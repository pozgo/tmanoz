package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pozgo/tmanoz/internal/config"
	"github.com/pozgo/tmanoz/internal/database"
	"github.com/pozgo/tmanoz/internal/handlers"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	// Parse command line flags
	showVersion := flag.Bool("version", false, "Show version information")
	configPath := flag.String("config", "", "Path to config file")
	flag.Parse()

	if *showVersion {
		fmt.Printf("tmanoz %s (commit: %s, built: %s)\n", version, commit, date)
		os.Exit(0)
	}

	// Initialize logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Initialize database
	db, err := database.New(cfg.DataDir)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Run migrations
	if err := db.Migrate(); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	// Create handler with dependencies
	h := handlers.New(db, cfg)

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      h.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Create context for cleanup goroutine
	cleanupCtx, cleanupCancel := context.WithCancel(context.Background())
	defer cleanupCancel()

	// Start background cleanup goroutine for Done column auto-clean
	go func() {
		ticker := time.NewTicker(15 * time.Minute) // Check every 15 minutes
		defer ticker.Stop()

		for {
			select {
			case <-cleanupCtx.Done():
				slog.Info("cleanup goroutine stopped")
				return
			case <-ticker.C:
				// Get auto-clean hours from database settings
				hours, err := db.GetAutoCleanHours()
				if err != nil {
					slog.Warn("failed to get auto-clean hours", "error", err)
					continue
				}
				if hours <= 0 {
					continue // Cleanup disabled
				}

				// Run cleanup
				deleted, err := db.CleanupOldDoneTasks(hours)
				if err != nil {
					slog.Warn("failed to cleanup old done tasks", "error", err)
				} else if deleted > 0 {
					slog.Info("cleaned up old done tasks", "deleted", deleted, "hours", hours)
				}
			}
		}
	}()

	// Start server in goroutine
	go func() {
		slog.Info("starting server", "port", cfg.Port, "version", version)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Stop cleanup goroutine
	cleanupCancel()

	slog.Info("shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}
