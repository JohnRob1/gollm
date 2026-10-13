// Package handler automatically batches concurrent typed decision calls.
package handler

import (
	"context"
	"gollm/internal/systemone"
	"time"
)

// Handler groups calls sharing the same state, endpoint, model, and credentials.
// It is safe for concurrent use. Attach it to each caller's context with Context.
type Handler struct{ batcher *systemone.Batcher }

// New creates a handler with a collection window. A small window (for example
// time.Millisecond) trades a little latency for batching opportunities. Each
// request contains at most 256 decisions. Negative windows are treated as zero.
// Timers run only while calls are pending; no Close or worker pool is needed.
func New(window time.Duration) *Handler {
	return &Handler{batcher: systemone.NewBatcher(window)}
}

// Context enables automatic batching for ordinary Noul, Choice, and Score calls.
// Derived contexts preserve the handler, and each caller retains its own deadline.
// Calls with different state or configuration are sent in separate requests.
func (handler *Handler) Context(ctx context.Context) context.Context {
	return handler.batcher.Context(ctx)
}
