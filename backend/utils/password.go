package utils

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const maxBcryptBytes = 72

var ErrPasswordTooLong = errors.New("password must not exceed 72 bytes")

// HashPassword hashes a plaintext password with bcrypt using the configured cost.
func HashPassword(password string, cost int) (string, error) {
	if len([]byte(password)) > maxBcryptBytes {
		return "", ErrPasswordTooLong
	}
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// CheckPassword verifies a plaintext password against a stored bcrypt hash.
func CheckPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
