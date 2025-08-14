package search

import (
	"context"
	"database/sql"
	"embed"
	"html/template"
	"net/http"
)

//go:embed templates/*.html
var templateFS embed.FS

type SearchPlugin struct {
	name        string
	version     string
	description string
	enabled     bool
	
	service    *SearchService
	repository *SearchRepository
	deps       Dependencies
	templates  *template.Template
}

// Dependencies interface (imported from main package)
type Dependencies interface {
	Database() *sql.DB
	Templates() *template.Template
	Logger() Logger
	EventBus() EventPublisher
	Cache() Cache
	Config() Config
}

type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
}

type EventPublisher interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(eventType string, handler EventHandler)
}

type Event struct {
	Type string
	Data map[string]interface{}
}

type EventHandler func(ctx context.Context, event Event) error

type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
	Delete(key string)
}

type Config interface {
	Get(key string) interface{}
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
}

type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

func NewSearchPlugin() *SearchPlugin {
	return &SearchPlugin{
		name:        "recipe-search",
		version:     "1.0.0",
		description: "Full-text recipe search with faceted filtering",
		enabled:     true,
	}
}

// Plugin interface implementation

func (p *SearchPlugin) Name() string        { return p.name }
func (p *SearchPlugin) Version() string     { return p.version }
func (p *SearchPlugin) Description() string { return p.description }

func (p *SearchPlugin) Initialize(ctx context.Context, deps Dependencies) error {
	p.deps = deps
	
	// Initialize repository and service
	p.repository = NewSearchRepository(deps.Database())
	p.service = NewSearchService(p.repository, deps.Logger())
	
	// Parse plugin-specific templates
	templates, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return err
	}
	p.templates = templates
	
	// Create search tables
	if err := p.repository.CreateTables(ctx); err != nil {
		return err
	}
	
	deps.Logger().Info("Search plugin initialized", "version", p.version)
	return nil
}

func (p *SearchPlugin) Start(ctx context.Context) error {
	// Subscribe to recipe events
	p.deps.EventBus().Subscribe("recipe.created", p.handleRecipeCreated)
	p.deps.EventBus().Subscribe("recipe.updated", p.handleRecipeUpdated)
	p.deps.EventBus().Subscribe("recipe.deleted", p.handleRecipeDeleted)
	
	p.deps.Logger().Info("Search plugin started")
	return nil
}

func (p *SearchPlugin) Stop(ctx context.Context) error {
	p.deps.Logger().Info("Search plugin stopped")
	return nil
}

func (p *SearchPlugin) HealthCheck(ctx context.Context) error {
	// Check if search tables exist
	return p.repository.HealthCheck(ctx)
}

func (p *SearchPlugin) Configure(config map[string]interface{}) error {
	if val, ok := config["enabled"].(bool); ok {
		p.enabled = val
	}
	
	if val, ok := config["max_results"].(int); ok {
		p.service.maxResults = val
	}
	
	return nil
}

// FeaturePlugin interface implementation

func (p *SearchPlugin) Routes() []Route {
	return []Route{
		{Method: "GET", Path: "/search", Handler: p.handleSearchPage},
		{Method: "GET", Path: "/api/search", Handler: p.handleSearchAPI},
		{Method: "POST", Path: "/api/search/reindex", Handler: p.handleReindex},
	}
}

func (p *SearchPlugin) IsEnabled(ctx context.Context) bool {
	return p.enabled
}

func (p *SearchPlugin) RequiredServices() []string {
	return []string{"database", "event_bus"}
}

// Event handlers

func (p *SearchPlugin) handleRecipeCreated(ctx context.Context, event Event) error {
	recipeID, ok := event.Data["recipe_id"].(int)
	if !ok {
		return nil
	}
	
	p.deps.Logger().Debug("Indexing new recipe", "recipe_id", recipeID)
	return p.service.IndexRecipe(ctx, recipeID)
}

func (p *SearchPlugin) handleRecipeUpdated(ctx context.Context, event Event) error {
	recipeID, ok := event.Data["recipe_id"].(int)
	if !ok {
		return nil
	}
	
	p.deps.Logger().Debug("Reindexing updated recipe", "recipe_id", recipeID)
	return p.service.ReindexRecipe(ctx, recipeID)
}

func (p *SearchPlugin) handleRecipeDeleted(ctx context.Context, event Event) error {
	recipeID, ok := event.Data["recipe_id"].(int)
	if !ok {
		return nil
	}
	
	p.deps.Logger().Debug("Removing recipe from index", "recipe_id", recipeID)
	return p.service.RemoveFromIndex(ctx, recipeID)
}

// HTTP handlers

func (p *SearchPlugin) handleSearchPage(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	filters := p.parseFilters(r)
	
	results, facets, err := p.service.Search(r.Context(), query, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	data := struct {
		Query   string
		Results []SearchResult
		Facets  map[string][]FacetValue
		Filters map[string][]string
	}{
		Query:   query,
		Results: results,
		Facets:  facets,
		Filters: filters,
	}
	
	p.templates.ExecuteTemplate(w, "search.html", data)
}

func (p *SearchPlugin) handleSearchAPI(w http.ResponseWriter, r *http.Request) {
	// API endpoint for AJAX/HTMX requests
	query := r.URL.Query().Get("q")
	filters := p.parseFilters(r)
	
	results, _, err := p.service.Search(r.Context(), query, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	// Return partial HTML for HTMX
	w.Header().Set("Content-Type", "text/html")
	p.templates.ExecuteTemplate(w, "search_results.html", results)
}

func (p *SearchPlugin) handleReindex(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	go func() {
		if err := p.service.ReindexAll(context.Background()); err != nil {
			p.deps.Logger().Error("Reindex failed", "error", err)
		}
	}()
	
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Reindexing started"))
}

func (p *SearchPlugin) parseFilters(r *http.Request) map[string][]string {
	filters := make(map[string][]string)
	
	// Parse dietary filters
	if dietary := r.URL.Query()["dietary"]; len(dietary) > 0 {
		filters["dietary"] = dietary
	}
	
	// Parse category filters
	if categories := r.URL.Query()["category"]; len(categories) > 0 {
		filters["category"] = categories
	}
	
	// Parse time filters
	if maxTime := r.URL.Query().Get("max_time"); maxTime != "" {
		filters["max_time"] = []string{maxTime}
	}
	
	return filters
}