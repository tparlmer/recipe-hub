# Recipe Hub Plugin System

## Overview

The Recipe Hub plugin system enables rapid feature development through self-contained, pluggable modules. Each feature is developed as a plugin that can be enabled, disabled, or replaced without affecting the core application.

## Quick Start

### Creating a New Plugin

1. **Create plugin directory structure:**
   ```bash
   mkdir -p plugins/your-feature/templates
   ```

2. **Implement the plugin interface:**
   ```go
   package yourfeature

   type YourPlugin struct {
       name    string
       version string
       enabled bool
       deps    Dependencies
   }

   func NewYourPlugin() FeaturePlugin {
       return &YourPlugin{
           name:    "your-feature",
           version: "1.0.0",
           enabled: true,
       }
   }
   ```

3. **Register with the system:**
   ```go
   // In main.go
   registry.Register(yourfeature.NewYourPlugin())
   ```

## Plugin Architecture

### Core Interfaces

Every plugin must implement:
- `Plugin` - Base lifecycle management
- `FeaturePlugin` - HTTP routing and feature toggles

### Plugin Lifecycle

1. **Initialize** - Set up dependencies, create tables
2. **Start** - Subscribe to events, start background tasks
3. **Stop** - Clean shutdown, release resources

### Dependencies

Plugins receive standardized dependencies:
- Database connection
- Template engine
- Logger
- Event bus
- Cache
- Configuration

## Available Plugins

### Search Plugin (`/plugins/search/`)
Full-text recipe search with faceted filtering.
- **Routes**: `/search`, `/api/search`
- **Features**: Token matching, facets, real-time indexing
- **Tables**: `search_indices`, `search_metadata`

### Meal Planning Plugin (Coming Soon)
Weekly meal planning with drag-and-drop calendar.
- **Routes**: `/meal-plan`, `/api/meal-plan`
- **Features**: Calendar view, shopping list generation
- **Tables**: `mealplan_plans`, `mealplan_meals`

### Shopping List Plugin (Coming Soon)
Smart shopping list generation from recipes.
- **Routes**: `/shopping-list`, `/api/shopping-list`
- **Features**: Store integration, quantity aggregation
- **Tables**: `shopping_lists`, `shopping_items`

## Development Guidelines

### 1. Plugin Isolation
- All code in `/plugins/[name]/`
- No imports between plugins
- Communication only through events

### 2. Database Conventions
- Prefix tables with plugin name
- Foreign keys to core tables only
- Manage own migrations

### 3. Template Management
- Embed templates in plugin
- Use plugin-specific layouts
- Support partial rendering

### 4. Event Handling
- Subscribe in Start()
- Handle events asynchronously
- Don't block core operations

### 5. Configuration
- Support runtime toggles
- Document all options
- Provide sensible defaults

## Testing Plugins

### Unit Tests
```go
func TestPlugin_Initialize(t *testing.T)
func TestPlugin_Routes(t *testing.T)
func TestPlugin_EventHandling(t *testing.T)
```

### Integration Tests
```go
func TestPlugin_WithRealDatabase(t *testing.T)
func TestPlugin_WithOtherPlugins(t *testing.T)
```

## Plugin Communication

### Events
Plugins communicate through events:
```go
// Publishing
deps.EventBus().Publish(ctx, Event{
    Type: "recipe.created",
    Data: map[string]interface{}{
        "recipe_id": 123,
    },
})

// Subscribing
deps.EventBus().Subscribe("recipe.created", handler)
```

### Shared Data
Access core data through services:
```go
recipe := deps.RecipeService().GetRecipe(ctx, id)
```

## Best Practices

1. **Start Simple** - Basic functionality first
2. **Document Everything** - Clear README for each plugin
3. **Handle Errors** - Graceful degradation
4. **Performance** - Consider async operations
5. **Security** - Validate all inputs

## Debugging

### Enable debug logging:
```go
plugin.Configure(map[string]interface{}{
    "debug": true,
})
```

### Check plugin status:
```go
err := plugin.HealthCheck(ctx)
```

### Monitor events:
```go
deps.EventBus().Subscribe("*", debugHandler)
```

## Future Enhancements

- Plugin marketplace
- Dynamic loading/unloading
- Plugin dependencies
- Version management
- Plugin UI framework

## Contributing

1. Follow the plugin template
2. Include comprehensive tests
3. Document all features
4. Add example usage
5. Update this README

The plugin system enables Recipe Hub to grow organically while maintaining code quality and system stability.