package middleware

import (
	"time"
	"user-age-api/internal/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// LoggingMiddleware creates a middleware that logs HTTP requests and responses
func LoggingMiddleware(log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Generate request ID if not present
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
			c.Set("X-Request-ID", requestID)
		}

		// Store request ID in context for use in handlers
		c.Locals("request_id", requestID)
		c.Locals("logger", log.WithRequestID(requestID))

		// Record start time
		start := time.Now()

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start).Milliseconds()

		// Get response details
		statusCode := c.Response().StatusCode()
		method := c.Method()
		path := c.Path()
		userAgent := c.Get("User-Agent")
		clientIP := c.IP()

		// Log the request
		contextLogger := log.WithRequestID(requestID)
		contextLogger.LogHTTPRequest(method, path, userAgent, clientIP, statusCode, duration)

		// Log error if present
		if err != nil {
			contextLogger.WithError(err).Error("Request processing error")
		}

		return err
	}
}

// GetLoggerFromContext retrieves the logger with request context from Fiber context
func GetLoggerFromContext(c *fiber.Ctx) *logger.Logger {
	if log, ok := c.Locals("logger").(*logger.Logger); ok {
		return log
	}
	// Fallback to a basic logger if not found (shouldn't happen with proper middleware setup)
	return &logger.Logger{}
}

// GetRequestIDFromContext retrieves the request ID from Fiber context
func GetRequestIDFromContext(c *fiber.Ctx) string {
	if requestID, ok := c.Locals("request_id").(string); ok {
		return requestID
	}
	return ""
}