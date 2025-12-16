package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"user-age-api/config"
	"user-age-api/internal/database"
	"user-age-api/internal/db"
	"user-age-api/internal/errors"
	"user-age-api/internal/handlers"
	"user-age-api/internal/logger"
	"user-age-api/internal/routes"
	"user-age-api/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	appLogger, err := logger.New(&cfg.Logger)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer appLogger.Sync()

	appLogger.Info("Starting User Age API...")

	// Initialize database connection
	database, err := database.New(&cfg.Database, appLogger)
	if err != nil {
		appLogger.WithError(err).Fatal("Failed to connect to database")
	}
	defer database.Close()

	// Run database migrations
	if err := database.RunMigrations(); err != nil {
		appLogger.WithError(err).Fatal("Failed to run database migrations")
	}

	// Initialize dependencies
	validator := validator.New()
	queries := db.New(database.Pool)
	ageCalculator := services.NewAgeCalculator()

	// Initialize services
	userService := services.NewUserService(queries, ageCalculator)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService, validator, appLogger)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler:          errors.ErrorHandler(appLogger),
		DisableStartupMessage: true,
	})

	// Setup routes
	routes.SetupRoutes(app, userHandler, validator, appLogger)

	// Start server in a goroutine
	serverAddr := cfg.GetServerAddress()
	go func() {
		appLogger.Info(fmt.Sprintf("Server starting on %s", serverAddr))
		if err := app.Listen(serverAddr); err != nil {
			appLogger.WithError(err).Fatal("Failed to start server")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		appLogger.WithError(err).Error("Server forced to shutdown")
	}

	appLogger.Info("Server exited")
}