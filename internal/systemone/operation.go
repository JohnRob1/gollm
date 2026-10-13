package systemone

import (
	"context"
	"encoding/json"
)

// Operation couples a typed decoder to its validated wire question.
type Operation[Result any] struct {
	Question any
	Decode   func(json.RawMessage) (Result, error)
}

func Execute[Result any](ctx context.Context, state string, operation Operation[Result]) (Result, error) {
	body, err := Call(ctx, state, operation.Question)
	if err != nil {
		var zero Result
		return zero, err
	}
	return operation.Decode(body)
}
