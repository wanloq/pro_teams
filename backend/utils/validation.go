package utils

import (
	"errors"
	"regexp"
)

// ValidateEmail checks if the provided email is valid.
func ValidateEmail(email string) error {
	const emailRegex = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	if matched, _ := regexp.MatchString(emailRegex, email); !matched {
		return errors.New("invalid email format")
	}
	return nil
}

// ValidatePassword checks if the provided password meets the required criteria.
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	return nil
}

// ValidateJobTitle checks if the job title is valid.
func ValidateJobTitle(title string) error {
	if len(title) == 0 {
		return errors.New("job title cannot be empty")
	}
	return nil
}

// ValidateJobDescription checks if the job description is valid.
func ValidateJobDescription(description string) error {
	if len(description) == 0 {
		return errors.New("job description cannot be empty")
	}
	return nil
}