// Package batch groups independent typed decisions about one shared state.
package batch

import (
	"context"
	"encoding/json"
	"fmt"

	"gollm/decision"
	"gollm/internal/choice"
	"gollm/internal/noul"
	"gollm/internal/score"
	"gollm/internal/systemone"
)

// Batch collects up to 256 decisions. Its zero value is ready to use.
// Inputs are copied when added. Destinations must remain valid until Run returns.
// A batch and its destinations must not be used concurrently.
type Batch struct {
	entries []entry
	err     error
}

type entry struct {
	question any
	decode   func(json.RawMessage) (func(), error)
}

// Noul registers a statement probability to be written to destination by Run.
func (batch *Batch) Noul(destination *decision.Probability, statement string) {
	operation, err := noul.Prepare(statement)
	add(batch, destination, operation, err)
}

// Choice registers a selection to be written to destination by Run.
func (batch *Batch) Choice(destination *decision.ChoiceResult, instructions string, options ...decision.Option) {
	operation, err := choice.Prepare(instructions, options...)
	add(batch, destination, operation, err)
}

// Score registers an ordered-level result to be written to destination by Run.
func (batch *Batch) Score(destination *decision.ScoreResult, instructions string, levels ...string) {
	operation, err := score.Prepare(instructions, levels...)
	add(batch, destination, operation, err)
}

func add[Result any](batch *Batch, destination *Result, operation systemone.Operation[Result], err error) {
	if batch.err != nil {
		return
	}
	if err == nil && destination == nil {
		err = fmt.Errorf("destination must not be nil")
	}
	if err != nil {
		batch.err = fmt.Errorf("decision %d: %w", len(batch.entries), err)
		return
	}
	batch.entries = append(batch.entries, entry{
		question: operation.Question,
		decode: func(body json.RawMessage) (func(), error) {
			result, err := operation.Decode(body)
			if err != nil {
				return nil, err
			}
			return func() { *destination = result }, nil
		},
	})
}

// Run sends one HTTP request for the shared state. Validation errors are returned
// before sending. Destinations are updated only after every answer is valid.
// Run may be called again to evaluate the same decisions against another state.
func (batch *Batch) Run(ctx context.Context, state string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if batch.err != nil {
		return batch.err
	}
	if len(batch.entries) == 0 || len(batch.entries) > 256 {
		return fmt.Errorf("batch requires between 1 and 256 decisions")
	}
	questions := make(map[string]any, len(batch.entries))
	for index, entry := range batch.entries {
		// Zero padding keeps JSON map-key order equal to registration order.
		questions[fmt.Sprintf("%03d", index)] = entry.question
	}
	answers, err := systemone.CallBatch(ctx, state, questions)
	if err != nil {
		return err
	}
	assignments := make([]func(), len(batch.entries))
	for index, entry := range batch.entries {
		assignment, err := entry.decode(answers[fmt.Sprintf("%03d", index)])
		if err != nil {
			return fmt.Errorf("decision %d: %w", index, err)
		}
		assignments[index] = assignment
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, assign := range assignments {
		assign()
	}
	return nil
}
