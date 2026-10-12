// Package decision provides typed Choice, Score, and Noul decisions over HTTP.
// Calls are synchronous and default to local Ollaya with laya:en. Override the
// endpoint, model, protocol, or Bearer key with GOLLM_HTTP_ENDPOINT,
// GOLLM_HTTP_MODEL, GOLLM_HTTP_PROTOCOL, and GOLLM_API_KEY respectively.
package decision

import (
	"context"
	"fmt"
	"math"
	"slices"
	"unicode/utf8"
)

type Probability float64
type Option struct{ Label, Description string }
type OptionProbability struct {
	Label       string
	Probability Probability
}
type ChoiceResult struct {
	Selected      string
	Confidence    Probability
	Probabilities []OptionProbability
}
type ScoreResult struct {
	Value         float64
	Confidence    Probability
	Levels        []string
	Probabilities []Probability
}

// Choice selects among at least two uniquely labeled options.
func Choice(ctx context.Context, state, instructions string, options ...Option) (ChoiceResult, error) {
	r := request{instructions: instructions}
	if len(options) < 2 {
		return ChoiceResult{}, fmt.Errorf("choice requires at least two options")
	}
	seen := make(map[string]bool)
	for _, o := range options {
		if o.Label == "" || seen[o.Label] {
			return ChoiceResult{}, fmt.Errorf("empty or duplicate choice label: %q", o.Label)
		}
		seen[o.Label] = true
		r.labels = append(r.labels, o.Label)
		r.descriptions = append(r.descriptions, o.Description)
	}
	a, err := infer(ctx, state, r)
	if err != nil {
		return ChoiceResult{}, err
	}
	return a.(ChoiceResult), nil
}

// Score returns the expected zero-based level among at least two ordered levels.
func Score(ctx context.Context, state, instructions string, levels ...string) (ScoreResult, error) {
	if len(levels) < 2 {
		return ScoreResult{}, fmt.Errorf("score requires at least two ordered levels")
	}
	r := request{kind: 1, instructions: instructions, descriptions: append([]string(nil), levels...)}
	a, err := infer(ctx, state, r)
	if err != nil {
		return ScoreResult{}, err
	}
	return a.(ScoreResult), nil
}

// Noul returns the probability that the statement is true of the state, not a boolean.
func Noul(ctx context.Context, state, statement string) (Probability, error) {
	a, err := infer(ctx, state, request{kind: 2, instructions: statement, descriptions: []string{"", ""}})
	if err != nil {
		return 0, err
	}
	return a.(Probability), nil
}

type request struct {
	kind                 int
	instructions         string
	labels, descriptions []string
}

func validText(s string) bool { return utf8.ValidString(s) }
func (r request) validate() error {
	for _, s := range append(append([]string{r.instructions}, r.labels...), r.descriptions...) {
		if !validText(s) {
			return fmt.Errorf("text must be UTF-8")
		}
	}
	return nil
}

func decode(r request, prediction prediction) (any, error) {
	probabilities := prediction.probabilities
	if len(probabilities) != len(r.descriptions) {
		return nil, fmt.Errorf("invalid probability count")
	}
	sum, best := 0.0, 0
	for i, p := range probabilities {
		if math.IsNaN(p) || math.IsInf(p, 0) || p < 0 || p > 1 {
			return nil, fmt.Errorf("invalid probability")
		}
		sum += p
		if p > probabilities[best] {
			best = i
		}
	}
	if math.Abs(sum-1) > 0.001 {
		return nil, fmt.Errorf("probabilities do not sum to one")
	}
	if prediction.selected != "" && (r.kind != 0 || !slices.Contains(r.labels, prediction.selected)) {
		return nil, fmt.Errorf("invalid selected choice label")
	}
	k := float64(len(probabilities))
	confidence := Probability(math.Max(0, math.Min(1, (k*probabilities[best]-1)/(k-1))))
	switch r.kind {
	case 0:
		a := ChoiceResult{Selected: r.labels[best], Confidence: confidence}
		if prediction.selected != "" {
			a.Selected = prediction.selected
		}
		for i, p := range probabilities {
			a.Probabilities = append(a.Probabilities, OptionProbability{r.labels[i], Probability(p)})
		}
		return a, nil
	case 1:
		a := ScoreResult{Confidence: confidence, Levels: append([]string(nil), r.descriptions...)}
		for i, p := range probabilities {
			a.Value += float64(i) * p
			a.Probabilities = append(a.Probabilities, Probability(p))
		}
		return a, nil
	default:
		return Probability(probabilities[1]), nil
	}
}
