// Package choice selects among labeled options using a System One model.
package choice

import (
	"context"

	"gollm/decision"
	codec "gollm/internal/choice"
	"gollm/internal/systemone"
)

// Choice returns a selected label and probabilities in the caller's option order.
func Choice(ctx context.Context, state, instructions string, options ...decision.Option) (decision.ChoiceResult, error) {
	operation, err := codec.Prepare(instructions, options...)
	if err != nil {
		return decision.ChoiceResult{}, err
	}
	return systemone.Execute(ctx, state, operation)
}
