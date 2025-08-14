package main

import (
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"sync"
)

// Core plugin interfaces

type Plugin interface {
	// Metadata
	Name() string
	Version() string
	Description() string

	// Lifecycle
	Initialize(ctx context.Context, deps Dependencies) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error

	// Health
	HealthCheck(ctx context.Context) error

	// Configuration
	Configure(config map[string]interface{}) error
}

type FeaturePlugin interface {
	Plugin

	// HTTP routing
	Routes() []Route

	// Feature toggle support
	IsEnabled(ctx context.Context) bool

	// Dependencies this plugin requires
	RequiredServices() []string
}

type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

// Dependencies provided to plugins

type Dependencies interface {
	// Core services
	Database() *sql.DB
	Templates() *template.Template
	Logger() Logger

	// Domain services
	RecipeService() RecipeService
	UserService() UserService
	IngredientService() IngredientService

	// Infrastructure
	EventBus() EventPublisher
	Cache() Cache
	Config() Config
}

// Simple logger interface
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
}

// Event publisher interface
type EventPublisher interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(eventType string, handler EventHandler)
}

type Event struct {
	Type string
	Data map[string]interface{}
}

type EventHandler func(ctx context.Context, event Event) error

// Cache interface
type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
	Delete(key string)
}

// Config interface
type Config interface {
	Get(key string) interface{}
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
}

// Plugin Registry

type PluginRegistry struct {
	plugins map[string]FeaturePlugin
	mu      sync.RWMutex
}

func NewPluginRegistry() *PluginRegistry {
	return &PluginRegistry{
		plugins: make(map[string]FeaturePlugin),
	}
}

func (r *PluginRegistry) Register(plugin FeaturePlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.plugins[plugin.Name()]; exists {
		return fmt.Errorf("plugin %s already registered", plugin.Name())
	}

	r.plugins[plugin.Name()] = plugin
	return nil
}

func (r *PluginRegistry) InitializeAll(ctx context.Context, deps Dependencies) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for name, plugin := range r.plugins {
		if err := plugin.Initialize(ctx, deps); err != nil {
			return fmt.Errorf("failed to initialize plugin %s: %w", name, err)
		}
	}
	return nil
}

func (r *PluginRegistry) StartAll(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for name, plugin := range r.plugins {
		if !plugin.IsEnabled(ctx) {
			continue
		}
		
		if err := plugin.Start(ctx); err != nil {
			return fmt.Errorf("failed to start plugin %s: %w", name, err)
		}
	}
	return nil
}

func (r *PluginRegistry) StopAll(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for name, plugin := range r.plugins {
		if err := plugin.Stop(ctx); err != nil {
			// Log error but continue stopping other plugins
			fmt.Printf("Error stopping plugin %s: %v\n", name, err)
		}
	}
	return nil
}

func (r *PluginRegistry) MountRoutes(mux *http.ServeMux) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, plugin := range r.plugins {
		if !plugin.IsEnabled(context.Background()) {
			continue
		}

		for _, route := range plugin.Routes() {
			pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
			mux.HandleFunc(pattern, route.Handler)
		}
	}
}

func (r *PluginRegistry) GetPlugin(name string) (FeaturePlugin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	plugin, exists := r.plugins[name]
	return plugin, exists
}

// Default dependencies implementation

type DefaultDependencies struct {
	db         *sql.DB
	templates  *template.Template
	logger     Logger
	eventBus   EventPublisher
	cache      Cache
	config     Config
}

func NewDefaultDependencies(db *sql.DB, templates *template.Template) *DefaultDependencies {
	return &DefaultDependencies{
		db:        db,
		templates: templates,
		logger:    &ConsoleLogger{},
		eventBus:  NewSimpleEventBus(),
		cache:     NewMemoryCache(),
		config:    NewMapConfig(),
	}
}

func (d *DefaultDependencies) Database() *sql.DB               { return d.db }
func (d *DefaultDependencies) Templates() *template.Template   { return d.templates }
func (d *DefaultDependencies) Logger() Logger                  { return d.logger }
func (d *DefaultDependencies) EventBus() EventPublisher        { return d.eventBus }
func (d *DefaultDependencies) Cache() Cache                    { return d.cache }
func (d *DefaultDependencies) Config() Config                  { return d.config }
func (d *DefaultDependencies) RecipeService() RecipeService    { return nil } // Simplified for prototype
func (d *DefaultDependencies) UserService() UserService        { return nil }
func (d *DefaultDependencies) IngredientService() IngredientService { return nil }

// Simple implementations for prototype

type ConsoleLogger struct{}

func (l *ConsoleLogger) Info(msg string, args ...interface{}) {
	fmt.Printf("[INFO] "+msg+"\n", args...)
}

func (l *ConsoleLogger) Error(msg string, args ...interface{}) {
	fmt.Printf("[ERROR] "+msg+"\n", args...)
}

func (l *ConsoleLogger) Debug(msg string, args ...interface{}) {
	fmt.Printf("[DEBUG] "+msg+"\n", args...)
}

type SimpleEventBus struct {
	handlers map[string][]EventHandler
	mu       sync.RWMutex
}

func NewSimpleEventBus() *SimpleEventBus {
	return &SimpleEventBus{
		handlers: make(map[string][]EventHandler),
	}
}

func (e *SimpleEventBus) Publish(ctx context.Context, event Event) error {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if handlers, ok := e.handlers[event.Type]; ok {
		for _, handler := range handlers {
			go handler(ctx, event) // Async for simplicity
		}
	}
	return nil
}

func (e *SimpleEventBus) Subscribe(eventType string, handler EventHandler) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.handlers[eventType] = append(e.handlers[eventType], handler)
}

type MemoryCache struct {
	data map[string]interface{}
	mu   sync.RWMutex
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		data: make(map[string]interface{}),
	}
}

func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.data[key]
	return val, ok
}

func (c *MemoryCache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

type MapConfig struct {
	data map[string]interface{}
	mu   sync.RWMutex
}

func NewMapConfig() *MapConfig {
	return &MapConfig{
		data: make(map[string]interface{}),
	}
}

func (c *MapConfig) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data[key]
}

func (c *MapConfig) GetString(key string) string {
	if val, ok := c.Get(key).(string); ok {
		return val
	}
	return ""
}

func (c *MapConfig) GetInt(key string) int {
	if val, ok := c.Get(key).(int); ok {
		return val
	}
	return 0
}

func (c *MapConfig) GetBool(key string) bool {
	if val, ok := c.Get(key).(bool); ok {
		return val
	}
	return false
}