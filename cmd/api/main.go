package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"wishlist-api/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx); err != nil {
		log.Printf("wishlist-api stopped with error: %v", err)
		os.Exit(1)
	}
}
