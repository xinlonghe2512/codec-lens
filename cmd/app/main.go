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
	"github.com/xinlonghe2512/codec-lens/internal/job"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/repository"
	"github.com/xinlonghe2512/codec-lens/internal/router"
	"github.com/xinlonghe2512/codec-lens/internal/server"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

func main() {
	// Define Logger
	logger := logger.NewLogger()

	// Load configuration from environment variables
	config, err := config.LoadConfig()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize server, database connection, and background job service
	server, err := server.NewServer(&config, logger)
	if err != nil {
		logger.Error(
			"failed to initialize server, database connection or job service",
			"error",
			err)
		os.Exit(1)
	}

	// Initialize repositories
	repository := repository.NewRepositories(server)

	// Initialize services
	services, err := service.NewServices(server, repository)
	if err != nil {
		logger.Error("failed to create services", "error", err)
		_ = server.Close()
		os.Exit(1)
	}

	// Initialize job handlers.
	emailHandler := job.NewEmailHandler(
		repository.User,
		services.Email,
		logger,
	)

	// Register job handlers.
	server.JobService.RegisterHandlers(emailHandler)

	// Start background job workers.
	server.JobService.Start()

	// Initialize HTTP handlers
	handlers := handler.NewHandlers(server, services)

	// Initialize router
	router := router.NewRouter(server, handlers, services)

	// Setup HTTP server
	server.SetupHTTPServer(router)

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
		serverErr <- server.Start()
	}()

	select {
	case err = <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("failed to start server", "error", err)
		}

	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	// Graceful shutdown.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(config.ApplicationConfig.ContextTimeout),
	)
	defer cancel()

	// Shutdown server.
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shutdown server gracefully", "error", err)
	}

	logger.Info("server exited properly")
}
