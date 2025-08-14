-- Base ingredients (category leaders)
INSERT OR IGNORE INTO ingredients (id, name, category, base_ingredient_id, nutritional_category, is_vegetarian, is_vegan) VALUES 
(1, 'Chicken', 'Poultry', NULL, 'protein', 0, 0),
(2, 'Beef', 'Meat', NULL, 'protein', 0, 0),
(3, 'Tomato', 'Vegetables', NULL, 'vegetable', 1, 1),
(4, 'Milk', 'Dairy', NULL, 'protein', 1, 0),
(5, 'Rice', 'Grains', NULL, 'carb', 1, 1),
(6, 'Onion', 'Vegetables', NULL, 'vegetable', 1, 1),
(7, 'Garlic', 'Vegetables', NULL, 'vegetable', 1, 1),
(8, 'Olive Oil', 'Oils', NULL, 'fat', 1, 1);

-- Specific variations
INSERT OR IGNORE INTO ingredients (id, name, category, base_ingredient_id, description, nutritional_category, is_vegetarian, is_vegan) VALUES 
(9, 'Chicken Breast', 'Poultry', 1, 'Boneless, skinless chicken breast', 'protein', 0, 0),
(10, 'Chicken Thigh', 'Poultry', 1, 'Bone-in or boneless chicken thighs', 'protein', 0, 0),
(11, 'Ground Beef', 'Meat', 2, 'Ground beef, various fat percentages', 'protein', 0, 0),
(12, 'Beef Chuck Roast', 'Meat', 2, 'Shoulder cut ideal for braising', 'protein', 0, 0),
(13, 'Cherry Tomato', 'Vegetables', 3, 'Small, sweet tomatoes', 'vegetable', 1, 1),
(14, 'Roma Tomato', 'Vegetables', 3, 'Paste tomato, less watery', 'vegetable', 1, 1),
(15, 'Whole Milk', 'Dairy', 4, 'Full-fat milk', 'protein', 1, 0),
(16, 'Heavy Cream', 'Dairy', 4, 'High-fat dairy cream', 'fat', 1, 0),
(17, 'White Rice', 'Grains', 5, 'Long grain white rice', 'carb', 1, 1),
(18, 'Brown Rice', 'Grains', 5, 'Whole grain brown rice', 'carb', 1, 1),
(19, 'Yellow Onion', 'Vegetables', 6, 'Common cooking onion', 'vegetable', 1, 1),
(20, 'Red Onion', 'Vegetables', 6, 'Sweet, mild onion', 'vegetable', 1, 1);

-- Common aliases for ingredients
-- Chicken Breast aliases
INSERT OR IGNORE INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence) VALUES 
(9, 'chicken breast', 'exact', 1.0),
(9, 'chicken breasts', 'plural', 0.98),
(9, 'chickn breast', 'typo', 0.9),
(9, 'chkn breast', 'abbreviation', 0.85),
(9, 'boneless chicken', 'partial', 0.8),
(9, 'skinless chicken breast', 'detailed', 0.95),
(9, 'chicken', 'generic', 0.7);

-- Ground Beef aliases
INSERT OR IGNORE INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence) VALUES
(11, 'ground beef', 'exact', 1.0),
(11, 'hamburger', 'common_name', 0.9),
(11, 'hamburger meat', 'common_name', 0.9),
(11, 'ground chuck', 'specific_cut', 0.85),
(11, 'minced beef', 'regional', 0.9),
(11, 'mince', 'regional', 0.7),
(11, 'beef mince', 'regional', 0.85);

-- Tomato aliases
INSERT OR IGNORE INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence) VALUES
(13, 'cherry tomato', 'exact', 1.0),
(13, 'cherry tomatoes', 'plural', 0.98),
(13, 'grape tomatoes', 'similar', 0.85),
(13, 'baby tomatoes', 'colloquial', 0.8),
(14, 'roma tomato', 'exact', 1.0),
(14, 'roma tomatoes', 'plural', 0.98),
(14, 'plum tomatoes', 'alternative_name', 0.9),
(14, 'paste tomatoes', 'category', 0.85);

-- Onion aliases
INSERT OR IGNORE INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence) VALUES
(19, 'yellow onion', 'exact', 1.0),
(19, 'onion', 'generic', 0.9),
(19, 'onions', 'plural', 0.88),
(19, 'cooking onion', 'description', 0.85),
(20, 'red onion', 'exact', 1.0),
(20, 'purple onion', 'alternative_name', 0.9);

-- Garlic aliases
INSERT OR IGNORE INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence) VALUES
(7, 'garlic', 'exact', 1.0),
(7, 'garlic clove', 'unit', 0.95),
(7, 'garlic cloves', 'plural', 0.93),
(7, 'fresh garlic', 'detailed', 0.95),
(7, 'minced garlic', 'preparation', 0.85);

-- Oil aliases
INSERT OR IGNORE INTO ingredient_aliases (ingredient_id, alias, alias_type, confidence) VALUES
(8, 'olive oil', 'exact', 1.0),
(8, 'extra virgin olive oil', 'detailed', 0.95),
(8, 'evoo', 'abbreviation', 0.8),
(8, 'cooking oil', 'generic', 0.7);

-- Sample recipes
INSERT OR IGNORE INTO recipes (id, title, description, created_at) VALUES
(1, 'Quick Chicken Stir Fry', 'A fast and easy weeknight dinner', datetime('now')),
(2, 'Classic Beef Stew', 'Hearty comfort food for cold days', datetime('now'));

-- Sample recipe ingredients showing the system in action
-- Recipe 1: Chicken Stir Fry (showing various matching scenarios)
INSERT OR IGNORE INTO recipe_ingredients 
(recipe_id, ingredient_id, raw_text, parsed_quantity, parsed_unit, parsed_preparation, parsed_ingredient_name, confidence_score, needs_review, order_in_recipe) VALUES
-- High confidence match
(1, 9, '2 cups chickn breast, diced', '2', 'cups', 'diced', 'chickn breast', 0.9, 0, 1),
-- Needs ingredient creation
(1, NULL, '1 TBS sesame oil', '1', 'TBS', NULL, 'sesame oil', 0.0, 1, 2),
-- Good match
(1, 8, '2 tablespoons olive oil', '2', 'tablespoons', NULL, 'olive oil', 1.0, 0, 3),
-- Ambiguous
(1, NULL, '3 cloves garlic, minced', '3', 'cloves', 'minced', 'garlic', 0.0, 1, 4),
-- Good match with typo
(1, 19, '1 large onion, sliced thin', '1', 'large', 'sliced thin', 'onion', 0.9, 0, 5);

-- Recipe 2: Beef Stew
INSERT OR IGNORE INTO recipe_ingredients 
(recipe_id, ingredient_id, raw_text, parsed_quantity, parsed_unit, parsed_preparation, parsed_ingredient_name, confidence_score, needs_review, order_in_recipe) VALUES
-- Perfect match
(1, 12, '2 lbs beef chuck roast, cubed', '2', 'lbs', 'cubed', 'beef chuck roast', 1.0, 0, 1),
-- Needs review
(1, NULL, '4 cups beef broth', '4', 'cups', NULL, 'beef broth', 0.0, 1, 2),
-- Regional variation
(1, 11, '1 lb mince (optional)', '1', 'lb', NULL, 'mince', 0.7, 0, 3);