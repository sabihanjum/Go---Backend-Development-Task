package services

import (
	"context"
	"testing"
	"time"
	"user-age-api/internal/db"
	"user-age-api/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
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
		return db.User{}, &MockError{msg: "mock error"}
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

// Mock error types
type MockError struct {
	msg string
}

func (e *MockError) Error() string {
	return e.msg
}

type MockNotFoundError struct{}

func (e *MockNotFoundError) Error() string {
	return "not found"
}

// **Feature: user-age-api, Property 4: Service operation invariants**
// **Validates: Requirements 2.1, 5.1**
func TestProperty_ServiceOperationInvariants(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("Age calculation consistency across service operations", prop.ForAll(
		func(name string, dob time.Time) bool {
			// Ensure dob is in the past for valid age calculation
			if dob.After(time.Now()) {
				return true // Skip invalid cases
			}

			// Set up service with mock repository and age calculator
			mockRepo := NewMockUserRepository()
			ageCalc := NewAgeCalculator()
			service := NewUserService(mockRepo, ageCalc)

			ctx := context.Background()

			// Create a user
			createReq := models.CreateUserRequest{
				Name: name,
				DOB:  dob.Format("2006-01-02"),
			}

			createdUser, err := service.CreateUser(ctx, createReq)
			if err != nil {
				return false // Creation should succeed with valid data
			}

			// Test GetUser - should return same age calculation
			retrievedUser, err := service.GetUser(ctx, createdUser.ID)
			if err != nil {
				return false // Retrieval should succeed
			}

			// Age should be consistent between creation and retrieval
			// (allowing for small time differences in test execution)
			ageDiff := retrievedUser.Age - createdUser.Age
			if ageDiff < -1 || ageDiff > 1 {
				return false
			}

			// Test GetAllUsers - should return same user with consistent age
			allUsers, err := service.GetAllUsers(ctx)
			if err != nil {
				return false // GetAllUsers should succeed
			}

			if len(allUsers) != 1 {
				return false // Should have exactly one user
			}

			// Age should be consistent across all operations
			allUsersAge := allUsers[0].Age
			ageDiffAll := allUsersAge - createdUser.Age
			if ageDiffAll < -1 || ageDiffAll > 1 {
				return false
			}

			// Verify that the age calculation is reasonable
			// (should be non-negative and not exceed reasonable human lifespan)
			if retrievedUser.Age < 0 || retrievedUser.Age > 150 {
				return false
			}

			// Verify that all operations return the same user data
			if retrievedUser.ID != createdUser.ID || retrievedUser.Name != createdUser.Name {
				return false
			}

			if allUsers[0].ID != createdUser.ID || allUsers[0].Name != createdUser.Name {
				return false
			}

			// Verify DOB is preserved correctly (truncated to day precision)
			if !retrievedUser.DOB.Truncate(24*time.Hour).Equal(dob.Truncate(24*time.Hour)) {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 100
		}),
		gen.Time(),
	))

	properties.Property("Dynamic age calculation for individual and bulk retrieval", prop.ForAll(
		func(name string, dob time.Time) bool {
			// Ensure dob is in the past for valid age calculation
			if dob.After(time.Now()) {
				return true // Skip invalid cases
			}

			// Set up service with mock repository and age calculator
			mockRepo := NewMockUserRepository()
			ageCalc := NewAgeCalculator()
			service := NewUserService(mockRepo, ageCalc)

			ctx := context.Background()

			// Create a user
			createReq := models.CreateUserRequest{
				Name: name,
				DOB:  dob.Format("2006-01-02"),
			}

			createdUser, err := service.CreateUser(ctx, createReq)
			if err != nil {
				return false // Creation should succeed with valid data
			}

			// Calculate expected age manually
			expectedAge := ageCalc.CalculateAge(dob)

			// Test Requirement 2.1: GetUser should return dynamically calculated age
			retrievedUser, err := service.GetUser(ctx, createdUser.ID)
			if err != nil {
				return false // Retrieval should succeed
			}

			// Age should match expected calculation (allowing for time passage during test)
			ageDiff := retrievedUser.Age - expectedAge
			if ageDiff < -1 || ageDiff > 1 {
				return false
			}

			// Test Requirement 5.1: GetAllUsers should return all users with dynamically calculated ages
			allUsers, err := service.GetAllUsers(ctx)
			if err != nil {
				return false // GetAllUsers should succeed
			}

			if len(allUsers) != 1 {
				return false // Should have exactly one user
			}

			// Age in bulk retrieval should also match expected calculation
			bulkAgeDiff := allUsers[0].Age - expectedAge
			if bulkAgeDiff < -1 || bulkAgeDiff > 1 {
				return false
			}

			// Both individual and bulk retrieval should return consistent ages
			individualVsBulkDiff := retrievedUser.Age - allUsers[0].Age
			if individualVsBulkDiff < -1 || individualVsBulkDiff > 1 {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 100
		}),
		gen.Time(),
	))

	properties.Property("Service operations maintain data integrity", prop.ForAll(
		func(name string, dob time.Time) bool {
			// Ensure valid input
			if len(name) == 0 || len(name) > 100 || dob.After(time.Now()) {
				return true // Skip invalid cases
			}

			// Set up service
			mockRepo := NewMockUserRepository()
			ageCalc := NewAgeCalculator()
			service := NewUserService(mockRepo, ageCalc)

			ctx := context.Background()

			// Create a user
			createReq := models.CreateUserRequest{
				Name: name,
				DOB:  dob.Format("2006-01-02"),
			}

			createdUser, err := service.CreateUser(ctx, createReq)
			if err != nil {
				return false // Creation should succeed with valid data
			}

			// Verify created user has correct data
			if createdUser.Name != name {
				return false
			}

			if !createdUser.DOB.Equal(dob.Truncate(24 * time.Hour)) {
				return false // DOB should match (truncated to day precision)
			}

			// Update the user
			updateReq := models.UpdateUserRequest{
				Name: name + "_updated",
				DOB:  dob.Format("2006-01-02"),
			}

			updatedUser, err := service.UpdateUser(ctx, createdUser.ID, updateReq)
			if err != nil {
				return false // Update should succeed
			}

			// Verify updated user has correct data
			if updatedUser.Name != name+"_updated" {
				return false
			}

			if updatedUser.ID != createdUser.ID {
				return false // ID should remain the same
			}

			// Delete the user
			err = service.DeleteUser(ctx, createdUser.ID)
			if err != nil {
				return false // Delete should succeed
			}

			// Verify user is deleted
			_, err = service.GetUser(ctx, createdUser.ID)
			if err == nil {
				return false // Should return error for deleted user
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 100
		}),
		gen.Time(),
	))

	properties.TestingRun(t)
}