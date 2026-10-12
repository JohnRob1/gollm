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
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"GOLLM_HTTP_ENDPOINT", "GOLLM_HTTP_MODEL", "GOLLM_HTTP_PROTOCOL", "GOLLM_API_KEY"} {
		t.Setenv(name, "")
	}
}

func mockHTTP(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	clearEnv(t)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("GOLLM_HTTP_ENDPOINT", server.URL)
}

func mockResponse(t *testing.T, body string) {
	t.Helper()
	mockHTTP(t, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, body) })
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestPrimitives(t *testing.T) {
	t.Run("choice", func(t *testing.T) {
		mockResponse(t, `{"answers":{"answer":{"probabilities":{"a":0.25,"b":0.75}}}}`)
		a, err := Choice(testContext(t), "state\x00", "pick", Option{Label: "a"}, Option{Label: "b"})
		if err != nil || a.Selected != "b" || a.Confidence != .5 || len(a.Probabilities) != 2 {
			t.Fatalf("%+v %v", a, err)
		}
	})
	t.Run("score", func(t *testing.T) {
		mockResponse(t, `{"answers":{"answer":{"probabilities":{"0":0.25,"1":0.75}}}}`)
		a, err := Score(testContext(t), "state", "rate", "low", "high")
		if err != nil || a.Value != .75 || a.Confidence != .5 || a.Levels[1] != "high" {
			t.Fatalf("%+v %v", a, err)
		}
	})
	t.Run("noul", func(t *testing.T) {
		mockResponse(t, `{"answers":{"answer":{"noul":0.75}}}`)
		p, err := Noul(testContext(t), "state", "Refund?")
		if err != nil || p != .75 {
			t.Fatalf("%v %v", p, err)
		}
	})
}

func TestDefaultConfiguration(t *testing.T) {
	clearEnv(t)
	m, err := httpFromEnv() // Configuration inspection never connects to a model.
	if err != nil {
		t.Fatal(err)
	}
	if m.endpoint != "http://127.0.0.1:11435/v1/systemone" || m.model != "laya:en" || m.client.Timeout != time.Minute || m.headers.Get("Authorization") != "" {
		t.Fatalf("incorrect defaults: %+v", m)
	}
	if _, ok := m.adapter.(systemOneAdapter); !ok {
		t.Fatalf("incorrect default adapter: %T", m.adapter)
	}
}

func TestEnvironmentOverridesAndRequest(t *testing.T) {
	var calls atomic.Int32
	mockHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer secret" || r.Header.Get("Content-Type") != "application/json" || !strings.Contains(string(body), `"model":"custom"`) || !strings.Contains(string(body), `"criteria":{"z":"last","a":"first"}`) {
			t.Errorf("incorrect request: %s", body)
		}
		io.WriteString(w, `{"answers":{"answer":{"probabilities":{"z":0.25,"a":0.75}}}}`)
	})
	t.Setenv("GOLLM_HTTP_MODEL", "custom")
	t.Setenv("GOLLM_API_KEY", "secret")
	options := []Option{{"z", "last"}, {"a", "first"}}
	a, err := Choice(testContext(t), "state", "pick", options...)
	if err != nil || a.Selected != "a" {
		t.Fatalf("%+v %v", a, err)
	}
	a.Probabilities[0].Label = "mutated"
	if options[0].Label != "z" {
		t.Fatal("result aliases input")
	}
	b, err := Choice(testContext(t), "state", "pick", options...)
	if err != nil || b.Probabilities[0].Label != "z" || calls.Load() != 2 {
		t.Fatalf("calls do not produce independent results: %+v %v", b, err)
	}
}

func TestConfigurationReadPerCall(t *testing.T) {
	mockResponse(t, `{"answers":{"answer":{"noul":0.75}}}`)
	ctx := testContext(t)
	if p, err := Noul(ctx, "state", "Refund?"); err != nil || p != .75 {
		t.Fatalf("%v %v", p, err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"model":"hosted"`) || !strings.Contains(string(body), `"messages"`) || !strings.Contains(string(body), `"type":"json_schema"`) || r.Header.Get("Authorization") != "Bearer new-key" {
			t.Errorf("configuration was not refreshed: %s", body)
		}
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"{\"probabilities\":[0.8,0.2]}"}}]}`)
	}))
	defer server.Close()
	t.Setenv("GOLLM_HTTP_ENDPOINT", server.URL)
	t.Setenv("GOLLM_HTTP_PROTOCOL", "chat")
	t.Setenv("GOLLM_HTTP_MODEL", "hosted")
	t.Setenv("GOLLM_API_KEY", "new-key")
	if p, err := Noul(ctx, "state", "Refund?"); err != nil || p != .2 {
		t.Fatalf("%v %v", p, err)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	for _, tt := range []struct{ name, value string }{
		{"GOLLM_HTTP_ENDPOINT", "localhost:11435"},
		{"GOLLM_HTTP_ENDPOINT", "ftp://example.com"},
		{"GOLLM_HTTP_ENDPOINT", "http://user:secret@example.com"},
		{"GOLLM_HTTP_ENDPOINT", "https://example.com/#fragment"},
		{"GOLLM_HTTP_ENDPOINT", "http://"},
		{"GOLLM_HTTP_MODEL", " "},
		{"GOLLM_HTTP_MODEL", string([]byte{255})},
		{"GOLLM_API_KEY", "secret\r\nheader"},
		{"GOLLM_HTTP_PROTOCOL", "unknown"},
	} {
		t.Run(tt.name+"="+tt.value, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(tt.name, tt.value)
			if _, err := Noul(testContext(t), "state", "Refund?"); err == nil {
				t.Fatal("accepted invalid configuration")
			}
		})
	}
}

func TestInvalidInputDoesNotSendHTTP(t *testing.T) {
	var calls atomic.Int32
	mockHTTP(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	ctx := testContext(t)
	bad := string([]byte{255})
	for _, options := range [][]Option{nil, {{Label: "a"}}, {{Label: "a"}, {Label: "a"}}, {{}, {Label: "b"}}, {{Label: bad}, {Label: "b"}}, {{Label: "a", Description: bad}, {Label: "b"}}} {
		if _, err := Choice(ctx, "state", "pick", options...); err == nil {
			t.Fatalf("accepted invalid options: %+v", options)
		}
	}
	for _, levels := range [][]string{nil, {"only"}, {"low", bad}} {
		if _, err := Score(ctx, "state", "rate", levels...); err == nil {
			t.Fatalf("accepted invalid levels: %+v", levels)
		}
	}
	if _, err := Noul(ctx, bad, "Refund?"); err == nil {
		t.Fatal("accepted invalid state")
	}
	if _, err := Noul(ctx, "state", bad); err == nil {
		t.Fatal("accepted invalid statement")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Noul(canceled, "state", "Refund?"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatal("invalid input sent HTTP requests")
	}
}

func TestInvalidOutput(t *testing.T) {
	for _, tt := range []struct{ protocol, body string }{
		{"systemone", `not JSON`}, {"systemone", `{"answers":{}}`},
		{"systemone", `{"answers":{"answer":{"noul":null}}}`},
		{"systemone", `{"answers":{"answer":{"noul":1.1}}}`},
		{"systemone", `{"answers":{"answer":{"type":"choice","noul":0.5}}}`},
		{"chat", `{"choices":[{"message":{"content":"{\"probabilities\":[0.2,0.2]}"}}]}`},
		{"chat", `{"choices":[{"message":{"content":"{\"probabilities\":[null,1]}"}}]}`},
		{"chat", `{"choices":[{"finish_reason":"length","message":{"content":"{\"probabilities\":[0.5,0.5]}"}}]}`},
		{"chat", `{"choices":[{"message":{"refusal":"no"}}]}`},
		{"systemone", strings.Repeat("x", (4<<20)+1)},
	} {
		mockResponse(t, tt.body)
		t.Setenv("GOLLM_HTTP_PROTOCOL", tt.protocol)
		if _, err := Noul(testContext(t), "state", "Refund?"); err == nil {
			t.Fatal("accepted invalid response")
		}
	}
}

func TestSystemOneRoundedDistributions(t *testing.T) {
	for _, count := range []int{31, 39, 255} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			var options []Option
			p := make(map[string]float64, count)
			for i := range count {
				label := fmt.Sprintf("option%d", i)
				options = append(options, Option{Label: label})
				p[label] = math.Round(1/float64(count)*1e4) / 1e4
			}
			body, err := json.Marshal(map[string]any{"answers": map[string]any{"answer": map[string]any{
				"type": "choice", "choice": "option1", "probabilities": p,
			}}})
			if err != nil {
				t.Fatal(err)
			}
			mockResponse(t, string(body))
			choice, err := Choice(testContext(t), "state", "pick", options...)
			if err != nil {
				t.Fatal(err)
			}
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
	mockResponse(t, `{"answers":{"answer":{"type":"score","probabilities":{"0":0.3333,"1":0.3333,"2":0.3333}}}}`)
	a, err := Score(testContext(t), "state", "rate", "low", "middle", "high")
	if err != nil || math.Abs(a.Value-1) > 1e-12 {
		t.Fatalf("incorrect normalized score: %+v %v", a, err)
	}
}

func TestSystemOneSelectionAndInvalidProbabilities(t *testing.T) {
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
		mockResponse(t, `{"answers":{"answer":`+tt.answer+`}}`)
		a, err := Choice(testContext(t), "state", "pick", Option{Label: "a"}, Option{Label: "b"})
		if tt.selected == "" {
			if err == nil {
				t.Fatalf("accepted invalid response: %s", tt.answer)
			}
		} else if err != nil || a.Selected != tt.selected {
			t.Fatalf("unexpected selection: %+v %v", a, err)
		}
	}
}

func TestChatDoesNotUseSystemOneRoundingTolerance(t *testing.T) {
	mockResponse(t, `{"choices":[{"message":{"content":"{\"probabilities\":[0.25,0.75]}"}}]}`)
	t.Setenv("GOLLM_HTTP_PROTOCOL", "chat")
	ctx := testContext(t)
	if a, err := Choice(ctx, "state", "pick", Option{Label: "a"}, Option{Label: "b"}); err != nil || a.Selected != "b" {
		t.Fatalf("incorrect chat argmax: %+v %v", a, err)
	}
	probabilities := make([]float64, 31)
	var options []Option
	for i := range probabilities {
		options = append(options, Option{Label: fmt.Sprint(i)})
		probabilities[i] = .0323
	}
	content, _ := json.Marshal(map[string]any{"probabilities": probabilities})
	body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": string(content)}}}})
	mockResponse(t, string(body))
	t.Setenv("GOLLM_HTTP_PROTOCOL", "chat")
	if _, err := Choice(ctx, "state", "pick", options...); err == nil {
		t.Fatal("chat unexpectedly inherited System One rounding tolerance")
	}
}

func TestHTTPCancellation(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	mockHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		close(started)
		<-r.Context().Done()
		close(stopped)
	})
	wait := testContext(t)
	ctx, cancel := context.WithCancel(wait)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := Noul(ctx, "state", "Refund?")
		done <- err
	}()
	select {
	case <-started:
	case <-wait.Done():
		t.Fatal("request did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-wait.Done():
		t.Fatal("call did not return after cancellation")
	}
	select {
	case <-stopped:
	case <-wait.Done():
		t.Fatal("HTTP request was not canceled")
	}
}

func TestConcurrentCalls(t *testing.T) {
	var calls atomic.Int32
	mockHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		io.WriteString(w, `{"answers":{"answer":{"noul":0.75}}}`)
	})
	ctx := testContext(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if p, err := Noul(ctx, "state", "Refund?"); err != nil || p != .75 {
				t.Errorf("%v %v", p, err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 8 {
		t.Fatalf("got %d HTTP requests", calls.Load())
	}
}

func TestHTTPStatusAndRedirect(t *testing.T) {
	for _, code := range []int{401, 429, 503, 307} {
		var calls atomic.Int32
		mockHTTP(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Location", "/elsewhere")
			w.WriteHeader(code)
			io.WriteString(w, "sensitive response")
		})
		_, err := Noul(testContext(t), "state", "Refund?")
		var status *HTTPError
		if !errors.As(err, &status) || status.StatusCode != code || calls.Load() != 1 || strings.Contains(err.Error(), "sensitive") {
			t.Fatalf("incorrect HTTP error: %v", err)
		}
	}
}
