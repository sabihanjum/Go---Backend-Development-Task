package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"user-age-api/config"
	"user-age-api/internal/logger"
)

// DB wraps the database connection pool
type DB struct {
	Pool   *pgxpool.Pool
	logger *logger.Logger
}

// New creates a new database connection with connection pooling
func New(cfg *config.DatabaseConfig, log *logger.Logger) (*DB, error) {
	// Build connection string
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	// Configure connection pool
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Set connection pool settings
	poolConfig.MaxConns = 25                // Maximum number of connections in the pool
	poolConfig.MinConns = 5                 // Minimum number of connections in the pool
	poolConfig.MaxConnLifetime = time.Hour  // Maximum lifetime of a connection
	poolConfig.MaxConnIdleTime = time.Minute * 30 // Maximum idle time for a connection
	poolConfig.HealthCheckPeriod = time.Minute * 5 // Health check interval

	// Create connection pool
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info("Database connection established successfully",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("database", cfg.DBName),
	)

	return &DB{
		Pool:   pool,
		logger: log,
	}, nil
}

// Close closes the database connection pool
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
		db.logger.Info("Database connection pool closed")
	}
}

// Health checks the database connection health
func (db *DB) Health(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

// Stats returns connection pool statistics
func (db *DB) Stats() *pgxpool.Stat {
	return db.Pool.Stat()
}

// RunMigrations runs database migrations
func (db *DB) RunMigrations() error {
	// Run migrations from embedded filesystem
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	// For now, we'll use a simple approach since we don't have embedded FS
	// This would typically use embed.FS in a real application
	return db.runSimpleMigrations(ctx)
}

// runSimpleMigrations runs a simple migration check
func (db *DB) runSimpleMigrations(ctx context.Context) error {
	// Create migrations table if it doesn't exist
	createMigrationsTable := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);
	`
	
	if _, err := db.Pool.Exec(ctx, createMigrationsTable); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Check if users table exists, if not create it
	checkUsersTable := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'users'
		);
	`
	
	var exists bool
	if err := db.Pool.QueryRow(ctx, checkUsersTable).Scan(&exists); err != nil {
		return fmt.Errorf("failed to check users table existence: %w", err)
	}

	if !exists {
		// Create users table
		createUsersTable := `
			CREATE TABLE users (
				id SERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				dob DATE NOT NULL,
				created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
			);
		`
		
		if _, err := db.Pool.Exec(ctx, createUsersTable); err != nil {
			return fmt.Errorf("failed to create users table: %w", err)
		}

		// Record migration
		recordMigration := `
			INSERT INTO schema_migrations (version, name) 
			VALUES (1, 'create_users_table')
			ON CONFLICT (version) DO NOTHING;
		`
		
		if _, err := db.Pool.Exec(ctx, recordMigration); err != nil {
			return fmt.Errorf("failed to record migration: %w", err)
		}

		db.logger.Info("Users table created successfully")
	}

	return nil
}