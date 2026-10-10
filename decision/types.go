// Package decision provides typed Choice, Score, and Noul decisions over HTTP.
package decision

import (
	"fmt"
	"math"
	"slices"
	"unicode/utf8"
)

type Probability float64

// Question is one of ChoiceQuestion, ScoreQuestion, or NoulQuestion.
// This initial API supports text states and text criteria only.
type Question interface{ prepare() (request, error) }
type Option struct{ Label, Description string }
type ChoiceQuestion struct {
	Instructions string
	Options      []Option
}
type ScoreQuestion struct {
	Instructions string
	Levels       []string
}
type NoulQuestion struct{ Instructions, FalseDescription, TrueDescription string }

type request struct {
	kind                 int
	instructions         string
	labels, descriptions []string
}

func nilQuestion(q Question) bool {
	switch q := q.(type) {
	case *ChoiceQuestion:
		return q == nil
	case *ScoreQuestion:
		return q == nil
	case *NoulQuestion:
		return q == nil
	default:
		return q == nil
	}
}

func (q ChoiceQuestion) prepare() (request, error) {
	r := request{instructions: q.Instructions}
	if len(q.Options) < 2 {
		return r, fmt.Errorf("choice requires at least two options")
	}
	seen := make(map[string]bool)
	for _, o := range q.Options {
		if o.Label == "" || seen[o.Label] {
			return r, fmt.Errorf("empty or duplicate choice label: %q", o.Label)
		}
		seen[o.Label] = true
		r.labels = append(r.labels, o.Label)
		r.descriptions = append(r.descriptions, o.Description)
	}
	return r, r.validate()
}
func (q ScoreQuestion) prepare() (request, error) {
	r := request{kind: 1, instructions: q.Instructions, descriptions: append([]string(nil), q.Levels...)}
	if len(q.Levels) < 2 {
		return r, fmt.Errorf("score requires at least two ordered levels")
	}
	return r, r.validate()
}
func (q NoulQuestion) prepare() (request, error) {
	r := request{kind: 2, instructions: q.Instructions, descriptions: []string{q.FalseDescription, q.TrueDescription}}
	return r, r.validate()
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

// Answer preserves uncertainty. Noul is not implicitly converted to bool.
type Answer interface{ answer() }
type OptionProbability struct {
	Label       string
	Probability Probability
}
type Choice struct {
	Selected      string
	Confidence    Probability
	Probabilities []OptionProbability
}
type Score struct {
	Value         float64
	Confidence    Probability
	Levels        []string
	Probabilities []Probability
}
type Noul struct{ Probability Probability }

func (Choice) answer() {}
func (Score) answer()  {}
func (Noul) answer()   {}

func decode(r request, prediction Prediction) (Answer, error) {
	probabilities := prediction.Probabilities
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
	if prediction.Selected != "" && (r.kind != 0 || !slices.Contains(r.labels, prediction.Selected)) {
		return nil, fmt.Errorf("invalid selected choice label")
	}
	k := float64(len(probabilities))
	confidence := Probability(math.Max(0, math.Min(1, (k*probabilities[best]-1)/(k-1))))
	switch r.kind {
	case 0:
		a := Choice{Selected: r.labels[best], Confidence: confidence}
		if prediction.Selected != "" {
			a.Selected = prediction.Selected
		}
		for i, p := range probabilities {
			a.Probabilities = append(a.Probabilities, OptionProbability{r.labels[i], Probability(p)})
		}
		return a, nil
	case 1:
		a := Score{Confidence: confidence, Levels: append([]string(nil), r.descriptions...)}
		for i, p := range probabilities {
			a.Value += float64(i) * p
			a.Probabilities = append(a.Probabilities, Probability(p))
		}
		return a, nil
	default:
		return Noul{Probability(probabilities[1])}, nil
	}
}

func cloneAnswer(a Answer) Answer {
	switch a := a.(type) {
	case Choice:
		a.Probabilities = append([]OptionProbability(nil), a.Probabilities...)
		return a
	case Score:
		a.Levels = append([]string(nil), a.Levels...)
		a.Probabilities = append([]Probability(nil), a.Probabilities...)
		return a
	default:
		return a
	}
}
