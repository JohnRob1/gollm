// Package score evaluates ordered levels using a System One model.
package score

import (
	"context"

	"gollm/decision"
	codec "gollm/internal/score"
	"gollm/internal/systemone"
)

// Score returns the expected zero-based level among at least two ordered levels.
// Levels describe the scale from lowest to highest and are treated as equally
// spaced: "low", "medium", "high" map to 0, 1, 2. Value is the probability-weighted
// average of these positions, so it can be fractional and ranges from 0 to
// len(levels)-1. Levels and Probabilities in the result retain the input order.
func Score(ctx context.Context, state, instructions string, levels ...string) (decision.ScoreResult, error) {
	operation, err := codec.Prepare(instructions, levels...)
	if err != nil {
		return decision.ScoreResult{}, err
	}
	return systemone.Execute(ctx, state, operation)
}
