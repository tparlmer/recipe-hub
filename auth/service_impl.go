package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"recipe-hub/auth/token"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserDeactivated   = errors.New("user has been deactivated")
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrUserNotFound is defined in bolt_repository.go
)

// Unexported struct - only accessible via interface
type authServiceImpl struct {
	repo         UserRepository
	tokenManager token.Manager // Injected dependency
	bcryptCost   int
}

func NewAuthService(repo UserRepository, tm token.Manager, bcryptCost int) AuthService {
	return &authServiceImpl{
		repo:         repo,
		tokenManager: tm,
		bcryptCost:   bcryptCost,
	}
}

func (s *authServiceImpl) Login(ctx context.Context, email, password string) (string, error) {
	// Check context
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("login cancelled: %w", err)
	}

	// Get user by email (using username field for now)
	user, err := s.repo.GetUserByUsername(ctx, email)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive {
		return "", ErrUserDeactivated
	}

	// Generate token with string UserID
	tokenString, err := s.tokenManager.Generate(user.UserID, user.Email)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return tokenString, nil
}

func (s *authServiceImpl) Logout(ctx context.Context) error {
	// Logout is handled client-side by removing the cookie
	// Server-side could blacklist tokens if needed
	return nil
}

// Register is business logic for creating a new user
func (s *authServiceImpl) Register(ctx context.Context, email, username, password string) (*User, error) {
	// Check context early
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("registration cancelled: %w", err)
	}

	// Validate password length
	if len(password) > 72 {
		return nil, bcrypt.ErrPasswordTooLong
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Generate unique user ID
	userID := generateUserID()

	user := &User{
		UserID:       userID,
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		IsActive:     true,
	}

	// Save to repository
	err = s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *authServiceImpl) GetUser(ctx context.Context, userID string) (*User, error) {
	// Check context
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("get user cancelled: %w", err)
	}

	return s.repo.GetUserByID(ctx, userID)
}

// Examples of future business rules to place in ValidateToken:
// - is user still active? (user can be deactivated and locked out even with an active JWT)
// - has users role changed?
// - is users subscription still valid?
// - does user need to verify email?
// - etc...
func (s *authServiceImpl) ValidateToken(ctx context.Context, tokenString string) (*User, error) {
	// Validate the JWT cryptographically
	claims, err := s.tokenManager.Validate(tokenString)
	if err != nil {
		return nil, err
	}

	// Get fresh user data from the database
	user, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	// Check if user is still active
	if !user.IsActive {
		return nil, ErrUserDeactivated
	}

	return user, nil
}

// generateUserID creates a unique user ID using UUID v4
func generateUserID() string {
	return uuid.New().String()
}
