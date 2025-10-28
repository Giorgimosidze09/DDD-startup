package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTGenerator implements TokenGenerator for issuing JWT tokens
type JWTGenerator struct {
	secret    []byte
	expiresIn time.Duration
}

func NewJWTGenerator(secret string, expiresIn time.Duration) *JWTGenerator {
	return &JWTGenerator{secret: []byte(secret), expiresIn: expiresIn}
}

func (j *JWTGenerator) GenerateToken(userID, email, role string) (string, error) {
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"role":  role,
		"exp":   time.Now().Add(j.expiresIn).Unix(),
		"iat":   time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}
