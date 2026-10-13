// Package score evaluates ordered levels using a System One model.
package score

import (
	"encoding/json"
	"fmt"
	"strconv"

	"gollm/decision"
	"gollm/internal/systemone"
)

// Prepare validates and snapshots a typed decision for either execution path.
func Prepare(instructions string, levels ...string) (systemone.Operation[decision.ScoreResult], error) {
	levels = append([]string(nil), levels...)
	if len(levels) < 2 {
		return systemone.Operation[decision.ScoreResult]{}, fmt.Errorf("score requires at least two ordered levels")
	}
	if err := systemone.ValidateText(instructions); err != nil {
		return systemone.Operation[decision.ScoreResult]{}, err
	}
	if err := systemone.ValidateText(levels...); err != nil {
		return systemone.Operation[decision.ScoreResult]{}, err
	}

	question := struct {
		Type         string   `json:"type"`
		Instructions string   `json:"instructions"`
		Criteria     []string `json:"criteria"`
	}{"score", instructions, levels}
	return systemone.Operation[decision.ScoreResult]{Question: question, Decode: func(body json.RawMessage) (decision.ScoreResult, error) {
		var answer struct {
			Type          string              `json:"type"`
			Probabilities map[string]*float64 `json:"probabilities"`
		}
		if err := json.Unmarshal(body, &answer); err != nil {
			return decision.ScoreResult{}, fmt.Errorf("invalid Score answer: %w", err)
		}
		if answer.Type != "" && answer.Type != "score" {
			return decision.ScoreResult{}, fmt.Errorf("unexpected System One answer type")
		}

		labels := make([]string, len(levels))
		for index := range labels {
			labels[index] = strconv.Itoa(index)
		}

		probabilities, err := systemone.Distribution(answer.Probabilities, labels)
		if err != nil {
			return decision.ScoreResult{}, err
		}

		result := decision.ScoreResult{Confidence: decision.Probability(systemone.Confidence(probabilities)), Levels: append([]string(nil), levels...)}
		for index, probability := range probabilities {
			result.Value += float64(index) * probability
			result.Probabilities = append(result.Probabilities, decision.Probability(probability))
		}

		return result, nil
	}}, nil
}
