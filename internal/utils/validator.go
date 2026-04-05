package utils

import (
	"errors"
)

func ValidateSignup(name, email, password string) error {
	if name == "" {
		return errors.New("name is required")
	}
	if email == "" {
		return errors.New("email is required")
	}
	if len(password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

func ValidateRecord(amount float64, recordType, category string) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if recordType != "income" && recordType != "expense" {
		return errors.New("type must be income or expense")
	}
	if category == "" {
		return errors.New("category is required")
	}
	return nil
}