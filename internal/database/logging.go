package database

import (
	"context"
	"time"
	"user-age-api/internal/logger"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// LoggingWrapper wraps database operations with logging
type LoggingWrapper struct {
	db     *DB
	logger *logger.Logger
}

// NewLoggingWrapper creates a new database logging wrapper
func NewLoggingWrapper(db *DB, log *logger.Logger) *LoggingWrapper {
	return &LoggingWrapper{
		db:     db,
		logger: log,
	}
}

// QueryRow executes a query that returns a single row with logging
func (lw *LoggingWrapper) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	start := time.Now()
	row := lw.db.Pool.QueryRow(ctx, sql, args...)
	duration := time.Since(start).Milliseconds()
	
	lw.logger.LogDatabaseOperation("QueryRow", extractTableFromSQL(sql), duration, 1)
	return row
}

// Query executes a query that returns multiple rows with logging
func (lw *LoggingWrapper) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	start := time.Now()
	rows, err := lw.db.Pool.Query(ctx, sql, args...)
	duration := time.Since(start).Milliseconds()
	
	if err != nil {
		lw.logger.LogDatabaseError("Query", extractTableFromSQL(sql), err)
		return nil, err
	}
	
	lw.logger.LogDatabaseOperation("Query", extractTableFromSQL(sql), duration, -1) // -1 indicates multiple rows
	return rows, nil
}

// Exec executes a query that doesn't return rows with logging
func (lw *LoggingWrapper) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	start := time.Now()
	tag, err := lw.db.Pool.Exec(ctx, sql, args...)
	duration := time.Since(start).Milliseconds()
	
	if err != nil {
		lw.logger.LogDatabaseError("Exec", extractTableFromSQL(sql), err)
		return tag, err
	}
	
	rowsAffected := tag.RowsAffected()
	lw.logger.LogDatabaseOperation("Exec", extractTableFromSQL(sql), duration, rowsAffected)
	return tag, nil
}

// Begin starts a transaction with logging
func (lw *LoggingWrapper) Begin(ctx context.Context) (pgx.Tx, error) {
	start := time.Now()
	tx, err := lw.db.Pool.Begin(ctx)
	duration := time.Since(start).Milliseconds()
	
	if err != nil {
		lw.logger.LogDatabaseError("Begin", "transaction", err)
		return nil, err
	}
	
	lw.logger.LogDatabaseOperation("Begin", "transaction", duration, 0)
	return tx, nil
}

// extractTableFromSQL attempts to extract table name from SQL query
// This is a simple implementation - in production you might want a more sophisticated parser
func extractTableFromSQL(sql string) string {
	// Simple extraction - look for common patterns
	// This is a basic implementation, could be enhanced with proper SQL parsing
	if len(sql) > 50 {
		return "query" // For complex queries, just return generic name
	}
	
	// Look for table patterns in common operations
	keywords := []string{"FROM ", "INTO ", "UPDATE ", "DELETE FROM "}
	for _, keyword := range keywords {
		if idx := findCaseInsensitive(sql, keyword); idx != -1 {
			remaining := sql[idx+len(keyword):]
			// Extract the next word (table name)
			for i, char := range remaining {
				if char == ' ' || char == '(' || char == '\n' || char == '\t' {
					if i > 0 {
						return remaining[:i]
					}
					break
				}
			}
		}
	}
	
	return "unknown"
}

// findCaseInsensitive finds a substring in a case-insensitive manner
func findCaseInsensitive(s, substr string) int {
	s = toLower(s)
	substr = toLower(substr)
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// toLower converts string to lowercase (simple implementation)
func toLower(s string) string {
	result := make([]byte, len(s))
	for i, b := range []byte(s) {
		if b >= 'A' && b <= 'Z' {
			result[i] = b + 32
		} else {
			result[i] = b
		}
	}
	return string(result)
}