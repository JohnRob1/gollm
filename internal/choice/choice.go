// Package choice selects among labeled options using a System One model.
package choice

import (
	"encoding/json"
	"fmt"
	"slices"

	"gollm/decision"
	"gollm/internal/systemone"
)

// Prepare validates and snapshots a typed decision for either execution path.
func Prepare(instructions string, options ...decision.Option) (systemone.Operation[decision.ChoiceResult], error) {
	options = append([]decision.Option(nil), options...)
	if len(options) < 2 {
		return systemone.Operation[decision.ChoiceResult]{}, fmt.Errorf("choice requires at least two options")
	}
	if err := systemone.ValidateText(instructions); err != nil {
		return systemone.Operation[decision.ChoiceResult]{}, err
	}

	labels := make([]string, len(options))
	seen := make(map[string]bool, len(options))

	for index, option := range options {
		if option.Label == "" || seen[option.Label] {
			return systemone.Operation[decision.ChoiceResult]{}, fmt.Errorf("empty or duplicate choice label: %q", option.Label)
		}
		if err := systemone.ValidateText(option.Label, option.Description); err != nil {
			return systemone.Operation[decision.ChoiceResult]{}, err
		}
		seen[option.Label] = true
		labels[index] = option.Label
	}

	question := struct {
		Type         string          `json:"type"`
		Instructions string          `json:"instructions"`
		Criteria     orderedCriteria `json:"criteria"`
	}{"choice", instructions, options}

	return systemone.Operation[decision.ChoiceResult]{Question: question, Decode: func(body json.RawMessage) (decision.ChoiceResult, error) {
		var answer struct {
			Type          string              `json:"type"`
			Choice        *string             `json:"choice"`
			Probabilities map[string]*float64 `json:"probabilities"`
		}

		if err := json.Unmarshal(body, &answer); err != nil {
			return decision.ChoiceResult{}, fmt.Errorf("invalid Choice answer: %w", err)
		}
		if answer.Type != "" && answer.Type != "choice" {
			return decision.ChoiceResult{}, fmt.Errorf("unexpected System One answer type")
		}

		probabilities, err := systemone.Distribution(answer.Probabilities, labels)
		if err != nil {
			return decision.ChoiceResult{}, err
		}

		bestIndex := 0
		for index, probability := range probabilities {
			if probability > probabilities[bestIndex] {
				bestIndex = index
			}
		}

		result := decision.ChoiceResult{Selected: labels[bestIndex], Confidence: decision.Probability(systemone.Confidence(probabilities))}
		if answer.Choice != nil {
			if !slices.Contains(labels, *answer.Choice) {
				return decision.ChoiceResult{}, fmt.Errorf("invalid selected choice label")
			}
			result.Selected = *answer.Choice
		}

		for index, probability := range probabilities {
			result.Probabilities = append(result.Probabilities, decision.OptionProbability{
				Label: labels[index], Probability: decision.Probability(probability),
			})
		}
		return result, nil
	}}, nil
}

// Preserve insertion order for servers that use it to encode choice markers.
type orderedCriteria []decision.Option

func (options orderedCriteria) MarshalJSON() ([]byte, error) {
	body := []byte{'{'}
	for index, option := range options {
		if index != 0 {
			body = append(body, ',')
		}
		label, _ := json.Marshal(option.Label)
		description, _ := json.Marshal(option.Description)
		body = append(body, label...)
		body = append(body, ':')
		body = append(body, description...)
	}
	return append(body, '}'), nil
}
