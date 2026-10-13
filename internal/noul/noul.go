// Package noul evaluates the probability of a statement using a System One model.
package noul

import (
	"encoding/json"
	"fmt"

	"gollm/decision/types"
	"gollm/internal/systemone"
)

// Prepare validates and snapshots a typed decision for either execution path.
func Prepare(statement string) (systemone.Operation[types.Probability], error) {
	if err := systemone.ValidateText(statement); err != nil {
		return systemone.Operation[types.Probability]{}, err
	}

	question := struct {
		Type         string `json:"type"`
		Instructions string `json:"instructions"`
	}{"noul", statement}

	return systemone.Operation[types.Probability]{Question: question, Decode: func(body json.RawMessage) (types.Probability, error) {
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

		return types.Probability(*answer.Noul), nil
	}}, nil
}
