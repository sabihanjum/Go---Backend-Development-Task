package middleware

import (
	"user-age-api/internal/errors"
	"user-age-api/internal/logger"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// ValidationMiddleware creates a middleware that provides request validation
func ValidationMiddleware(validator *validator.Validate, log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Store validator in context for use in handlers
		c.Locals("validator", validator)
		
		// Continue to next handler
		return c.Next()
	}
}

// GetValidatorFromContext retrieves the validator from Fiber context
func GetValidatorFromContext(c *fiber.Ctx) *validator.Validate {
	if v, ok := c.Locals("validator").(*validator.Validate); ok {
		return v
	}
	// Return a new validator if not found (fallback)
	return validator.New()
}

// ValidateStruct validates a struct using the validator from context
func ValidateStruct(c *fiber.Ctx, s interface{}) error {
	validator := GetValidatorFromContext(c)
	if err := validator.Struct(s); err != nil {
		return errors.NewValidationError("Validation failed", err.Error())
	}
	return nil
}