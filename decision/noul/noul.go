// Package noul evaluates the probability of a statement using a System One model.
package noul

import (
	"context"

	"gollm/decision"
	codec "gollm/internal/noul"
	"gollm/internal/systemone"
)

// Noul returns the probability that the statement is true of the state.
func Noul(ctx context.Context, state, statement string) (decision.Probability, error) {
	operation, err := codec.Prepare(statement)
	if err != nil {
		return 0, err
	}
	return systemone.Execute(ctx, state, operation)
}
