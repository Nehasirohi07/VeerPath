package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Nehasirohi07/veerpath/internal/app"

	"github.com/Nehasirohi07/veerpath/internal/config"
)

func main() {
	cfg := config.Load()
	application := app.New(cfg)

	server := &http.Server{
		Addr:              ":" + application.Config.Port,
		Handler:           application.Handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	//start server

	go func() {
		log.Printf("VeerPath AI API listening on %s", server.Addr)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}

	}()

	//wait for shutdown signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	<-stop

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("Shutting down server...")

	if err := server.Shutdown(ctx); err != nil {
		log.Println("Graceful shutdown failed:", err)
	}

}
