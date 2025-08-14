package auth

import "time"

// TODO: force user struct to implement strict types
// The User type defines User for the service layer and DB layer
// It is imported by the DB layer
type User struct {
	UserID       string // TODO: evaluate whether this should be an int
	Username     string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	IsActive     bool
}

// UserID uniquely identifies a user in the system
type UserID string

// Username for login (3-20 chars, alphanumeric + underscore)
type Username string

// Email for user contact and password reset
type Email string

// Password represents a raw password (never stored!)
type Password string

// HashedPassword is a bcrypt hash for storage
type HashedPassword string

// Token is a JWT token string
type Token string

// TokenType helps distinguish token purposes
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
	TokenTypeReset   TokenType = "reset"
)
