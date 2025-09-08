# CLAUDE.md - Auth Package Instructions

This file provides specific guidance for AI assistants working with the Recipe Hub authentication system. Follow these instructions when modifying or extending auth-related code.

## Package Overview

The `auth` package implements JWT-based authentication with support for both web (HTTP-only cookies) and API (Bearer tokens) clients. It follows a clean three-layer architecture: Handlers → Service → Repository.

## Core Architecture Principles

### 1. Interface-First Design
- **ALWAYS** define interfaces before implementations
- Keep implementation structs unexported (lowercase: `authServiceImpl`)
- Only expose functionality through interfaces
- This enables easy testing and future implementation swaps

### 2. Three-Layer Architecture
```
HTTP Handlers (auth/handlers.go)
    ↓ uses
Service Layer (auth/service.go, auth/service_impl.go)
    ↓ uses
Repository Layer (auth/repository.go, auth/bolt_repository.go)
```
- **NEVER** allow handlers to directly access repository
- **NEVER** put business logic in handlers or repositories
- **ALWAYS** keep business logic in the service layer

### 3. Context Propagation
- **EVERY** method that does I/O must accept `context.Context` as first parameter
- **ALWAYS** check `ctx.Err()` at the start of repository methods
- For long operations, add periodic context checks
- Pass context through the entire call stack

## Security Requirements

### Password Handling
- **NEVER** store plain text passwords
- **NEVER** log passwords or password hashes
- **ALWAYS** use bcrypt with configurable cost (minimum 10)
- **ENFORCE** 72-byte password limit (bcrypt limitation)
- **ALWAYS** use constant-time comparison for password verification

### JWT Tokens
- **ALWAYS** use HTTP-only cookies for web clients
- **NEVER** store JWTs in localStorage or sessionStorage
- **ALWAYS** validate token AND fetch fresh user data from DB
- Token should contain minimal claims: user_id, email, exp, iat
- **IMPORTANT**: User might be deactivated since token was issued

### User IDs
- **ALWAYS** use UUID v4 for new user IDs
- **NEVER** use auto-incrementing integers (information disclosure)
- **USE** `github.com/google/uuid` package
- IDs are strings throughout the system

## Code Style Guidelines

### Error Handling
```go
// Define errors at package level
var (
    ErrUserNotFound      = errors.New("user not found")
    ErrInvalidCredentials = errors.New("invalid credentials")
)

// Wrap errors with context
return fmt.Errorf("failed to create user: %w", err)

// Don't expose internal errors to users
if err != nil {
    // Log the real error
    log.Error("database error", "error", err)
    // Return generic error to user
    return "", ErrInvalidCredentials
}
```

### Method Signatures
```go
// Service methods - business operations
func (s *authServiceImpl) Login(ctx context.Context, email, password string) (string, error)

// Repository methods - data operations  
func (r *BoltAuthRepository) GetUserByID(ctx context.Context, userID string) (*User, error)

// Handler methods - HTTP handling
func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request)
```

### Dependency Injection
```go
// ALWAYS use constructor injection
func NewAuthService(repo UserRepository, tm token.Manager, bcryptCost int) AuthService {
    return &authServiceImpl{
        repo:         repo,
        tokenManager: tm,
        bcryptCost:   bcryptCost,
    }
}
```

## Testing Guidelines

### Unit Testing
- Mock dependencies using interfaces
- Test service layer business logic thoroughly
- Test error cases and edge conditions
- Use table-driven tests for multiple scenarios

### Integration Testing
- Test the full authentication flow
- Verify JWT token generation and validation
- Test password hashing and verification
- Ensure context cancellation works

## Database Schema

### BoltDB Buckets
- `users`: Primary user data (key: UserID, value: JSON)
- `username_index`: Username to UserID mapping

### User Model
```go
type User struct {
    UserID       string    // UUID v4
    Username     string    // Unique, indexed
    Email        string    // Should be unique (TODO)
    PasswordHash string    // Bcrypt hash
    CreatedAt    time.Time
    UpdatedAt    time.Time
    IsActive     bool      // For soft deletes
}
```

## Common Tasks

### Adding a New Auth Method (e.g., OAuth)
1. Extend the AuthService interface
2. Implement in authServiceImpl
3. Add new handler methods
4. Update middleware if needed
5. Add tests for new flow

### Changing Password Requirements
1. Update validation in Register method (service_impl.go)
2. Add password strength checking before bcrypt
3. Return appropriate error messages
4. Update tests

### Adding Email Verification
1. Add `EmailVerified bool` to User struct
2. Add `VerificationToken string` field
3. Create new service methods: SendVerificationEmail, VerifyEmail
4. Add handlers for verification flow
5. Update ValidateToken to check EmailVerified

### Implementing Refresh Tokens
1. Uncomment refresh token code in token/types.go
2. Implement Refresh method in JWTManager
3. Store refresh tokens separately (new bucket)
4. Add refresh endpoint in handlers
5. Update middleware to handle refresh flow

## Refactoring Priorities

### High Priority
1. **Email Uniqueness**: Add email to index, check uniqueness
2. **Password Strength**: Add validation rules
3. **Rate Limiting**: Prevent brute force attacks
4. **Audit Logging**: Track login attempts

### Medium Priority
1. **Refresh Tokens**: Implement token refresh flow
2. **Email Verification**: Require email confirmation
3. **Password Reset**: Implement forgot password flow
4. **Remember Me**: Longer-lived tokens option

### Low Priority
1. **OAuth Integration**: Social login providers
2. **2FA Support**: TOTP/SMS second factor
3. **Session Management**: Active session tracking
4. **Device Management**: Track and manage devices

## Migration Guidelines

### Moving to PostgreSQL
1. Create new PostgresUserRepository implementing UserRepository
2. Implement all interface methods with SQL queries
3. Add migration scripts for schema
4. Update main.go to use Postgres repository
5. Migrate existing BoltDB data

### Adding Redis for Sessions
1. Create SessionStore interface
2. Implement RedisSessionStore
3. Store session data separately from user data
4. Update middleware to check session store
5. Add session expiry and renewal

## Performance Considerations

- BoltDB read operations are fast, but writes lock the entire DB
- Consider caching frequently accessed users in memory
- JWT validation is CPU-intensive, consider caching validated tokens briefly
- Username index prevents full table scans
- Context checks add minimal overhead but prevent resource leaks

## Security Checklist

Before deploying auth changes:
- [ ] Passwords are hashed with bcrypt
- [ ] No sensitive data in logs
- [ ] JWT secrets are strong and environment-specific
- [ ] HTTP-only flag set on auth cookies
- [ ] Secure flag set on cookies (production)
- [ ] CSRF protection implemented
- [ ] Rate limiting on login endpoint
- [ ] Account lockout after failed attempts
- [ ] Audit logging for security events
- [ ] Input validation on all fields

## Common Pitfalls to Avoid

1. **Don't trust JWT claims blindly** - Always validate against DB
2. **Don't use math/rand for IDs** - Use crypto/rand or UUID
3. **Don't store passwords** - Only store hashes
4. **Don't skip context checks** - They prevent resource leaks
5. **Don't put logic in handlers** - Keep it in service layer
6. **Don't break interfaces** - Extend them instead
7. **Don't ignore errors** - Handle or propagate appropriately
8. **Don't use globals** - Use dependency injection
9. **Don't hardcode secrets** - Use configuration
10. **Don't skip tests** - Auth is critical infrastructure

## Debug Commands

```bash
# Test registration
curl -X POST http://localhost:8080/register \
  -d "email=test@example.com&username=testuser&password=password123"

# Test login
curl -X POST http://localhost:8080/login \
  -d "email=test@example.com&password=password123" \
  -c cookies.txt

# Test protected route
curl http://localhost:8080/recipes -b cookies.txt

# Inspect BoltDB
go run github.com/br0xen/boltbrowser ./data/users.db
```

## References

- [ADR-002: Authentication Architecture](/docs/adr/002-authentication-architecture.md)
- [JWT RFC 8725](https://tools.ietf.org/html/rfc8725)
- [OWASP Auth Cheatsheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [Go Context Best Practices](https://blog.golang.org/context)

## Contact

When in doubt about auth changes, consider:
1. Security implications
2. Backward compatibility  
3. Performance impact
4. Testing coverage

Remember: Authentication is critical infrastructure. When making changes, prioritize security and reliability over features.