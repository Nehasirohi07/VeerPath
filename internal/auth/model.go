package auth

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidInput = errors.New("Invalid auth input")
	ErrAlreadyExist = errors.New("user already exists")
	ErrNotFound     = errors.New("user not found")
)

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func (u User) Validate() error {
	if strings.TrimSpace(u.ID) == "" {
		return ErrInvalidInput
	}
	if !strings.Contains(strings.TrimSpace(u.Email), "@") {
		return ErrInvalidInput
	}
	if strings.TrimSpace(u.Role) == "" {
		return ErrInvalidInput
	}
	return nil
}
