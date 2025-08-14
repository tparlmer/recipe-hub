package middleware

import (
	"context"
	"net/http"
	"recipe-hub/auth"
	"strings"
)

// This wraps all requests to the server that require authentication
func RequireAuth(authSvc auth.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from header or cookie
			tokenString := extractToken(r)
			if tokenString == "" {
				http.Error(w, "Unauthorized", 401)
				return
			}

			// Use auth service to validate
			user, err := authSvc.ValidateToken(r.Context(), tokenString)
			if err != nil {
				http.Error(w, "Invalid token", 401)
				return
			}

			// Add user to context
			ctx := context.WithValue(r.Context(), "user", user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractToken(r *http.Request) string {
	// Try Authorization header first (for API/mobile)
	if auth := r.Header.Get("Authorization"); auth != "" {
		if strings.HasPrefix(auth, "Bearer ") {
			return strings.TrimPrefix(auth, "Bearer ")
		}
	}

	// Fall back to cookie (for web)
	if cookie, err := r.Cookie("auth-token"); err == nil {
		return cookie.Value
	}

	return ""
}
