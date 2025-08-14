package auth

import (
	"context"
)

// Just interface in this file

// TODO: Change from primitives to types
// AuthService defines business logic contract
type AuthService interface {
	// Core Authentication
	Login(ctx context.Context, email, password string) (string, error)
	Logout(ctx context.Context, email, username, password string)

	// User Management
	Register(ctx context.Context) (*User, error)
	GetUser(ctx context.Context) (*User, error)
}
