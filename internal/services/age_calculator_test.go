package services

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: user-age-api, Property 2: Age calculation consistency**
// **Validates: Requirements 2.3**
func TestProperty_AgeCalculationConsistency(t *testing.T) {
	properties := gopter.NewProperties(nil)
	calculator := NewAgeCalculator()

	properties.Property("Age calculation should be consistent and logical", prop.ForAll(
		func(dob time.Time, referenceTime time.Time) bool {
			// Constrain to reasonable date ranges to avoid overflow
			if dob.Year() < 1900 || dob.Year() > 2100 || referenceTime.Year() < 1900 || referenceTime.Year() > 2100 {
				return true // Skip unreasonable dates
			}

			// Ensure reference time is after DOB for meaningful age calculation
			if referenceTime.Before(dob) {
				// If reference time is before DOB, age should be 0
				age := calculator.CalculateAgeAt(dob, referenceTime)
				return age == 0
			}

			age := calculator.CalculateAgeAt(dob, referenceTime)

			// Age should never be negative
			if age < 0 {
				return false
			}

			// Age should be reasonable (not more than 200 years for this test)
			if age > 200 {
				return false
			}

			// Calculate expected age manually for verification
			expectedAge := referenceTime.Year() - dob.Year()
			if referenceTime.Month() < dob.Month() ||
				(referenceTime.Month() == dob.Month() && referenceTime.Day() < dob.Day()) {
				expectedAge--
			}

			// Ensure expected age is not negative
			if expectedAge < 0 {
				expectedAge = 0
			}

			return age == expectedAge
		},
		gen.Time(),
		gen.Time(),
	))

	properties.Property("Age should increase by 1 on birthday", prop.ForAll(
		func(dob time.Time) bool {
			// Constrain to reasonable date ranges
			if dob.Year() < 1950 || dob.Year() > 2000 {
				return true // Skip unreasonable dates
			}

			// Skip if DOB is too close to year boundaries to avoid edge cases
			if dob.Month() == time.January && dob.Day() == 1 {
				return true
			}

			// Skip February 29th to avoid leap year complications
			if dob.Month() == time.February && dob.Day() == 29 {
				return true
			}

			// Calculate age one day before birthday (20 years later)
			beforeBirthday := time.Date(dob.Year()+20, dob.Month(), dob.Day()-1, 12, 0, 0, 0, time.UTC)
			ageBefore := calculator.CalculateAgeAt(dob, beforeBirthday)

			// Calculate age on birthday
			onBirthday := time.Date(dob.Year()+20, dob.Month(), dob.Day(), 12, 0, 0, 0, time.UTC)
			ageOn := calculator.CalculateAgeAt(dob, onBirthday)

			// Age should increase by exactly 1 on birthday
			return ageOn == ageBefore+1
		},
		gen.Time(),
	))

	properties.Property("Same DOB should give same age at same reference time", prop.ForAll(
		func(dob time.Time, referenceTime time.Time) bool {
			age1 := calculator.CalculateAgeAt(dob, referenceTime)
			age2 := calculator.CalculateAgeAt(dob, referenceTime)
			return age1 == age2
		},
		gen.Time(),
		gen.Time(),
	))

	properties.TestingRun(t)
}

// Unit tests for edge cases in age calculation
func TestAgeCalculator_EdgeCases(t *testing.T) {
	calculator := NewAgeCalculator()

	tests := []struct {
		name          string
		dob           time.Time
		referenceTime time.Time
		expectedAge   int
		description   string
	}{
		{
			name:          "Future DOB returns 0",
			dob:           time.Date(2030, 5, 15, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2025, 5, 15, 0, 0, 0, 0, time.UTC),
			expectedAge:   0,
			description:   "When DOB is in the future, age should be 0",
		},
		{
			name:          "Same date returns 0",
			dob:           time.Date(2000, 5, 15, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2000, 5, 15, 0, 0, 0, 0, time.UTC),
			expectedAge:   0,
			description:   "When DOB and reference time are the same, age should be 0",
		},
		{
			name:          "Leap year birthday - Feb 29",
			dob:           time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2021, 3, 1, 0, 0, 0, 0, time.UTC),
			expectedAge:   21,
			description:   "Leap year birthday should be handled correctly",
		},
		{
			name:          "Leap year birthday before Feb 29 in non-leap year",
			dob:           time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2021, 2, 28, 0, 0, 0, 0, time.UTC),
			expectedAge:   20,
			description:   "Before leap day in non-leap year should not increment age",
		},
		{
			name:          "Birthday today",
			dob:           time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2020, 5, 15, 0, 0, 0, 0, time.UTC),
			expectedAge:   30,
			description:   "On exact birthday, age should be incremented",
		},
		{
			name:          "Day before birthday",
			dob:           time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2020, 5, 14, 0, 0, 0, 0, time.UTC),
			expectedAge:   29,
			description:   "Day before birthday, age should not be incremented yet",
		},
		{
			name:          "Day after birthday",
			dob:           time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2020, 5, 16, 0, 0, 0, 0, time.UTC),
			expectedAge:   30,
			description:   "Day after birthday, age should be incremented",
		},
		{
			name:          "Different timezones - same UTC time",
			dob:           time.Date(1990, 5, 15, 12, 0, 0, 0, time.FixedZone("EST", -5*3600)),
			referenceTime: time.Date(2020, 5, 15, 17, 0, 0, 0, time.UTC),
			expectedAge:   30,
			description:   "Different timezones should be normalized to UTC",
		},
		{
			name:          "End of year birthday",
			dob:           time.Date(1990, 12, 31, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC),
			expectedAge:   30,
			description:   "End of year birthday should be handled correctly",
		},
		{
			name:          "Beginning of year birthday",
			dob:           time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			referenceTime: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedAge:   30,
			description:   "Beginning of year birthday should be handled correctly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := calculator.CalculateAgeAt(tt.dob, tt.referenceTime)
			if age != tt.expectedAge {
				t.Errorf("CalculateAgeAt() = %d, expected %d. %s", age, tt.expectedAge, tt.description)
			}
		})
	}
}

// Test the CalculateAge method (using current time)
func TestAgeCalculator_CalculateAge(t *testing.T) {
	calculator := NewAgeCalculator()

	// Test with a known past date
	pastDOB := time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC)
	age := calculator.CalculateAge(pastDOB)

	// Age should be reasonable (between 0 and 150)
	if age < 0 || age > 150 {
		t.Errorf("CalculateAge() returned unreasonable age: %d", age)
	}

	// Test with future date
	futureDOB := time.Now().Add(24 * time.Hour)
	futureAge := calculator.CalculateAge(futureDOB)
	if futureAge != 0 {
		t.Errorf("CalculateAge() with future DOB should return 0, got %d", futureAge)
	}
}

// Benchmark the age calculation
func BenchmarkAgeCalculator_CalculateAge(b *testing.B) {
	calculator := NewAgeCalculator()
	dob := time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculator.CalculateAge(dob)
	}
}