package decision_test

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

	. "gollm/decision"
	"gollm/decision/types"
)

func clearEnv(test *testing.T) {
	test.Helper()
	for _, name := range []string{"GOLLM_HTTP_ENDPOINT", "GOLLM_HTTP_MODEL", "GOLLM_API_KEY"} {
		test.Setenv(name, "")
	}
}

func mockHTTP(test *testing.T, handler http.HandlerFunc) {
	test.Helper()
	clearEnv(test)
	server := httptest.NewServer(handler)
	test.Cleanup(server.Close)
	test.Setenv("GOLLM_HTTP_ENDPOINT", server.URL)
}

func mockResponse(test *testing.T, body string) {
	test.Helper()
	mockHTTP(test, func(writer http.ResponseWriter, request *http.Request) { io.WriteString(writer, body) })
}

func testContext(test *testing.T) context.Context {
	test.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	test.Cleanup(cancel)
	return ctx
}

func TestPrimitives(test *testing.T) {
	test.Run("choice", func(test *testing.T) {
		mockResponse(test, `{"answers":{"000":{"probabilities":{"a":0.25,"b":0.75}}}}`)
		result, err := Choice(testContext(test), "state\x00", "pick", types.Option{Label: "a"}, types.Option{Label: "b"})
		if err != nil || result.Selected != "b" || result.Confidence != .5 || len(result.Probabilities) != 2 {
			test.Fatalf("%+v %v", result, err)
		}
	})
	test.Run("score", func(test *testing.T) {
		mockResponse(test, `{"answers":{"000":{"probabilities":{"0":0.25,"1":0.75}}}}`)
		result, err := Score(testContext(test), "state", "rate", "low", "high")
		if err != nil || result.Value != .75 || result.Confidence != .5 || result.Levels[1] != "high" {
			test.Fatalf("%+v %v", result, err)
		}
	})
	test.Run("noul", func(test *testing.T) {
		mockResponse(test, `{"answers":{"000":{"noul":0.75}}}`)
		probability, err := Noul(testContext(test), "state", "Refund?")
		if err != nil || probability != .75 {
			test.Fatalf("%v %v", probability, err)
		}
	})
}

func TestSystemOneRequestShapes(test *testing.T) {
	for _, testCase := range []struct {
		name     string
		criteria string
		response string
		call     func(context.Context) error
	}{
		{"choice", `{"billing":"Payments","technical":"Troubleshooting"}`, `{"probabilities":{"billing":0.75,"technical":0.25}}`, func(ctx context.Context) error {
			_, err := Choice(ctx, "customer input", "instructions", types.Option{Label: "billing", Description: "Payments"}, types.Option{Label: "technical", Description: "Troubleshooting"})
			return err
		}},
		{"score", `["low","medium","high"]`, `{"probabilities":{"0":0.25,"1":0.5,"2":0.25}}`, func(ctx context.Context) error {
			_, err := Score(ctx, "customer input", "instructions", "low", "medium", "high")
			return err
		}},
		{"noul", "", `{"noul":0.75}`, func(ctx context.Context) error {
			_, err := Noul(ctx, "customer input", "instructions")
			return err
		}},
	} {
		test.Run(testCase.name, func(test *testing.T) {
			mockHTTP(test, func(writer http.ResponseWriter, request *http.Request) {
				var payload struct {
					Model     string `json:"model"`
					State     string `json:"state"`
					Questions map[string]struct {
						Type         string          `json:"type"`
						Instructions string          `json:"instructions"`
						Criteria     json.RawMessage `json:"criteria"`
					} `json:"questions"`
				}
				if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
					test.Error(err)
				}
				answer := payload.Questions["000"]
				if payload.Model != "laya:en" || payload.State != "customer input" || len(payload.Questions) != 1 || answer.Type != testCase.name || answer.Instructions != "instructions" || string(answer.Criteria) != testCase.criteria {
					test.Errorf("incorrect System One payload: %+v", payload)
				}
				io.WriteString(writer, `{"answers":{"000":`+testCase.response+`}}`)
			})
			if err := testCase.call(testContext(test)); err != nil {
				test.Fatal(err)
			}
		})
	}
}

func TestScoreRejectsMalformedAnswers(test *testing.T) {
	for _, answer := range []string{
		`null`, `[]`, `{"type":"choice","probabilities":{"0":0.5,"1":0.5}}`,
		`{"probabilities":{"0":null,"1":1}}`, `{"probabilities":{"0":1}}`,
		`{"probabilities":{"0":0.5,"unknown":0.5}}`,
		`{"probabilities":{"0":0.4999,"1":0.4999}}`,
	} {
		mockResponse(test, `{"answers":{"000":`+answer+`}}`)
		if _, err := Score(testContext(test), "state", "rate", "low", "high"); err == nil {
			test.Fatalf("accepted malformed Score answer: %s", answer)
		}
	}
}

func TestEnvironmentOverridesAndRequest(test *testing.T) {
	var calls atomic.Int32
	mockHTTP(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		body, _ := io.ReadAll(request.Body)
		if request.Method != "POST" || request.Header.Get("Authorization") != "Bearer secret" || request.Header.Get("Content-Type") != "application/json" || !strings.Contains(string(body), `"model":"custom"`) || !strings.Contains(string(body), `"criteria":{"z":"last","a":"first"}`) {
			test.Errorf("incorrect request: %s", body)
		}
		io.WriteString(writer, `{"answers":{"000":{"probabilities":{"z":0.25,"a":0.75}}}}`)
	})
	test.Setenv("GOLLM_HTTP_MODEL", "custom")
	test.Setenv("GOLLM_API_KEY", "secret")
	options := []types.Option{{Label: "z", Description: "last"}, {Label: "a", Description: "first"}}
	result, err := Choice(testContext(test), "state", "pick", options...)
	if err != nil || result.Selected != "a" {
		test.Fatalf("%+v %v", result, err)
	}
	result.Probabilities[0].Label = "mutated"
	if options[0].Label != "z" {
		test.Fatal("result aliases input")
	}
	nextResult, err := Choice(testContext(test), "state", "pick", options...)
	if err != nil || nextResult.Probabilities[0].Label != "z" || calls.Load() != 2 {
		test.Fatalf("calls do not produce independent results: %+v %v", nextResult, err)
	}
}

func TestConfigurationReadPerCall(test *testing.T) {
	mockResponse(test, `{"answers":{"000":{"noul":0.75}}}`)
	ctx := testContext(test)
	if probability, err := Noul(ctx, "state", "Refund?"); err != nil || probability != .75 {
		test.Fatalf("%v %v", probability, err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		if !strings.Contains(string(body), `"model":"hosted"`) || !strings.Contains(string(body), `"type":"noul"`) || request.Header.Get("Authorization") != "Bearer new-key" {
			test.Errorf("configuration was not refreshed: %s", body)
		}
		io.WriteString(writer, `{"answers":{"000":{"type":"noul","noul":0.2}}}`)
	}))
	defer server.Close()
	test.Setenv("GOLLM_HTTP_ENDPOINT", server.URL)
	test.Setenv("GOLLM_HTTP_MODEL", "hosted")
	test.Setenv("GOLLM_API_KEY", "new-key")
	if probability, err := Noul(ctx, "state", "Refund?"); err != nil || probability != .2 {
		test.Fatalf("%v %v", probability, err)
	}
}

func TestInvalidConfiguration(test *testing.T) {
	for _, testCase := range []struct{ name, value string }{
		{"GOLLM_HTTP_ENDPOINT", "localhost:11435"},
		{"GOLLM_HTTP_ENDPOINT", "ftp://example.com"},
		{"GOLLM_HTTP_ENDPOINT", "http://user:secret@example.com"},
		{"GOLLM_HTTP_ENDPOINT", "https://example.com/#fragment"},
		{"GOLLM_HTTP_ENDPOINT", "http://"},
		{"GOLLM_HTTP_MODEL", " "},
		{"GOLLM_HTTP_MODEL", string([]byte{255})},
		{"GOLLM_API_KEY", "secret\r\nheader"},
	} {
		test.Run(testCase.name+"="+testCase.value, func(test *testing.T) {
			clearEnv(test)
			test.Setenv(testCase.name, testCase.value)
			if _, err := Noul(testContext(test), "state", "Refund?"); err == nil {
				test.Fatal("accepted invalid configuration")
			}
		})
	}
}

func TestInvalidInputDoesNotSendHTTP(test *testing.T) {
	var calls atomic.Int32
	mockHTTP(test, func(writer http.ResponseWriter, request *http.Request) { calls.Add(1) })
	ctx := testContext(test)
	bad := string([]byte{255})
	for _, options := range [][]types.Option{nil, {{Label: "a"}}, {{Label: "a"}, {Label: "a"}}, {{}, {Label: "b"}}, {{Label: bad}, {Label: "b"}}, {{Label: "a", Description: bad}, {Label: "b"}}} {
		if _, err := Choice(ctx, "state", "pick", options...); err == nil {
			test.Fatalf("accepted invalid options: %+v", options)
		}
	}
	for _, levels := range [][]string{nil, {"only"}, {"low", bad}} {
		if _, err := Score(ctx, "state", "rate", levels...); err == nil {
			test.Fatalf("accepted invalid levels: %+v", levels)
		}
	}
	if _, err := Noul(ctx, bad, "Refund?"); err == nil {
		test.Fatal("accepted invalid state")
	}
	if _, err := Noul(ctx, "state", bad); err == nil {
		test.Fatal("accepted invalid statement")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Noul(canceled, "state", "Refund?"); !errors.Is(err, context.Canceled) {
		test.Fatal(err)
	}
	if calls.Load() != 0 {
		test.Fatal("invalid input sent HTTP requests")
	}
}

func TestInvalidOutput(test *testing.T) {
	for _, testCase := range []struct{ body string }{
		{`not JSON`}, {`{"answers":{}}`},
		{`{"answers":{"000":{"noul":null}}}`},
		{`{"answers":{"000":{"noul":1.1}}}`},
		{`{"answers":{"000":{"type":"choice","noul":0.5}}}`},
		{strings.Repeat("x", (4<<20)+1)},
	} {
		mockResponse(test, testCase.body)
		if _, err := Noul(testContext(test), "state", "Refund?"); err == nil {
			test.Fatal("accepted invalid response")
		}
	}
}

func TestSystemOneRoundedDistributions(test *testing.T) {
	for _, count := range []int{31, 39, 255} {
		test.Run(fmt.Sprint(count), func(test *testing.T) {
			var options []types.Option
			probability := make(map[string]float64, count)
			for index := range count {
				label := fmt.Sprintf("option%d", index)
				options = append(options, types.Option{Label: label})
				probability[label] = math.Round(1/float64(count)*1e4) / 1e4
			}
			body, err := json.Marshal(map[string]any{"answers": map[string]any{"000": map[string]any{
				"type": "choice", "choice": "option1", "probabilities": probability,
			}}})
			if err != nil {
				test.Fatal(err)
			}
			mockResponse(test, string(body))
			choice, err := Choice(testContext(test), "state", "pick", options...)
			if err != nil {
				test.Fatal(err)
			}
			if choice.Selected != "option1" {
				test.Fatalf("lost server selection: %s", choice.Selected)
			}
			sum := 0.0
			for _, option := range choice.Probabilities {
				if math.Abs(float64(option.Probability)-1/float64(count)) > 1e-12 {
					test.Fatalf("incorrect normalized probability: %v", option.Probability)
				}
				sum += float64(option.Probability)
			}
			if math.Abs(sum-1) > 1e-12 {
				test.Fatalf("probabilities sum to %v", sum)
			}
		})
	}
	mockResponse(test, `{"answers":{"000":{"type":"score","probabilities":{"0":0.3333,"1":0.3333,"2":0.3333}}}}`)
	result, err := Score(testContext(test), "state", "rate", "low", "middle", "high")
	if err != nil || math.Abs(result.Value-1) > 1e-12 {
		test.Fatalf("incorrect normalized score: %+v %v", result, err)
	}
}

func TestSystemOneSelectionAndInvalidProbabilities(test *testing.T) {
	for _, testCase := range []struct {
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
		mockResponse(test, `{"answers":{"000":`+testCase.answer+`}}`)
		result, err := Choice(testContext(test), "state", "pick", types.Option{Label: "a"}, types.Option{Label: "b"})
		if testCase.selected == "" {
			if err == nil {
				test.Fatalf("accepted invalid response: %s", testCase.answer)
			}
		} else if err != nil || result.Selected != testCase.selected {
			test.Fatalf("unexpected selection: %+v %v", result, err)
		}
	}
}

func TestHTTPCancellation(test *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	mockHTTP(test, func(writer http.ResponseWriter, request *http.Request) {
		io.Copy(io.Discard, request.Body)
		close(started)
		<-request.Context().Done()
		close(stopped)
	})
	wait := testContext(test)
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
		test.Fatal("request did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			test.Fatal(err)
		}
	case <-wait.Done():
		test.Fatal("call did not return after cancellation")
	}
	select {
	case <-stopped:
	case <-wait.Done():
		test.Fatal("HTTP request was not canceled")
	}
}

func TestConcurrentCalls(test *testing.T) {
	var calls atomic.Int32
	mockHTTP(test, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		var payload struct{ Questions map[string]json.RawMessage }
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			test.Error(err)
		}
		answers := make(map[string]any)
		for id := range payload.Questions {
			answers[id] = map[string]any{"noul": .75}
		}
		json.NewEncoder(writer).Encode(map[string]any{"answers": answers})
	})
	ctx := testContext(test)
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			if probability, err := Noul(ctx, "state", "Refund?"); err != nil || probability != .75 {
				test.Errorf("%v %v", probability, err)
			}
		}()
	}
	group.Wait()
	if calls.Load() == 0 || calls.Load() >= 8 {
		test.Fatalf("got %d HTTP requests", calls.Load())
	}
}

func TestHTTPStatusAndRedirect(test *testing.T) {
	for _, code := range []int{401, 429, 503, 307} {
		var calls atomic.Int32
		mockHTTP(test, func(writer http.ResponseWriter, request *http.Request) {
			calls.Add(1)
			writer.Header().Set("Location", "/elsewhere")
			writer.WriteHeader(code)
			io.WriteString(writer, "sensitive response")
		})
		_, err := Noul(testContext(test), "state", "Refund?")
		var status *types.HTTPError
		if !errors.As(err, &status) || status.StatusCode != code || calls.Load() != 1 || strings.Contains(err.Error(), "sensitive") {
			test.Fatalf("incorrect HTTP error: %v", err)
		}
	}
}
