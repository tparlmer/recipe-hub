package main

import "recipe-hub/auth/token"

func main() {
	cfg := loadConfig()

	// Create token manager
	tokenManager := token.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTExpiry,
		cfg.JWTRefreshExpiry,
	)

	// Each service gets its own DB connection
	authDB := connectDB(cfg.Auth.DatabaseURL)
	recipeDB := connectDB(cfg.Recipe.DatabaseURL)

	// Initialize services
	authSvc := auth.NewService(authDB, cfg.Auth)
	recipeSvc := recipe.NewService(recipeDB)

	// Setup Server
	r := chi.NewRouter()

	// Global middlware (all requests)
	// r.Use(middeware.Logger) // Logs requests
	// r.Use(middlware.Recoverer) // Catches panics
	// r.Use(middleware.ReqeustID) // Adds request ID

	// Public Routes
	// r.Group(func(r chi.Router)) {}
	// r.Use(RedirectIfAuthenticated(authService))
	// r.Get("/login", showLoginHandler)
	// r.Post("/login", processLoginHandler)
	// r.Get("/register", showRegisterHandler)
	// r.Post("/register", processRegisterHandler)

	// Public routes with optional auth
	// r.Group(func(r chi.Router) {
	// r.Use(OptionalAuth(authService))

	// Protected Rotues (must be logged in)
	r.Group(func(r chi.Router) {
		// This middleware only applies to routes in this group
		r.Use(RequireAuth(authService))
		r.Get("recipes", recipeHandler)
	})

	// Protected Routes

	// server start on 8080
}
