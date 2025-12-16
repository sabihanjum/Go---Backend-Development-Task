package logger

import (
	"user-age-api/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps zap.Logger to provide application-specific logging functionality
type Logger struct {
	*zap.Logger
}

// New creates a new logger instance based on the provided configuration
func New(cfg *config.LoggerConfig) (*Logger, error) {
	var zapConfig zap.Config

	// Configure logger based on mode (development vs production)
	switch cfg.Mode {
	case "production":
		zapConfig = zap.NewProductionConfig()
		// Production settings: JSON format, structured logging
		zapConfig.Encoding = "json"
		zapConfig.DisableStacktrace = false
		zapConfig.DisableCaller = false
	default: // development
		zapConfig = zap.NewDevelopmentConfig()
		// Development settings: Console format, colored output
		zapConfig.Encoding = "console"
		zapConfig.DisableStacktrace = false
		zapConfig.DisableCaller = false
		zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// Set log level based on configuration
	switch cfg.Level {
	case "debug":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// Build the logger
	zapLogger, err := zapConfig.Build()
	if err != nil {
		return nil, err
	}

	return &Logger{Logger: zapLogger}, nil
}

// WithRequestID adds a request ID field to the logger context
func (l *Logger) WithRequestID(requestID string) *Logger {
	return &Logger{Logger: l.Logger.With(zap.String("request_id", requestID))}
}

// WithUserID adds a user ID field to the logger context
func (l *Logger) WithUserID(userID int64) *Logger {
	return &Logger{Logger: l.Logger.With(zap.Int64("user_id", userID))}
}

// WithError adds an error field to the logger context
func (l *Logger) WithError(err error) *Logger {
	return &Logger{Logger: l.Logger.With(zap.Error(err))}
}

// LogHTTPRequest logs HTTP request details
func (l *Logger) LogHTTPRequest(method, path, userAgent, clientIP string, statusCode int, duration int64) {
	l.Logger.Info("HTTP request",
		zap.String("method", method),
		zap.String("path", path),
		zap.String("user_agent", userAgent),
		zap.String("client_ip", clientIP),
		zap.Int("status_code", statusCode),
		zap.Int64("duration_ms", duration),
	)
}

// LogDatabaseOperation logs database operation details
func (l *Logger) LogDatabaseOperation(operation, table string, duration int64, rowsAffected int64) {
	l.Logger.Info("Database operation",
		zap.String("operation", operation),
		zap.String("table", table),
		zap.Int64("duration_ms", duration),
		zap.Int64("rows_affected", rowsAffected),
	)
}

// LogDatabaseError logs database operation errors
func (l *Logger) LogDatabaseError(operation, table string, err error) {
	l.Logger.Error("Database operation failed",
		zap.String("operation", operation),
		zap.String("table", table),
		zap.Error(err),
	)
}

// LogValidationError logs input validation errors
func (l *Logger) LogValidationError(field, value, reason string) {
	l.Logger.Warn("Validation error",
		zap.String("field", field),
		zap.String("value", value),
		zap.String("reason", reason),
	)
}

// Sync flushes any buffered log entries
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}