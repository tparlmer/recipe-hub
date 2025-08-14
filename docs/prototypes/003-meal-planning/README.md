# Prototype: Meal Planning Plugin

---
**Status**: 📋 Planned  
**Started**: Not yet  
**Owner**: TBD  
**Prototype Location**: `/prototype/plugins/meal-planning/` (planned)  
---

## Problem Statement

Users want to plan their meals for the week to:
- Save time on daily decision making
- Generate consolidated shopping lists
- Ensure dietary variety
- Reduce food waste
- Stay within budget

Current solutions are either too complex (full nutrition tracking) or too simple (basic lists).

## Success Criteria

- [ ] Visual weekly calendar interface
- [ ] Drag-and-drop recipe assignment
- [ ] Automatic shopping list generation
- [ ] Serving size adjustments
- [ ] Multi-user support (family planning)

## Hypothesis

A simple, visual meal planning interface that integrates with the recipe database will increase user engagement and provide value beyond individual recipe lookup.

## Technical Approach

### Architecture
```mermaid
graph TD
    A[Meal Planning Plugin] --> B[Calendar View]
    A --> C[Shopping List Generator]
    A --> D[Recipe Service]
    C --> E[Ingredient Aggregator]
    E --> F[Store Integration]
```

### Key Design Decisions

1. **Week-based planning**: Most natural planning unit
2. **Recipe linking**: Reuse existing recipe data
3. **Smart aggregation**: Combine ingredients intelligently
4. **Flexible scheduling**: Breakfast/lunch/dinner/snacks

### Technology Choices
- **Calendar UI**: CSS Grid for week view
- **Drag-and-Drop**: HTML5 drag events + HTMX
- **Data Model**: Meal plans link to recipes with metadata

## Implementation Plan

### Phase 1: Basic Calendar
- [ ] Week view with meal slots
- [ ] Add recipes to days
- [ ] View/edit meal plan
- [ ] Save plans

### Phase 2: Smart Features
- [ ] Serving adjustments
- [ ] Leftover tracking
- [ ] Recipe suggestions
- [ ] Copy previous weeks

### Phase 3: Shopping Integration
- [ ] Generate shopping lists
- [ ] Aggregate ingredients
- [ ] Store organization
- [ ] Budget estimates

## Planned Experiments

### Experiment 1: UI Approach
**Question**: Calendar grid vs list view?  
**Method**: Build both, test with users  
**Metrics**: Task completion time, user preference  

### Experiment 2: Data Model
**Question**: Normalized vs denormalized meal data?  
**Method**: Benchmark performance and flexibility  
**Metrics**: Query speed, storage size, update complexity  

### Experiment 3: Shopping List Algorithm
**Question**: How to aggregate "1 cup + 2 cups" of same ingredient?  
**Method**: Test various approaches  
**Metrics**: Accuracy, user satisfaction  

## Database Schema (Proposed)

```sql
-- Meal plans
CREATE TABLE mealplan_plans (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL,
    name TEXT,
    week_start DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Meals within plans
CREATE TABLE mealplan_meals (
    id INTEGER PRIMARY KEY,
    plan_id INTEGER NOT NULL,
    recipe_id INTEGER NOT NULL,
    day_of_week INTEGER NOT NULL, -- 0-6
    meal_type TEXT NOT NULL, -- breakfast, lunch, dinner, snack
    servings INTEGER DEFAULT 1,
    notes TEXT,
    FOREIGN KEY (plan_id) REFERENCES mealplan_plans(id),
    FOREIGN KEY (recipe_id) REFERENCES recipes(id)
);

-- Shopping lists
CREATE TABLE mealplan_shopping_lists (
    id INTEGER PRIMARY KEY,
    plan_id INTEGER NOT NULL,
    generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (plan_id) REFERENCES mealplan_plans(id)
);

-- Shopping list items
CREATE TABLE mealplan_shopping_items (
    id INTEGER PRIMARY KEY,
    list_id INTEGER NOT NULL,
    ingredient_id INTEGER,
    raw_text TEXT NOT NULL,
    quantity TEXT,
    unit TEXT,
    checked BOOLEAN DEFAULT FALSE,
    FOREIGN KEY (list_id) REFERENCES mealplan_shopping_lists(id),
    FOREIGN KEY (ingredient_id) REFERENCES ingredients(id)
);
```

## UI Mockups

### Week View
```
┌─────────────────────────────────────────────┐
│ < Week of Jan 28, 2024 >          [+ New]   │
├─────┬─────┬─────┬─────┬─────┬─────┬─────┤
│ Mon │ Tue │ Wed │ Thu │ Fri │ Sat │ Sun │
├─────┼─────┼─────┼─────┼─────┼─────┼─────┤
│ B:  │ B:  │ B:  │ B:  │ B:  │ B:  │ B:  │
│ L:  │ L:  │ L:  │ L:  │ L:  │ L:  │ L:  │
│ D:  │ D:  │ D:  │ D:  │ D:  │ D:  │ D:  │
└─────┴─────┴─────┴─────┴─────┴─────┴─────┘
[Generate Shopping List] [Copy Last Week]
```

### Drag-and-Drop
- Drag recipes from sidebar
- Drop onto meal slots
- Visual feedback during drag
- Undo/redo support

## Integration Points

### With Recipe Service
- Load recipe details
- Calculate nutrition
- Adjust servings
- Get ingredients

### With Search Plugin
- Find recipes by criteria
- Filter by meal type
- Quick add from search

### With Shopping Features
- Generate lists
- Store preferences
- Price estimates
- Inventory tracking

## Performance Considerations

- Lazy load recipe details
- Cache weekly views
- Batch shopping list generation
- Optimize ingredient aggregation

## Future Enhancements

### Smart Suggestions
- Based on history
- Seasonal ingredients
- Sales/coupons
- Nutrition goals

### Family Features
- Multiple planners
- Preference tracking
- Allergy alerts
- Kid-friendly indicators

### Advanced Planning
- Multi-week templates
- Batch cooking support
- Leftover management
- Event planning mode

## Success Metrics

- Weekly active users
- Plans created per user
- Shopping lists generated
- Recipe diversity score
- Time saved (survey)

## Open Questions

1. How to handle partial recipes (e.g., just sides)?
2. Should we support meal prep workflows?
3. How to integrate with external calendars?
4. What about restaurant meals in planning?
5. How detailed should nutrition tracking be?

## Resources

- [Plugin Architecture](/docs/architecture-and-design/plugin-patterns.md)
- [Ingredient System](/docs/prototypes/001-ingredient-system/)
- [Shopping List Research](TBD)
- [Calendar UI Patterns](TBD)