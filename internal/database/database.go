package database

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"user-age-api/config"
	"user-age-api/internal/db"
	"user-age-api/internal/logger"
)

// Service wraps database operations
type Service struct {
	DB      *DB
	Queries *db.Queries
	logger  *zap.Logger
}

// NewService creates a new database service with connection pooling
func NewService(cfg *config.DatabaseConfig, zapLogger *zap.Logger) (*Service, error) {
	// Create logger wrapper
	loggerWrapper, err := logger.New(&config.LoggerConfig{
		Mode:  "development",
		Level: "info",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}
	
	// Create database connection
	database, err := New(cfg, loggerWrapper)
	if err != nil {
		return nil, fmt.Errorf("failed to create database connection: %w", err)
	}

	// Run migrations
	if err := RunMigrationsFromEmbedded(context.Background(), database, zapLogger); err != nil {
		database.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create SQLC queries instance
	queries := db.New(database.Pool)

	return &Service{
		DB:      database,
		Queries: queries,
		logger:  zapLogger,
	}, nil
}

// Close closes the database service
func (s *Service) Close() {
	if s.DB != nil {
		s.DB.Close()
	}
}

// Health checks the database health
func (s *Service) Health(ctx context.Context) error {
	return s.DB.Health(ctx)
}