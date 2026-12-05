package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/config"
	"github.com/xinlonghe2512/codec-lens/internal/database"
	"github.com/xinlonghe2512/codec-lens/internal/job"
	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
	"github.com/xinlonghe2512/codec-lens/internal/lib/token"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type Server struct {
	Config       *config.Config
	Logger       *logger.Logger
	Database     *sql.DB
	httpServer   *http.Server
	JobService   *job.JobService
	TokenManager *token.Manager
	EmailClient  *email.Client
}

func NewServer(config *config.Config, logger *logger.Logger) (*Server, error) {
	if config == nil {
		return nil, errors.New("configuration cannot be nil")
	}

	if logger == nil {
		return nil, errors.New("logger cannot be nil")
	}

	// Initialize database.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	database, err := database.OpenDB(ctx, config.DatabaseConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	logger.Info("connected to database", "dsn", config.DatabaseConfig.GetDSN())

	// Initialize token manager
	tokenManager, err := token.NewManager(
		config.AuthConfig.JwtSecretKey,
		config.AuthConfig.JwtIssuer,
		config.AuthConfig.JwtAudience,
		time.Duration(config.AuthConfig.JwtAccessTokenTTL)*time.Second,
	)
	if err != nil {
		return nil, err
	}

	// Initialize email client
	emailClient := email.NewClient(config, logger)

	// Initialize background job service
	jobService := job.NewJobService(
		logger,
		config.BackgroundJobConfig.BackgroundJobWorkers,
		config.BackgroundJobConfig.BackgroundJobQueueSize,
	)

	server := &Server{
		Config:       config,
		Logger:       logger,
		Database:     database,
		JobService:   jobService,
		TokenManager: tokenManager,
		EmailClient:  emailClient,
	}

	return server, nil
}

func (server *Server) SetupHTTPServer(handler http.Handler) {
	server.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", server.Config.ServerConfig.Port),
		Handler:      handler,
		ReadTimeout:  time.Duration(server.Config.ServerConfig.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(server.Config.ServerConfig.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(server.Config.ServerConfig.IdleTimeout) * time.Second,
	}
}

func (server *Server) Start() error {
	if server.httpServer == nil {
		return errors.New("HTTP server not initialized")
	}

	// Start background job workers.
	server.JobService.Start()

	server.Logger.Info(
		"Server has started",
		"addr", server.Config.ServerConfig.Port)

	err := server.httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (server *Server) Shutdown(ctx context.Context) error {
	var shutdownErrors []error

	// Stop HTTP server.
	if server.httpServer != nil {
		if err := server.httpServer.Shutdown(ctx); err != nil {
			shutdownErrors = append(shutdownErrors,
				fmt.Errorf("failed to shutdown HTTP server: %w", err))
		}
	}

	// Stop background workers.
	if server.JobService != nil {
		server.JobService.Stop()
	}

	// Close database.
	if server.Database != nil {
		if err := server.Database.Close(); err != nil {
			shutdownErrors = append(shutdownErrors,
				fmt.Errorf("failed to close database: %w", err))
		}
	}

	return nil
}

func (server *Server) Close() error {
	if server.Database == nil {
		return nil
	}

	if err := server.Database.Close(); err != nil {
		server.Logger.Error("failed to close database connection", "error", err)
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	return nil
}
