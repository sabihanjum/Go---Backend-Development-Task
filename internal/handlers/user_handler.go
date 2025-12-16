package handlers

import (
	"strconv"
	"user-age-api/internal/errors"
	"user-age-api/internal/logger"
	"user-age-api/internal/models"
	"user-age-api/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	userService *services.UserService
	validator   *validator.Validate
	logger      *logger.Logger
}

// NewUserHandler creates a new UserHandler instance
func NewUserHandler(userService *services.UserService, validator *validator.Validate, logger *logger.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator,
		logger:      logger,
	}
}

// CreateUser handles POST /users - creates a new user
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		h.logger.WithError(err).Warn("Failed to parse request body")
		return errors.NewValidationError("Invalid request body", err.Error())
	}

	// Validate request
	if err := h.validator.Struct(&req); err != nil {
		h.logger.WithError(err).Warn("Request validation failed")
		return errors.NewValidationError("Validation failed", err.Error())
	}

	// Create user
	user, err := h.userService.CreateUser(c.Context(), req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create user")
		return errors.NewInternalError("Failed to create user", err)
	}

	h.logger.Info("User created successfully")
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id - retrieves a user by ID
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	// Parse user ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.WithError(err).Warn("Invalid user ID format")
		return errors.NewValidationError("Invalid user ID", "ID must be a valid integer")
	}

	// Get user
	user, err := h.userService.GetUser(c.Context(), id)
	if err != nil {
		if err.Error() == "user not found" {
			h.logger.Warn("User not found")
			return errors.NewNotFoundError("User")
		}
		h.logger.WithError(err).Error("Failed to get user")
		return errors.NewInternalError("Failed to get user", err)
	}

	h.logger.Info("User retrieved successfully")
	return c.Status(fiber.StatusOK).JSON(user)
}

// UpdateUser handles PUT /users/:id - updates an existing user
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	// Parse user ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.WithError(err).Warn("Invalid user ID format")
		return errors.NewValidationError("Invalid user ID", "ID must be a valid integer")
	}

	var req models.UpdateUserRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		h.logger.WithError(err).Warn("Failed to parse request body")
		return errors.NewValidationError("Invalid request body", err.Error())
	}

	// Validate request
	if err := h.validator.Struct(&req); err != nil {
		h.logger.WithError(err).Warn("Request validation failed")
		return errors.NewValidationError("Validation failed", err.Error())
	}

	// Update user
	user, err := h.userService.UpdateUser(c.Context(), id, req)
	if err != nil {
		if err.Error() == "user not found" {
			h.logger.Warn("User not found for update")
			return errors.NewNotFoundError("User")
		}
		h.logger.WithError(err).Error("Failed to update user")
		return errors.NewInternalError("Failed to update user", err)
	}

	h.logger.Info("User updated successfully")
	return c.Status(fiber.StatusOK).JSON(user)
}

// DeleteUser handles DELETE /users/:id - deletes a user
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	// Parse user ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.WithError(err).Warn("Invalid user ID format")
		return errors.NewValidationError("Invalid user ID", "ID must be a valid integer")
	}

	// Delete user
	err = h.userService.DeleteUser(c.Context(), id)
	if err != nil {
		if err.Error() == "user not found" {
			h.logger.Warn("User not found for deletion")
			return errors.NewNotFoundError("User")
		}
		h.logger.WithError(err).Error("Failed to delete user")
		return errors.NewInternalError("Failed to delete user", err)
	}

	h.logger.Info("User deleted successfully")
	return c.SendStatus(fiber.StatusNoContent)
}

// ListUsers handles GET /users - retrieves all users
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	// Get all users
	users, err := h.userService.GetAllUsers(c.Context())
	if err != nil {
		h.logger.WithError(err).Error("Failed to get users")
		return errors.NewInternalError("Failed to get users", err)
	}

	h.logger.Info("Users retrieved successfully")
	return c.Status(fiber.StatusOK).JSON(users)
}