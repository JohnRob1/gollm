// Run with: go run ./examples/http
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"gollm/decision"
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
	probability, err := decision.Noul(ctx, "I was charged twice. Please refund me.", "The customer asks for money back.")
	if err != nil {
		return err
	}
	fmt.Printf("Refund probability: %.4f\n", probability)
	return nil
}
