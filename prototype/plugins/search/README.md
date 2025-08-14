# Recipe Search Plugin

## Overview

The Recipe Search Plugin provides full-text recipe search with faceted filtering capabilities. It demonstrates the plugin architecture by implementing a self-contained search feature that can be enabled/disabled without affecting the core application.

## Architecture Decisions

### 1. **Plugin Isolation**
- All search functionality is contained within the `/plugins/search/` directory
- Uses embedded templates specific to search UI
- Manages its own database tables with `search_` prefix
- No direct dependencies on other plugins

### 2. **Search Implementation**
- **SQLite Full-Text Search**: Uses LIKE queries for simplicity (production would use PostgreSQL GIN indexes)
- **Token-Based Matching**: Breaks queries into tokens for flexible matching
- **Faceted Search**: Provides category, dietary, and time-based filtering
- **Real-time Indexing**: Listens to recipe events for automatic index updates

### 3. **Data Model**
```sql
search_indices
├── recipe_id (FK to recipes)
├── content (concatenated searchable text)
├── tokens (space-separated tokens)
└── timestamps

search_metadata
├── recipe_id (FK to recipes)
├── category
├── cook_time
└── dietary_flags
```

### 4. **Event-Driven Updates**
The plugin subscribes to recipe lifecycle events:
- `recipe.created` → Index new recipe
- `recipe.updated` → Reindex recipe
- `recipe.deleted` → Remove from index

## Features Demonstrated

### 1. **Plugin Interface Implementation**
Shows how to implement all required plugin methods:
```go
func (p *SearchPlugin) Initialize(ctx context.Context, deps Dependencies) error
func (p *SearchPlugin) Start(ctx context.Context) error
func (p *SearchPlugin) Stop(ctx context.Context) error
func (p *SearchPlugin) HealthCheck(ctx context.Context) error
func (p *SearchPlugin) Configure(config map[string]interface{}) error
```

### 2. **Route Registration**
Demonstrates plugin-specific routes:
- `GET /search` - Main search page
- `GET /api/search` - AJAX/HTMX endpoint
- `POST /api/search/reindex` - Admin reindex trigger

### 3. **Dependency Injection**
Shows how plugins receive and use dependencies:
- Database connection
- Logger
- Event bus
- Configuration

### 4. **Template Management**
- Embeds plugin-specific templates
- Renders search UI independently
- Supports partial template rendering for HTMX

## Code Structure

```
search/
├── plugin.go       # Plugin interface implementation
├── service.go      # Business logic (tokenization, scoring)
├── repository.go   # Data access layer
├── README.md       # This file
└── templates/
    ├── search.html         # Main search page
    └── search_results.html # Results partial
```

### Key Components

#### Plugin.go
- Implements FeaturePlugin interface
- Manages plugin lifecycle
- Routes HTTP requests to handlers
- Subscribes to events

#### Service.go
- Tokenizes search queries
- Builds search content from recipes
- Manages search scoring
- Handles reindexing logic

#### Repository.go
- Manages search tables
- Executes search queries
- Calculates facets
- Handles index updates

## Usage

### 1. **Basic Search**
```
GET /search?q=chicken+pasta
```
Searches for recipes containing "chicken" OR "pasta" tokens.

### 2. **Filtered Search**
```
GET /search?q=chicken&dietary=vegetarian&max_time=30
```
Searches for vegetarian chicken recipes under 30 minutes.

### 3. **Faceted Filtering**
```
GET /search?category=Main+Dish&category=Appetizer
```
Shows only main dishes and appetizers.

### 4. **Reindexing**
```
POST /api/search/reindex
```
Triggers full reindex of all recipes (async).

## Configuration

The plugin supports runtime configuration:

```go
config := map[string]interface{}{
    "enabled": true,
    "max_results": 50,
}
plugin.Configure(config)
```

## Testing Approach

### Unit Tests
```go
func TestSearchService_Tokenize(t *testing.T)
func TestSearchService_BuildSearchContent(t *testing.T)
func TestSearchRepository_Search(t *testing.T)
```

### Integration Tests
```go
func TestSearchPlugin_EndToEnd(t *testing.T)
func TestSearchPlugin_EventHandling(t *testing.T)
```

## Performance Considerations

1. **Indexing**: Async indexing prevents blocking recipe creation
2. **Caching**: Results could be cached (not implemented in prototype)
3. **Pagination**: Would add limit/offset for large result sets
4. **Batch Updates**: Reindex processes recipes in batches

## Future Enhancements

1. **Advanced Search**
   - Boolean operators (AND, OR, NOT)
   - Phrase matching ("exact phrase")
   - Wildcard support

2. **Better Ranking**
   - TF-IDF scoring
   - Boost recent recipes
   - User preference learning

3. **Search Suggestions**
   - Autocomplete
   - "Did you mean?" corrections
   - Popular searches

4. **Production Features**
   - PostgreSQL full-text search
   - Elasticsearch integration option
   - Search analytics

## Lessons Learned

1. **Plugin Boundaries**: Clear interfaces make plugins truly independent
2. **Event System**: Async events prevent plugin coupling
3. **Template Embedding**: Keeps plugins self-contained
4. **Configuration**: Runtime config allows A/B testing
5. **Health Checks**: Essential for monitoring plugin status

## Development Workflow

1. **Create Plugin Structure**
   ```bash
   mkdir -p plugins/search/templates
   ```

2. **Implement Interfaces**
   - Start with minimal Plugin interface
   - Add FeaturePlugin methods
   - Implement business logic

3. **Add Templates**
   - Create embedded templates
   - Design minimal UI
   - Support progressive enhancement

4. **Test in Isolation**
   - Unit test services
   - Mock dependencies
   - Verify event handling

5. **Integrate**
   - Register with plugin registry
   - Test with main app
   - Verify no conflicts

This search plugin serves as a template for building other Recipe Hub features as plugins, demonstrating best practices for plugin development within the monolith architecture.