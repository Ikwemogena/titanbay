package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ikwemogena/titanbay/internal/app"
)

// @title Titanbay Private Markets API
// @version 1.0.0
// @description RESTful API for managing private market funds, investors, and their investments.
// @BasePath /
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx); err != nil {
		log.Printf("titanbay exited with error: %v", err)
		os.Exit(1)
	}

	select {
	case <-ctx.Done():
	case <-time.After(10 * time.Millisecond):
	}
}
