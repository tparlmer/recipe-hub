package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secret []byte
	expiry time.Duration
	// refreshExp time.Duration
}

func NewJWTManager(secret string, expiry, refreshExpiry time.Duration) *JWTManager {
	return &JWTManager{
		secret: []byte(secret),
		expiry: expiry,
		// refreshExp: refreshExpiry,
	}
}

// Generates a JWT
func (m *JWTManager) Generate(userID int, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(m.expiry).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// Validates the JWT
func (m *JWTManager) Validate(tokenString string) (*Claims, error) {
	// Parse and validate JWT
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return m.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return &Claims{
			UserID: int(claims["user_id"].(float64)),
			Email:  claims["email"].(string),
		}, nil
	}

	return nil, jwt.ErrTokenInvalidClaims
}

// func (m *JWTManager) Refresh()
