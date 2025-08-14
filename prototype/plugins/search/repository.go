package search

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type SearchRepository struct {
	db *sql.DB
}

type RecipeData struct {
	ID          int
	Title       string
	Description string
	Category    string
	CookTime    int
	Ingredients []string
	Dietary     []string
}

func NewSearchRepository(db *sql.DB) *SearchRepository {
	return &SearchRepository{db: db}
}

func (r *SearchRepository) CreateTables(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS search_indices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		recipe_id INTEGER NOT NULL UNIQUE,
		content TEXT NOT NULL,
		tokens TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (recipe_id) REFERENCES recipes(id)
	);

	CREATE INDEX IF NOT EXISTS idx_search_recipe_id ON search_indices(recipe_id);
	CREATE INDEX IF NOT EXISTS idx_search_tokens ON search_indices(tokens);

	CREATE TABLE IF NOT EXISTS search_metadata (
		recipe_id INTEGER PRIMARY KEY,
		category TEXT,
		cook_time INTEGER,
		dietary_flags TEXT,
		FOREIGN KEY (recipe_id) REFERENCES recipes(id)
	);
	`
	
	_, err := r.db.ExecContext(ctx, schema)
	return err
}

func (r *SearchRepository) HealthCheck(ctx context.Context) error {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM search_indices").Scan(&count)
	return err
}

func (r *SearchRepository) Search(ctx context.Context, tokens []string, filters map[string][]string, limit int) ([]SearchResult, error) {
	// Build query
	query := `
		SELECT 
			s.recipe_id,
			r.title,
			r.description,
			sm.cook_time,
			sm.dietary_flags,
			COUNT(*) as match_count
		FROM search_indices s
		JOIN recipes r ON s.recipe_id = r.id
		LEFT JOIN search_metadata sm ON s.recipe_id = sm.recipe_id
		WHERE 1=1
	`
	
	args := []interface{}{}
	
	// Add token matching
	if len(tokens) > 0 {
		conditions := make([]string, len(tokens))
		for i, token := range tokens {
			conditions[i] = "s.tokens LIKE ?"
			args = append(args, "%"+token+"%")
		}
		query += " AND (" + strings.Join(conditions, " OR ") + ")"
	}
	
	// Add filters
	if dietary, ok := filters["dietary"]; ok && len(dietary) > 0 {
		placeholders := make([]string, len(dietary))
		for i, d := range dietary {
			placeholders[i] = "sm.dietary_flags LIKE ?"
			args = append(args, "%"+d+"%")
		}
		query += " AND (" + strings.Join(placeholders, " OR ") + ")"
	}
	
	if categories, ok := filters["category"]; ok && len(categories) > 0 {
		placeholders := make([]string, len(categories))
		for i, c := range categories {
			placeholders[i] = "sm.category = ?"
			args = append(args, c)
		}
		query += " AND (" + strings.Join(placeholders, " OR ") + ")"
	}
	
	if maxTime, ok := filters["max_time"]; ok && len(maxTime) > 0 {
		query += " AND sm.cook_time <= ?"
		args = append(args, maxTime[0])
	}
	
	query += " GROUP BY s.recipe_id ORDER BY match_count DESC LIMIT ?"
	args = append(args, limit)
	
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	results := []SearchResult{}
	for rows.Next() {
		var result SearchResult
		var dietaryFlags sql.NullString
		var cookTime sql.NullInt64
		var matchCount int
		
		err := rows.Scan(
			&result.RecipeID,
			&result.Title,
			&result.Description,
			&cookTime,
			&dietaryFlags,
			&matchCount,
		)
		if err != nil {
			continue
		}
		
		if cookTime.Valid {
			result.CookTime = int(cookTime.Int64)
		}
		
		if dietaryFlags.Valid {
			result.Dietary = strings.Split(dietaryFlags.String, ",")
		}
		
		result.Score = float64(matchCount)
		results = append(results, result)
	}
	
	return results, nil
}

func (r *SearchRepository) GetFacets(ctx context.Context, tokens []string, currentFilters map[string][]string) (map[string][]FacetValue, error) {
	facets := make(map[string][]FacetValue)
	
	// Get category facets
	categoryQuery := `
		SELECT sm.category, COUNT(*) as count
		FROM search_metadata sm
		JOIN search_indices s ON sm.recipe_id = s.recipe_id
		WHERE sm.category IS NOT NULL
		GROUP BY sm.category
		ORDER BY count DESC
	`
	
	rows, err := r.db.QueryContext(ctx, categoryQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	categoryFacets := []FacetValue{}
	for rows.Next() {
		var facet FacetValue
		rows.Scan(&facet.Value, &facet.Count)
		categoryFacets = append(categoryFacets, facet)
	}
	facets["category"] = categoryFacets
	
	// Get dietary facets
	dietaryFacets := []FacetValue{
		{Value: "vegetarian", Count: 0},
		{Value: "vegan", Count: 0},
		{Value: "gluten-free", Count: 0},
	}
	
	for i, dietary := range dietaryFacets {
		var count int
		err := r.db.QueryRowContext(ctx, 
			"SELECT COUNT(*) FROM search_metadata WHERE dietary_flags LIKE ?",
			"%"+dietary.Value+"%",
		).Scan(&count)
		if err == nil {
			dietaryFacets[i].Count = count
		}
	}
	facets["dietary"] = dietaryFacets
	
	return facets, nil
}

func (r *SearchRepository) IndexRecipe(ctx context.Context, recipeID int, content string, tokens []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	// Insert or update search index
	_, err = tx.ExecContext(ctx, `
		INSERT INTO search_indices (recipe_id, content, tokens)
		VALUES (?, ?, ?)
		ON CONFLICT(recipe_id) DO UPDATE SET
			content = excluded.content,
			tokens = excluded.tokens,
			updated_at = CURRENT_TIMESTAMP
	`, recipeID, content, strings.Join(tokens, " "))
	
	if err != nil {
		return err
	}
	
	// Get metadata
	recipe, err := r.GetRecipe(ctx, recipeID)
	if err != nil {
		return err
	}
	
	// Insert or update metadata
	_, err = tx.ExecContext(ctx, `
		INSERT INTO search_metadata (recipe_id, category, cook_time, dietary_flags)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(recipe_id) DO UPDATE SET
			category = excluded.category,
			cook_time = excluded.cook_time,
			dietary_flags = excluded.dietary_flags
	`, recipeID, recipe.Category, recipe.CookTime, strings.Join(recipe.Dietary, ","))
	
	if err != nil {
		return err
	}
	
	return tx.Commit()
}

func (r *SearchRepository) RemoveFromIndex(ctx context.Context, recipeID int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	_, err = tx.ExecContext(ctx, "DELETE FROM search_indices WHERE recipe_id = ?", recipeID)
	if err != nil {
		return err
	}
	
	_, err = tx.ExecContext(ctx, "DELETE FROM search_metadata WHERE recipe_id = ?", recipeID)
	if err != nil {
		return err
	}
	
	return tx.Commit()
}

func (r *SearchRepository) GetRecipe(ctx context.Context, recipeID int) (*RecipeData, error) {
	recipe := &RecipeData{ID: recipeID}
	
	// Get basic recipe data
	err := r.db.QueryRowContext(ctx, 
		"SELECT title, description FROM recipes WHERE id = ?",
		recipeID,
	).Scan(&recipe.Title, &recipe.Description)
	
	if err != nil {
		return nil, err
	}
	
	// Get ingredients
	rows, err := r.db.QueryContext(ctx,
		"SELECT raw_text FROM recipe_ingredients WHERE recipe_id = ? ORDER BY order_in_recipe",
		recipeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var ingredient string
		rows.Scan(&ingredient)
		recipe.Ingredients = append(recipe.Ingredients, ingredient)
	}
	
	// For prototype, set some defaults
	recipe.Category = "Main Dish"
	recipe.CookTime = 30
	recipe.Dietary = []string{}
	
	return recipe, nil
}

func (r *SearchRepository) GetAllRecipeIDs(ctx context.Context) ([]int, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id FROM recipes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	ids := []int{}
	for rows.Next() {
		var id int
		rows.Scan(&id)
		ids = append(ids, id)
	}
	
	return ids, nil
}

func (r *SearchRepository) ClearIndex(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	_, err = tx.ExecContext(ctx, "DELETE FROM search_indices")
	if err != nil {
		return err
	}
	
	_, err = tx.ExecContext(ctx, "DELETE FROM search_metadata")
	if err != nil {
		return err
	}
	
	return tx.Commit()
}