package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gollm/decision"
	"gollm/decision/choice"
	"gollm/decision/handler"
	"gollm/decision/noul"
	"gollm/decision/score"
)

type payload struct {
	Model, State string
	Questions    map[string]struct {
		Type, Instructions string
		Criteria           json.RawMessage
	}
}

func server(test *testing.T, serve http.HandlerFunc) {
	test.Helper()
	local := httptest.NewServer(serve)
	test.Cleanup(local.Close)
	test.Setenv("GOLLM_HTTP_ENDPOINT", local.URL)
	test.Setenv("GOLLM_HTTP_MODEL", "")
	test.Setenv("GOLLM_API_KEY", "")
}
func read(test *testing.T, request *http.Request) payload {
	test.Helper()
	var body payload
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		test.Error(err)
	}
	return body
}
func respond(writer http.ResponseWriter, body payload) {
	answers := map[string]any{}
	for id, question := range body.Questions {
		switch question.Type {
		case "noul":
			answers[id] = map[string]any{"type": "noul", "noul": .75}
		case "choice":
			answers[id] = map[string]any{"type": "choice", "choice": "a", "probabilities": map[string]float64{"z": .5, "a": .5}}
		case "score":
			answers[id] = map[string]any{"type": "score", "probabilities": map[string]float64{"0": .25, "1": .75}}
		}
	}
	json.NewEncoder(writer).Encode(map[string]any{"answers": answers})
}
func handlerContext(test *testing.T, window time.Duration) context.Context {
	test.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	test.Cleanup(cancel)
	return handler.New(window).Context(ctx)
}
func TestConcurrentPrimitivesShareOneRequest(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		body := read(test, request)
		if body.State != "shared state" || len(body.Questions) != 3 {
			test.Errorf("incorrect batch: %+v", body)
		}
		for _, question := range body.Questions {
			if question.Type == "choice" && string(question.Criteria) != `{"z":"last","a":"first"}` {
				test.Errorf("lost criteria order: %s", question.Criteria)
			}
		}
		respond(writer, body)
	})
	ctx := handlerContext(test, 100*time.Millisecond)
	start := make(chan struct{})
	var group sync.WaitGroup
	group.Add(3)
	go func() {
		defer group.Done()
		<-start
		probability, err := noul.Noul(ctx, "shared state", "refund")
		if err != nil || probability != .75 {
			test.Errorf("noul: %v %v", probability, err)
		}
	}()
	go func() {
		defer group.Done()
		<-start
		result, err := choice.Choice(ctx, "shared state", "route", decision.Option{Label: "z", Description: "last"}, decision.Option{Label: "a", Description: "first"})
		if err != nil || result.Selected != "a" || result.Probabilities[0].Label != "z" {
			test.Errorf("choice: %+v %v", result, err)
		}
	}()
	go func() {
		defer group.Done()
		<-start
		result, err := score.Score(ctx, "shared state", "rate", "low", "high")
		if err != nil || result.Value != .75 {
			test.Errorf("score: %+v %v", result, err)
		}
	}()
	close(start)
	group.Wait()
	if calls.Load() != 1 {
		test.Fatalf("expected one HTTP request, got %d", calls.Load())
	}
}
func TestDifferentStatesAreSeparate(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		body := read(test, request)
		if len(body.Questions) != 1 {
			test.Error("combined different states")
		}
		respond(writer, body)
	})
	ctx := handlerContext(test, 20*time.Millisecond)
	var group sync.WaitGroup
	for _, state := range []string{"first", "second"} {
		group.Add(1)
		go func() {
			defer group.Done()
			if _, err := noul.Noul(ctx, state, "refund"); err != nil {
				test.Error(err)
			}
		}()
	}
	group.Wait()
	if calls.Load() != 2 {
		test.Fatalf("incorrect request count: %d", calls.Load())
	}
}

func TestAnswersReturnToTheCorrectConcurrentCaller(test *testing.T) {
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		body := read(test, request)
		if len(body.Questions) != 8 {
			test.Errorf("expected 8 questions, got %d", len(body.Questions))
		}
		answers := make(map[string]any)
		for id, question := range body.Questions {
			index, err := strconv.Atoi(question.Instructions)
			if err != nil {
				test.Error(err)
			}
			answers[id] = map[string]any{"type": "noul", "noul": float64(index) / 10}
		}
		json.NewEncoder(writer).Encode(map[string]any{"answers": answers})
	})
	ctx := handlerContext(test, 100*time.Millisecond)
	var group sync.WaitGroup
	start := make(chan struct{})
	for index := range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			probability, err := noul.Noul(ctx, "state", strconv.Itoa(index))
			if err != nil || probability != decision.Probability(float64(index)/10) {
				test.Errorf("incorrect result for caller %d: %v %v", index, probability, err)
			}
		}()
	}
	close(start)
	group.Wait()
}
func TestInvalidAndCanceledCallsDoNotSend(test *testing.T) {
	var calls atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		respond(writer, read(test, request))
	})
	ctx := handlerContext(test, time.Second)
	if _, err := noul.Noul(ctx, string([]byte{255}), "refund"); err == nil {
		test.Error("accepted invalid state")
	}
	if _, err := choice.Choice(ctx, "state", "route", decision.Option{Label: "a"}); err == nil {
		test.Error("accepted invalid options")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := noul.Noul(canceled, "state", "refund"); !errors.Is(err, context.Canceled) {
		test.Fatal(err)
	}
	pending, stop := context.WithTimeout(ctx, 10*time.Millisecond)
	defer stop()
	if _, err := noul.Noul(pending, "state", "refund"); !errors.Is(err, context.DeadlineExceeded) {
		test.Fatal(err)
	}
	if calls.Load() != 0 {
		test.Fatalf("invalid/canceled calls sent %d requests", calls.Load())
	}
}
func TestCancellationDoesNotAbortOtherCallers(test *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		body := read(test, request)
		if len(body.Questions) != 2 {
			test.Errorf("expected two questions, got %d", len(body.Questions))
		}
		close(started)
		select {
		case <-release:
			respond(writer, body)
		case <-request.Context().Done():
			test.Error("one caller canceled shared request")
		}
	})
	ctx := handlerContext(test, 100*time.Millisecond)
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	first := make(chan error, 1)
	second := make(chan error, 1)
	go func() { _, err := noul.Noul(canceled, "state", "first"); first <- err }()
	go func() {
		probability, err := noul.Noul(ctx, "state", "second")
		if err == nil && probability != .75 {
			err = errors.New("incorrect probability")
		}
		second <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		test.Fatal("request did not start")
	}
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		test.Fatal(err)
	}
	close(release)
	if err := <-second; err != nil {
		test.Fatal(err)
	}
}
func TestAllCanceledCallersCancelSharedHTTP(test *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		io.Copy(io.Discard, request.Body)
		close(started)
		<-request.Context().Done()
		close(stopped)
	})
	ctx := handlerContext(test, time.Millisecond)
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := noul.Noul(canceled, "state", "refund"); done <- err }()
	select {
	case <-started:
	case <-ctx.Done():
		test.Fatal("request did not start")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		test.Fatal(err)
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		test.Fatal("shared request did not cancel")
	}
}
func TestBatchSizeNeverExceeds256(test *testing.T) {
	var calls, questions atomic.Int32
	server(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		body := read(test, request)
		if len(body.Questions) > 256 {
			test.Errorf("oversized batch: %d", len(body.Questions))
		}
		questions.Add(int32(len(body.Questions)))
		respond(writer, body)
	})
	ctx := handlerContext(test, 100*time.Millisecond)
	var group sync.WaitGroup
	start := make(chan struct{})
	for range 300 {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			probability, err := noul.Noul(ctx, "state", "refund")
			if err != nil || probability != .75 {
				test.Errorf("%v %v", probability, err)
			}
		}()
	}
	close(start)
	group.Wait()
	if questions.Load() != 300 || calls.Load() < 2 {
		test.Fatalf("incorrect partition: requests=%d questions=%d", calls.Load(), questions.Load())
	}
}
func TestMalformedResponseAndHTTPFailureReachCallers(test *testing.T) {
	for _, body := range []string{`not JSON`, `{"answers":{}}`, `{"answers":{"000":{"noul":1.1}}}`} {
		test.Run(body, func(test *testing.T) {
			server(test, func(writer http.ResponseWriter, request *http.Request) { io.WriteString(writer, body) })
			if _, err := noul.Noul(handlerContext(test, time.Millisecond), "state", "refund"); err == nil {
				test.Error("accepted malformed answer")
			}
		})
	}
	test.Run("HTTP status", func(test *testing.T) {
		server(test, func(writer http.ResponseWriter, request *http.Request) { writer.WriteHeader(503) })
		_, err := noul.Noul(handlerContext(test, time.Millisecond), "state", "refund")
		var status *decision.HTTPError
		if !errors.As(err, &status) || status.StatusCode != 503 {
			test.Fatal(err)
		}
	})
}
