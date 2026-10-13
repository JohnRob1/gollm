package systemone

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func waitForPending(test *testing.T, batcher *Batcher, count int) {
	test.Helper()
	deadline := time.After(3 * time.Second)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		batcher.mutex.Lock()
		found := len(batcher.pending)
		batcher.mutex.Unlock()
		if found == count {
			return
		}
		select {
		case <-ticker.C:
		case <-deadline:
			test.Fatalf("expected %d pending groups, got %d", count, found)
		}
	}
}
func TestConfigurationIsCapturedAndSeparatesGroups(test *testing.T) {
	for _, variable := range []string{"GOLLM_HTTP_MODEL", "GOLLM_API_KEY", "GOLLM_HTTP_ENDPOINT"} {
		test.Run(variable, func(test *testing.T) {
			type observed struct {
				model, authorization, endpoint string
				count                          int
			}
			observedCalls := make(chan observed, 2)
			makeServer := func(endpoint string) *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
					var body struct {
						Model     string
						Questions map[string]json.RawMessage
					}
					if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
						test.Error(err)
					}
					observedCalls <- observed{body.Model, request.Header.Get("Authorization"), endpoint, len(body.Questions)}
					answers := map[string]any{}
					for id := range body.Questions {
						answers[id] = map[string]any{"noul": .75}
					}
					json.NewEncoder(writer).Encode(map[string]any{"answers": answers})
				}))
			}
			firstServer := makeServer("first")
			defer firstServer.Close()
			secondServer := makeServer("second")
			defer secondServer.Close()
			test.Setenv("GOLLM_HTTP_ENDPOINT", firstServer.URL)
			test.Setenv("GOLLM_HTTP_MODEL", "first")
			test.Setenv("GOLLM_API_KEY", "first")
			batcher := NewBatcher(100 * time.Millisecond)
			base, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			ctx := batcher.Context(base)
			done := make(chan error, 2)
			evaluate := func() {
				_, err := Call(ctx, "state", map[string]any{"type": "noul", "instructions": "refund"})
				done <- err
			}
			go evaluate()
			waitForPending(test, batcher, 1)
			value := "second"
			if variable == "GOLLM_HTTP_ENDPOINT" {
				value = secondServer.URL
			}
			test.Setenv(variable, value)
			go evaluate()
			waitForPending(test, batcher, 2)
			for range 2 {
				if err := <-done; err != nil {
					test.Fatal(err)
				}
			}
			one, two := <-observedCalls, <-observedCalls
			if one.count != 1 || two.count != 1 {
				test.Fatalf("combined configurations: %+v %+v", one, two)
			}
			switch variable {
			case "GOLLM_HTTP_MODEL":
				if one.model == two.model {
					test.Fatal("model configuration not captured")
				}
			case "GOLLM_API_KEY":
				if one.authorization == two.authorization {
					test.Fatal("credentials not captured")
				}
			case "GOLLM_HTTP_ENDPOINT":
				if one.endpoint == two.endpoint {
					test.Fatal("endpoint not captured")
				}
			}
			waitForPending(test, batcher, 0)
		})
	}
}
