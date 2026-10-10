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

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func run() error {
	cfg := decision.HTTPConfig{
		Endpoint: env("GOLLM_HTTP_ENDPOINT", "http://127.0.0.1:11435/v1/systemone"),
		Model:    env("GOLLM_HTTP_MODEL", "laya:en"),
		APIKey:   os.Getenv("GOLLM_API_KEY"),
	}
	switch env("GOLLM_HTTP_PROTOCOL", "systemone") {
	case "systemone":
		cfg.Adapter = decision.SystemOneAdapter{}
	case "chat":
		cfg.Adapter = decision.ChatAdapter{JSONSchema: true}
	default:
		return fmt.Errorf("GOLLM_HTTP_PROTOCOL must be systemone or chat")
	}
	model, err := decision.OpenHTTP(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	task, err := model.Infer(ctx, "I was charged twice. Please refund me.", decision.NoulQuestion{
		Instructions: "The customer asks for money back.",
	})
	if err != nil {
		return err
	}
	answer, err := task.Await(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Refund probability: %.4f\n", answer.(decision.Noul).Probability)
	return nil
}
