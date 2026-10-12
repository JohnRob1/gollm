// Package decision contains the shared input, result, and HTTP error types for
// the choice, score, and noul packages. Decisions use local Laya by default.
package decision

import (
	"fmt"
	"strings"
	"text/tabwriter"
)

// Probability is a value between zero and one.
type Probability float64

// String formats a probability to four decimal places.
func (probability Probability) String() string {
	return fmt.Sprintf("%.4f", float64(probability))
}

// HTTPError excludes the response body, which may echo sensitive input.
type HTTPError struct{ StatusCode int }

func (httpError *HTTPError) Error() string {
	return fmt.Sprintf("decision HTTP status %d", httpError.StatusCode)
}

// Option describes a labeled Choice outcome.
type Option struct{ Label, Description string }

// OptionProbability pairs a Choice label with its probability.
type OptionProbability struct {
	Label       string
	Probability Probability
}

func (option OptionProbability) String() string {
	return fmt.Sprintf("%s: %s", option.Label, option.Probability)
}

// ChoiceResult contains the selected label and the ordered distribution.
type ChoiceResult struct {
	Selected      string
	Confidence    Probability
	Probabilities []OptionProbability
}

// String summarizes the selection, confidence, and ordered probabilities.
func (result ChoiceResult) String() string {
	var output strings.Builder
	writer := tabwriter.NewWriter(&output, 0, 4, 2, ' ', 0)
	fmt.Fprintf(writer, "Selected:\t%s\nConfidence:\t%.2f%%\nProbabilities:\n",
		result.Selected, float64(result.Confidence)*100)
	for _, option := range result.Probabilities {
		fmt.Fprintf(writer, "  %s\t%.2f%%\n", option.Label, float64(option.Probability)*100)
	}
	writer.Flush()
	return strings.TrimSuffix(output.String(), "\n")
}

// ScoreResult contains the expected zero-based level and ordered distribution.
type ScoreResult struct {
	Value         float64
	Confidence    Probability
	Levels        []string
	Probabilities []Probability
}

// String summarizes the expected level, confidence, and ordered distribution.
func (result ScoreResult) String() string {
	var output strings.Builder
	writer := tabwriter.NewWriter(&output, 0, 4, 2, ' ', 0)
	fmt.Fprintf(writer, "Expected level:\t%.4f\nConfidence:\t%.2f%%\nProbabilities:\n",
		result.Value, float64(result.Confidence)*100)
	for index, probability := range result.Probabilities {
		label := fmt.Sprintf("Level %d", index)
		if index < len(result.Levels) {
			label = result.Levels[index]
		}
		fmt.Fprintf(writer, "  %d: %s\t%.2f%%\n", index, label, float64(probability)*100)
	}
	writer.Flush()
	return strings.TrimSuffix(output.String(), "\n")
}
