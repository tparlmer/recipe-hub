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
	UserID    int       `json:"user_id"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"exp"`
	IssuedAt  time.Time `json:"iat"`
}

type Manager interface {
	Generate(userID int, email string) (string, error)
	Validate(tokenString string) (*Claims, error)
	// Refresh(tokenString string) (string, error)
}
