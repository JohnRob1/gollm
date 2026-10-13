package systemone

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type batcherKey struct{}
type groupKey struct{ state, endpoint, model, authorization string }
type callResult struct {
	body json.RawMessage
	err  error
}
type pendingCall struct {
	ctx      context.Context
	question any
	result   chan callResult
	stop     func() bool
}
type callGroup struct {
	key               groupKey
	model             *httpModel
	ctx               context.Context
	cancel            context.CancelFunc
	timer             *time.Timer
	calls             []*pendingCall
	remaining         int
	running, finished bool
}

// Batcher coalesces concurrent calls without owning a persistent worker goroutine.
type Batcher struct {
	mutex   sync.Mutex
	window  time.Duration
	pending map[groupKey]*callGroup
}

func NewBatcher(window time.Duration) *Batcher {
	if window < 0 {
		window = 0
	}
	return &Batcher{window: window, pending: make(map[groupKey]*callGroup)}
}

func (batcher *Batcher) Context(ctx context.Context) context.Context {
	return context.WithValue(ctx, batcherKey{}, batcher)
}

func (batcher *Batcher) call(ctx context.Context, state string, question any) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := ValidateText(state); err != nil {
		return nil, err
	}
	model, err := httpFromEnv()
	if err != nil {
		return nil, err
	}
	key := groupKey{state, model.endpoint, model.model, model.headers.Get("Authorization")}
	caller := &pendingCall{ctx: ctx, question: question, result: make(chan callResult, 1)}
	batcher.mutex.Lock()
	group := batcher.pending[key]
	if group == nil {
		// Each caller controls its own lifetime. The shared request is canceled
		// only when no callers remain, rather than inheriting the first deadline.
		groupContext, cancel := context.WithCancel(context.Background())
		group = &callGroup{key: key, model: model, ctx: groupContext, cancel: cancel}
		batcher.pending[key] = group
		group.timer = time.AfterFunc(batcher.window, func() { batcher.flush(group) })
	}
	group.calls = append(group.calls, caller)
	group.remaining++
	caller.stop = context.AfterFunc(ctx, func() { batcher.cancelCaller(group) })
	full := len(group.calls) == 256
	if full {
		delete(batcher.pending, key)
		group.timer.Stop()
	}
	batcher.mutex.Unlock()
	if full {
		go batcher.flush(group)
	}
	select {
	case result := <-caller.result:
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return result.body, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (batcher *Batcher) cancelCaller(group *callGroup) {
	batcher.mutex.Lock()
	defer batcher.mutex.Unlock()
	if group.finished {
		return
	}
	group.remaining--
	if group.remaining == 0 {
		group.cancel()
		if !group.running {
			group.finished = true
			group.timer.Stop()
			if batcher.pending[group.key] == group {
				delete(batcher.pending, group.key)
			}
		}
	}
}

func (batcher *Batcher) flush(group *callGroup) {
	batcher.mutex.Lock()
	if group.running || group.finished {
		batcher.mutex.Unlock()
		return
	}
	group.running = true
	if batcher.pending[group.key] == group {
		delete(batcher.pending, group.key)
	}
	questions := make(map[string]any, len(group.calls))
	for index, caller := range group.calls {
		if caller.ctx.Err() == nil {
			questions[fmt.Sprintf("%03d", index)] = caller.question
		}
	}
	batcher.mutex.Unlock()
	var answers map[string]json.RawMessage
	var err error
	if len(questions) != 0 {
		answers, err = group.model.callBatch(group.ctx, group.key.state, questions)
	}
	batcher.mutex.Lock()
	group.finished = true
	for _, caller := range group.calls {
		caller.stop()
	}
	group.cancel()
	batcher.mutex.Unlock()
	for index, caller := range group.calls {
		caller.result <- callResult{body: answers[fmt.Sprintf("%03d", index)], err: err}
	}
}
