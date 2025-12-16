package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
	"user-age-api/config"
	"user-age-api/internal/db"
	"user-age-api/internal/errors"
	"user-age-api/internal/logger"
	"user-age-api/internal/models"
	"user-age-api/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

// MockUserRepository implements UserRepository for testing
type MockUserRepository struct {
	users   map[int64]db.User
	nextID  int64
	failGet bool
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:  make(map[int64]db.User),
		nextID: 1,
	}
}

func (m *MockUserRepository) CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
	user := db.User{
		ID:        m.nextID,
		Name:      arg.Name,
		Dob:       arg.Dob,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	m.users[m.nextID] = user
	m.nextID++
	return user, nil
}

func (m *MockUserRepository) GetUser(ctx context.Context, id int64) (db.User, error) {
	if m.failGet {
		return db.User{}, fmt.Errorf("mock error")
	}
	user, exists := m.users[id]
	if !exists {
		return db.User{}, pgx.ErrNoRows
	}
	return user, nil
}

func (m *MockUserRepository) GetAllUsers(ctx context.Context) ([]db.User, error) {
	users := make([]db.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *MockUserRepository) UpdateUser(ctx context.Context, arg db.UpdateUserParams) (db.User, error) {
	user, exists := m.users[arg.ID]
	if !exists {
		return db.User{}, pgx.ErrNoRows
	}
	user.Name = arg.Name
	user.Dob = arg.Dob
	user.UpdatedAt = time.Now()
	m.users[arg.ID] = user
	return user, nil
}

func (m *MockUserRepository) DeleteUser(ctx context.Context, id int64) error {
	_, exists := m.users[id]
	if !exists {
		return pgx.ErrNoRows
	}
	delete(m.users, id)
	return nil
}

func (m *MockUserRepository) UserExists(ctx context.Context, id int64) (bool, error) {
	_, exists := m.users[id]
	return exists, nil
}

// setupTestApp creates a Fiber app with test dependencies
func setupTestApp() (*fiber.App, *MockUserRepository) {
	// Create mock dependencies
	mockRepo := NewMockUserRepository()
	ageCalc := services.NewAgeCalculator()
	userService := services.NewUserService(mockRepo, ageCalc)
	validator := validator.New()
	loggerCfg := &config.LoggerConfig{
		Mode:  "development",
		Level: "debug",
	}
	logger, _ := logger.New(loggerCfg)

	// Create handler
	userHandler := NewUserHandler(userService, validator, logger)

	// Create Fiber app with error handler
	app := fiber.New(fiber.Config{
		ErrorHandler: errors.ErrorHandler(logger),
	})

	// Setup routes
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users", userHandler.ListUsers)
	app.Get("/users/:id", userHandler.GetUser)
	app.Put("/users/:id", userHandler.UpdateUser)
	app.Delete("/users/:id", userHandler.DeleteUser)

	return app, mockRepo
}

// Test CreateUser endpoint - Requirements 1.1, 1.5
func TestCreateUser(t *testing.T) {
	app, _ := setupTestApp()

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectError    bool
	}{
		{
			name: "Valid user creation",
			requestBody: models.CreateUserRequest{
				Name: "John Doe",
				DOB:  "1990-01-01",
			},
			expectedStatus: http.StatusCreated,
			expectError:    false,
		},
		{
			name: "Invalid request body",
			requestBody: map[string]interface{}{
				"name": "",
				"dob":  "invalid-date",
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name: "Missing required fields",
			requestBody: map[string]interface{}{
				"name": "John Doe",
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal request body
			body, _ := json.Marshal(tt.requestBody)

			// Create request
			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			// Perform request
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to perform request: %v", err)
			}

			// Check status code
			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			// Parse response
			var response map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&response)

			// Check for error presence
			if tt.expectError {
				if _, hasError := response["error"]; !hasError {
					t.Error("Expected error in response, but none found")
				}
			} else {
				// For successful creation, check response structure
				if id, ok := response["id"]; !ok || id == nil {
					t.Error("Expected ID in successful response")
				}
				if name, ok := response["name"]; !ok || name != "John Doe" {
					t.Error("Expected correct name in response")
				}
				if age, ok := response["age"]; !ok || age == nil {
					t.Error("Expected age in response")
				}
			}
		})
	}
}

// Test GetUser endpoint - Requirements 2.1, 2.5
func TestGetUser(t *testing.T) {
	app, mockRepo := setupTestApp()

	// Create a test user
	testUser := db.User{
		ID:        1,
		Name:      "Jane Doe",
		Dob:       time.Date(1985, 5, 15, 0, 0, 0, 0, time.UTC),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	mockRepo.users[1] = testUser

	tests := []struct {
		name           string
		userID         string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "Valid user retrieval",
			userID:         "1",
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:           "Non-existent user",
			userID:         "999",
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
		{
			name:           "Invalid user ID format",
			userID:         "invalid",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID, nil)

			// Perform request
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to perform request: %v", err)
			}

			// Check status code
			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			// Parse response
			var response map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&response)

			// Check for error presence
			if tt.expectError {
				if _, hasError := response["error"]; !hasError {
					t.Error("Expected error in response, but none found")
				}
			} else {
				// For successful retrieval, check response structure
				if id, ok := response["id"]; !ok || id != float64(1) {
					t.Error("Expected correct ID in response")
				}
				if name, ok := response["name"]; !ok || name != "Jane Doe" {
					t.Error("Expected correct name in response")
				}
				if age, ok := response["age"]; !ok || age == nil {
					t.Error("Expected age in response")
				}
			}
		})
	}
}

// Test UpdateUser endpoint - Requirements 3.1
func TestUpdateUser(t *testing.T) {
	app, mockRepo := setupTestApp()

	// Create a test user
	testUser := db.User{
		ID:        1,
		Name:      "Original Name",
		Dob:       time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	mockRepo.users[1] = testUser

	tests := []struct {
		name           string
		userID         string
		requestBody    interface{}
		expectedStatus int
		expectError    bool
	}{
		{
			name:   "Valid user update",
			userID: "1",
			requestBody: models.UpdateUserRequest{
				Name: "Updated Name",
				DOB:  "1990-01-01",
			},
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:   "Non-existent user update",
			userID: "999",
			requestBody: models.UpdateUserRequest{
				Name: "Updated Name",
				DOB:  "1990-01-01",
			},
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
		{
			name:   "Invalid request body",
			userID: "1",
			requestBody: map[string]interface{}{
				"name": "",
				"dob":  "invalid-date",
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal request body
			body, _ := json.Marshal(tt.requestBody)

			// Create request
			req := httptest.NewRequest(http.MethodPut, "/users/"+tt.userID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			// Perform request
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to perform request: %v", err)
			}

			// Check status code
			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			// Parse response
			var response map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&response)

			// Check for error presence
			if tt.expectError {
				if _, hasError := response["error"]; !hasError {
					t.Error("Expected error in response, but none found")
				}
			} else {
				// For successful update, check response structure
				if name, ok := response["name"]; !ok || name != "Updated Name" {
					t.Error("Expected updated name in response")
				}
			}
		})
	}
}

// Test DeleteUser endpoint - Requirements 4.4
func TestDeleteUser(t *testing.T) {
	app, mockRepo := setupTestApp()

	// Create a test user
	testUser := db.User{
		ID:        1,
		Name:      "To Be Deleted",
		Dob:       time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	mockRepo.users[1] = testUser

	tests := []struct {
		name           string
		userID         string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "Valid user deletion",
			userID:         "1",
			expectedStatus: http.StatusNoContent,
			expectError:    false,
		},
		{
			name:           "Non-existent user deletion",
			userID:         "999",
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
		{
			name:           "Invalid user ID format",
			userID:         "invalid",
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodDelete, "/users/"+tt.userID, nil)

			// Perform request
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to perform request: %v", err)
			}

			// Check status code
			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			// For successful deletion, verify user is actually deleted
			if !tt.expectError && tt.expectedStatus == http.StatusNoContent {
				id, _ := strconv.ParseInt(tt.userID, 10, 64)
				if _, exists := mockRepo.users[id]; exists {
					t.Error("User should have been deleted from repository")
				}
			}
		})
	}
}

// Test ListUsers endpoint - Requirements 5.5
func TestListUsers(t *testing.T) {
	app, mockRepo := setupTestApp()

	// Create test users
	user1 := db.User{
		ID:        1,
		Name:      "User One",
		Dob:       time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	user2 := db.User{
		ID:        2,
		Name:      "User Two",
		Dob:       time.Date(1985, 5, 15, 0, 0, 0, 0, time.UTC),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	mockRepo.users[1] = user1
	mockRepo.users[2] = user2

	tests := []struct {
		name           string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "List all users",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodGet, "/users", nil)

			// Perform request
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Failed to perform request: %v", err)
			}

			// Check status code
			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			// Parse response
			var users []map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&users)

			// Check user count
			if len(users) != tt.expectedCount {
				t.Errorf("Expected %d users, got %d", tt.expectedCount, len(users))
			}

			// Check that each user has required fields including calculated age
			for _, user := range users {
				if _, ok := user["id"]; !ok {
					t.Error("Expected ID in user response")
				}
				if _, ok := user["name"]; !ok {
					t.Error("Expected name in user response")
				}
				if _, ok := user["dob"]; !ok {
					t.Error("Expected DOB in user response")
				}
				if _, ok := user["age"]; !ok {
					t.Error("Expected calculated age in user response")
				}
			}
		})
	}
}

// Test empty user list - Requirements 5.5
func TestListUsersEmpty(t *testing.T) {
	app, _ := setupTestApp()

	// Create request
	req := httptest.NewRequest(http.MethodGet, "/users", nil)

	// Perform request
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Failed to perform request: %v", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	// Parse response
	var users []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&users)

	// Check that empty list is returned
	if len(users) != 0 {
		t.Errorf("Expected empty user list, got %d users", len(users))
	}
}