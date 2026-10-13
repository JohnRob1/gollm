// Package handler executes independent typed decisions in one request.
package handler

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

// Request is a typed decision bound to a result destination. Construct requests
// with Noul, Choice, or Score. Inputs are copied at construction; destinations
// are written only when Handle succeeds. Use distinct destinations for concurrent calls.
type Request struct {
	question any
	decode   func(json.RawMessage) (func(), error)
	err      error
}

// Noul describes a probability to be written to destination by Handle.
func Noul(destination *decision.Probability, statement string) Request {
	operation, err := noul.Prepare(statement)
	return prepare(destination, operation, err)
}

// Choice describes a selection to be written to destination by Handle.
func Choice(destination *decision.ChoiceResult, instructions string, options ...decision.Option) Request {
	operation, err := choice.Prepare(instructions, options...)
	return prepare(destination, operation, err)
}

// Score describes an ordered-level result to be written to destination by Handle.
func Score(destination *decision.ScoreResult, instructions string, levels ...string) Request {
	operation, err := score.Prepare(instructions, levels...)
	return prepare(destination, operation, err)
}

func prepare[Result any](destination *Result, operation systemone.Operation[Result], err error) Request {
	if err == nil && destination == nil {
		err = fmt.Errorf("destination must not be nil")
	}
	if err != nil {
		return Request{err: err}
	}
	return Request{
		question: operation.Question,
		decode: func(body json.RawMessage) (func(), error) {
			result, err := operation.Decode(body)
			if err != nil {
				return nil, err
			}
			return func() { *destination = result }, nil
		},
	}
}

// Handle executes 1–256 independent decisions about one shared state in a single
// HTTP request. Invalid requests fail before sending. Destinations remain unchanged
// on failure, including invalid answers. Requests may be reused with another state.
func Handle(ctx context.Context, state string, requests ...Request) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(requests) == 0 || len(requests) > 256 {
		return fmt.Errorf("handler requires between 1 and 256 decisions")
	}
	questions := make(map[string]any, len(requests))
	for index, request := range requests {
		if request.err != nil {
			return fmt.Errorf("decision %d: %w", index, request.err)
		}
		if request.question == nil || request.decode == nil {
			return fmt.Errorf("decision %d: invalid request; use Noul, Choice, or Score", index)
		}
		// Zero padding keeps JSON map-key order equal to argument order.
		questions[fmt.Sprintf("%03d", index)] = request.question
	}
	answers, err := systemone.CallBatch(ctx, state, questions)
	if err != nil {
		return err
	}
	assignments := make([]func(), len(requests))
	for index, request := range requests {
		assignment, err := request.decode(answers[fmt.Sprintf("%03d", index)])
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
