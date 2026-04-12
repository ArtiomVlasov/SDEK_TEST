package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"wishlist-api/internal/apidocs"
	"wishlist-api/internal/auth"
	"wishlist-api/internal/config"
	"wishlist-api/internal/publicwishlist"
	"wishlist-api/internal/response"
	"wishlist-api/internal/webui"
	"wishlist-api/internal/wishlist"
	"wishlist-api/internal/wishlistitem"
)

type Server struct {
	server *http.Server
}

type DBPingFunc func(context.Context) error

func New(
	cfg config.HTTPConfig,
	dbPing DBPingFunc,
	authHandler *auth.Handler,
	wishlistHandler *wishlist.Handler,
	wishlistItemHandler *wishlistitem.Handler,
	publicWishlistHandler *publicwishlist.Handler,
	authMiddleware func(http.Handler) http.Handler,
) *Server {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))

	router.Get("/", webui.Index)
	router.Handle("/assets/*", http.StripPrefix("/", webui.Assets()))

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	router.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := dbPing(ctx); err != nil {
			response.Error(w, http.StatusServiceUnavailable, "database is not ready")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	router.Get("/docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(apidocs.OpenAPI)
	})

	router.Mount("/auth", authHandler.Routes())
	router.Mount("/public/wishlists", publicWishlistHandler.Routes())
	router.With(authMiddleware).Get("/me", authHandler.Me)
	router.With(authMiddleware).Mount("/wishlists/{wishlistID}/items", wishlistItemHandler.Routes())
	router.With(authMiddleware).Mount("/wishlists", wishlistHandler.Routes())

	return &Server{
		server: &http.Server{
			Addr:         cfg.Address,
			Handler:      router,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
	}
}

func (s *Server) Run() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
