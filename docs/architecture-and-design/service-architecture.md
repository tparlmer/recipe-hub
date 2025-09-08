# Service Architecture in Recipe Hub Elegant Monolith

## Overview

Recipe Hub implements an "elegant monolith" architecture where services are composed within a single deployable binary. This approach provides the modularity and testability benefits of microservices while maintaining the simplicity and performance of a monolithic deployment.

## Architecture Principles

### 1. Service Boundaries Without Network Boundaries
- Services are Go packages with clean interfaces
- Direct method calls instead of network communication
- Compile-time type safety and interface verification
- Zero serialization overhead between services
- Service boundaries are defined in the 'contract/' directory

### 2. Dependency Injection Over Service Discovery
- Constructor injection with interface dependencies
- Service registry manages dependency graph at startup
- No runtime service discovery or registration complexity
- Clear dependency relationships visible in code

### 3. Domain-Driven Service Design
- Each service owns a specific business domain
- Services expose behavior, not data structures
- Cross-service communication through well-defined interfaces
- Data consistency managed through clear ownership boundaries

## Service Layer Structure

### Domain Services (Business Logic Layer)

Domain services encapsulate core business logic and domain rules. Each service is responsible for a specific business domain.

```go
// Example: Recipe Service Interface
type RecipeService interface {
    CreateRecipe(ctx context.Context, recipe Recipe) (*Recipe, error)
    UpdateRecipe(ctx context.Context, id string, updates RecipeUpdates) error
    FindRecipes(ctx context.Context, criteria SearchCriteria) ([]Recipe, error)
    ScaleRecipe(ctx context.Context, id string, servings int) (*Recipe, error)
    DeleteRecipe(ctx context.Context, id string) error
}

// Implementation
type recipeService struct {
    repo   RecipeRepository
    media  MediaService
    events EventPublisher
}

func NewRecipeService(
    repo RecipeRepository,
    media MediaService,
    events EventPublisher,
) RecipeService {
    return &recipeService{
        repo:   repo,
        media:  media,
        events: events,
    }
}
```

**Key Domain Services:**
- `RecipeService` - Recipe CRUD, search, scaling
- `IngredientService` - Ingredient normalization, substitutions
- `AuthService` - Authentication, authorization, token management
- `UserService` - User profiles, preferences
- `MealPlanService` - Meal planning, shopping lists
- `SocialService` - Following, sharing, reviews
- `RecommendationService` - Personalized recipe suggestions

### Application Services (Orchestration Layer)

Application services orchestrate multiple domain services for complex workflows and handle cross-cutting concerns.

```go
type RecipeCreationWorkflow struct {
    recipes     RecipeService
    ingredients IngredientService
    media       MediaService
    search      SearchService
    auth        AuthService
}

func (w *RecipeCreationWorkflow) CreateRecipeFromPhoto(
    ctx context.Context,
    userID string,
    photo []byte,
) (*Recipe, error) {
    // Authenticate user
    if err := w.auth.ValidateUser(ctx, userID); err != nil {
        return nil, fmt.Errorf("authentication failed: %w", err)
    }

    // Parse recipe from photo
    parsed, err := w.media.ParseRecipeFromImage(ctx, photo)
    if err != nil {
        return nil, fmt.Errorf("photo parsing failed: %w", err)
    }

    // Normalize ingredients
    for i, ingredient := range parsed.Ingredients {
        normalized, err := w.ingredients.NormalizeIngredient(ctx, ingredient)
        if err != nil {
            // Log warning but continue
            log.Warn("failed to normalize ingredient", "ingredient", ingredient)
        } else {
            parsed.Ingredients[i] = normalized
        }
    }

    // Create recipe
    recipe, err := w.recipes.CreateRecipe(ctx, *parsed)
    if err != nil {
        return nil, fmt.Errorf("recipe creation failed: %w", err)
    }

    // Update search index (async)
    go func() {
        if err := w.search.IndexRecipe(context.Background(), recipe); err != nil {
            log.Error("failed to index recipe", "recipeID", recipe.ID, "error", err)
        }
    }()

    return recipe, nil
}
```

### Infrastructure Services (Technical Layer)

Infrastructure services handle technical concerns and external integrations.

```go
type MediaService interface {
    UploadImage(ctx context.Context, data []byte) (string, error)
    ParseRecipeFromImage(ctx context.Context, data []byte) (*Recipe, error)
    GeneratePDF(ctx context.Context, recipe Recipe) ([]byte, error)
}

type EmailService interface {
    SendWelcomeEmail(ctx context.Context, user User) error
    SendRecipeSharedNotification(ctx context.Context, to User, recipe Recipe) error
}

type PaymentService interface {
    ProcessPayment(ctx context.Context, amount int, userID string) error
    CreateSubscription(ctx context.Context, plan Plan, userID string) error
}
```

## Service Communication Patterns

### 1. Direct Interface Calls (Primary Pattern)

Most service interactions use direct method calls through interfaces.

```go
type MealPlanService struct {
    recipes RecipeService
    users   UserService
    events  EventPublisher
}

func (s *MealPlanService) CreateWeeklyPlan(
    ctx context.Context,
    userID string,
    preferences MealPlanPreferences,
) (*MealPlan, error) {
    // Get user dietary restrictions
    user, err := s.users.GetUser(ctx, userID)
    if err != nil {
        return nil, err
    }

    // Find suitable recipes
    criteria := SearchCriteria{
        DietaryRestrictions: user.DietaryRestrictions,
        MaxCookTime:        preferences.MaxCookTime,
        AvailableEquipment: user.Equipment,
    }

    recipes, err := s.recipes.FindRecipes(ctx, criteria)
    if err != nil {
        return nil, err
    }

    // Create meal plan
    plan := s.generatePlan(recipes, preferences)

    // Publish event for analytics
    s.events.Publish(ctx, MealPlanCreatedEvent{
        UserID:     userID,
        PlanID:     plan.ID,
        RecipeIDs:  plan.RecipeIDs(),
    })

    return plan, nil
}
```

### 2. Event Publishing (For Loose Coupling)

Use events for async operations and loose coupling between services.

```go
type EventPublisher interface {
    Publish(ctx context.Context, event Event) error
}

type EventSubscriber interface {
    Subscribe(eventType string, handler EventHandler)
}

// Example: Recommendation service updates when recipes are created
func (r *RecommendationService) handleRecipeCreated(ctx context.Context, event RecipeCreatedEvent) error {
    return r.updateUserRecommendations(ctx, event.AuthorID)
}

// Register during service initialization
func (r *RecommendationService) Start(subscriber EventSubscriber) {
    subscriber.Subscribe("recipe.created", r.handleRecipeCreated)
    subscriber.Subscribe("user.preferences.updated", r.handlePreferencesUpdated)
}
```

### 3. Repository Pattern (Data Access)

Each service owns its data access through repository interfaces.

```go
type RecipeRepository interface {
    Create(ctx context.Context, recipe Recipe) error
    GetByID(ctx context.Context, id string) (*Recipe, error)
    Search(ctx context.Context, criteria SearchCriteria) ([]Recipe, error)
    Update(ctx context.Context, id string, updates RecipeUpdates) error
    Delete(ctx context.Context, id string) error
}

// Implementation can be swapped for testing
type PostgresRecipeRepository struct {
    db *sql.DB
}

type InMemoryRecipeRepository struct {
    recipes map[string]Recipe
    mu      sync.RWMutex
}
```

## Dependency Management

### Service Registry Pattern

Central registry manages service initialization and dependency injection.

```go
type ServiceRegistry struct {
    services map[string]interface{}
    mu       sync.RWMutex
}

func (r *ServiceRegistry) Register(name string, service interface{}) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.services[name] = service
}

func (r *ServiceRegistry) Get(name string) (interface{}, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    service, exists := r.services[name]
    if !exists {
        return nil, fmt.Errorf("service %s not found", name)
    }
    return service, nil
}

// Initialization order matters
func InitializeServices(cfg Config) (*ServiceRegistry, error) {
    registry := NewServiceRegistry()

    // Infrastructure services first
    db := initDatabase(cfg.DatabaseURL)
    eventBus := NewEventBus()

    // Repositories
    recipeRepo := NewPostgresRecipeRepository(db)
    userRepo := NewPostgresUserRepository(db)

    // Domain services
    tokenManager := token.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiry)
    authService := NewAuthService(userRepo, tokenManager, cfg.BcryptCost)
    recipeService := NewRecipeService(recipeRepo, eventBus)
    userService := NewUserService(userRepo, eventBus)
    ingredientService := NewIngredientService(recipeRepo)

    // Application services
    mealPlanService := NewMealPlanService(recipeService, userService, eventBus)

    // Register all services
    registry.Register("auth", authService)
    registry.Register("recipes", recipeService)
    registry.Register("users", userService)
    registry.Register("mealplans", mealPlanService)

    return registry, nil
}
```

### Feature Toggle Integration

Services can be conditionally enabled based on feature flags.

```go
type FeatureToggle interface {
    IsEnabled(ctx context.Context, feature string) bool
}

func NewRecommendationService(
    recipes RecipeService,
    users UserService,
    features FeatureToggle,
) RecommendationService {
    if features.IsEnabled(context.Background(), "ai_recommendations") {
        return NewAIRecommendationService(recipes, users)
    }
    return NewBasicRecommendationService(recipes, users)
}
```

## Cross-Cutting Concerns

### Middleware Chain

All service calls can be wrapped with middleware for cross-cutting concerns.

```go
type ServiceMiddleware func(next ServiceMethod) ServiceMethod

type ServiceMethod func(ctx context.Context, req interface{}) (interface{}, error)

// Authentication middleware
func AuthMiddleware(auth AuthService) ServiceMiddleware {
    return func(next ServiceMethod) ServiceMethod {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            if err := auth.ValidateRequest(ctx, req); err != nil {
                return nil, fmt.Errorf("authentication failed: %w", err)
            }
            return next(ctx, req)
        }
    }
}

// Logging middleware
func LoggingMiddleware(logger Logger) ServiceMiddleware {
    return func(next ServiceMethod) ServiceMethod {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            start := time.Now()
            result, err := next(ctx, req)

            logger.Info("service call completed",
                "duration", time.Since(start),
                "error", err,
                "request", fmt.Sprintf("%T", req),
            )

            return result, err
        }
    }
}

// Apply middleware to service
func WithMiddleware(service interface{}, middlewares ...ServiceMiddleware) interface{} {
    // Use reflection or code generation to wrap service methods
    // This is implementation-specific but the concept remains
    return wrapServiceWithMiddleware(service, middlewares...)
}
```

### Context Propagation

Use Go context to propagate request-scoped data.

```go
type RequestContext struct {
    UserID      string
    RequestID   string
    FeatureFlags map[string]bool
    Permissions []string
}

func WithRequestContext(ctx context.Context, reqCtx RequestContext) context.Context {
    return context.WithValue(ctx, "request", reqCtx)
}

func GetRequestContext(ctx context.Context) (RequestContext, error) {
    reqCtx, ok := ctx.Value("request").(RequestContext)
    if !ok {
        return RequestContext{}, errors.New("request context not found")
    }
    return reqCtx, nil
}

// Services can access request context
func (s *RecipeService) CreateRecipe(ctx context.Context, recipe Recipe) error {
    reqCtx, err := GetRequestContext(ctx)
    if err != nil {
        return err
    }

    // Check permissions
    if !contains(reqCtx.Permissions, "recipe:create") {
        return errors.New("insufficient permissions")
    }

    // Set recipe author
    recipe.AuthorID = reqCtx.UserID

    return s.repo.Create(ctx, recipe)
}
```

## Testing Strategy

### Service Testing with Mocks

Services can be easily tested by mocking their dependencies.

```go
func TestMealPlanService_CreateWeeklyPlan(t *testing.T) {
    // Create mocks
    mockRecipes := &MockRecipeService{}
    mockUsers := &MockUserService{}
    mockEvents := &MockEventPublisher{}

    // Setup expectations
    mockUsers.On("GetUser", mock.Anything, "user123").Return(&User{
        ID: "user123",
        DietaryRestrictions: []string{"vegetarian"},
        Equipment: []string{"oven", "stovetop"},
    }, nil)

    mockRecipes.On("FindRecipes", mock.Anything, mock.MatchedBy(func(criteria SearchCriteria) bool {
        return contains(criteria.DietaryRestrictions, "vegetarian")
    })).Return([]Recipe{
        {ID: "recipe1", Name: "Veggie Pasta"},
        {ID: "recipe2", Name: "Lentil Soup"},
    }, nil)

    // Create service
    service := NewMealPlanService(mockRecipes, mockUsers, mockEvents)

    // Test
    plan, err := service.CreateWeeklyPlan(context.Background(), "user123", MealPlanPreferences{
        MaxCookTime: 30,
    })

    // Assertions
    assert.NoError(t, err)
    assert.NotNil(t, plan)
    assert.Len(t, plan.Meals, 7) // One week

    // Verify mocks
    mockUsers.AssertExpectations(t)
    mockRecipes.AssertExpectations(t)
}
```

### Integration Testing

Test service interactions with real dependencies.

```go
func TestRecipeWorkflow_Integration(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)

    // Create real services with test database
    recipeRepo := NewPostgresRecipeRepository(db)
    ingredientRepo := NewPostgresIngredientRepository(db)

    recipeService := NewRecipeService(recipeRepo, NewEventBus())
    ingredientService := NewIngredientService(ingredientRepo)

    workflow := NewRecipeCreationWorkflow(
        recipeService,
        ingredientService,
        &MockMediaService{}, // Still mock external services
        &MockAuthService{},
    )

    // Test the full workflow
    recipe, err := workflow.CreateRecipeFromPhoto(
        context.Background(),
        "user123",
        testPhotoData,
    )

    assert.NoError(t, err)
    assert.NotEmpty(t, recipe.ID)

    // Verify data was persisted
    saved, err := recipeService.GetRecipe(context.Background(), recipe.ID)
    assert.NoError(t, err)
    assert.Equal(t, recipe.Name, saved.Name)
}
```

## Benefits of This Architecture

### 1. Development Velocity
- **Fast Compilation**: Single binary with no network calls between services
- **Easy Debugging**: Full stack traces across service boundaries
- **Simple Deployment**: One binary, one database, minimal configuration
- **Hot Reloading**: Entire application restarts quickly during development

### 2. Operational Simplicity
- **Single Point of Failure**: Easier to monitor and troubleshoot
- **No Service Discovery**: No complex networking or service mesh requirements
- **Simplified Logging**: Centralized logs with correlated request IDs
- **Easy Backup**: Single database to backup and restore

### 3. Performance
- **Zero Serialization**: Direct method calls with native Go types
- **Shared Memory**: Services can share data structures efficiently
- **Connection Pooling**: Single connection pool shared across services
- **CPU Cache Locality**: Related operations execute in same process

### 4. Flexibility for Future Evolution
- **Service Extraction**: Clean interfaces make it easy to extract services later
- **A/B Testing**: Feature toggles allow gradual rollout of new implementations
- **Technology Migration**: Can replace service implementations without changing interfaces
- **Microservice Migration Path**: If needed, services can be extracted to separate processes

## Conclusion

This service architecture provides the modularity and testing benefits of microservices while maintaining the simplicity and performance characteristics of a monolithic deployment. The key insight is that **monolith doesn't mean monolithic code** - we achieve service benefits through clean interfaces, dependency injection, and careful separation of concerns while keeping everything in a single deployable unit.

The architecture supports Recipe Hub's mission to be "the most feature rich and crash resistant recipe application" by prioritizing simplicity, performance, and maintainability over premature distribution complexity.
