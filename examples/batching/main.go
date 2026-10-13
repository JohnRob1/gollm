// Run with: go run ./examples/batching
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"gollm/decision"
	. "gollm/decision/choice"
	"gollm/decision/handler"
	. "gollm/decision/noul"
	. "gollm/decision/score"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	state := "I was charged twice. Please refund me."
	options := []decision.Option{
		{Label: "billing", Description: "Payments and refunds"},
		{Label: "technical", Description: "Product troubleshooting"},
	}
	levels := []string{"low", "medium", "high"}
	// Warm the model before comparing the two request patterns.
	if _, err := Noul(ctx, state, "The customer asks for money back."); err != nil {
		return err
	}
	started := time.Now()
	if _, err := Noul(ctx, state, "The customer asks for money back."); err != nil {
		return err
	}
	if _, err := Choice(ctx, state, "Route this request.", options...); err != nil {
		return err
	}
	if _, err := Score(ctx, state, "Rate the urgency.", levels...); err != nil {
		return err
	}
	serialTime := time.Since(started)

	var probability decision.Probability
	var selection decision.ChoiceResult
	var rating decision.ScoreResult
	batching := handler.New(time.Millisecond)
	batchedContext := batching.Context(ctx)
	started = time.Now()
	var group sync.WaitGroup
	failures := make(chan error, 3)
	group.Add(3)
	go func() {
		defer group.Done()
		result, err := Noul(batchedContext, state, "The customer asks for money back.")
		probability = result
		failures <- err
	}()
	go func() {
		defer group.Done()
		result, err := Choice(batchedContext, state, "Route this request.", options...)
		selection = result
		failures <- err
	}()
	go func() {
		defer group.Done()
		result, err := Score(batchedContext, state, "Rate the urgency.", levels...)
		rating = result
		failures <- err
	}()
	group.Wait()
	for range 3 {
		if err := <-failures; err != nil {
			return err
		}
	}
	batchTime := time.Since(started)

	fmt.Printf("Noul\n  Refund probability: %.2f%%\n\n", float64(probability)*100)
	fmt.Printf("Choice\n  %s\n\n", strings.ReplaceAll(selection.String(), "\n", "\n  "))
	fmt.Printf("Score\n  %s\n\n", strings.ReplaceAll(rating.String(), "\n", "\n  "))
	fmt.Printf("Three serial requests: %.2f ms\nConcurrent handler:    %.2f ms\nMeasured speedup:       %.2fx\n", float64(serialTime)/float64(time.Millisecond), float64(batchTime)/float64(time.Millisecond), float64(serialTime)/float64(batchTime))
	return nil
}
