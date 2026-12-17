// Package score evaluates ordered levels using a System One model.
package score

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"gollm/decision"
	"gollm/internal/systemone"
)

// Score returns the expected zero-based level among at least two ordered levels.
// Levels describe the scale from lowest to highest and are treated as equally
// spaced: "low", "medium", "high" map to 0, 1, 2. Value is the probability-weighted
// average of these positions, so it can be fractional and ranges from 0 to
// len(levels)-1. Levels and Probabilities in the result retain the input order.
func Score(ctx context.Context, state, instructions string, levels ...string) (decision.ScoreResult, error) {
	if len(levels) < 2 {
		return decision.ScoreResult{}, fmt.Errorf("score requires at least two ordered levels")
	}
	if err := systemone.ValidateText(instructions); err != nil {
		return decision.ScoreResult{}, err
	}
	if err := systemone.ValidateText(levels...); err != nil {
		return decision.ScoreResult{}, err
	}

	question := struct {
		Type         string   `json:"type"`
		Instructions string   `json:"instructions"`
		Criteria     []string `json:"criteria"`
	}{"score", instructions, levels}
	body, err := systemone.Call(ctx, state, question)
	if err != nil {
		return decision.ScoreResult{}, err
	}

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
}
