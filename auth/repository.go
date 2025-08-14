package auth

import (
	"context"
)

// User struct is defined at service layer and is imported from types.go
type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByID(ctx context.Context, userID string) (*User, error)  // Added userID parameter
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, id string) error
	// ListUsers(ctx context.Context) ([]*User, error)

	Close() error
}
