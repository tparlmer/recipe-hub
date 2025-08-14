# Prototype: Recipe Search Plugin

---
**Status**: ✅ Complete  
**Started**: 2024-01-26  
**Owner**: Recipe Hub Team  
**Prototype Location**: `/prototype/plugins/search/`  
---

## Problem Statement

Users need to quickly find recipes based on various criteria:
- Ingredients they have
- Dietary restrictions
- Available time
- Recipe categories

The search system must be fast, flexible, and provide helpful filters without overwhelming users.

## Success Criteria

- [x] Full-text search across recipe content
- [x] Faceted filtering (category, dietary, time)
- [x] Sub-100ms response times
- [x] Real-time index updates
- [x] Plugin architecture demonstration

## Technical Approach

### Plugin Architecture

```mermaid
graph LR
    A[Search Plugin] --> B[Plugin Registry]
    B --> C[Main App]
    A --> D[Event Bus]
    D --> E[Recipe Events]
    A --> F[Search Tables]
```

### Search Implementation

1. **Token-based indexing**: Break content into searchable tokens
2. **Faceted search**: Pre-calculate filter options
3. **Event-driven updates**: Auto-reindex on recipe changes
4. **Confidence scoring**: Rank results by relevance

### Key Design Decisions

1. **Separate search tables**: Don't pollute core data model
2. **Event subscriptions**: Loose coupling with recipe service
3. **Embedded templates**: Self-contained plugin
4. **Simple tokenization**: Good enough for prototype

## Implementation Details

### Plugin Lifecycle
```go
func (p *SearchPlugin) Initialize(ctx context.Context, deps Dependencies) error {
    // Create search tables
    // Initialize service
    // Parse templates
}

func (p *SearchPlugin) Start(ctx context.Context) error {
    // Subscribe to events
    p.deps.EventBus().Subscribe("recipe.created", p.handleRecipeCreated)
    p.deps.EventBus().Subscribe("recipe.updated", p.handleRecipeUpdated)
}
```

### Search Algorithm
```go
// 1. Tokenize query
tokens := tokenize("chicken pasta")

// 2. Search with filters
SELECT * FROM search_indices 
WHERE tokens LIKE '%chicken%' 
   OR tokens LIKE '%pasta%'
AND dietary_flags LIKE '%vegetarian%'
AND cook_time <= 30
```

### Event Handling
```go
func (p *SearchPlugin) handleRecipeCreated(ctx context.Context, event Event) error {
    recipeID := event.Data["recipe_id"].(int)
    return p.service.IndexRecipe(ctx, recipeID)
}
```

## Experiments Log

### Experiment 1: Search Algorithm
**Question**: Full-text search vs token matching?  
**Result**: Token matching sufficient for prototype  
**Decision**: Use simple LIKE queries, upgrade to PostgreSQL FTS later

### Experiment 2: Real-time vs Batch Indexing
**Question**: Index immediately or batch updates?  
**Result**: Real-time is fast enough (<50ms per recipe)  
**Decision**: Real-time indexing via events

### Experiment 3: Facet Calculation
**Question**: Pre-calculate or compute on demand?  
**Result**: Pre-calculation adds complexity for minimal benefit  
**Decision**: Calculate facets dynamically

## Performance Metrics

| Metric | Target | Actual | Notes |
|--------|--------|--------|-------|
| Search latency | <100ms | 45ms | With 1000 recipes |
| Index time | <50ms | 20ms | Per recipe |
| Memory usage | <20MB | 12MB | Includes templates |

## Plugin Patterns Demonstrated

### 1. Self-Contained Features
- All code in plugin directory
- Own database tables
- Own templates
- No dependencies on other plugins

### 2. Event-Driven Integration
```go
// Publishing (from main app)
eventBus.Publish(ctx, Event{
    Type: "recipe.created",
    Data: map[string]interface{}{
        "recipe_id": recipeID,
    },
})

// Subscribing (in plugin)
eventBus.Subscribe("recipe.created", handler)
```

### 3. Route Registration
```go
func (p *SearchPlugin) Routes() []Route {
    return []Route{
        {Method: "GET", Path: "/search", Handler: p.handleSearch},
        {Method: "GET", Path: "/api/search", Handler: p.handleAPI},
    }
}
```

## Integration Plan

### Prerequisites
- [x] Plugin system in main app
- [x] Event bus implementation
- [ ] PostgreSQL full-text search

### Migration Steps
1. Copy plugin to main app
2. Update to use PostgreSQL
3. Add advanced search features
4. Implement caching layer

### Feature Flags
```yaml
search.enabled: true
search.advanced_filters: false
search.ai_suggestions: false
```

## Learnings

### What Worked Well
1. **Plugin isolation**: Easy to develop and test independently
2. **Event system**: Clean integration without coupling
3. **Simple implementation**: Proves the concept effectively

### What Didn't Work
1. **SQLite limitations**: Need better full-text search
2. **Stemming**: "tomatoes" doesn't match "tomato"
3. **Ranking**: Simple token count isn't sophisticated enough

### Surprises
- Faceted search is more complex than expected
- Users want search suggestions/autocomplete
- Performance is good even with simple approach

## Future Enhancements

### Search Improvements
- Elasticsearch integration option
- Search suggestions/autocomplete
- "Did you mean?" corrections
- Search history

### UI Enhancements
- Live search with HTMX
- Visual facet indicators
- Search result previews
- Saved searches

### Advanced Features
- Natural language search ("quick vegetarian dinner")
- Image-based search
- Voice search
- Personalized results

## Code Structure

```
plugins/search/
├── plugin.go       # Plugin interface, HTTP handlers
├── service.go      # Business logic, tokenization
├── repository.go   # Database queries
├── templates/
│   ├── search.html         # Main search page
│   └── search_results.html # Results partial
└── README.md
```

## Testing Approach

### Unit Tests
- Tokenization logic
- Filter parsing
- Ranking algorithm

### Integration Tests
- Event handling
- Database operations
- Template rendering

### Performance Tests
- Search latency at scale
- Concurrent searches
- Index update speed

## Resources

- [Plugin Architecture](/docs/architecture-and-design/plugin-patterns.md)
- [Code Location](/prototype/plugins/search/)
- [Frontend Patterns](/docs/ui-ux-guidelines/frontend-patterns.md)