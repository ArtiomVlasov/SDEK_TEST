package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"wishlist-api/internal/config"
	"wishlist-api/internal/httpserver"
	"wishlist-api/internal/migrations"
	"wishlist-api/internal/storage/postgres"
)

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := log.New(os.Stdout, "", log.LstdFlags)
	logger.Printf("starting %s (%s)", cfg.App.Name, cfg.App.Environment)

	db, err := postgres.ConnectWithRetry(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	migrator := migrations.New(db, cfg.Migrations.Dir)
	if err := migrator.Apply(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	server := httpserver.New(cfg.HTTP, db.Ping)
	serverErrCh := make(chan error, 1)

	go func() {
		logger.Printf("http server listening on %s", cfg.HTTP.Address)
		serverErrCh <- server.Run()
	}()

	select {
	case <-ctx.Done():
		logger.Println("shutdown signal received")
	case err := <-serverErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("run http server: %w", err)
		}
		return nil
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	err = <-serverErrCh
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("finalize http server: %w", err)
	}

	logger.Println("wishlist-api stopped gracefully")
	return nil
}
