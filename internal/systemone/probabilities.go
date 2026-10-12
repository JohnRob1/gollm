package systemone

import (
	"fmt"
	"math"
)

// Distribution orders and normalizes four-decimal wire probabilities.
func Distribution(values map[string]*float64, labels []string) ([]float64, error) {
	if len(values) != len(labels) {
		return nil, fmt.Errorf("invalid System One probability count")
	}

	probabilities := make([]float64, len(labels))
	sum := 0.0
	for index, label := range labels {
		value := values[label]
		if value == nil {
			return nil, fmt.Errorf("missing System One option probability")
		}
		if err := ValidateProbability(*value); err != nil {
			return nil, err
		}
		probabilities[index] = *value
		sum += *value
	}

	// Each four-decimal wire value can be off by at most 0.00005.
	if sum == 0 || math.Abs(sum-1) > float64(len(labels))*0.00005+1e-12 {
		return nil, fmt.Errorf("System One probabilities exceed rounding tolerance")
	}
	for index := range probabilities {
		probabilities[index] /= sum
	}

	return probabilities, nil
}

func ValidateProbability(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
		return fmt.Errorf("invalid System One probability")
	}
	return nil
}

// Confidence is the normalized top probability, not a correctness guarantee.
func Confidence(probabilities []float64) float64 {
	maximum := 0.0
	for _, probability := range probabilities {
		maximum = math.Max(maximum, probability)
	}
	count := float64(len(probabilities))
	return math.Max(0, math.Min(1, (count*maximum-1)/(count-1)))
}
