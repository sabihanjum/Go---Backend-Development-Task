package models

import (
	"time"
)

// CreateUserRequest represents the request payload for creating a new user
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest represents the request payload for updating an existing user
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// ParseDOB parses the DOB string into a time.Time
func (r CreateUserRequest) ParseDOB() (time.Time, error) {
	return time.Parse("2006-01-02", r.DOB)
}

// ParseDOB parses the DOB string into a time.Time
func (r UpdateUserRequest) ParseDOB() (time.Time, error) {
	return time.Parse("2006-01-02", r.DOB)
}