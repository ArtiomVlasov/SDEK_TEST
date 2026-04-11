package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"wishlist-api/internal/auth"
	"wishlist-api/internal/config"
	"wishlist-api/internal/httpserver"
	"wishlist-api/internal/migrations"
	"wishlist-api/internal/publicwishlist"
	"wishlist-api/internal/storage/postgres"
	"wishlist-api/internal/wishlist"
	"wishlist-api/internal/wishlistitem"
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

	userRepo := postgres.NewUserRepository(db)
	wishlistRepo := postgres.NewWishlistRepository(db)
	wishlistItemRepo := postgres.NewWishlistItemRepository(db)
	publicWishlistRepo := postgres.NewPublicWishlistRepository(db)
	tokenManager := auth.NewJWTManager(cfg.Auth)
	authService := auth.NewService(userRepo, tokenManager)
	wishlistService := wishlist.NewService(wishlistRepo)
	wishlistItemService := wishlistitem.NewService(wishlistItemRepo)
	publicWishlistService := publicwishlist.NewService(publicWishlistRepo)
	authHandler := auth.NewHandler(authService)
	wishlistHandler := wishlist.NewHandler(wishlistService)
	wishlistItemHandler := wishlistitem.NewHandler(wishlistItemService)
	publicWishlistHandler := publicwishlist.NewHandler(publicWishlistService)

	server := httpserver.New(
		cfg.HTTP,
		db.Ping,
		authHandler,
		wishlistHandler,
		wishlistItemHandler,
		publicWishlistHandler,
		auth.Middleware(tokenManager),
	)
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
