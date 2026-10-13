// Package noul evaluates the probability of a statement using a System One model.
package noul

import (
	"encoding/json"
	"fmt"

	"gollm/decision"
	"gollm/internal/systemone"
)

// Prepare validates and snapshots a typed decision for either execution path.
func Prepare(statement string) (systemone.Operation[decision.Probability], error) {
	if err := systemone.ValidateText(statement); err != nil {
		return systemone.Operation[decision.Probability]{}, err
	}

	question := struct {
		Type         string `json:"type"`
		Instructions string `json:"instructions"`
	}{"noul", statement}

	return systemone.Operation[decision.Probability]{Question: question, Decode: func(body json.RawMessage) (decision.Probability, error) {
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
	}}, nil
}
