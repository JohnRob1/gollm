// Run with: go run ./examples/decisions
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"gollm/decision"
	. "gollm/decision/choice"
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
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	started := time.Now()
	probability, err := Noul(ctx, "I was charged twice. Please refund me.", "The customer asks for money back.")
	responseTime := time.Since(started)
	if err != nil {
		return err
	}
	printResult("Noul — refund request", fmt.Sprintf("Probability: %.2f%%", float64(probability)*100), responseTime)

	started = time.Now()
	selection, err := Choice(ctx, "var charge := ", "assign the correct variable",
		decision.Option{Label: "product.listing", Description: ""},
		decision.Option{Label: "product.pricing", Description: ""},
		decision.Option{Label: "product", Description: ""},
	)
	responseTime = time.Since(started)
	if err != nil {
		return err
	}
	printResult("Choice — variable assignment", selection.String(), responseTime)

	started = time.Now()
	rating, err := Score(ctx, "var charge := ", "assign the correct variable",
		"product.listing",
		"product.pricing",
		"product",
	)
	responseTime = time.Since(started)
	if err != nil {
		return err
	}
	printResult("Score — ordered levels", rating.String(), responseTime)

	return nil
}

func printResult(name, result string, responseTime time.Duration) {
	fmt.Printf("%s\n  %s\n  Response time: %.2f ms\n\n",
		name, strings.ReplaceAll(result, "\n", "\n  "), float64(responseTime)/float64(time.Millisecond))
}
