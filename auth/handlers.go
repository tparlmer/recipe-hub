package auth

import (
	"net/http"
)

// handlers should use struct pattern
// handlers are called by router in main.go

// Base handlers struct (not sure if I need this yet)
// type Handlers struct {
// }

// Embeds base handler
type AuthHandlers struct {
}

// Auth Handlers Constructor
func NewAuthHandlers() {
	return &AuthHandlers{
		// Handlers:    base,
		authService: authSvc,
		templates:   tmpl,
	}
}

func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {

}

func (h *AuthHandlers) Register(w http.ResponseWriter, r *http.Request) {
	// Context is created when HTTP request is made and passed thru application
	ctx := r.Context()
}
