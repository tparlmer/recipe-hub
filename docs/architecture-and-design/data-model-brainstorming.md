# Data Model Brainstorming: Ingredient System

## Problem Statement

Recipe applications face a fundamental tension in ingredient modeling:

- **Users want flexibility**: They type "2 cups chickn breast, diced" or "1 lb hamburger meat"
- **System needs structure**: To enable search, substitutions, nutritional data, shopping lists
- **Reality is messy**: Same ingredient has many names, spellings, regional variations

**Core Challenge**: How do we normalize ingredients for powerful search while preserving user intent and natural language input?

## Proposed Solution: Three-Table Architecture

### Overview

Instead of forcing users into rigid dropdowns or losing search capability, we use three complementary tables:

1. **`ingredients`** - Normalized, curated ingredient database (the "source of truth")
2. **`recipe_ingredients`** - User input preserved exactly as typed (the "reality layer") 
3. **`ingredient_aliases`** - Fuzzy matching and synonyms (the "translation layer")

This approach enables natural user input while building searchable, structured data over time.

---

## Table Schema Details

### Table 1: `ingredients` (Normalized Ingredient Catalog)

```sql
CREATE TABLE ingredients (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,           -- "Chicken Breast"
    category TEXT,                       -- "Poultry"
    base_ingredient_id INTEGER,          -- Hierarchy: points to "Chicken"
    description TEXT,                    -- "Boneless, skinless chicken breast"
    common_units TEXT[],                 -- ["lb", "piece", "cup", "oz"]
    typical_preparations TEXT[],         -- ["diced", "sliced", "cubed", "whole"]
    allergens TEXT[],                    -- ["none"] vs ["dairy", "nuts", "gluten"]
    storage_type TEXT,                   -- "refrigerated", "pantry", "frozen"
    nutritional_category TEXT,           -- "protein", "carb", "fat", "vegetable"
    is_vegetarian BOOLEAN DEFAULT FALSE,
    is_vegan BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (base_ingredient_id) REFERENCES ingredients(id)
);

-- Indexes for performance
CREATE INDEX idx_ingredients_category ON ingredients(category);
CREATE INDEX idx_ingredients_base ON ingredients(base_ingredient_id);
CREATE INDEX idx_ingredients_name_search ON ingredients USING GIN(to_tsvector('english', name));
```

**Example Data:**
```sql
-- Base ingredients (category leaders)
INSERT INTO ingredients (id, name, category, base_ingredient_id, nutritional_category, is_vegetarian, is_vegan) VALUES 
(1, 'Chicken', 'Poultry', NULL, 'protein', FALSE, FALSE),
(2, 'Beef', 'Meat', NULL, 'protein', FALSE, FALSE),
(3, 'Tomato', 'Vegetables', NULL, 'vegetable', TRUE, TRUE),
(4, 'Milk', 'Dairy', NULL, 'protein', TRUE, FALSE),
(5, 'Rice', 'Grains', NULL, 'carb', TRUE, TRUE);

-- Specific variations
INSERT INTO ingredients (id, name, category, base_ingredient_id, description, common_units, typical_preparations) VALUES 
(6, 'Chicken Breast', 'Poultry', 1, 'Boneless, skinless chicken breast', '["lb", "piece", "oz"]', '["diced", "sliced", "cubed", "grilled"]'),
(7, 'Chicken Thigh', 'Poultry', 1, 'Bone-in or boneless chicken thighs', '["lb", "piece"]', '["whole", "deboned", "diced"]'),
(8, 'Cornish Hen', 'Poultry', 1, 'Small whole chicken, typically 1-2 lbs', '["whole", "piece"]', '["roasted", "spatchcocked"]'),
(9, 'Ground Beef', 'Meat', 2, 'Ground beef, various fat percentages', '["lb", "oz"]', '["browned", "formed into patties"]'),
(10, 'Beef Chuck Roast', 'Meat', 2, 'Shoulder cut ideal for braising', '["lb"]', '["cubed", "whole", "shredded"]'),
(11, 'Cherry Tomato', 'Vegetables', 3, 'Small, sweet tomatoes', '["cup", "pint", "piece"]', '["halved", "whole", "diced"]'),
(12, 'Roma Tomato', 'Vegetables', 3, 'Paste tomato, less watery', '["piece", "cup", "can"]', '["diced", "crushed", "whole"]');
```

### Table 2: `recipe_ingredients` (User Input Preservation)

```sql
CREATE TABLE recipe_ingredients (
    id INTEGER PRIMARY KEY,
    recipe_id INTEGER NOT NULL,
    ingredient_id INTEGER,               -- NULL if not yet mapped to normalized ingredient
    raw_text TEXT NOT NULL,              -- Exactly what user typed: "2 cups chickn breast, diced"
    
    -- Parsed components (extracted from raw_text)
    parsed_quantity TEXT,                -- "2", "1.5", "1/2", "a pinch"
    parsed_unit TEXT,                    -- "cups", "lbs", "pieces", "cloves"
    parsed_preparation TEXT,             -- "diced", "chopped fine", "thinly sliced"
    parsed_ingredient_name TEXT,         -- "chickn breast" (before normalization)
    
    -- Matching metadata
    confidence_score REAL DEFAULT 0.0,   -- 0.0-1.0: how confident are we in the mapping?
    needs_review BOOLEAN DEFAULT FALSE,   -- Flag for human review
    suggested_ingredient_ids INTEGER[],   -- Multiple suggestions for ambiguous cases
    
    -- Recipe context
    order_in_recipe INTEGER,             -- 1st ingredient, 2nd ingredient, etc.
    is_optional BOOLEAN DEFAULT FALSE,   -- "optional: garnish with parsley"
    notes TEXT,                          -- "or substitute with thighs"
    section TEXT,                        -- "for marinade", "for garnish"
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (recipe_id) REFERENCES recipes(id),
    FOREIGN KEY (ingredient_id) REFERENCES ingredients(id)
);

-- Indexes
CREATE INDEX idx_recipe_ingredients_recipe ON recipe_ingredients(recipe_id);
CREATE INDEX idx_recipe_ingredients_ingredient ON recipe_ingredients(ingredient_id);
CREATE INDEX idx_recipe_ingredients_needs_review ON recipe_ingredients(needs_review) WHERE needs_review = TRUE;
```

**Example Data:**
```sql
-- Recipe ID 101: "Quick Chicken Stir Fry"
INSERT INTO recipe_ingredients VALUES 
-- User typed: "2 cups chickn breast, diced"
(1, 101, 6, -- mapped to ingredient_id=6 (Chicken Breast)
 "2 cups chickn breast, diced",
 "2", "cups", "diced", "chickn breast",
 0.85, FALSE, NULL, -- 85% confidence, no review needed
 1, FALSE, NULL, "main", 
 NOW(), NOW()),

-- User typed: "1 TBS olive oil" 
(2, 101, NULL, -- not yet mapped - needs ingredient creation
 "1 TBS olive oil",
 "1", "TBS", NULL, "olive oil",
 0.0, TRUE, NULL, -- needs review
 2, FALSE, NULL, "cooking",
 NOW(), NOW()),

-- User typed: "1 lb ground turkey (or beef if preferred)"
(3, 101, NULL, -- ambiguous - multiple options
 "1 lb ground turkey (or beef if preferred)",
 "1", "lb", NULL, "ground turkey",
 0.45, TRUE, ARRAY[13, 9], -- suggested: ground turkey, ground beef
 3, FALSE, "or beef if preferred", "main",
 NOW(), NOW()),

-- User typed: "2-3 Roma tomatoes, chopped"
(4, 101, 12, -- mapped to Roma Tomato
 "2-3 Roma tomatoes, chopped", 
 "2-3", "pieces", "chopped", "Roma tomatoes",
 0.95, FALSE, NULL, -- high confidence
 4, FALSE, NULL, "vegetables",
 NOW(), NOW());
```

### Table 3: `ingredient_aliases` (Fuzzy Matching Layer)

```sql
CREATE TABLE ingredient_aliases (
    id INTEGER PRIMARY KEY,
    ingredient_id INTEGER NOT NULL,
    alias TEXT NOT NULL,                 -- How users might refer to this ingredient
    alias_type TEXT,                     -- Classification for better matching
    confidence REAL DEFAULT 1.0,        -- How strong is this alias? (0.0-1.0)
    language TEXT DEFAULT 'en',         -- Support international recipes
    region TEXT,                         -- "US", "UK", "AU" for regional terms
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by TEXT DEFAULT 'system',   -- "system", "user_correction", "admin"
    usage_count INTEGER DEFAULT 0,      -- Track how often this alias is used
    FOREIGN KEY (ingredient_id) REFERENCES ingredients(id)
);

-- Prevent duplicate aliases
CREATE UNIQUE INDEX idx_ingredient_aliases_unique ON ingredient_aliases(ingredient_id, alias);
-- Fast fuzzy searching (PostgreSQL trigram extension)
CREATE INDEX idx_ingredient_aliases_trigram ON ingredient_aliases USING GIN(alias gin_trgm_ops);
```

**Example Data:**
```sql
-- Chicken Breast aliases
INSERT INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence, created_by) VALUES 
(6, 'chicken breast', 'exact', 1.0, 'system'),
(6, 'chicken breasts', 'plural', 0.98, 'system'),
(6, 'chickn breast', 'typo', 0.9, 'user_correction'),
(6, 'chkn breast', 'abbreviation', 0.85, 'user_correction'),
(6, 'boneless chicken', 'partial', 0.8, 'system'),
(6, 'skinless chicken breast', 'detailed', 0.95, 'system'),
(6, 'pollo pecho', 'translation', 0.9, 'system'),

-- Ground Beef aliases
(9, 'ground beef', 'exact', 1.0, 'system'),
(9, 'hamburger', 'common_name', 0.9, 'system'),
(9, 'hamburger meat', 'common_name', 0.9, 'system'),
(9, 'ground chuck', 'specific_cut', 0.85, 'system'),
(9, 'minced beef', 'regional', 0.9, 'system'),
(9, 'mince', 'regional', 0.7, 'system'),

-- Tomato aliases
(11, 'cherry tomato', 'exact', 1.0, 'system'),
(11, 'cherry tomatoes', 'plural', 0.98, 'system'),
(11, 'grape tomatoes', 'similar', 0.85, 'system'),
(11, 'baby tomatoes', 'colloquial', 0.8, 'system'),

(12, 'roma tomato', 'exact', 1.0, 'system'),
(12, 'roma tomatoes', 'plural', 0.98, 'system'),
(12, 'plum tomatoes', 'alternative_name', 0.9, 'system'),
(12, 'paste tomatoes', 'category', 0.85, 'system');
```

---

## Example Queries and Use Cases

### 1. Ingredient Suggestion During Input

```sql
-- User typed "chickn" - find suggestions
SELECT DISTINCT
    i.id,
    i.name,
    a.alias,
    a.confidence,
    similarity(a.alias, 'chickn') as fuzzy_score
FROM ingredients i
JOIN ingredient_aliases a ON i.id = a.ingredient_id
WHERE 
    -- Starts with the input
    a.alias ILIKE 'chickn%'
    OR
    -- Fuzzy match (requires pg_trgm extension)
    similarity(a.alias, 'chickn') > 0.4
ORDER BY 
    -- Prioritize exact starts, then fuzzy score, then confidence
    (CASE WHEN a.alias ILIKE 'chickn%' THEN 1 ELSE 0 END) DESC,
    fuzzy_score DESC,
    a.confidence DESC
LIMIT 5;

-- Results:
-- id | name           | alias          | confidence | fuzzy_score
-- 6  | Chicken Breast | chickn breast  | 0.9        | 0.8
-- 7  | Chicken Thigh  | chickn thigh   | 0.9        | 0.8  
-- 1  | Chicken        | chickn         | 0.85       | 0.9
```

### 2. Search Recipes by Ingredient

```sql
-- Find all recipes containing any form of chicken
WITH chicken_ingredients AS (
    SELECT i.id 
    FROM ingredients i
    WHERE 
        i.id = 1  -- Base chicken
        OR i.base_ingredient_id = 1  -- All chicken variations
)
SELECT DISTINCT 
    r.id,
    r.title,
    r.description,
    -- Show what chicken ingredients are used
    array_agg(DISTINCT i.name) as chicken_types
FROM recipes r
JOIN recipe_ingredients ri ON r.id = ri.recipe_id
JOIN ingredients i ON ri.ingredient_id = i.id
WHERE ri.ingredient_id IN (SELECT id FROM chicken_ingredients)
GROUP BY r.id, r.title, r.description
ORDER BY r.created_at DESC;
```

### 3. Find Ingredient Substitutions

```sql
-- User wants substitutes for chicken breast
SELECT 
    sub.id,
    sub.name,
    sub.description,
    'same_base' as substitution_type
FROM ingredients base
JOIN ingredients sub ON base.base_ingredient_id = sub.base_ingredient_id
WHERE 
    base.id = 6  -- Chicken Breast
    AND sub.id != 6  -- Exclude itself
    
UNION

-- Also find similar proteins
SELECT 
    i.id,
    i.name,
    i.description,
    'similar_protein' as substitution_type
FROM ingredients i
WHERE 
    i.nutritional_category = 'protein'
    AND i.category IN ('Poultry', 'Meat', 'Seafood')
    AND i.id != 6
ORDER BY substitution_type, name;

-- Results suggest: Chicken Thigh, Turkey Breast, Pork Tenderloin, etc.
```

### 4. Handle Unmapped Ingredients

```sql
-- Find ingredients that need human review
SELECT 
    ri.id,
    ri.raw_text,
    ri.parsed_ingredient_name,
    ri.confidence_score,
    r.title as recipe_title
FROM recipe_ingredients ri
JOIN recipes r ON ri.recipe_id = r.id
WHERE 
    ri.needs_review = TRUE
    OR ri.ingredient_id IS NULL
    OR ri.confidence_score < 0.6
ORDER BY ri.created_at DESC;

-- Admin can review and either:
-- 1. Map to existing ingredient
-- 2. Create new ingredient
-- 3. Add new alias for better future matching
```

### 5. Improve Matching Over Time

```sql
-- When user confirms "chickn breast" → "Chicken Breast"
INSERT INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence, created_by)
VALUES (6, 'chickn breast', 'typo', 0.9, 'user_correction')
ON CONFLICT (ingredient_id, alias) DO UPDATE SET
    usage_count = ingredient_aliases.usage_count + 1,
    confidence = GREATEST(ingredient_aliases.confidence, 0.9);

-- Update the original recipe ingredient
UPDATE recipe_ingredients 
SET 
    ingredient_id = 6,
    confidence_score = 0.9,
    needs_review = FALSE
WHERE id = 1;
```

---

## Benefits of This Approach

### ✅ **User Experience**
- Natural language input: "2 cups chickn breast, diced"
- Smart suggestions appear as you type
- No forced rigid dropdowns
- Preserves original intent and context

### ✅ **Powerful Search**
- Find recipes by base ingredient: "chicken" finds breast, thigh, whole
- Search by category: all "Poultry" recipes
- Dietary filters: vegetarian, vegan, allergen-free
- Substitution suggestions: "out of chicken breast? try chicken thigh"

### ✅ **Data Quality**
- Gradual normalization without breaking user flow
- Human review for ambiguous cases
- Machine learning can improve confidence scores
- Aliases grow organically from user corrections

### ✅ **Scalability**
- Works in SQLite (development) and PostgreSQL (production)
- Handles international recipes and regional terms
- Performance optimized with proper indexing
- Can add ML/AI enhancement later

### ✅ **Future Features**
- Nutrition calculation (normalized ingredients have nutrition data)
- Shopping list generation (group by store sections)
- Recipe scaling (unit conversions)
- Meal planning (dietary restrictions)

---

## Implementation Phases

### Phase 1: MVP (Core Tables)
1. Create three tables with basic indexing
2. Seed `ingredients` with ~500 common ingredients
3. Seed `ingredient_aliases` with obvious variations
4. Build basic fuzzy matching for user input

### Phase 2: Smart Suggestions (HTMX Frontend)
1. Implement debounced search endpoint
2. Add confidence scoring and user review UI
3. Allow users to create new ingredients
4. Track usage to improve matching

### Phase 3: Advanced Features
1. Add PostgreSQL full-text search
2. Implement ingredient hierarchy navigation
3. Build substitution recommendation engine
4. Add nutrition and allergen data

### Phase 4: Machine Learning
1. Use user corrections to train better matching
2. Implement semantic similarity for ingredients
3. Auto-categorize new ingredients
4. Predict quantities and preparations

---

## Migration Strategy: SQLite → PostgreSQL

The schema is designed to work identically in both databases:

```sql
-- SQLite version (basic fuzzy matching)
SELECT * FROM ingredient_aliases 
WHERE alias LIKE '%chickn%' 
ORDER BY length(alias);

-- PostgreSQL version (advanced fuzzy matching)
SELECT * FROM ingredient_aliases 
WHERE similarity(alias, 'chickn') > 0.4
ORDER BY similarity(alias, 'chickn') DESC;
```

When migrating to PostgreSQL, we'll gain:
- Trigram fuzzy matching (`pg_trgm`)
- Full-text search (`to_tsvector`)
- Array operations for multi-value fields
- Better performance with large datasets

---

## Trade-offs and Considerations

### ✅ **Advantages**
- Preserves user intent while building structure
- Enables both flexible input and powerful search
- Grows smarter over time
- Handles edge cases gracefully
- Supports international and regional variations

### ⚠️ **Challenges**
- More complex than single ingredient table
- Requires ongoing curation and review
- May have slight performance overhead
- Need to handle ambiguous cases thoughtfully

### 🔧 **Mitigation Strategies**
- Start with high-confidence matches only
- Use human review for edge cases
- Implement batch processing for large data cleanup
- Monitor and optimize query performance
- Build admin tools for ingredient management

---

## Decision Recommendation

**Adopt the three-table approach** for Recipe Hub's ingredient system because:

1. **Aligns with user research**: Diane specifically mentioned the "chickn → chicken Tinga" use case
2. **Supports core features**: Search by ingredient, substitutions, dietary filters
3. **Enables growth**: Can add nutrition, shopping, meal planning later
4. **Balances flexibility with structure**: Users aren't constrained, system gets searchable data
5. **Fits architecture**: Works with server-side rendering, HTMX patterns, single binary deployment

The complexity cost is justified by the user experience benefits and long-term platform capabilities this enables.
