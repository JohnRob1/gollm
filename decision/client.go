package decision

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HTTPAdapter translates a provider's JSON protocol. Methods must be concurrency-safe
// and not mutate q. Decode's result is validated before becoming a typed Answer.
type HTTPAdapter interface {
	Encode(model, state string, q Question) ([]byte, error)
	Decode(q Question, body []byte) (Prediction, error)
}

// Prediction carries probabilities in question order (false, true for Noul).
// Selected optionally preserves a server-selected Choice label; empty means infer it.
type Prediction struct {
	Probabilities []float64
	Selected      string
}

type HTTPConfig struct {
	Endpoint, Model, APIKey string
	Adapter                 HTTPAdapter  // nil selects SystemOneAdapter
	Headers                 http.Header  // optional provider-specific headers
	Client                  *http.Client // optional; default timeout is 60 seconds
}

// Model is an HTTP client, not an owner of model weights or a background scheduler.
type Model struct {
	config HTTPConfig
}

// OpenHTTP validates configuration without connecting to the server.
func OpenHTTP(c HTTPConfig) (*Model, error) {
	u, err := url.Parse(c.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return nil, fmt.Errorf("endpoint must be a full HTTP(S) URL without userinfo or fragment")
	}

	if strings.TrimSpace(c.Model) == "" || !validText(c.Model) || strings.ContainsAny(c.APIKey, "\r\n") {
		return nil, fmt.Errorf("model is required and credentials must not contain newlines")
	}

	headers := make(http.Header)
	for name, values := range c.Headers {
		for _, value := range values {
			headers.Add(name, value)
		}
	}

	if c.APIKey != "" {
		if len(headers.Values("Authorization")) != 0 {
			return nil, fmt.Errorf("set APIKey or Authorization, not both")
		}
		headers.Set("Authorization", "Bearer "+c.APIKey)
	}

	headers.Set("Content-Type", "application/json")
	c.Headers = headers

	client := http.Client{Timeout: 60 * time.Second}
	if c.Client != nil {
		client = *c.Client
	}

	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.Client = &client
	if c.Adapter == nil {
		c.Adapter = SystemOneAdapter{}
	}

	return &Model{config: c}, nil
}

// Infer starts one HTTP request in one goroutine. Its context cancels the request.
// Question slices are copied; do not mutate them during submission.
func (m *Model) Infer(ctx context.Context, state string, q Question) (*Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if nilQuestion(q) || !validText(state) {
		return nil, fmt.Errorf("a question and UTF-8 state are required")
	}

	r, err := q.prepare()
	if err != nil {
		return nil, err
	}

	q = r.question()
	t := &Task{done: make(chan struct{}), ctx: ctx}
	go func() {
		p, err := m.evaluate(ctx, state, q)
		if err == nil {
			t.answer, err = decode(r, p)
		}
		if canceled := ctx.Err(); canceled != nil {
			t.answer, err = nil, canceled
		}
		t.err = err
		close(t.done)
	}()
	return t, nil
}

// Task holds one result. Await can be called repeatedly or concurrently.
type Task struct {
	done   chan struct{}
	ctx    context.Context
	answer Answer
	err    error
}

// Await's context cancels waiting only; Infer's context cancels the HTTP request.
func (t *Task) Await(ctx context.Context) (Answer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case <-t.done:
		return cloneAnswer(t.answer), t.err
	default:
	}
	select {
	case <-t.done:
		return cloneAnswer(t.answer), t.err
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-t.ctx.Done():
		return nil, t.ctx.Err()
	}
}

// HTTPError excludes the response body, which may echo sensitive input.
type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("decision HTTP status %d", e.StatusCode) }

func (m *Model) evaluate(ctx context.Context, state string, q Question) (Prediction, error) {
	c := m.config
	body, err := c.Adapter.Encode(c.Model, state, q)
	if err != nil {
		return Prediction{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return Prediction{}, err
	}
	req.Header = c.Headers.Clone()
	resp, err := c.Client.Do(req)
	if err != nil {
		return Prediction{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Prediction{}, &HTTPError{resp.StatusCode}
	}
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return Prediction{}, err
	}
	if len(data) > limit {
		return Prediction{}, fmt.Errorf("response exceeds 4 MiB")
	}
	return c.Adapter.Decode(q, data)
}

func (r request) question() Question {
	switch r.kind {
	case 0:
		q := ChoiceQuestion{Instructions: r.instructions}
		for i, label := range r.labels {
			q.Options = append(q.Options, Option{label, r.descriptions[i]})
		}
		return q
	case 1:
		return ScoreQuestion{r.instructions, append([]string(nil), r.descriptions...)}
	default:
		return NoulQuestion{r.instructions, r.descriptions[0], r.descriptions[1]}
	}
}
