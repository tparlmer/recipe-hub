package auth

import (
	"html/template"
	"net/http"
	"time"
)

// AuthHandlers handles HTTP requests for authentication
type AuthHandlers struct {
	authService AuthService
	templates   *template.Template
}

// NewAuthHandlers creates a new auth handlers instance
func NewAuthHandlers(authSvc AuthService, tmpl *template.Template) *AuthHandlers {
	return &AuthHandlers{
		authService: authSvc,
		templates:   tmpl,
	}
}

// LoginForm displays the login form (GET /login)
func (h *AuthHandlers) LoginForm(w http.ResponseWriter, r *http.Request) {
	h.templates.ExecuteTemplate(w, "login.html", nil)
}

// Login processes login credentials (POST /login)
func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	// Parse form data
	email := r.FormValue("email")
	password := r.FormValue("password")

	// Attempt login
	token, err := h.authService.Login(r.Context(), email, password)
	if err != nil {
		// Re-render form with error
		data := map[string]interface{}{
			"Error": "Invalid email or password",
			"Email": email,
		}
		h.templates.ExecuteTemplate(w, "login.html", data)
		return
	}

	// Set JWT cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-token",
		Value:    token,
		HttpOnly: true,
		Path:     "/",
		MaxAge:   86400, // 24 hours
	})

	// Redirect to home or requested page
	redirectURL := r.URL.Query().Get("redirect")
	if redirectURL == "" {
		redirectURL = "/"
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// RegisterForm displays the registration form (GET /register)
func (h *AuthHandlers) RegisterForm(w http.ResponseWriter, r *http.Request) {
	h.templates.ExecuteTemplate(w, "register.html", nil)
}

// Register processes new user registration (POST /register)
func (h *AuthHandlers) Register(w http.ResponseWriter, r *http.Request) {
	// Parse form data
	email := r.FormValue("email")
	username := r.FormValue("username")
	password := r.FormValue("password")

	// Create new user
	_, err := h.authService.Register(r.Context(), email, username, password)
	if err != nil {
		// Re-render form with error
		data := map[string]interface{}{
			"Error":    err.Error(),
			"Email":    email,
			"Username": username,
		}
		h.templates.ExecuteTemplate(w, "register.html", data)
		return
	}

	// Auto-login after registration
	token, err := h.authService.Login(r.Context(), email, password)
	if err != nil {
		// Registration succeeded but login failed - redirect to login
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Set JWT cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-token",
		Value:    token,
		HttpOnly: true,
		Path:     "/",
		MaxAge:   86400, // 24 hours
	})

	// Redirect to home
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout handles user logout (POST /logout)
func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	// Clear the auth cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-token",
		Value:    "",
		HttpOnly: true,
		Path:     "/",
		MaxAge:   -1, // Delete cookie
		Expires:  time.Now().Add(-time.Hour),
	})

	// Redirect to home
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
