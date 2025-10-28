package vo

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// Password represents a password value object
type Password struct {
	hashedValue string
}

// NewPassword creates a new password value object from plain text
func NewPassword(plainPassword string) (*Password, error) {
	if len(plainPassword) < 8 {
		return nil, errors.New("password must be at least 8 characters long")
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return &Password{hashedValue: string(hashedBytes)}, nil
}

// NewPasswordFromHash creates a password value object from existing hash
func NewPasswordFromHash(hashedPassword string) *Password {
	return &Password{hashedValue: hashedPassword}
}

// Hash returns the hashed password
func (p *Password) Hash() string {
	return p.hashedValue
}

// Verify checks if the plain password matches the hash
func (p *Password) Verify(plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(p.hashedValue), []byte(plainPassword))
	return err == nil
}
