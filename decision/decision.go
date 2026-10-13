// Package decision provides automatically batched Noul, Choice, and Score calls.
package decision

import (
	"context"
	"gollm/decision/types"
	"gollm/internal/choice"
	"gollm/internal/noul"
	"gollm/internal/score"
	"gollm/internal/systemone"
)

// Choice returns a selected label and probabilities in the caller's option order.
func Choice(ctx context.Context, state, instructions string, options ...types.Option) (types.ChoiceResult, error) {
	operation, err := choice.Prepare(instructions, options...)
	if err != nil {
		return types.ChoiceResult{}, err
	}
	return systemone.Execute(ctx, state, operation)
}

// Noul returns the probability that the statement is true of the state.
func Noul(ctx context.Context, state, statement string) (types.Probability, error) {
	operation, err := noul.Prepare(statement)
	if err != nil {
		return 0, err
	}
	return systemone.Execute(ctx, state, operation)
}

// Score returns the expected zero-based level among at least two ordered levels.
// Levels describe the scale from lowest to highest and are treated as equally
// spaced: "low", "medium", "high" map to 0, 1, 2. Value is the probability-weighted
// average of these positions, so it can be fractional and ranges from 0 to
// len(levels)-1. Levels and Probabilities in the result retain the input order.
func Score(ctx context.Context, state, instructions string, levels ...string) (types.ScoreResult, error) {
	operation, err := score.Prepare(instructions, levels...)
	if err != nil {
		return types.ScoreResult{}, err
	}
	return systemone.Execute(ctx, state, operation)
}
