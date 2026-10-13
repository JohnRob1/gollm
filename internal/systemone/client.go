// Package systemone provides the shared HTTP transport for typed decisions.
package systemone

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"gollm/decision"
)

type httpModel struct {
	endpoint, model string
	headers         http.Header
	client          *http.Client
}

func ValidateText(values ...string) error {
	for _, value := range values {
		if !utf8.ValidString(value) {
			return fmt.Errorf("text must be UTF-8")
		}
	}
	return nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// Read configuration per call, without a global client or initialization step.
func httpFromEnv() (*httpModel, error) {
	model := &httpModel{
		endpoint: env("GOLLM_HTTP_ENDPOINT", "http://127.0.0.1:11435/v1/systemone"),
		model:    env("GOLLM_HTTP_MODEL", "laya:en"),
		headers:  http.Header{"Content-Type": {"application/json"}},
		client: &http.Client{
			Timeout:       60 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}

	endpoint, err := url.Parse(model.endpoint)
	if err != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" {
		return nil, fmt.Errorf("endpoint must be a full HTTP(S) URL without userinfo or fragment")
	}

	key := os.Getenv("GOLLM_API_KEY")
	if strings.TrimSpace(model.model) == "" || !utf8.ValidString(model.model) || strings.ContainsAny(key, "\r\n") {
		return nil, fmt.Errorf("model is required and credentials must not contain newlines")
	}
	if key != "" {
		model.headers.Set("Authorization", "Bearer "+key)
	}

	return model, nil
}

// Call sends one typed System One question and returns its raw answer.
// Decision packages own their question and answer shapes.
func Call(ctx context.Context, state string, question any) (json.RawMessage, error) {
	if batcher, ok := ctx.Value(batcherKey{}).(*Batcher); ok {
		return batcher.call(ctx, state, question)
	}
	answers, err := CallBatch(ctx, state, map[string]any{"answer": question})
	if err != nil {
		return nil, err
	}
	return answers["answer"], nil
}

// CallBatch sends all questions in one request and requires an answer for each.
func CallBatch(ctx context.Context, state string, questions map[string]any) (map[string]json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(questions) == 0 || len(questions) > 256 {
		return nil, fmt.Errorf("batch requires between 1 and 256 decisions")
	}

	if err := ValidateText(state); err != nil {
		return nil, err
	}

	model, err := httpFromEnv()
	if err != nil {
		return nil, err
	}

	return model.callBatch(ctx, state, questions)
}

// Configuration is captured when a call enters a batch, rather than at flush time.
func (model *httpModel) callBatch(ctx context.Context, state string, questions map[string]any) (map[string]json.RawMessage, error) {

	body, err := json.Marshal(struct {
		Model     string         `json:"model"`
		State     string         `json:"state"`
		Questions map[string]any `json:"questions"`
	}{model.model, state, questions})
	if err != nil {
		return nil, err
	}

	data, err := model.evaluate(ctx, body)
	if canceled := ctx.Err(); canceled != nil {
		return nil, canceled
	}
	if err != nil {
		return nil, err
	}

	var response struct {
		Answers map[string]json.RawMessage `json:"answers"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("invalid System One JSON: %w", err)
	}

	if len(response.Answers) != len(questions) {
		return nil, fmt.Errorf("invalid System One answer count")
	}
	for id := range questions {
		answer, exists := response.Answers[id]
		if !exists || string(answer) == "null" {
			return nil, fmt.Errorf("missing System One answer: %s", id)
		}
	}

	return response.Answers, nil
}

func (model *httpModel) evaluate(ctx context.Context, body []byte) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, model.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	request.Header = model.headers.Clone()
	response, err := model.client.Do(request)
	if err != nil {
		if errors.Is(err, syscall.ECONNREFUSED) && model.endpoint == "http://127.0.0.1:11435/v1/systemone" {
			return nil, fmt.Errorf("local Ollaya is not running; start it with 'ollaya serve' or 'sh scripts/start-ollaya.sh': %w", err)
		}
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, &decision.HTTPError{StatusCode: response.StatusCode}
	}

	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("response exceeds 4 MiB")
	}

	return data, nil
}
