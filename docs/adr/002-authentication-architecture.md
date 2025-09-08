# ADR-002: Authentication Architecture

## Status
Accepted

## Context
Recipe Hub needs a secure, scalable authentication system that supports both web browsers and potential API clients while maintaining the elegant monolith architecture.

## Decision

### JWT-Based Authentication
We will use JWT (JSON Web Tokens) for authentication with dual support:
- **HTTP-only cookies** for web browsers (CSRF protection)
- **Bearer tokens** in Authorization headers for API/mobile clients

### UUID for User Identifiers
We will use UUID v4 for user IDs instead of:
- Auto-incrementing integers (expose user count, registration order)
- Custom ID generation (reinventing the wheel)
- Snowflake IDs (overkill for monolith)

### Service Layer Pattern
Authentication follows a three-layer architecture:
```
HTTP Handlers → Service Layer → Repository Layer
     ↓              ↓                ↓
  Routing      Business Logic    Data Access
```

### Context Propagation
All database operations accept `context.Context` for:
- Timeout control
- Request cancellation
- Request-scoped values (trace IDs)

### Password Security
- Bcrypt for hashing with configurable cost factor
- 72-byte password limit (bcrypt limitation)
- Passwords never logged or stored in plain text

## Consequences

### Positive
- **Security**: HTTP-only cookies prevent XSS attacks
- **Flexibility**: Dual auth support enables multiple client types
- **Scalability**: UUID prevents ID collisions in distributed future
- **Maintainability**: Clean separation of concerns
- **Performance**: BoltDB provides fast local storage for MVP
- **Safety**: Context cancellation prevents resource leaks

### Negative
- **Complexity**: JWT validation requires fresh DB lookup
- **Storage**: UUIDs use more space than integers (36 chars vs 4-8 bytes)
- **Migration**: Moving from BoltDB to SQL requires data migration

### Neutral
- JWT tokens are stateless but we still check DB for user status
- No refresh tokens implemented yet (can add later)

## Implementation Notes

### Token Validation Flow
1. Extract token from cookie or header
2. Validate JWT signature and expiry
3. Fetch fresh user data from database
4. Check if user is still active
5. Add user to request context

### Repository Interface
```go
type UserRepository interface {
    CreateUser(ctx context.Context, user *User) error
    GetUserByUsername(ctx context.Context, username string) (*User, error)
    GetUserByID(ctx context.Context, userID string) (*User, error)
    UpdateUser(ctx context.Context, user *User) error
    DeleteUser(ctx context.Context, id string) error
    Close() error
}
```

### Error Handling
Separate error types for different failures:
- `ErrUserNotFound` - User doesn't exist
- `ErrUserAlreadyExists` - Username/email taken
- `ErrInvalidCredentials` - Wrong password
- `ErrUserDeactivated` - Account disabled

## References
- [JWT Best Practices](https://tools.ietf.org/html/rfc8725)
- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [Go Context Package](https://blog.golang.org/context)