package services

import (
	"time"
)

// AgeCalculator provides utilities for calculating age from date of birth
type AgeCalculator struct{}

// NewAgeCalculator creates a new AgeCalculator instance
func NewAgeCalculator() *AgeCalculator {
	return &AgeCalculator{}
}

// CalculateAge calculates the age in years from a date of birth to the current time
// It handles leap years and timezone considerations properly
func (ac *AgeCalculator) CalculateAge(dob time.Time) int {
	return ac.CalculateAgeAt(dob, time.Now())
}

// CalculateAgeAt calculates the age in years from a date of birth to a specific reference time
// This method allows for testing with specific dates and handles edge cases properly
func (ac *AgeCalculator) CalculateAgeAt(dob time.Time, referenceTime time.Time) int {
	// Normalize both times to UTC to avoid timezone issues
	dobUTC := dob.UTC()
	refUTC := referenceTime.UTC()
	
	// If the date of birth is in the future, return 0
	if dobUTC.After(refUTC) {
		return 0
	}
	
	// Calculate the initial age based on year difference
	age := refUTC.Year() - dobUTC.Year()
	
	// Adjust for cases where the birthday hasn't occurred yet this year
	// We need to check if the current month/day is before the birth month/day
	if refUTC.Month() < dobUTC.Month() || 
		(refUTC.Month() == dobUTC.Month() && refUTC.Day() < dobUTC.Day()) {
		age--
	}
	
	// Ensure age is never negative
	if age < 0 {
		return 0
	}
	
	return age
}