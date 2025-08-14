// auth/token/types.go
package token

import "time"

// JWT FLOW
// 1. Login from submitted
// 2. AuthService.Login() -> token.Manager.Generate() -> JWT string
// 3. JWT stored in httpOnly cookie
// 4. Next request includes cookie
// 5. Middleware -> AuthService.ValidateToken() -> token.Manager.Validate()
// 6. User object put in context
// 7. Handler renders HTML using user from context

type Claims struct {
	UserID    string    `json:"user_id"`  // Changed to string
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"exp"`
	IssuedAt  time.Time `json:"iat"`
}

type Manager interface {
	Generate(userID string, email string) (string, error)  // Changed to string
	Validate(tokenString string) (*Claims, error)
	// Refresh(tokenString string) (string, error)
}
