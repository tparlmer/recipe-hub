# Recipe Hub Authentication System - Anki Flashcards

This document contains atomic information elements from the Recipe Hub authentication system, formatted for import into Anki. Each Q&A pair follows principles of effective spaced repetition: atomic information, clear context, and avoiding ambiguous sets.

## JWT Token System

**Q:** In Recipe Hub's JWT implementation, what data type is used for UserID in the token claims?
**A:** string (to accommodate UUID v4)

---

**Q:** What are the three fields stored in Recipe Hub's JWT token claims?
**A:** user_id (string), email (string), exp (expiry unix timestamp)

---

**Q:** In Recipe Hub, what Go package is used for JWT token generation and validation?
**A:** github.com/golang-jwt/jwt/v5

---

**Q:** What signing method does Recipe Hub use for JWT tokens?
**A:** HS256 (HMAC with SHA-256)

---

**Q:** In Recipe Hub's JWTManager, what type is the `secret` field?
**A:** []byte (byte slice)

---

**Q:** How does Recipe Hub's auth middleware extract tokens from requests? (2 methods in order of priority)
**A:** 1. Authorization header with "Bearer " prefix, 2. Cookie named "auth-token"

---

**Q:** What is the cookie name used for JWT storage in Recipe Hub's web authentication?
**A:** auth-token

---

**Q:** What HTTP-only cookie attribute prevents XSS attacks in Recipe Hub's auth system?
**A:** HttpOnly: true

---

**Q:** In Recipe Hub's token validation, why does ValidateToken fetch fresh user data from the database?
**A:** To check if the user is still active (might be deactivated since token was issued)

---

## User ID Generation

**Q:** What format does Recipe Hub use for user IDs?
**A:** UUID v4 (Universally Unique Identifier version 4)

---

**Q:** What Go package does Recipe Hub use for UUID generation?
**A:** github.com/google/uuid

---

**Q:** In Recipe Hub, what function generates a new user ID?
**A:** generateUserID() which calls uuid.New().String()

---

**Q:** How many bits of randomness does UUID v4 provide for Recipe Hub's user IDs?
**A:** 122 bits

---

## Password Security

**Q:** What hashing algorithm does Recipe Hub use for passwords?
**A:** bcrypt

---

**Q:** What is the maximum password length enforced by Recipe Hub (bcrypt limitation)?
**A:** 72 bytes

---

**Q:** In Recipe Hub's authServiceImpl, what field controls bcrypt hashing cost?
**A:** bcryptCost (int)

---

**Q:** What error does Recipe Hub return when password exceeds 72 bytes?
**A:** bcrypt.ErrPasswordTooLong

---

**Q:** In Recipe Hub's Login method, what function verifies a password against its hash?
**A:** bcrypt.CompareHashAndPassword(hashBytes, passwordBytes)

---

## Service Architecture

**Q:** What pattern does Recipe Hub use to separate business logic from data access?
**A:** Repository pattern

---

**Q:** In Recipe Hub, what interface defines the authentication business logic contract?
**A:** AuthService

---

**Q:** What struct implements the AuthService interface in Recipe Hub?
**A:** authServiceImpl (unexported)

---

**Q:** In Recipe Hub's auth package, why is authServiceImpl unexported (lowercase)?
**A:** To enforce access only through the AuthService interface

---

**Q:** What three dependencies are injected into Recipe Hub's NewAuthService constructor?
**A:** UserRepository, token.Manager, bcryptCost (int)

---

## Repository Layer

**Q:** What database does Recipe Hub's auth system use for user storage?
**A:** BoltDB (embedded key-value database)

---

**Q:** In Recipe Hub's BoltDB implementation, what are the two bucket names?
**A:** "users" and "username_index"

---

**Q:** What is the purpose of the "username_index" bucket in Recipe Hub's BoltDB?
**A:** Maps username to UserID for fast username lookups

---

**Q:** In Recipe Hub's repository methods, what is the first parameter of every method?
**A:** ctx context.Context

---

**Q:** What error does Recipe Hub return when attempting to create a user with existing username?
**A:** ErrUserAlreadyExists

---

## Context Handling

**Q:** In Recipe Hub's repository methods, what does checking ctx.Err() at method entry accomplish?
**A:** Fails fast if context is already cancelled/timed out

---

**Q:** In Recipe Hub's BoltDB UpdateUser, why is there a mid-operation context check?
**A:** Because it has multiple steps and checking mid-operation improves cancellation responsiveness

---

**Q:** How does Recipe Hub's RequireAuth middleware add user data to the request?
**A:** context.WithValue(r.Context(), "user", user)

---

**Q:** In Recipe Hub handlers, how do you retrieve the authenticated user from context?
**A:** r.Context().Value("user").(*auth.User)

---

## Error Handling

**Q:** What are the three custom errors defined in Recipe Hub's auth service?
**A:** ErrUserDeactivated, ErrInvalidCredentials, ErrUserNotFound

---

**Q:** In Recipe Hub's Login method, what error is returned for wrong password?
**A:** ErrInvalidCredentials

---

**Q:** What error does Recipe Hub return when a deactivated user tries to authenticate?
**A:** ErrUserDeactivated

---

## HTTP Handlers

**Q:** In Recipe Hub, what struct holds auth-related HTTP handlers?
**A:** AuthHandlers

---

**Q:** What two dependencies does Recipe Hub's AuthHandlers struct have?
**A:** authService (AuthService) and templates (*template.Template)

---

**Q:** In Recipe Hub's auth handlers, what HTTP method displays the login form?
**A:** GET /login

---

**Q:** In Recipe Hub's auth handlers, what HTTP method processes login credentials?
**A:** POST /login

---

**Q:** After successful login in Recipe Hub, what cookie attribute determines expiry time?
**A:** MaxAge: 86400 (24 hours in seconds)

---

**Q:** In Recipe Hub's Register handler, what happens after successful user creation?
**A:** Auto-login by calling authService.Login() with the same credentials

---

**Q:** How does Recipe Hub's Logout handler clear the auth cookie?
**A:** Sets MaxAge: -1 and Expires: time.Now().Add(-time.Hour)

---

## User Data Model

**Q:** In Recipe Hub's User struct, what type is the UserID field?
**A:** string (stores UUID)

---

**Q:** What field in Recipe Hub's User struct stores the bcrypt hash?
**A:** PasswordHash (string type)

---

**Q:** In Recipe Hub's User struct, what field enables soft deletes?
**A:** IsActive (bool)

---

**Q:** What two timestamp fields does Recipe Hub's User struct contain?
**A:** CreatedAt and UpdatedAt (both time.Time)

---

## Type System

**Q:** In Recipe Hub's auth package, what is the purpose of defining types like `type Username string`?
**A:** Type safety and domain modeling (prevents mixing different string types)

---

**Q:** What three token types are defined in Recipe Hub's TokenType constants?
**A:** TokenTypeAccess, TokenTypeRefresh, TokenTypeReset

---

## Middleware Pattern

**Q:** What function does Recipe Hub's RequireAuth middleware return?
**A:** func(http.Handler) http.Handler

---

**Q:** In Recipe Hub's middleware, what HTTP status code is returned for missing token?
**A:** 401 Unauthorized

---

**Q:** What two-step validation does Recipe Hub perform in RequireAuth middleware?
**A:** 1. Extract token from request, 2. Validate token via authService.ValidateToken()

---

## Template Rendering

**Q:** In Recipe Hub's LoginForm handler, what method renders the HTML template?
**A:** templates.ExecuteTemplate(w, "login.html", data)

---

**Q:** When Recipe Hub's Login handler fails authentication, what data is passed to re-render the form?
**A:** Error message and Email (to preserve user input)

---

## Registration Flow

**Q:** What three form values does Recipe Hub's Register handler extract?
**A:** email, username, password

---

**Q:** In Recipe Hub's Register method, what happens before hashing the password?
**A:** Validates password length doesn't exceed 72 bytes

---

**Q:** What time values are set when Recipe Hub creates a new User during registration?
**A:** CreatedAt: time.Now(), UpdatedAt: time.Now()

---

## Security Patterns

**Q:** Why does Recipe Hub use HTTP-only cookies instead of localStorage for JWT storage?
**A:** Prevents XSS attacks from accessing the token via JavaScript

---

**Q:** In Recipe Hub's auth, why fetch fresh user data on every ValidateToken instead of trusting JWT claims?
**A:** User might be deactivated/banned since token was issued

---

**Q:** What prevents timing attacks in Recipe Hub's password verification?
**A:** bcrypt.CompareHashAndPassword uses constant-time comparison

---

## Database Operations

**Q:** In Recipe Hub's BoltDB, what method creates buckets if they don't exist?
**A:** tx.CreateBucketIfNotExists([]byte("bucket_name"))

---

**Q:** What BoltDB transaction type does Recipe Hub use for write operations?
**A:** db.Update(func(tx *bolt.Tx) error {...})

---

**Q:** What BoltDB transaction type does Recipe Hub use for read operations?
**A:** db.View(func(tx *bolt.Tx) error {...})

---

**Q:** In Recipe Hub's CreateUser, what encoding format is used to store user data?
**A:** JSON (using json.Marshal)

---

## Dependency Injection

**Q:** In Recipe Hub, what pattern ensures services receive their dependencies?
**A:** Constructor injection (dependencies passed to New functions)

---

**Q:** What interface does Recipe Hub inject into AuthHandlers for auth operations?
**A:** AuthService interface (not the concrete implementation)

---

## Configuration

**Q:** In Recipe Hub's main.go MVP, what is the default JWT expiry duration?
**A:** 24 * time.Hour (24 hours)

---

**Q:** What is Recipe Hub's default database path for BoltDB?
**A:** ./data/users.db

---

## Interface Design

**Q:** In Recipe Hub's AuthService interface, what does the Login method return?
**A:** (string, error) - the JWT token string and error

---

**Q:** What parameters does Recipe Hub's Register method in AuthService accept?
**A:** ctx context.Context, email string, username string, password string

---

**Q:** In Recipe Hub's repository interface, what method signature gets a user by username?
**A:** GetUserByUsername(ctx context.Context, username string) (*User, error)

---

## Import Organization

**Q:** In Recipe Hub's Go files, what are the three import group categories in order?
**A:** 1. Standard library, 2. Internal packages (recipe-hub/...), 3. External packages

---

## Testing Patterns

**Q:** What makes Recipe Hub's auth service easily testable?
**A:** Interface-based design allows mocking dependencies

---

**Q:** In Recipe Hub, why can BoltAuthRepository be swapped for PostgresRepository without changing service code?
**A:** Both implement the same UserRepository interface

---

## Compilation and Building

**Q:** What command builds Recipe Hub into a binary named "recipe-hub"?
**A:** go build -o recipe-hub main.go

---

**Q:** What external package provides HTTP routing in Recipe Hub?
**A:** github.com/go-chi/chi/v5

---

## HTTP Status Codes

**Q:** What HTTP status code does Recipe Hub use for successful login redirect?
**A:** 303 See Other (http.StatusSeeOther)

---

**Q:** What status does Recipe Hub's middleware return for invalid tokens?
**A:** 401 Unauthorized

---

## Notes for Anki Import

1. **Card Type**: Use Basic (front/back) card type
2. **Tags**: Add tags like `golang`, `auth`, `jwt`, `security`, `recipe-hub`
3. **Formatting**: Questions starting with "What", "How", "Why" test understanding; those starting with "In Recipe Hub" test specific implementation knowledge
4. **Review Strategy**: Start with conceptual cards before implementation-specific ones
5. **Cloze Alternatives**: Many of these could be converted to cloze deletions for variety

## Study Tips

- Review architecture patterns before implementation details
- Group related cards in subdeck (JWT, Security, Repository, etc.)
- Add code snippets as extra fields for context
- Use image occlusion for architecture diagrams
- Create reverse cards for critical concepts (definition → term)