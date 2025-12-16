package services

import (
	"context"
	"errors"
	"fmt"
	"user-age-api/internal/db"
	"user-age-api/internal/models"

	"github.com/jackc/pgx/v5"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	GetUser(ctx context.Context, id int64) (db.User, error)
	GetAllUsers(ctx context.Context) ([]db.User, error)
	UpdateUser(ctx context.Context, arg db.UpdateUserParams) (db.User, error)
	DeleteUser(ctx context.Context, id int64) error
	UserExists(ctx context.Context, id int64) (bool, error)
}

// UserService handles business logic for user operations
type UserService struct {
	repo      UserRepository
	ageCalc   *AgeCalculator
}

// NewUserService creates a new UserService instance
func NewUserService(repo UserRepository, ageCalc *AgeCalculator) *UserService {
	return &UserService{
		repo:    repo,
		ageCalc: ageCalc,
	}
}

// CreateUser creates a new user with the provided data
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	// Parse the date of birth
	dob, err := req.ParseDOB()
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid date format: %w", err)
	}

	// Create user in database
	dbUser, err := s.repo.CreateUser(ctx, db.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("failed to create user: %w", err)
	}

	// Convert to model and calculate age
	user := models.FromDBUser(dbUser)
	age := s.ageCalc.CalculateAge(user.DOB)

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB,
		Age:  age,
	}, nil
}

// GetUser retrieves a user by ID with calculated age
func (s *UserService) GetUser(ctx context.Context, id int64) (models.UserResponse, error) {
	dbUser, err := s.repo.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserResponse{}, fmt.Errorf("user not found")
		}
		return models.UserResponse{}, fmt.Errorf("failed to get user: %w", err)
	}

	// Convert to model and calculate age
	user := models.FromDBUser(dbUser)
	age := s.ageCalc.CalculateAge(user.DOB)

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB,
		Age:  age,
	}, nil
}

// GetAllUsers retrieves all users with calculated ages
func (s *UserService) GetAllUsers(ctx context.Context) ([]models.UserResponse, error) {
	dbUsers, err := s.repo.GetAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	users := make([]models.UserResponse, len(dbUsers))
	for i, dbUser := range dbUsers {
		user := models.FromDBUser(dbUser)
		age := s.ageCalc.CalculateAge(user.DOB)
		
		users[i] = models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			DOB:  user.DOB,
			Age:  age,
		}
	}

	return users, nil
}

// UpdateUser updates an existing user with new data
func (s *UserService) UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (models.UserResponse, error) {
	// Check if user exists first
	exists, err := s.repo.UserExists(ctx, id)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("failed to check user existence: %w", err)
	}
	if !exists {
		return models.UserResponse{}, fmt.Errorf("user not found")
	}

	// Parse the date of birth
	dob, err := req.ParseDOB()
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid date format: %w", err)
	}

	// Update user in database
	dbUser, err := s.repo.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("failed to update user: %w", err)
	}

	// Convert to model and calculate age
	user := models.FromDBUser(dbUser)
	age := s.ageCalc.CalculateAge(user.DOB)

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB,
		Age:  age,
	}, nil
}

// DeleteUser removes a user from the system
func (s *UserService) DeleteUser(ctx context.Context, id int64) error {
	// Check if user exists first
	exists, err := s.repo.UserExists(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check user existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("user not found")
	}

	// Delete user from database
	err = s.repo.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}