package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"

	"shipshape/cmd"
	"shipshape/internal/web/config"
	lambdahandler "shipshape/internal/web/lambda"
)

func main() {
	cfg, err := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	if err != nil {
		logger.Error("Lambda configuration failed", "error", err)
		os.Exit(1)
	}
	startup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	handler, err := cmd.ComposeHandler(startup, cfg, logger)
	cancel()
	if err != nil {
		logger.Error("Lambda initialization failed", "error", err)
		os.Exit(1)
	}
	// Dependencies are reused by warm invocations; invocation context is passed
	// through the adapter to the HTTP handler and request-driven SDK operations.
	lambda.Start(lambdahandler.NewHandler(handler))
}
