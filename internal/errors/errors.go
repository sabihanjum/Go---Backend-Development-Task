package errors

import (
	"fmt"
	"net/http"
	"user-age-api/internal/logger"

	"github.com/gofiber/fiber/v2"
)

// AppError represents an application error with context
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
	Err     error  `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// NewAppError creates a new application error
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// NewValidationError creates a validation error
func NewValidationError(message string, details string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: message,
		Details: details,
	}
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: fmt.Sprintf("%s not found", resource),
	}
}

// NewInternalError creates an internal server error
func NewInternalError(message string, err error) *AppError {
	return &AppError{
		Code:    http.StatusInternalServerError,
		Message: message,
		Err:     err,
	}
}

// ErrorHandler creates a Fiber error handler that logs errors and returns appropriate responses
func ErrorHandler(log *logger.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		// Get logger with request context if available
		contextLogger := log
		if reqID := c.Locals("request_id"); reqID != nil {
			contextLogger = log.WithRequestID(reqID.(string))
		}

		// Handle different error types
		switch e := err.(type) {
		case *AppError:
			// Log application errors
			if e.Code >= 500 {
				contextLogger.WithError(e.Err).Error("Internal server error")
			} else {
				contextLogger.Warn("Client error")
			}

			return c.Status(e.Code).JSON(fiber.Map{
				"error": fiber.Map{
					"code":    e.Code,
					"message": e.Message,
					"details": e.Details,
				},
			})

		case *fiber.Error:
			// Handle Fiber errors
			contextLogger.Warn("Fiber error")

			return c.Status(e.Code).JSON(fiber.Map{
				"error": fiber.Map{
					"code":    e.Code,
					"message": e.Message,
				},
			})

		default:
			// Handle unknown errors
			contextLogger.WithError(err).Error("Unexpected error")

			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error": fiber.Map{
					"code":    http.StatusInternalServerError,
					"message": "Internal server error",
				},
			})
		}
	}
}