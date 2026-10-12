package decision

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type httpAdapter interface {
	Encode(model, state string, r request) ([]byte, error)
	Decode(r request, body []byte) (prediction, error)
}

// Probabilities are in input order (false, true for Noul). A selected label
// preserves the server's Choice selection when rounded probabilities tie.
type prediction struct {
	probabilities []float64
	selected      string
}

type httpModel struct {
	endpoint, model string
	headers         http.Header
	adapter         httpAdapter
	client          *http.Client
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// Read configuration per call, without a global client or initialization step.
func httpFromEnv() (*httpModel, error) {
	m := &httpModel{
		endpoint: env("GOLLM_HTTP_ENDPOINT", "http://127.0.0.1:11435/v1/systemone"),
		model:    env("GOLLM_HTTP_MODEL", "laya:en"),
		headers:  http.Header{"Content-Type": {"application/json"}},
		client: &http.Client{
			Timeout:       60 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	u, err := url.Parse(m.endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return nil, fmt.Errorf("endpoint must be a full HTTP(S) URL without userinfo or fragment")
	}
	key := os.Getenv("GOLLM_API_KEY")
	if strings.TrimSpace(m.model) == "" || !validText(m.model) || strings.ContainsAny(key, "\r\n") {
		return nil, fmt.Errorf("model is required and credentials must not contain newlines")
	}
	if key != "" {
		m.headers.Set("Authorization", "Bearer "+key)
	}
	switch env("GOLLM_HTTP_PROTOCOL", "systemone") {
	case "systemone":
		m.adapter = systemOneAdapter{}
	case "chat":
		m.adapter = chatAdapter{}
	default:
		return nil, fmt.Errorf("GOLLM_HTTP_PROTOCOL must be systemone or chat")
	}
	return m, nil
}

func infer(ctx context.Context, state string, r request) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validText(state) {
		return nil, fmt.Errorf("state must be UTF-8")
	}
	if err := r.validate(); err != nil {
		return nil, err
	}
	m, err := httpFromEnv()
	if err != nil {
		return nil, err
	}
	p, err := m.evaluate(ctx, state, r)
	if canceled := ctx.Err(); canceled != nil {
		return nil, canceled
	}
	if err != nil {
		return nil, err
	}
	return decode(r, p)
}

// HTTPError excludes the response body, which may echo sensitive input.
type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("decision HTTP status %d", e.StatusCode) }

func (m *httpModel) evaluate(ctx context.Context, state string, r request) (prediction, error) {
	body, err := m.adapter.Encode(m.model, state, r)
	if err != nil {
		return prediction{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(body))
	if err != nil {
		return prediction{}, err
	}
	req.Header = m.headers.Clone()
	resp, err := m.client.Do(req)
	if err != nil {
		return prediction{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return prediction{}, &HTTPError{resp.StatusCode}
	}
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return prediction{}, err
	}
	if len(data) > limit {
		return prediction{}, fmt.Errorf("response exceeds 4 MiB")
	}
	return m.adapter.Decode(r, data)
}
