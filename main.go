package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"recipe-hub/auth"
	"recipe-hub/auth/token"
	"recipe-hub/middleware"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Simple config for MVP
	cfg := &Config{
		Port:             ":8080",
		JWTSecret:        "your-secret-key-change-in-production",
		JWTExpiry:        24 * time.Hour,
		JWTRefreshExpiry: 7 * 24 * time.Hour,
		BcryptCost:       bcrypt.DefaultCost,
		DatabasePath:     "./data/users.db",
	}

	// Original code - commented out for MVP
	// cfg := loadConfig()

	// Create token manager
	tokenManager := token.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTExpiry,
		cfg.JWTRefreshExpiry,
	)

	// Create auth repository (MVP version)
	authRepo, err := auth.NewBoltAuthRepository(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Failed to create auth repository:", err)
	}
	defer authRepo.Close()

	// Initialize auth service (MVP version)
	authSvc := auth.NewAuthService(authRepo, tokenManager, cfg.BcryptCost)

	// Original code - commented out for MVP
	// // Each service gets its own DB connection
	// authDB := connectDB(cfg.Auth.DatabaseURL)
	// recipeDB := connectDB(cfg.Recipe.DatabaseURL)
	// // Initialize services
	// authSvc := auth.NewService(authDB, cfg.Auth)
	// recipeSvc := recipe.NewService(recipeDB)

	// Load templates
	templates, err := template.ParseGlob("auth/templates/*.html")
	if err != nil {
		log.Fatal("Failed to load templates:", err)
	}

	// Create handlers
	authHandlers := auth.NewAuthHandlers(authSvc, templates)

	// Setup Server
	r := chi.NewRouter()

	// Global middlware (all requests)
	// r.Use(middeware.Logger) // Logs requests
	// r.Use(middlware.Recoverer) // Catches panics
	// r.Use(middleware.ReqeustID) // Adds request ID

	// Public routes
	r.Get("/", homeHandler)
	
	// Auth routes (public)
	r.Get("/login", authHandlers.LoginForm)
	r.Post("/login", authHandlers.Login)
	r.Get("/register", authHandlers.RegisterForm)
	r.Post("/register", authHandlers.Register)
	r.Post("/logout", authHandlers.Logout)

	// Original public routes - commented out for MVP
	// // Public Routes
	// // r.Group(func(r chi.Router)) {}
	// // r.Use(RedirectIfAuthenticated(authService))
	// // r.Get("/login", showLoginHandler)
	// // r.Post("/login", processLoginHandler)
	// // r.Get("/register", showRegisterHandler)
	// // r.Post("/register", processRegisterHandler)

	// Public routes with optional auth
	// r.Group(func(r chi.Router) {
	// r.Use(OptionalAuth(authService))

	// Protected Rotues (must be logged in)
	r.Group(func(r chi.Router) {
		// This middleware only applies to routes in this group
		r.Use(middleware.RequireAuth(authSvc))  // Fixed: was RequireAuth(authService)
		r.Get("/recipes", recipesHandler)  // Fixed: was r.Get("recipes", recipeHandler)
		r.Get("/profile", profileHandler)
	})

	// Protected Routes

	// server start on 8080 - MVP version
	fmt.Printf("Server starting on %s\n", cfg.Port)
	log.Fatal(http.ListenAndServe(cfg.Port, r))
}

// Config holds application configuration
type Config struct {
	Port             string
	JWTSecret        string
	JWTExpiry        time.Duration
	JWTRefreshExpiry time.Duration
	BcryptCost       int
	DatabasePath     string
}

// Simple handlers for testing
func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Recipe Hub</title>
		<style>
			body { font-family: sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; }
			h1 { color: #333; }
			a { display: inline-block; margin: 10px; padding: 10px 20px; background: #007bff; color: white; text-decoration: none; border-radius: 4px; }
			a:hover { background: #0056b3; }
		</style>
	</head>
	<body>
		<h1>Welcome to Recipe Hub</h1>
		<p>A simple recipe sharing platform.</p>
		<a href="/login">Login</a>
		<a href="/register">Register</a>
		<a href="/recipes">View Recipes (Protected)</a>
	</body>
	</html>
	`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func recipesHandler(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	user := r.Context().Value("user").(*auth.User)
	
	html := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<title>Recipes - Recipe Hub</title>
		<style>
			body { font-family: sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; }
			h1 { color: #333; }
			.user-info { background: #f0f0f0; padding: 10px; border-radius: 4px; margin-bottom: 20px; }
			form { display: inline; }
			button { padding: 10px 20px; background: #dc3545; color: white; border: none; border-radius: 4px; cursor: pointer; }
			button:hover { background: #c82333; }
		</style>
	</head>
	<body>
		<h1>Your Recipes</h1>
		<div class="user-info">
			Logged in as: %s (%s)
		</div>
		<p>This is a protected page. You can only see this if you're logged in!</p>
		<p>Your recipes will appear here...</p>
		<form method="POST" action="/logout">
			<button type="submit">Logout</button>
		</form>
	</body>
	</html>
	`, user.Username, user.Email)
	
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value("user").(*auth.User)
	
	html := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<title>Profile - Recipe Hub</title>
		<style>
			body { font-family: sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; }
			h1 { color: #333; }
			.info { margin: 10px 0; }
			.label { font-weight: bold; }
		</style>
	</head>
	<body>
		<h1>User Profile</h1>
		<div class="info"><span class="label">User ID:</span> %s</div>
		<div class="info"><span class="label">Username:</span> %s</div>
		<div class="info"><span class="label">Email:</span> %s</div>
		<div class="info"><span class="label">Account Created:</span> %s</div>
		<div class="info"><span class="label">Active:</span> %v</div>
		<br>
		<a href="/">Home</a> | <a href="/recipes">Recipes</a>
	</body>
	</html>
	`, user.UserID, user.Username, user.Email, user.CreatedAt.Format("Jan 2, 2006"), user.IsActive)
	
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}
