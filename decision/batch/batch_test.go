package batch_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gollm/decision"
	"gollm/decision/batch"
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
	var requests batch.Batch
	options := []decision.Option{{Label: "z", Description: "last"}, {Label: "a", Description: "first"}}
	levels := []string{"low", "medium", "high"}
	requests.Noul(&probability, "refund")
	requests.Choice(&selection, "route", options...)
	requests.Score(&rating, "urgency", levels...)
	options[0].Label = "mutated"
	levels[0] = "mutated"
	if err := requests.Run(context.Background(), "shared state"); err != nil {
		test.Fatal(err)
	}
	if calls.Load() != 1 || probability != .75 || selection.Selected != "a" || selection.Probabilities[0].Label != "z" || selection.Confidence != 0 || rating.Value != 1 || rating.Levels[0] != "low" {
		test.Fatalf("incorrect batch results: calls=%d probability=%v choice=%+v score=%+v", calls.Load(), probability, selection, rating)
	}
}

func TestInvalidBatchDoesNotSendHTTP(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) { calls.Add(1) })
	for _, testCase := range []struct {
		name      string
		configure func(*batch.Batch)
	}{
		{"empty", func(*batch.Batch) {}},
		{"nil noul destination", func(requests *batch.Batch) { requests.Noul(nil, "refund") }},
		{"nil choice destination", func(requests *batch.Batch) {
			requests.Choice(nil, "route", decision.Option{Label: "a"}, decision.Option{Label: "b"})
		}},
		{"nil score destination", func(requests *batch.Batch) { requests.Score(nil, "rate", "low", "high") }},
		{"invalid statement", func(requests *batch.Batch) {
			var probability decision.Probability
			requests.Noul(&probability, string([]byte{255}))
		}},
		{"duplicate choice labels", func(requests *batch.Batch) {
			var selection decision.ChoiceResult
			requests.Choice(&selection, "route", decision.Option{Label: "a"}, decision.Option{Label: "a"})
		}},
		{"invalid score levels", func(requests *batch.Batch) { var rating decision.ScoreResult; requests.Score(&rating, "rate", "only") }},
		{"too many", func(requests *batch.Batch) {
			for range 257 {
				var probability decision.Probability
				requests.Noul(&probability, "refund")
			}
		}},
	} {
		test.Run(testCase.name, func(test *testing.T) {
			var requests batch.Batch
			testCase.configure(&requests)
			if err := requests.Run(context.Background(), "state"); err == nil {
				test.Fatal("accepted invalid batch")
			}
		})
	}
	var probability decision.Probability
	var requests batch.Batch
	requests.Noul(&probability, "refund")
	if err := requests.Run(context.Background(), string([]byte{255})); err == nil {
		test.Fatal("accepted invalid state")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := requests.Run(ctx, "state"); !errors.Is(err, context.Canceled) {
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
			var requests batch.Batch
			requests.Noul(&first, "first")
			requests.Noul(&second, "second")
			if err := requests.Run(context.Background(), "state"); err == nil {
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
	var requests batch.Batch
	for index := range results {
		requests.Noul(&results[index], "refund")
	}
	for _, state := range []string{"first", "second"} {
		if err := requests.Run(context.Background(), state); err != nil {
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
	var requests batch.Batch
	requests.Noul(&probability, "refund")
	done := make(chan error, 1)
	go func() { done <- requests.Run(ctx, "state") }()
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
	var requests batch.Batch
	requests.Noul(&probability, "refund")
	err := requests.Run(context.Background(), "state")
	var status *decision.HTTPError
	if !errors.As(err, &status) || status.StatusCode != 503 || strings.Contains(err.Error(), "sensitive") {
		test.Fatalf("incorrect HTTP error: %v", err)
	}
}
