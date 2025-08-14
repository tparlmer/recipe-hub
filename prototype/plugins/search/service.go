package search

import (
	"context"
	"fmt"
	"strings"
)

type SearchService struct {
	repository *SearchRepository
	logger     Logger
	maxResults int
}

type SearchResult struct {
	RecipeID    int
	Title       string
	Description string
	Score       float64
	CookTime    int
	Dietary     []string
	Highlights  []string
}

type FacetValue struct {
	Value string
	Count int
}

func NewSearchService(repo *SearchRepository, logger Logger) *SearchService {
	return &SearchService{
		repository: repo,
		logger:     logger,
		maxResults: 20,
	}
}

func (s *SearchService) Search(ctx context.Context, query string, filters map[string][]string) ([]SearchResult, map[string][]FacetValue, error) {
	// Tokenize query
	tokens := s.tokenize(query)
	
	// Build search query
	results, err := s.repository.Search(ctx, tokens, filters, s.maxResults)
	if err != nil {
		return nil, nil, err
	}
	
	// Get facets for filtering
	facets, err := s.repository.GetFacets(ctx, tokens, filters)
	if err != nil {
		return nil, nil, err
	}
	
	// Add highlights to results
	for i := range results {
		results[i].Highlights = s.generateHighlights(results[i], tokens)
	}
	
	return results, facets, nil
}

func (s *SearchService) IndexRecipe(ctx context.Context, recipeID int) error {
	// Get recipe data
	recipe, err := s.repository.GetRecipe(ctx, recipeID)
	if err != nil {
		return err
	}
	
	// Build search content
	content := s.buildSearchContent(recipe)
	tokens := s.tokenize(content)
	
	// Index the recipe
	return s.repository.IndexRecipe(ctx, recipeID, content, tokens)
}

func (s *SearchService) ReindexRecipe(ctx context.Context, recipeID int) error {
	// Remove old index
	if err := s.repository.RemoveFromIndex(ctx, recipeID); err != nil {
		return err
	}
	
	// Index again
	return s.IndexRecipe(ctx, recipeID)
}

func (s *SearchService) RemoveFromIndex(ctx context.Context, recipeID int) error {
	return s.repository.RemoveFromIndex(ctx, recipeID)
}

func (s *SearchService) ReindexAll(ctx context.Context) error {
	s.logger.Info("Starting full reindex")
	
	// Get all recipe IDs
	recipeIDs, err := s.repository.GetAllRecipeIDs(ctx)
	if err != nil {
		return err
	}
	
	// Clear existing index
	if err := s.repository.ClearIndex(ctx); err != nil {
		return err
	}
	
	// Reindex each recipe
	indexed := 0
	for _, id := range recipeIDs {
		if err := s.IndexRecipe(ctx, id); err != nil {
			s.logger.Error("Failed to index recipe", "recipe_id", id, "error", err)
			continue
		}
		indexed++
		
		if indexed%100 == 0 {
			s.logger.Info("Reindex progress", "indexed", indexed, "total", len(recipeIDs))
		}
	}
	
	s.logger.Info("Reindex completed", "indexed", indexed, "total", len(recipeIDs))
	return nil
}

func (s *SearchService) tokenize(text string) []string {
	// Simple tokenization - in production would use proper NLP
	text = strings.ToLower(text)
	
	// Remove punctuation
	replacer := strings.NewReplacer(
		".", " ", ",", " ", "!", " ", "?", " ",
		"(", " ", ")", " ", "[", " ", "]", " ",
	)
	text = replacer.Replace(text)
	
	// Split and filter
	words := strings.Fields(text)
	tokens := make([]string, 0, len(words))
	
	for _, word := range words {
		// Skip common words
		if len(word) > 2 && !s.isStopWord(word) {
			tokens = append(tokens, word)
		}
	}
	
	return tokens
}

func (s *SearchService) isStopWord(word string) bool {
	stopWords := map[string]bool{
		"the": true, "and": true, "or": true, "is": true,
		"it": true, "in": true, "to": true, "of": true,
		"for": true, "with": true, "on": true, "at": true,
	}
	return stopWords[word]
}

func (s *SearchService) buildSearchContent(recipe RecipeData) string {
	parts := []string{
		recipe.Title,
		recipe.Description,
	}
	
	// Add ingredients
	for _, ing := range recipe.Ingredients {
		parts = append(parts, ing)
	}
	
	// Add categories
	parts = append(parts, recipe.Category)
	
	return strings.Join(parts, " ")
}

func (s *SearchService) generateHighlights(result SearchResult, tokens []string) []string {
	highlights := make([]string, 0)
	
	// Simple highlight generation - mark matching tokens
	desc := strings.ToLower(result.Description)
	for _, token := range tokens {
		if strings.Contains(desc, token) {
			// Find sentence containing token
			sentences := strings.Split(result.Description, ".")
			for _, sentence := range sentences {
				if strings.Contains(strings.ToLower(sentence), token) {
					highlighted := strings.ReplaceAll(
						sentence,
						token,
						fmt.Sprintf("<mark>%s</mark>", token),
					)
					highlights = append(highlights, highlighted+"...")
					break
				}
			}
		}
	}
	
	return highlights
}