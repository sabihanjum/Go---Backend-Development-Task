package models

import (
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: user-age-api, Property 1: Valid user data acceptance**
// **Validates: Requirements 6.1**
func TestProperty_ValidUserDataAcceptance(t *testing.T) {
	properties := gopter.NewProperties(nil)
	validate := validator.New()

	properties.Property("Valid user data should pass validation", prop.ForAll(
		func(name string, dob time.Time) bool {
			// Create a user with valid data
			user := User{
				ID:        1,
				Name:      name,
				DOB:       dob,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// Validate the user
			err := validate.Struct(user)

			// If name is within valid range (1-100 chars) and not empty, validation should pass
			nameValid := len(name) >= 1 && len(name) <= 100
			dobValid := !dob.IsZero()

			if nameValid && dobValid {
				return err == nil
			} else {
				return err != nil
			}
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 100
		}),
		gen.Time(),
	))

	properties.Property("Empty name should fail validation", prop.ForAll(
		func() bool {
			// Create a user with empty name
			user := User{
				ID:        1,
				Name:      "",
				DOB:       time.Now(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// Validate the user
			err := validate.Struct(user)

			// Empty name should cause validation to fail
			return err != nil
		},
	))

	properties.Property("Too long name should fail validation", prop.ForAll(
		func(extraLength int) bool {
			// Generate a string longer than 100 characters
			name := strings.Repeat("a", 101+extraLength)

			// Create a user with too long name
			user := User{
				ID:        1,
				Name:      name,
				DOB:       time.Now(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// Validate the user
			err := validate.Struct(user)

			// Too long name should cause validation to fail
			return err != nil
		},
		gen.IntRange(0, 50), // Add 0-50 extra characters beyond 101
	))

	properties.TestingRun(t)
}

func TestProperty_CreateUserRequestValidation(t *testing.T) {
	properties := gopter.NewProperties(nil)
	validate := validator.New()

	properties.Property("Valid CreateUserRequest should pass validation", prop.ForAll(
		func(name string, dobStr string) bool {
			// Create a request with valid data
			req := CreateUserRequest{
				Name: name,
				DOB:  dobStr,
			}

			// Validate the request
			err := validate.Struct(req)

			// Check if inputs are valid
			nameValid := len(name) >= 1 && len(name) <= 100
			_, dobErr := time.Parse("2006-01-02", dobStr)
			dobValid := dobErr == nil

			if nameValid && dobValid {
				return err == nil
			} else {
				return err != nil
			}
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 100
		}),
		gen.Time().Map(func(t time.Time) string {
			return t.Format("2006-01-02")
		}),
	))

	properties.TestingRun(t)
}

func TestProperty_UpdateUserRequestValidation(t *testing.T) {
	properties := gopter.NewProperties(nil)
	validate := validator.New()

	properties.Property("Valid UpdateUserRequest should pass validation", prop.ForAll(
		func(name string, dobStr string) bool {
			// Create a request with valid data
			req := UpdateUserRequest{
				Name: name,
				DOB:  dobStr,
			}

			// Validate the request
			err := validate.Struct(req)

			// Check if inputs are valid
			nameValid := len(name) >= 1 && len(name) <= 100
			_, dobErr := time.Parse("2006-01-02", dobStr)
			dobValid := dobErr == nil

			if nameValid && dobValid {
				return err == nil
			} else {
				return err != nil
			}
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 100
		}),
		gen.Time().Map(func(t time.Time) string {
			return t.Format("2006-01-02")
		}),
	))

	properties.TestingRun(t)
}