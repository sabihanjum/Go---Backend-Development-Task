package routes

import (
	"user-age-api/internal/handlers"
	"user-age-api/internal/logger"
	"user-age-api/internal/middleware"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// SetupRoutes configures all routes and middleware for the application
func SetupRoutes(app *fiber.App, userHandler *handlers.UserHandler, validator *validator.Validate, logger *logger.Logger) {
	// Global middleware
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(middleware.LoggingMiddleware(logger))
	app.Use(middleware.ValidationMiddleware(validator, logger))

	// Note: Error handler is set in the Fiber app configuration in main.go

	// API routes
	api := app.Group("/api/v1")

	// User routes
	users := api.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)

	// Health check endpoint
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"message": "User Age API is running",
		})
	})
}