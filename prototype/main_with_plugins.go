package main

import (
	"context"
	"database/sql"
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed schema.sql
var schemaSQL string

//go:embed seed.sql
var seedSQL string

type Server struct {
	db             *sql.DB
	templates      *template.Template
	pluginRegistry *PluginRegistry
	eventBus       EventPublisher
}

// Domain models remain the same
type Recipe struct {
	ID          int
	Title       string
	Description string
	CreatedAt   time.Time
	Ingredients []RecipeIngredient
}

type RecipeIngredient struct {
	ID                     int
	RecipeID               int
	IngredientID           *int
	RawText                string
	ParsedQuantity         string
	ParsedUnit             string
	ParsedPreparation      string
	ParsedIngredientName   string
	ConfidenceScore        float64
	NeedsReview            bool
	OrderInRecipe          int
	MappedIngredientName   string
}

type Ingredient struct {
	ID                 int
	Name               string
	Category           string
	BaseIngredientID   *int
	Description        string
	NutritionalCategory string
	IsVegetarian       bool
	IsVegan            bool
}

func main() {
	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Parse templates
	funcMap := template.FuncMap{
		"mul": func(a, b float64) float64 {
			return a * b
		},
	}

	templates, err := template.New("").Funcs(funcMap).ParseFS(templateFS, "templates/*.html")
	if err != nil {
		log.Fatal("Failed to parse templates:", err)
	}

	// Create plugin registry and dependencies
	registry := NewPluginRegistry()
	eventBus := NewSimpleEventBus()
	
	deps := &DefaultDependencies{
		db:        db,
		templates: templates,
		logger:    &ConsoleLogger{},
		eventBus:  eventBus,
		cache:     NewMemoryCache(),
		config:    NewMapConfig(),
	}

	// Create server
	server := &Server{
		db:             db,
		templates:      templates,
		pluginRegistry: registry,
		eventBus:       eventBus,
	}

	// Register plugins
	// For now, we'll comment this out since we need to fix the import
	// searchPlugin := search.NewSearchPlugin()
	// registry.Register(searchPlugin)

	// Initialize all plugins
	ctx := context.Background()
	if err := registry.InitializeAll(ctx, deps); err != nil {
		log.Fatal("Failed to initialize plugins:", err)
	}

	// Start all plugins
	if err := registry.StartAll(ctx); err != nil {
		log.Fatal("Failed to start plugins:", err)
	}

	// Setup HTTP routes
	mux := http.NewServeMux()
	
	// Core routes
	mux.HandleFunc("/", server.handleHome)
	mux.HandleFunc("/recipes", server.handleRecipes)
	mux.HandleFunc("/recipes/new", server.handleNewRecipe)
	mux.HandleFunc("/recipes/create", server.handleCreateRecipe)
	mux.HandleFunc("/recipes/view/", server.handleViewRecipe)
	mux.HandleFunc("/ingredients", server.handleIngredients)
	mux.HandleFunc("/ingredients/search", server.handleIngredientSearch)
	mux.HandleFunc("/ingredients/map", server.handleMapIngredient)
	
	// Mount plugin routes
	registry.MountRoutes(mux)

	// Start server
	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down server...")
		
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		
		// Stop all plugins
		registry.StopAll(shutdownCtx)
		
		// Shutdown HTTP server
		srv.Shutdown(shutdownCtx)
	}()

	log.Println("Server starting on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./recipes.db")
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, err
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM ingredients").Scan(&count)
	if err != nil || count == 0 {
		if _, err := db.Exec(seedSQL); err != nil {
			return nil, err
		}
		log.Println("Database seeded with sample data")
	}

	return db, nil
}

// Core handlers
func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	data := struct {
		PluginsEnabled []string
	}{
		PluginsEnabled: s.getEnabledPlugins(),
	}
	s.templates.ExecuteTemplate(w, "home.html", data)
}

func (s *Server) getEnabledPlugins() []string {
	// This would list all enabled plugins
	return []string{}
}

func (s *Server) handleCreateRecipe(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/recipes/new", http.StatusSeeOther)
		return
	}

	title := r.FormValue("title")
	description := r.FormValue("description")
	ingredientsRaw := r.FormValue("ingredients")

	tx, err := s.db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO recipes (title, description, created_at) 
		VALUES (?, ?, ?)
	`, title, description, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	recipeID, _ := result.LastInsertId()

	// Parse and insert ingredients
	ingredients := strings.Split(ingredientsRaw, "\n")
	for i, ingredient := range ingredients {
		ingredient = strings.TrimSpace(ingredient)
		if ingredient == "" {
			continue
		}

		parsed := parseIngredientLine(ingredient)
		ingredientID, confidence := s.findBestIngredientMatch(parsed.ingredientName)

		_, err = tx.Exec(`
			INSERT INTO recipe_ingredients (
				recipe_id, ingredient_id, raw_text, 
				parsed_quantity, parsed_unit, parsed_preparation, parsed_ingredient_name,
				confidence_score, needs_review, order_in_recipe
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, recipeID, ingredientID, ingredient,
			parsed.quantity, parsed.unit, parsed.preparation, parsed.ingredientName,
			confidence, confidence < 0.6, i+1)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	tx.Commit()
	
	// Publish recipe created event
	s.eventBus.Publish(context.Background(), Event{
		Type: "recipe.created",
		Data: map[string]interface{}{
			"recipe_id": int(recipeID),
			"title":     title,
		},
	})

	http.Redirect(w, r, "/recipes", http.StatusSeeOther)
}

// The rest of the handlers remain the same...
func (s *Server) handleRecipes(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`
		SELECT id, title, description, created_at 
		FROM recipes 
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var recipes []Recipe
	for rows.Next() {
		var r Recipe
		err := rows.Scan(&r.ID, &r.Title, &r.Description, &r.CreatedAt)
		if err != nil {
			continue
		}
		recipes = append(recipes, r)
	}

	s.templates.ExecuteTemplate(w, "recipes.html", recipes)
}

func (s *Server) handleNewRecipe(w http.ResponseWriter, r *http.Request) {
	s.templates.ExecuteTemplate(w, "new_recipe.html", nil)
}

func (s *Server) handleViewRecipe(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/recipes/view/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var recipe Recipe
	err = s.db.QueryRow(`
		SELECT id, title, description, created_at 
		FROM recipes WHERE id = ?
	`, id).Scan(&recipe.ID, &recipe.Title, &recipe.Description, &recipe.CreatedAt)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	rows, err := s.db.Query(`
		SELECT 
			ri.id, ri.recipe_id, ri.ingredient_id, ri.raw_text,
			ri.parsed_quantity, ri.parsed_unit, ri.parsed_preparation, ri.parsed_ingredient_name,
			ri.confidence_score, ri.needs_review, ri.order_in_recipe,
			COALESCE(i.name, '') as mapped_ingredient_name
		FROM recipe_ingredients ri
		LEFT JOIN ingredients i ON ri.ingredient_id = i.id
		WHERE ri.recipe_id = ?
		ORDER BY ri.order_in_recipe
	`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var ri RecipeIngredient
		err := rows.Scan(
			&ri.ID, &ri.RecipeID, &ri.IngredientID, &ri.RawText,
			&ri.ParsedQuantity, &ri.ParsedUnit, &ri.ParsedPreparation, &ri.ParsedIngredientName,
			&ri.ConfidenceScore, &ri.NeedsReview, &ri.OrderInRecipe,
			&ri.MappedIngredientName,
		)
		if err != nil {
			continue
		}
		recipe.Ingredients = append(recipe.Ingredients, ri)
	}

	s.templates.ExecuteTemplate(w, "view_recipe.html", recipe)
}

func (s *Server) handleIngredients(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`
		SELECT id, name, category, description, nutritional_category, is_vegetarian, is_vegan
		FROM ingredients
		ORDER BY category, name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ingredients []Ingredient
	for rows.Next() {
		var i Ingredient
		err := rows.Scan(&i.ID, &i.Name, &i.Category, &i.Description, 
			&i.NutritionalCategory, &i.IsVegetarian, &i.IsVegan)
		if err != nil {
			continue
		}
		ingredients = append(ingredients, i)
	}

	needsReview, _ := s.getIngredientsNeedingReview()

	data := struct {
		Ingredients []Ingredient
		NeedsReview []RecipeIngredient
	}{
		Ingredients: ingredients,
		NeedsReview: needsReview,
	}

	s.templates.ExecuteTemplate(w, "ingredients.html", data)
}

func (s *Server) handleIngredientSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		w.Write([]byte("[]"))
		return
	}

	rows, err := s.db.Query(`
		SELECT DISTINCT i.id, i.name, ia.alias, ia.confidence
		FROM ingredients i
		JOIN ingredient_aliases ia ON i.id = ia.ingredient_id
		WHERE ia.alias LIKE '%' || ? || '%'
		ORDER BY 
			CASE WHEN ia.alias = ? THEN 1
				 WHEN ia.alias LIKE ? || '%' THEN 2
				 ELSE 3 END,
			ia.confidence DESC
		LIMIT 10
	`, query, query, query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/html")
	for rows.Next() {
		var id int
		var name, alias string
		var confidence float64
		rows.Scan(&id, &name, &alias, &confidence)
		w.Write([]byte("<div>"))
		w.Write([]byte(name))
		if alias != name {
			w.Write([]byte(" (matched: " + alias + ")"))
		}
		w.Write([]byte("</div>"))
	}
}

func (s *Server) handleMapIngredient(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	recipeIngredientID, _ := strconv.Atoi(r.FormValue("recipe_ingredient_id"))
	ingredientID, _ := strconv.Atoi(r.FormValue("ingredient_id"))

	_, err := s.db.Exec(`
		UPDATE recipe_ingredients 
		SET ingredient_id = ?, confidence_score = 1.0, needs_review = 0
		WHERE id = ?
	`, ingredientID, recipeIngredientID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/ingredients", http.StatusSeeOther)
}

// Helper functions remain the same
type ParsedIngredient struct {
	quantity       string
	unit           string
	preparation    string
	ingredientName string
}

func parseIngredientLine(line string) ParsedIngredient {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return ParsedIngredient{}
	}

	result := ParsedIngredient{}
	
	if len(parts) > 0 && isQuantity(parts[0]) {
		result.quantity = parts[0]
		parts = parts[1:]
	}

	if len(parts) > 0 && isUnit(parts[0]) {
		result.unit = parts[0]
		parts = parts[1:]
	}

	remaining := strings.Join(parts, " ")
	
	if idx := strings.Index(remaining, ","); idx > 0 {
		result.ingredientName = strings.TrimSpace(remaining[:idx])
		result.preparation = strings.TrimSpace(remaining[idx+1:])
	} else {
		result.ingredientName = remaining
	}

	return result
}

func isQuantity(s string) bool {
	s = strings.TrimSuffix(s, "-")
	for _, r := range s {
		if !((r >= '0' && r <= '9') || r == '.' || r == '/' || r == '-') {
			return false
		}
	}
	return true
}

func isUnit(s string) bool {
	units := []string{"cup", "cups", "tsp", "tbsp", "oz", "lb", "lbs", "g", "kg", "ml", "l"}
	s = strings.ToLower(s)
	for _, unit := range units {
		if s == unit {
			return true
		}
	}
	return false
}

func (s *Server) findBestIngredientMatch(name string) (*int, float64) {
	name = strings.ToLower(name)
	
	var ingredientID int
	var confidence float64
	
	err := s.db.QueryRow(`
		SELECT i.id, ia.confidence
		FROM ingredients i
		JOIN ingredient_aliases ia ON i.id = ia.ingredient_id
		WHERE LOWER(ia.alias) = ?
		ORDER BY ia.confidence DESC
		LIMIT 1
	`, name).Scan(&ingredientID, &confidence)
	
	if err == nil {
		return &ingredientID, confidence
	}

	err = s.db.QueryRow(`
		SELECT i.id, ia.confidence * 0.8
		FROM ingredients i
		JOIN ingredient_aliases ia ON i.id = ia.ingredient_id
		WHERE LOWER(ia.alias) LIKE '%' || ? || '%'
		ORDER BY ia.confidence DESC
		LIMIT 1
	`, name).Scan(&ingredientID, &confidence)
	
	if err == nil {
		return &ingredientID, confidence
	}

	return nil, 0.0
}

func (s *Server) getIngredientsNeedingReview() ([]RecipeIngredient, error) {
	rows, err := s.db.Query(`
		SELECT 
			ri.id, ri.recipe_id, ri.ingredient_id, ri.raw_text,
			ri.parsed_quantity, ri.parsed_unit, ri.parsed_preparation, ri.parsed_ingredient_name,
			ri.confidence_score, ri.needs_review, ri.order_in_recipe,
			COALESCE(i.name, '') as mapped_ingredient_name
		FROM recipe_ingredients ri
		LEFT JOIN ingredients i ON ri.ingredient_id = i.id
		WHERE ri.needs_review = 1 OR ri.ingredient_id IS NULL
		ORDER BY ri.created_at DESC
		LIMIT 20
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ingredients []RecipeIngredient
	for rows.Next() {
		var ri RecipeIngredient
		err := rows.Scan(
			&ri.ID, &ri.RecipeID, &ri.IngredientID, &ri.RawText,
			&ri.ParsedQuantity, &ri.ParsedUnit, &ri.ParsedPreparation, &ri.ParsedIngredientName,
			&ri.ConfidenceScore, &ri.NeedsReview, &ri.OrderInRecipe,
			&ri.MappedIngredientName,
		)
		if err != nil {
			continue
		}
		ingredients = append(ingredients, ri)
	}

	return ingredients, nil
}