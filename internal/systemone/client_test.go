package systemone

import (
	"testing"
	"time"
)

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
