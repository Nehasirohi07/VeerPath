package app

import (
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

	repo := veteran.NewMemoryStore()
	veteranHandler := veteran.NewHandler(repo)
	veteranHandler.RegisterRoutes(mux)
	authRepo := auth.NewMemoryStore()
	authHandler := auth.NewHandler(authRepo)
	authHandler.RegisterRoutes(mux)
	return &App{
		Config:  cfg,
		Handler: withRequestID(withRecover(withLogging(mux))),
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}
