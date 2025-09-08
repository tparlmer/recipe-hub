# Changelog

All notable changes to Recipe Hub will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added - 2025-08-14

#### Authentication System MVP
- **JWT-based authentication** with dual support for cookies (web) and Bearer tokens (API)
- **User registration and login** with bcrypt password hashing
- **BoltDB repository implementation** for user persistence
- **UUID v4 user identifiers** using Google's UUID package for guaranteed uniqueness
- **Context-aware database operations** with proper cancellation support
- **Chi router integration** for clean HTTP routing
- **Protected route middleware** that validates JWT tokens and enriches request context
- **HTML templates** for login and registration forms
- **User profile page** showing UUID and account details

#### Core Auth Components
- `auth/service.go` - Service interface defining authentication contract
- `auth/service_impl.go` - Service implementation with business logic
- `auth/repository.go` - Repository interface for data persistence
- `auth/bolt_repository.go` - BoltDB implementation with username indexing
- `auth/handlers.go` - HTTP handlers for auth endpoints
- `auth/token/` - JWT token management with string-based user IDs
- `middleware/auth.go` - Authentication middleware for protected routes

#### Security Features
- HTTP-only cookies to prevent XSS attacks
- Bcrypt with configurable cost factor
- Token validation includes database lookup for fresh user state
- Context cancellation throughout the stack
- Separate error types for different failure modes

### Changed
- Modified JWT implementation to use string UserIDs instead of integers
- Updated main.go to include minimal viable server configuration

### Technical Decisions
- Chose UUID v4 over custom ID generation for industry-standard unique identifiers
- Implemented separate handlers for GET and POST requests for cleaner testing
- Used flat package structure for auth components to avoid circular dependencies
- Repository methods accept context for timeout and cancellation support

### Dependencies Added
- `github.com/google/uuid` v1.6.0 - UUID generation
- `github.com/go-chi/chi/v5` v5.2.2 - HTTP router
- `github.com/golang-jwt/jwt/v5` v5.3.0 - JWT tokens
- `golang.org/x/crypto` v0.41.0 - Bcrypt password hashing
- `github.com/boltdb/bolt` v1.3.1 - Embedded database

### Known Issues
- Login currently uses email in username field (to be fixed)
- Need to add email uniqueness validation
- Missing password strength requirements
- No refresh token implementation yet

### Testing Instructions
1. Run `go build -o recipe-hub` to compile
2. Execute `./recipe-hub` to start server on :8080
3. Navigate to `/register` to create account
4. Access `/recipes` to test protected routes
5. Check `/profile` to see user details with UUID