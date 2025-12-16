package database

import (
	"context"

	"go.uber.org/zap"
)

// RunMigrationsFromEmbedded runs migrations from embedded filesystem
// Note: Embed functionality temporarily disabled due to Windows path issues
func RunMigrationsFromEmbedded(ctx context.Context, db *DB, logger *zap.Logger) error {
	// TODO: Implement embedded migrations when needed
	logger.Info("Migration runner called - embedded migrations not implemented yet")
	return nil
}