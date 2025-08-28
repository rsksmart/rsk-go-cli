package utils

import (
	"fmt"
	"strings"
	"syscall"

	"golang.org/x/term"
)

// ReadPassword securely reads a password from stdin.
func ReadPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(bytePassword)), nil
}

// ReadNewPassword reads a new password with requirements, validation, and confirmation.
func ReadNewPassword(prompt string) (string, error) {
	PrintPasswordRequirements()

	// First password entry
	password, err := ReadPassword(prompt)
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}

	// Validate password meets security requirements
	if err := ValidatePassword(password); err != nil {
		return "", fmt.Errorf("password validation failed: %w", err)
	}

	// Password confirmation
	confirmPassword, err := ReadPassword("Confirm password: ")
	if err != nil {
		return "", fmt.Errorf("failed to read password confirmation: %w", err)
	}

	// Check if passwords match
	if password != confirmPassword {
		return "", fmt.Errorf("passwords do not match")
	}

	return password, nil
}

// PrintPasswordRequirements displays the password requirements to the user.
func PrintPasswordRequirements() {
	fmt.Println("Password Requirements:")
	fmt.Println("  • At least 8 characters long")
	fmt.Println("  • Less than 128 characters")
	fmt.Println()
}
