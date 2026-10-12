// Package noul evaluates the probability of a statement using a System One model.
package noul

import (
	"context"
	"encoding/json"
	"fmt"

	"gollm/decision"
	"gollm/internal/systemone"
)

// Noul returns the probability that the statement is true of the state.
func Noul(ctx context.Context, state, statement string) (decision.Probability, error) {
	if err := systemone.ValidateText(statement); err != nil {
		return 0, err
	}

	question := struct {
		Type         string `json:"type"`
		Instructions string `json:"instructions"`
	}{"noul", statement}

	body, err := systemone.Call(ctx, state, question)
	if err != nil {
		return 0, err
	}

	var answer struct {
		Type string   `json:"type"`
		Noul *float64 `json:"noul"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return 0, fmt.Errorf("invalid Noul answer: %w", err)
	}
	if answer.Type != "" && answer.Type != "noul" {
		return 0, fmt.Errorf("unexpected System One answer type")
	}
	if answer.Noul == nil {
		return 0, fmt.Errorf("missing Noul probability")
	}

	if err := systemone.ValidateProbability(*answer.Noul); err != nil {
		return 0, err
	}

	return decision.Probability(*answer.Noul), nil
}
