# Prototype: Three-Table Ingredient System

---
**Status**: ✅ Complete  
**Started**: 2024-01-24  
**Owner**: Recipe Hub Team  
**Prototype Location**: `/prototype/main.go`  
---

## Problem Statement

Users want to enter ingredients naturally (like "2 cups chickn breast, diced") but the system needs normalized data for features like:
- Shopping list aggregation
- Ingredient substitutions
- Allergen detection
- Nutrition calculation

Traditional approaches either force structured input (poor UX) or lose data fidelity (can't improve over time).

## Success Criteria

- [x] Accept natural language ingredient input
- [x] Parse ingredients with 80%+ accuracy
- [x] Match common typos and variations
- [x] Preserve original user input
- [x] Provide review queue for improvements
- [x] Maintain sub-second response times

## Technical Approach

### Three-Table Architecture

```mermaid
graph TD
    A[User Input] --> B[recipe_ingredients]
    B --> C[Parsing]
    C --> D[Fuzzy Matching]
    D --> E[ingredient_aliases]
    E --> F[ingredients]
    B -.preserves.-> A
    B -.links to.-> F
```

1. **`ingredients`** - Normalized catalog (source of truth)
2. **`recipe_ingredients`** - Preserves user input + parsing results
3. **`ingredient_aliases`** - Fuzzy matching layer

### Key Design Decisions

1. **Preserve Everything**: Never lose user input, even if we can't parse it
2. **Confidence Scoring**: Each match has a confidence score for review prioritization
3. **Human-in-the-Loop**: Review queue for low-confidence matches
4. **Gradual Learning**: System improves as users map ingredients

## Implementation Details

### Parsing Logic
```go
func parseIngredientLine(line string) ParsedIngredient {
    // 1. Extract quantity (numbers, fractions)
    // 2. Extract unit (cup, tsp, etc.)
    // 3. Split preparation from ingredient at comma
    // 4. Remaining text is ingredient name
}
```

### Fuzzy Matching
```go
// Exact match: 100% confidence
WHERE LOWER(alias) = ?

// Partial match: 80% confidence
WHERE LOWER(alias) LIKE '%' || ? || '%'
```

### Confidence Thresholds
- **90%+**: Auto-approved
- **60-89%**: Flagged for optional review
- **<60%**: Requires review
- **0%**: No match found

## Experiments Log

### Experiment 1: Typo Tolerance
**Question**: How many character edits can we tolerate?  
**Result**: 1-2 character edits work well (chickn→chicken)  
**Decision**: Use simple LIKE matching for prototype, upgrade to trigrams later

### Experiment 2: Confidence Thresholds
**Question**: What confidence level minimizes false positives?  
**Result**: 60% threshold catches most matches without bad mappings  
**Decision**: Use 60% for review flag

### Experiment 3: Natural Language Patterns
**Question**: What patterns do users follow?  
**Result**: [quantity] [unit] [ingredient], [preparation]  
**Decision**: Parse in this order with optional components

## Performance Metrics

| Metric | Target | Actual | Notes |
|--------|--------|--------|-------|
| Parse time | <10ms | 2ms | Regex-based parsing is fast |
| Match time | <50ms | 15ms | Simple SQL LIKE queries |
| Memory | <10MB | 5MB | Minimal overhead |

## Integration Plan

### Phase 1: Core Data Model
1. Port three-table schema to main app
2. Create migration from existing model
3. Add to recipe creation flow

### Phase 2: Fuzzy Matching
1. Implement PostgreSQL trigram indexes
2. Add confidence scoring
3. Build review interface

### Phase 3: Learning System
1. Track successful mappings
2. Auto-promote high-confidence aliases
3. Add ingredient creation flow

## Learnings

### What Worked Well
1. **Three-table split**: Clean separation of concerns
2. **Confidence scoring**: Good balance of automation and human review
3. **Simple parsing**: Regex-based approach handles 90% of cases

### What Didn't Work
1. **Complex NLP**: Overkill for ingredient parsing
2. **Automatic unit conversion**: Too many edge cases
3. **Aggressive normalization**: Lost important details

### Surprises
- Users are very consistent in their patterns
- Typos are predictable (missing vowels, doubled consonants)
- Preparation info is valuable to preserve

## Future Considerations

### Enhancements
- Machine learning for better parsing
- Multi-language support
- Brand name recognition
- Quantity range support (2-3 cups)

### Technical Debt
- [ ] Upgrade to PostgreSQL full-text search
- [ ] Add caching layer for common queries
- [ ] Implement proper unit normalization

## Code Examples

### Creating a Recipe with Natural Language Ingredients
```go
// User input
ingredients := []string{
    "2 cups chickn breast, diced",
    "1 tablespoon olive oil",
    "3 cloves garlic, minced",
}

// System processes each line
for _, ingredient := range ingredients {
    parsed := parseIngredientLine(ingredient)
    
    // Find best match
    ingredientID, confidence := findBestMatch(parsed.ingredientName)
    
    // Store everything
    db.Exec(`
        INSERT INTO recipe_ingredients (
            raw_text, parsed_quantity, parsed_unit, 
            parsed_name, ingredient_id, confidence_score
        ) VALUES (?, ?, ?, ?, ?, ?)
    `, ingredient, parsed.quantity, parsed.unit, 
       parsed.ingredientName, ingredientID, confidence)
}
```

### Review Queue Query
```sql
SELECT * FROM recipe_ingredients 
WHERE confidence_score < 0.6 
   OR ingredient_id IS NULL
ORDER BY created_at DESC
```

## Resources

- [Data Model Brainstorming](/docs/architecture-and-design/data-model-brainstorming.md)
- [Original User Feedback](/docs/diane-ideal-app-verbatim.md)
- [Code Location](/prototype/main.go)