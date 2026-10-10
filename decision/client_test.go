package decision

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testModel(t *testing.T, body string, adapter HTTPAdapter) *Model {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, body) }))
	t.Cleanup(server.Close)
	m, err := OpenHTTP(HTTPConfig{Endpoint: server.URL, Model: "test", Adapter: adapter})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestPrimitives(t *testing.T) {
	for _, tt := range []struct {
		q     Question
		body  string
		check func(Answer) bool
	}{
		{ChoiceQuestion{Options: []Option{{Label: "a"}, {Label: "b"}}}, `{"probabilities":{"a":0.25,"b":0.75}}`, func(a Answer) bool { return a.(Choice).Selected == "b" && a.(Choice).Confidence == .5 }},
		{ScoreQuestion{Levels: []string{"low", "high"}}, `{"probabilities":{"0":0.25,"1":0.75}}`, func(a Answer) bool { return a.(Score).Value == .75 }},
		{NoulQuestion{}, `{"noul":0.75}`, func(a Answer) bool { return a.(Noul).Probability == .75 }},
	} {
		m := testModel(t, `{"answers":{"answer":`+tt.body+`}}`, nil)
		ctx := testContext(t)
		task, err := m.Infer(ctx, "state\x00", tt.q) // JSON, unlike the removed C ABI, permits NUL.
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			a, err := task.Await(ctx)
			if err != nil || !tt.check(a) {
				t.Fatalf("%+v %v", a, err)
			}
		}
	}
}

func TestRequestAndTaskSnapshot(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer secret" || r.Header.Get("X-Custom") != "original" || !strings.Contains(string(body), `"criteria":{"z":"last","a":"first"}`) {
			t.Errorf("incorrect request: %s", body)
		}
		close(started)
		select {
		case <-release:
			io.WriteString(w, `{"answers":{"answer":{"probabilities":{"z":0.25,"a":0.75}}}}`)
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	headers := http.Header{"X-Custom": {"original"}}
	m, err := OpenHTTP(HTTPConfig{Endpoint: server.URL, Model: "test", APIKey: "secret", Headers: headers})
	if err != nil {
		t.Fatal(err)
	}
	headers.Set("X-Custom", "changed")
	wait := testContext(t)
	ctx, cancel := context.WithCancel(wait)
	defer cancel()
	q := ChoiceQuestion{Options: []Option{{"z", "last"}, {"a", "first"}}}
	task, err := m.Infer(ctx, "state", q)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-wait.Done():
		t.Fatal("request did not start")
	}
	q.Options[1].Label = "changed"
	stopped, stop := context.WithCancel(wait)
	stop()
	if _, err := task.Await(stopped); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	close(release) // Canceling a wait must not cancel the request.
	a, err := task.Await(wait)
	if err != nil || a.(Choice).Selected != "a" {
		t.Fatalf("%+v %v", a, err)
	}
	a.(Choice).Probabilities[0].Label = "mutated"
	cancel() // A completed result remains stable.
	a, err = task.Await(wait)
	if err != nil || a.(Choice).Probabilities[0].Label != "z" || calls.Load() != 1 {
		t.Fatalf("result changed or inference repeated: %+v %v", a, err)
	}
}

func TestChat(t *testing.T) {
	q := NoulQuestion{Instructions: "Refund?"}
	for _, adapter := range []ChatAdapter{{}, {JSONMode: true}, {JSONSchema: true}} {
		body, err := adapter.Encode("hosted", "state", q)
		if err != nil || !json.Valid(body) || !strings.Contains(string(body), `"model":"hosted"`) || !strings.Contains(string(body), `"messages"`) {
			t.Fatalf("invalid chat request: %s %v", body, err)
		}
		m := testModel(t, `{"choices":[{"finish_reason":"stop","message":{"content":"{\"probabilities\":[0.25,0.75]}"}}]}`, adapter)
		ctx := testContext(t)
		task, _ := m.Infer(ctx, "state", q)
		if a, err := task.Await(ctx); err != nil || a.(Noul).Probability != .75 {
			t.Fatalf("%+v %v", a, err)
		}
	}
}

func TestInvalidInputAndOutput(t *testing.T) {
	m := testModel(t, `{}`, nil)
	for _, q := range []Question{nil, (*ChoiceQuestion)(nil), (*ScoreQuestion)(nil), (*NoulQuestion)(nil), ChoiceQuestion{}, ChoiceQuestion{Options: []Option{{Label: "a"}, {Label: "a"}}}, ScoreQuestion{Levels: []string{"only"}}, NoulQuestion{Instructions: string([]byte{255})}} {
		if _, err := m.Infer(testContext(t), "state", q); err == nil {
			t.Fatalf("accepted invalid question: %+v", q)
		}
	}
	for _, tt := range []struct {
		a    HTTPAdapter
		body string
	}{
		{nil, `not JSON`}, {nil, `{"answers":{}}`},
		{nil, `{"answers":{"answer":{"noul":null}}}`},
		{nil, `{"answers":{"answer":{"noul":1.1}}}`},
		{ChatAdapter{}, `{"choices":[{"message":{"content":"{\"probabilities\":[0.2,0.2]}"}}]}`},
		{ChatAdapter{}, `{"choices":[{"message":{"content":"{\"probabilities\":[null,1]}"}}]}`},
		{ChatAdapter{}, `{"choices":[{"finish_reason":"length","message":{"content":"{\"probabilities\":[0.5,0.5]}"}}]}`},
		{ChatAdapter{}, `{"choices":[{"message":{"refusal":"no"}}]}`},
		{nil, strings.Repeat("x", (4<<20)+1)},
	} {
		m := testModel(t, tt.body, tt.a)
		ctx := testContext(t)
		task, _ := m.Infer(ctx, "state", NoulQuestion{})
		if _, err := task.Await(ctx); err == nil {
			t.Fatal("accepted invalid response")
		}
	}
}

func TestSystemOneRoundedDistributions(t *testing.T) {
	for _, count := range []int{31, 39, 255} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			q := ChoiceQuestion{}
			p := make(map[string]float64, count)
			for i := range count {
				label := fmt.Sprintf("option%d", i)
				q.Options = append(q.Options, Option{Label: label})
				p[label] = math.Round(1/float64(count)*1e4) / 1e4
			}
			body, err := json.Marshal(map[string]any{"answers": map[string]any{"answer": map[string]any{
				"type": "choice", "choice": "option1", "probabilities": p,
			}}})
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t)
			task, err := testModel(t, string(body), nil).Infer(ctx, "state", q)
			if err != nil {
				t.Fatal(err)
			}
			a, err := task.Await(ctx)
			if err != nil {
				t.Fatal(err)
			}
			choice := a.(Choice)
			if choice.Selected != "option1" {
				t.Fatalf("lost server selection: %s", choice.Selected)
			}
			sum := 0.0
			for _, option := range choice.Probabilities {
				if math.Abs(float64(option.Probability)-1/float64(count)) > 1e-12 {
					t.Fatalf("incorrect normalized probability: %v", option.Probability)
				}
				sum += float64(option.Probability)
			}
			if math.Abs(sum-1) > 1e-12 {
				t.Fatalf("probabilities sum to %v", sum)
			}
		})
	}
	ctx := testContext(t)
	m := testModel(t, `{"answers":{"answer":{"type":"score","probabilities":{"0":0.3333,"1":0.3333,"2":0.3333}}}}`, nil)
	task, err := m.Infer(ctx, "state", ScoreQuestion{Levels: []string{"low", "middle", "high"}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := task.Await(ctx)
	if err != nil || math.Abs(a.(Score).Value-1) > 1e-12 {
		t.Fatalf("incorrect normalized score: %+v %v", a, err)
	}
}

func TestSystemOneSelectionAndInvalidProbabilities(t *testing.T) {
	q := ChoiceQuestion{Options: []Option{{Label: "a"}, {Label: "b"}}}
	for _, tt := range []struct {
		answer   string
		selected string // empty means an error is expected
	}{
		{`{"choice":"b","probabilities":{"a":0.5,"b":0.5}}`, "b"},
		{`{"probabilities":{"a":0.5,"b":0.5}}`, "a"},
		{`{"choice":"unknown","probabilities":{"a":0.5,"b":0.5}}`, ""},
		{`{"choice":"","probabilities":{"a":0.5,"b":0.5}}`, ""},
		{`{"probabilities":{"a":0.4999,"b":0.4999}}`, ""}, // exceeds four-decimal rounding bound
		{`{"probabilities":{"a":0,"b":0}}`, ""},
		{`{"probabilities":{"a":-0.1,"b":1.1}}`, ""},
		{`{"probabilities":{"a":0.5,"unknown":0.5}}`, ""},
	} {
		ctx := testContext(t)
		task, err := testModel(t, `{"answers":{"answer":`+tt.answer+`}}`, nil).Infer(ctx, "state", q)
		if err != nil {
			t.Fatal(err)
		}
		a, err := task.Await(ctx)
		if tt.selected == "" {
			if err == nil {
				t.Fatalf("accepted invalid response: %s", tt.answer)
			}
		} else if err != nil || a.(Choice).Selected != tt.selected {
			t.Fatalf("unexpected selection: %+v %v", a, err)
		}
	}
}

func TestChatDoesNotUseSystemOneRoundingTolerance(t *testing.T) {
	q := ChoiceQuestion{Options: []Option{{Label: "a"}, {Label: "b"}}}
	ctx := testContext(t)
	m := testModel(t, `{"choices":[{"message":{"content":"{\"probabilities\":[0.25,0.75]}"}}]}`, ChatAdapter{})
	task, err := m.Infer(ctx, "state", q)
	if err != nil {
		t.Fatal(err)
	}
	if a, err := task.Await(ctx); err != nil || a.(Choice).Selected != "b" {
		t.Fatalf("incorrect chat argmax: %+v %v", a, err)
	}
	probabilities := make([]float64, 31)
	q.Options = nil
	for i := range probabilities {
		q.Options = append(q.Options, Option{Label: fmt.Sprint(i)})
		probabilities[i] = .0323
	}
	content, _ := json.Marshal(map[string]any{"probabilities": probabilities})
	body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": string(content)}}}})
	task, err = testModel(t, string(body), ChatAdapter{}).Infer(ctx, "state", q)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := task.Await(ctx); err == nil {
		t.Fatal("chat unexpectedly inherited System One rounding tolerance")
	}
}

func TestNonNilQuestionPointers(t *testing.T) {
	for _, q := range []Question{
		&ChoiceQuestion{Options: []Option{{Label: "a"}, {Label: "b"}}},
		&ScoreQuestion{Levels: []string{"low", "high"}},
		&NoulQuestion{},
	} {
		r, err := q.prepare()
		if err != nil {
			t.Fatal(err)
		}
		if nilQuestion(q) {
			t.Fatalf("valid pointer rejected: %T", q)
		}
		if _, err := decode(r, Prediction{Probabilities: []float64{.25, .75}}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHTTPCancellation(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		close(started)
		<-r.Context().Done()
		close(stopped)
	}))
	defer server.Close()
	m, _ := OpenHTTP(HTTPConfig{Endpoint: server.URL, Model: "test"})
	wait := testContext(t)
	ctx, cancel := context.WithCancel(wait)
	defer cancel()
	task, _ := m.Infer(ctx, "state", NoulQuestion{})
	select {
	case <-started:
	case <-wait.Done():
		t.Fatal("request did not start")
	}
	cancel()
	if _, err := task.Await(wait); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	case <-wait.Done():
		t.Fatal("HTTP request was not canceled")
	}
}

func TestHTTPStatusAndRedirect(t *testing.T) {
	for _, code := range []int{401, 429, 503, 307} {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Location", "/elsewhere")
			w.WriteHeader(code)
			io.WriteString(w, "sensitive response")
		}))
		m, _ := OpenHTTP(HTTPConfig{Endpoint: server.URL, Model: "test"})
		ctx := testContext(t)
		task, _ := m.Infer(ctx, "state", NoulQuestion{})
		_, err := task.Await(ctx)
		server.Close()
		var status *HTTPError
		if !errors.As(err, &status) || status.StatusCode != code || calls.Load() != 1 || strings.Contains(err.Error(), "sensitive") {
			t.Fatalf("incorrect HTTP error: %v", err)
		}
	}
}
