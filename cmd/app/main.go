package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/config"
	"github.com/xinlonghe2512/codec-lens/internal/handler"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/repository"
	"github.com/xinlonghe2512/codec-lens/internal/router"
	"github.com/xinlonghe2512/codec-lens/internal/server"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

// Create a background context for the application
// ctx := context.Background()

const DefaultContextTimeout = 30 * time.Second

func main() {
	// Define Logger
	log := logger.NewLogger()

	// Load configuration from environment variables
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize server and database connection
	srv, err := server.NewServer(&cfg, log)
	if err != nil {
		log.Error("failed to initialize server and/or database connection", "error", err)
		os.Exit(1)
	}

	// Initialize repositories
	repo := repository.NewRepositories(srv)

	// Initialize services
	services, serviceErr := service.NewServices(srv, repo)
	if serviceErr != nil {
		log.Error("failed to create services", "error", err)
		_ = srv.Close()
		os.Exit(1)
	}

	// Initialize handlers
	handlers := handler.NewHandlers(srv, services)

	// Initialize router
	r := router.NewRouter(srv, handlers, services)

	// Setup HTTP server
	srv.SetupHTTPServer(r)

	// Handle termination signals.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start HTTP server.
	serverErr := make(chan error, 1)

	go func() {
		serverErr <- srv.Start()
	}()

	select {
	case err = <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("failed to start server", "error", err)
		}

	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	// Graceful shutdown.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		DefaultContextTimeout,
	)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("failed to shutdown server gracefully", "error", err)
	}

	log.Info("server exited properly")
}
