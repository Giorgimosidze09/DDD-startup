package vo

import (
	"errors"
	"regexp"
)

// Email represents an email value object
type Email struct {
	value string
}

// NewEmail creates a new email value object
func NewEmail(email string) (*Email, error) {
	if !isValidEmail(email) {
		return nil, errors.New("invalid email format")
	}
	return &Email{value: email}, nil
}

// Value returns the email value
func (e *Email) Value() string {
	return e.value
}

// String returns the email as string
func (e *Email) String() string {
	return e.value
}

// isValidEmail validates email format
func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}
