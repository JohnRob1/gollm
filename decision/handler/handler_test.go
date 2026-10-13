package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gollm/decision"
	"gollm/decision/handler"
)

func server(test *testing.T, handler http.HandlerFunc) {
	test.Helper()
	local := httptest.NewServer(handler)
	test.Cleanup(local.Close)
	test.Setenv("GOLLM_HTTP_ENDPOINT", local.URL)
	test.Setenv("GOLLM_HTTP_MODEL", "")
	test.Setenv("GOLLM_API_KEY", "")
}

func TestMixedBatchSnapshotsInputsAndDecodesByID(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		var payload struct {
			Model, State string
			Questions    map[string]struct {
				Type         string
				Instructions string
				Criteria     json.RawMessage
			}
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			test.Error(err)
		}
		if payload.Model != "laya:en" || payload.State != "shared state" || len(payload.Questions) != 3 {
			test.Errorf("incorrect request: %+v", payload)
		}
		if payload.Questions["000"].Type != "noul" || payload.Questions["000"].Instructions != "refund" || payload.Questions["001"].Type != "choice" || string(payload.Questions["001"].Criteria) != `{"z":"last","a":"first"}` || payload.Questions["002"].Type != "score" || string(payload.Questions["002"].Criteria) != `["low","medium","high"]` {
			test.Errorf("incorrect typed questions: %+v", payload.Questions)
		}
		io.WriteString(writer, `{"answers":{"002":{"type":"score","probabilities":{"0":0.3333,"1":0.3333,"2":0.3333}},"000":{"type":"noul","noul":0.75},"001":{"type":"choice","choice":"a","probabilities":{"z":0.5,"a":0.5}}}}`)
	})
	var probability decision.Probability
	var selection decision.ChoiceResult
	var rating decision.ScoreResult
	var requests []handler.Request
	options := []decision.Option{{Label: "z", Description: "last"}, {Label: "a", Description: "first"}}
	levels := []string{"low", "medium", "high"}
	requests = append(requests, handler.Noul(&probability, "refund"))
	requests = append(requests, handler.Choice(&selection, "route", options...))
	requests = append(requests, handler.Score(&rating, "urgency", levels...))
	options[0].Label = "mutated"
	levels[0] = "mutated"
	if err := handler.Handle(context.Background(), "shared state", requests...); err != nil {
		test.Fatal(err)
	}
	if calls.Load() != 1 || probability != .75 || selection.Selected != "a" || selection.Probabilities[0].Label != "z" || selection.Confidence != 0 || rating.Value != 1 || rating.Levels[0] != "low" {
		test.Fatalf("incorrect batch results: calls=%d probability=%v choice=%+v score=%+v", calls.Load(), probability, selection, rating)
	}
}

func TestInvalidBatchDoesNotSendHTTP(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) { calls.Add(1) })
	var probability decision.Probability
	var selection decision.ChoiceResult
	var rating decision.ScoreResult
	tooMany := make([]handler.Request, 257)
	for index := range tooMany {
		tooMany[index] = handler.Noul(&probability, "refund")
	}
	for _, testCase := range []struct {
		name     string
		requests []handler.Request
	}{
		{"empty", nil},
		{"zero request", []handler.Request{{}}},
		{"nil noul destination", []handler.Request{handler.Noul(nil, "refund")}},
		{"nil choice destination", []handler.Request{handler.Choice(nil, "route", decision.Option{Label: "a"}, decision.Option{Label: "b"})}},
		{"nil score destination", []handler.Request{handler.Score(nil, "rate", "low", "high")}},
		{"invalid statement", []handler.Request{handler.Noul(&probability, string([]byte{255}))}},
		{"duplicate labels", []handler.Request{handler.Choice(&selection, "route", decision.Option{Label: "a"}, decision.Option{Label: "a"})}},
		{"invalid levels", []handler.Request{handler.Score(&rating, "rate", "only")}},
		{"too many", tooMany},
	} {
		test.Run(testCase.name, func(test *testing.T) {
			if err := handler.Handle(context.Background(), "state", testCase.requests...); err == nil {
				test.Fatal("accepted invalid batch")
			}
		})
	}

	var requests []handler.Request
	requests = append(requests, handler.Noul(&probability, "refund"))
	if err := handler.Handle(context.Background(), string([]byte{255}), requests...); err == nil {
		test.Fatal("accepted invalid state")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := handler.Handle(ctx, "state", requests...); !errors.Is(err, context.Canceled) {
		test.Fatal(err)
	}
	if calls.Load() != 0 {
		test.Fatalf("invalid input sent %d requests", calls.Load())
	}
}

func TestMalformedResponseDoesNotUpdateAnyDestination(test *testing.T) {
	for _, response := range []string{
		`not JSON`,
		`{"answers":{}}`,
		`{"answers":{"000":{"noul":0.75},"unknown":{"noul":0.25}}}`,
		`{"answers":{"000":{"noul":0.75},"001":{"noul":0.25},"extra":{"noul":0.5}}}`,
		`{"answers":{"000":{"noul":0.75},"001":null}}`,
		`{"answers":{"000":{"noul":0.75},"001":{"noul":1.1}}}`,
		`{"answers":{"000":{"noul":0.75},"001":{"type":"choice","noul":0.25}}}`,
		`{"answers":{"000":{"noul":0.75},"001":{"noul":null}}}`,
	} {
		test.Run(response, func(test *testing.T) {
			server(test, func(writer http.ResponseWriter, request *http.Request) { io.WriteString(writer, response) })
			first, second := decision.Probability(.1), decision.Probability(.2)
			var requests []handler.Request
			requests = append(requests, handler.Noul(&first, "first"))
			requests = append(requests, handler.Noul(&second, "second"))
			if err := handler.Handle(context.Background(), "state", requests...); err == nil {
				test.Fatal("accepted malformed response")
			}
			if first != .1 || second != .2 {
				test.Fatalf("partially updated results: %v %v", first, second)
			}
		})
	}
}

func TestBatchLimitAndReuse(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		var payload struct {
			State     string
			Questions map[string]json.RawMessage
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			test.Error(err)
		}
		answers := make(map[string]any, len(payload.Questions))
		probability := .25
		if payload.State == "second" {
			probability = .75
		}
		for id := range payload.Questions {
			answers[id] = map[string]any{"type": "noul", "noul": probability}
		}
		json.NewEncoder(writer).Encode(map[string]any{"answers": answers})
	})
	results := make([]decision.Probability, 256)
	var requests []handler.Request
	for index := range results {
		requests = append(requests, handler.Noul(&results[index], "refund"))
	}
	for _, state := range []string{"first", "second"} {
		if err := handler.Handle(context.Background(), state, requests...); err != nil {
			test.Fatal(err)
		}
		expected := decision.Probability(.25)
		if state == "second" {
			expected = .75
		}
		for _, result := range results {
			if result != expected {
				test.Fatalf("incorrect reused result: %v", result)
			}
		}
	}
	if calls.Load() != 2 {
		test.Fatalf("expected one request per run, got %d", calls.Load())
	}
}

func TestBatchCancellation(test *testing.T) {
	started := make(chan struct{})
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		io.Copy(io.Discard, request.Body)
		close(started)
		<-request.Context().Done()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	probability := decision.Probability(.1)
	var requests []handler.Request
	requests = append(requests, handler.Noul(&probability, "refund"))
	done := make(chan error, 1)
	go func() { done <- handler.Handle(ctx, "state", requests...) }()
	select {
	case <-started:
	case <-ctx.Done():
		test.Fatal("request did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			test.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		test.Fatal("request did not cancel")
	}
	if probability != .1 {
		test.Fatal("canceled request updated destination")
	}
}

func TestBatchHTTPError(test *testing.T) {
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusServiceUnavailable)
		io.WriteString(writer, "sensitive input")
	})
	var probability decision.Probability
	var requests []handler.Request
	requests = append(requests, handler.Noul(&probability, "refund"))
	err := handler.Handle(context.Background(), "state", requests...)
	var status *decision.HTTPError
	if !errors.As(err, &status) || status.StatusCode != 503 || strings.Contains(err.Error(), "sensitive") {
		test.Fatalf("incorrect HTTP error: %v", err)
	}
}

func TestConcurrentHandlerCallsUseIndependentResults(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		io.WriteString(writer, `{"answers":{"000":{"type":"noul","noul":0.75}}}`)
	})
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			var probability decision.Probability
			if err := handler.Handle(context.Background(), "state", handler.Noul(&probability, "refund")); err != nil {
				test.Error(err)
			}
			if probability != .75 {
				test.Errorf("incorrect independent result: %v", probability)
			}
		}()
	}
	group.Wait()
	if calls.Load() != 8 {
		test.Fatalf("incorrect request count: %d", calls.Load())
	}
}
