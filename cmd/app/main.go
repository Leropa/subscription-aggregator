package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"subscription-aggregator/internal/config"
	"subscription-aggregator/internal/handler"
	"subscription-aggregator/internal/repository"
	"subscription-aggregator/internal/usecase"
	"syscall"
	"time"

	"github.com/gorilla/mux"
)

func main() {
	cfg := config.MustLoad()

	var log *slog.Logger
	if cfg.Env == "local" {
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	log.Info("Starting subscription aggregator service", "env", cfg.Env)

	repo, err := repository.NewPostgresRepository(cfg.Database)
	if err != nil {
		log.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer repo.Close()
	log.Info("Database connection established successfully")

	uc := usecase.NewSubscriptionUseCase(repo)
	h := handler.NewHandler(uc, log)

	r := mux.NewRouter()

	r.HandleFunc("/subscriptions", h.CreateSubscription).Methods(http.MethodPost)
	r.HandleFunc("/subscriptions", h.ListSubscriptions).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", h.GetSubscription).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", h.UpdateSubscription).Methods(http.MethodPut)
	r.HandleFunc("/subscriptions/{id}", h.DeleteSubscription).Methods(http.MethodDelete)

	r.HandleFunc("/subscriptions/aggregation/total", h.GetTotalCost).Methods(http.MethodGet)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPServer.Port,
		Handler:      r,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("HTTP server failed", "error", err)
		}
	}()
	log.Info("Server started on port " + cfg.HTTPServer.Port)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Info("Shutting down server gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("Server stopped elegantly")
}
