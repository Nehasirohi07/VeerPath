package app

import (
	"context"
	"net/http"

	"github.com/Nehasirohi07/veerpath/internal/auth"
	"github.com/Nehasirohi07/veerpath/internal/config"
	"github.com/Nehasirohi07/veerpath/internal/veteran"
)

type App struct {
	Config  config.Config
	Handler http.Handler
}

func New(cfg config.Config) *App {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)

	authRepo := auth.NewMemoryStore()
	authHandler := auth.NewHandler(authRepo)
	authHandler.RegisterRoutes(mux)

	veteranRepo := veteran.NewMemoryStore()
	veteranHandler := veteran.NewHandler(veteranRepo).WithUserExistsChecker(
		func(ctx context.Context, userID string) bool {
			_, err := authRepo.GetByID(ctx, userID)
			return err == nil
		},
	)
	veteranHandler.RegisterRoutes(mux)

	handler := withRequestID(withLogging(withRecover(mux)))

	return &App{
		Config:  cfg,
		Handler: handler,
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}
