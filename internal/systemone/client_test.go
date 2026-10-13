package systemone

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, syscall.ECONNREFUSED
}

func TestLocalConnectionRefusedExplainsRestart(test *testing.T) {
	model := &httpModel{
		endpoint: "http://127.0.0.1:11435/v1/systemone",
		client:   &http.Client{Transport: failingTransport{}},
	}
	_, err := model.evaluate(context.Background(), []byte(`{}`))
	if !errors.Is(err, syscall.ECONNREFUSED) || !strings.Contains(err.Error(), "scripts/start-ollaya.sh") {
		test.Fatalf("missing actionable connection error: %v", err)
	}
	model.endpoint = "https://example.com/v1/systemone"
	_, err = model.evaluate(context.Background(), []byte(`{}`))
	if !errors.Is(err, syscall.ECONNREFUSED) || strings.Contains(err.Error(), "start-ollaya") {
		test.Fatalf("incorrect restart advice for hosted endpoint: %v", err)
	}
}

func TestDefaultConfiguration(test *testing.T) {
	for _, name := range []string{"GOLLM_HTTP_ENDPOINT", "GOLLM_HTTP_MODEL", "GOLLM_API_KEY"} {
		test.Setenv(name, "")
	}
	// Inspect configuration without connecting to a running model.
	model, err := httpFromEnv()
	if err != nil {
		test.Fatal(err)
	}
	if model.endpoint != "http://127.0.0.1:11435/v1/systemone" || model.model != "laya:en" || model.client.Timeout != time.Minute || model.headers.Get("Authorization") != "" {
		test.Fatalf("incorrect defaults: %+v", model)
	}
}
