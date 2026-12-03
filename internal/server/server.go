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
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type Server struct {
	Config     *config.Config
	Logger     *logger.Logger
	Database   *sql.DB
	httpServer *http.Server
}

func NewServer(cfg *config.Config, log *logger.Logger) (*Server, error) {
	if cfg == nil {
		return nil, errors.New("configuration cannot be nil")
	}

	if log == nil {
		return nil, errors.New("logger cannot be nil")
	}

	// Initialize database.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := database.OpenDB(ctx, cfg.DatabaseConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	log.Info("connected to database", "dsn", cfg.DatabaseConfig.GetDSN())

	server := &Server{
		Config:   cfg,
		Logger:   log,
		Database: db,
	}

	return server, nil
}

func (s *Server) SetupHTTPServer(handler http.Handler) {
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.Config.ServerConfig.Port),
		Handler:      handler,
		ReadTimeout:  time.Duration(s.Config.ServerConfig.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.Config.ServerConfig.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(s.Config.ServerConfig.IdleTimeout) * time.Second,
	}
}

func (s *Server) Start() error {
	if s.httpServer == nil {
		return errors.New("HTTP server not initialized")
	}

	s.Logger.Info("Server has started", "addr", s.Config.ServerConfig.Port)

	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.Logger.Error("failed to shutdown HTTP server", "error", err)
		return fmt.Errorf("failed to shutdown HTTP server: %w", err)
	}

	if err := s.Database.Close(); err != nil {
		s.Logger.Error("failed to close database connection", "error", err)
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	return nil
}

func (s *Server) Close() error {
	if s.Database == nil {
		return nil
	}

	if err := s.Database.Close(); err != nil {
		s.Logger.Error("failed to close database connection", "error", err)
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	return nil
}
