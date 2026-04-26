package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"troedelmarkt/backend/internal/agents"
	"troedelmarkt/backend/internal/config"
	"troedelmarkt/backend/internal/db"
	"troedelmarkt/backend/internal/router"
	"troedelmarkt/backend/pkg/deepl"
	"troedelmarkt/backend/pkg/sendcloud"
	stripepkg "troedelmarkt/backend/pkg/stripe"
	"troedelmarkt/backend/pkg/swisspost"
	"troedelmarkt/backend/pkg/xai"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg := config.Load()

	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	xaiClient := xai.New(cfg.XAIAPIKey)
	deeplClient := deepl.New(cfg.DeepLAPIKey, cfg.DeepLAPIURL)
	stripeClient := stripepkg.New(cfg.StripeSecretKey)
	sendcloudClient := sendcloud.New(cfg.SendcloudPublicKey, cfg.SendcloudSecretKey)
	swisspostClient := swisspost.New(cfg.SwissPostAPIKey)

	agentSvc := agents.NewService(pool, xaiClient)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	go agentSvc.StartWorker(workerCtx)

	r := router.New(cfg, pool, agentSvc, xaiClient, deeplClient, stripeClient, sendcloudClient, swisspostClient)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	workerCancel()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
	slog.Info("server stopped")
}
