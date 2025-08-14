package auth

import (
	"context"
)

// Just interface in this file

// AuthService defines business logic contract
type AuthService interface {
	// Core Authentication
	Login(ctx context.Context, email, password string) (string, error)
	Logout(ctx context.Context) error

	// User Management
	Register(ctx context.Context, email, username, password string) (*User, error)
	GetUser(ctx context.Context, userID string) (*User, error)
	ValidateToken(ctx context.Context, tokenString string) (*User, error)
}
