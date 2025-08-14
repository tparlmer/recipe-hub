package auth

import (
	"context"
	"fmt"

	"recipe-hub/auth/token"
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

func (s *authServiceImpl) Login(ctx context.Context) {

}

func (s *authServiceImpl) Logout(ctx context.Context) {

}

// Register is business logic for creating a new user
func (s *authServiceImpl) Register(ctx context.Context) (*User, error) {
	// Check context early
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("registration cancelled: %w", err)
	}

	user := &User{
		Email:        email,
		PasswordHash: hash,
	}

	return s.repo.Create(ctx, user) // Passes new user to repository
}

func (s *authServiceImpl) GetUser(ctx context.Context) {

}

// func (s *authServiceImpl) ValidateToken(ctx context.Context)
