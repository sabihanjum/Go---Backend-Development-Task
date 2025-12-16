package models

import (
	"time"
	"user-age-api/internal/db"
)

// User represents a user with validation tags for API requests
type User struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name" validate:"required,min=1,max=100"`
	DOB       time.Time `json:"dob" db:"dob" validate:"required"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// FromDBUser converts a database User to a models User
func FromDBUser(dbUser db.User) User {
	return User{
		ID:        dbUser.ID,
		Name:      dbUser.Name,
		DOB:       dbUser.Dob,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
	}
}

// ToDBUser converts a models User to database User format
func (u User) ToDBUser() db.User {
	return db.User{
		ID:        u.ID,
		Name:      u.Name,
		Dob:       u.DOB,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}