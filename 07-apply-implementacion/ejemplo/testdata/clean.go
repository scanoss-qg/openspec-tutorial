// Package auth provides authentication utilities.
// This file uses no cryptographic algorithms — used as a clean test fixture.
package auth

import (
	"errors"
	"strings"
)

// ValidateUsername checks if a username meets the requirements.
func ValidateUsername(username string) error {
	if len(username) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	if strings.ContainsAny(username, " \t\n") {
		return errors.New("username must not contain whitespace")
	}
	return nil
}

// SanitizeInput removes leading and trailing whitespace.
func SanitizeInput(input string) string {
	return strings.TrimSpace(input)
}
