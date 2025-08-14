# Recipe Hub Ingredient System Prototype

This prototype demonstrates the three-table ingredient system design from the data model brainstorming document. It shows how to handle natural language recipe input while building a normalized, searchable ingredient database.

## Architecture Overview

### Three-Table Design

1. **`ingredients`** - Normalized ingredient catalog
   - Curated list of ingredients with categories, descriptions, and dietary info
   - Hierarchical structure (e.g., "Chicken" → "Chicken Breast")
   - Source of truth for ingredient data

2. **`recipe_ingredients`** - User input preservation layer
   - Stores exactly what users type (e.g., "2 cups chickn breast, diced")
   - Parses input into components (quantity, unit, name, preparation)
   - Links to normalized ingredients with confidence scores
   - Flags items needing human review

3. **`ingredient_aliases`** - Fuzzy matching layer
   - Maps variations, typos, and regional names to normalized ingredients
   - Weighted by confidence scores
   - Grows organically from user corrections

### Key Design Decisions

- **SQLite Database**: Simple, embedded database perfect for prototypes
- **Single Binary**: Everything compiles into one executable
- **Server-Side Rendering**: Plain HTML with forms, no JavaScript required
- **Minimal CSS**: Just enough styling to show data relationships
- **Embedded Templates**: Templates compiled into binary using `embed`

## Running the Prototype

```bash
# Install dependencies
go mod download

# Run the server
go run main.go

# Or build and run
go build -o recipe-hub
./recipe-hub
```

Visit http://localhost:8080 to see the prototype.

## Features Demonstrated

### 1. Natural Language Input
Users can enter ingredients as they naturally write them:
- "2 cups chickn breast, diced"
- "1 TBS olive oil"
- "3-4 Roma tomatoes, chopped"

### 2. Intelligent Parsing
The system breaks down each line into:
- Quantity (numbers, fractions, ranges)
- Units (cups, lbs, tablespoons, etc.)
- Ingredient name
- Preparation method (after commas)

### 3. Fuzzy Matching
Ingredients are matched against aliases with confidence scoring:
- Exact matches: 100% confidence
- Common typos: 90% confidence (chickn → chicken)
- Partial matches: 70-80% confidence
- No match: 0% confidence, flagged for review

### 4. Human Review Queue
Unmapped or low-confidence ingredients appear in the review queue where users can:
- Map to existing ingredients
- Create new ingredients (not implemented in prototype)
- Add new aliases for better future matching

### 5. Data Preservation
Original user input is always preserved alongside normalized data, allowing:
- Users to see exactly what they typed
- System to learn from corrections
- Future improvements without data loss

## Code Structure

```
prototype/
├── main.go           # All server logic in one file
├── schema.sql        # Database schema (embedded)
├── seed.sql          # Sample data (embedded)
├── go.mod            # Go module definition
├── templates/        # HTML templates (embedded)
│   ├── home.html
│   ├── recipes.html
│   ├── new_recipe.html
│   ├── view_recipe.html
│   └── ingredients.html
└── recipes.db        # SQLite database (created on first run)
```

## Simplified Choices

This prototype intentionally simplifies many aspects to focus on demonstrating the three-table concept:

- **No authentication**: Any user can create/edit
- **Basic parsing**: Simple regex-based ingredient parsing
- **Limited fuzzy matching**: SQLite LIKE queries instead of full-text search
- **No HTMX**: Standard form submissions and page reloads
- **Minimal error handling**: Focus on happy path
- **No tests**: Prototype code for demonstration only

## Future Enhancements

The production version would add:

- PostgreSQL with trigram matching for better fuzzy search
- HTMX for dynamic UI updates without page reloads
- Machine learning for ingredient parsing and matching
- Comprehensive test coverage
- API endpoints for mobile apps
- Nutrition data integration
- Shopping list generation
- Ingredient substitution suggestions

## Database Schema

The schema closely follows the data model document with minor SQLite adaptations:

- Arrays stored as TEXT (would be proper arrays in PostgreSQL)
- No full-text search indexes (would use PostgreSQL GIN indexes)
- Simplified foreign keys and constraints
- Basic indexes for common queries

## Sample Data

The seed data includes:
- 20 common ingredients with hierarchical relationships
- ~50 ingredient aliases covering typos, abbreviations, and regional names
- 2 sample recipes showing various matching scenarios
- Examples of high-confidence, low-confidence, and unmapped ingredients

This demonstrates how the system handles real-world messy data while building clean, normalized structures over time.