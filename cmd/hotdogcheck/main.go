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

	"hotdogcheck/internal/config"
	"hotdogcheck/internal/openai"
	"hotdogcheck/internal/server"
)

const readinessCacheTTL = 5 * time.Second

func main() {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	baseReadinessChecker := openai.NewConnectivityChecker(cfg.OpenAIAPIKey, cfg.OpenAITimeoutSeconds)
	readinessChecker := openai.NewCachedConnectivityChecker(baseReadinessChecker, readinessCacheTTL)

	app, err := server.New(cfg, readinessChecker)
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      app.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("hotdogcheck listening on :%s", cfg.Port)
		if serveErr := httpServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", serveErr)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if shutdownErr := httpServer.Shutdown(ctx); shutdownErr != nil {
		log.Printf("graceful shutdown failed: %v", shutdownErr)
	}
}
