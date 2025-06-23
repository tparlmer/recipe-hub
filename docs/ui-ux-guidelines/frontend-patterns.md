# Frontend Patterns: HTMX + Alpine.js

## Overview

Recipe Hub uses server-side rendering with HTMX for hypermedia interactions and Alpine.js for minimal client-side state management. This document outlines consistent patterns for building responsive, mobile-first interfaces that maintain our server-side philosophy.

## Core Principles

1. **Server-Side First**: All business logic and data processing happens on the server
2. **Progressive Enhancement**: Features work without JavaScript, enhanced with Alpine.js
3. **Mobile-Optimized**: Touch targets ≥44px, responsive design, fast interactions
4. **Hypermedia-Driven**: HTMX handles most dynamic behavior via HTML exchanges
5. **Minimal Client State**: Alpine.js only for UI state (dropdowns, modals, form validation)

## HTMX Patterns

### Pattern 1: Debounced Search/Autocomplete

Use for ingredient search, recipe search, user search, etc.

```html
<div x-data="{ 
    showResults: false,
    selectedItem: null 
}" class="search-wrapper">
    
    <input 
        type="text" 
        name="search_query"
        placeholder="Start typing..."
        hx-get="/api/search"
        hx-trigger="keyup changed delay:300ms"
        hx-target="#search-results"
        hx-indicator="#search-spinner"
        @focus="showResults = true"
        @input="selectedItem = null"
        class="w-full p-3 border rounded-lg">
    
    <div id="search-spinner" class="htmx-indicator">
        <span class="animate-pulse">🔍 Searching...</span>
    </div>
    
    <div id="search-results" 
         x-show="showResults" 
         @click.outside="showResults = false"
         class="absolute bg-white border shadow-lg max-h-60 overflow-y-auto z-50">
    </div>
    
    <input type="hidden" name="selected_id" x-model="selectedItem">
</div>
```

**Server Response Pattern:**
```html
{{range .Results}}
<div class="search-result p-3 hover:bg-gray-100 cursor-pointer min-h-[44px]"
     hx-post="/api/select"
     hx-vals='{"id": {{.ID}}, "name": "{{.Name}}"}'
     hx-target="#selected-item"
     @click="selectedItem = {{.ID}}; showResults = false">
    <div class="font-medium">{{.Title}}</div>
    <div class="text-sm text-gray-600">{{.Subtitle}}</div>
</div>
{{end}}
```

### Pattern 2: Dynamic Form Field Addition

Use for adding ingredients, instructions, tags, etc.

```html
<div id="form-fields-container">
    {{range .ExistingFields}}
    <div class="form-field-row">
        {{template "field-input" .}}
    </div>
    {{end}}
</div>

<button type="button" 
        hx-post="/forms/add-field"
        hx-target="#form-fields-container"
        hx-swap="beforeend"
        class="btn-secondary">
    + Add Another Field
</button>
```

### Pattern 3: Inline Editing

Use for recipe titles, descriptions, quick edits.

```html
<div x-data="{ editing: false }">
    <div x-show="!editing" @click="editing = true" class="cursor-pointer hover:bg-gray-50 p-2 rounded">
        <span>{{.CurrentValue}}</span>
        <span class="text-gray-400 ml-2">✏️</span>
    </div>
    
    <form x-show="editing" 
          hx-patch="/api/update/{{.ID}}"
          hx-target="closest div"
          @htmx:after-request="editing = false">
        <input type="text" 
               value="{{.CurrentValue}}" 
               name="value"
               @keydown.escape="editing = false"
               @keydown.enter="$el.closest('form').requestSubmit()"
               class="w-full p-2 border rounded">
        <div class="flex gap-2 mt-2">
            <button type="submit" class="btn-primary">Save</button>
            <button type="button" @click="editing = false" class="btn-secondary">Cancel</button>
        </div>
    </form>
</div>
```

## Ingredient Input Patterns

### Smart Ingredient Autocomplete

```html
<div x-data="{ 
    selectedIngredient: null,
    showSuggestions: false,
    confidence: 1.0
}" class="ingredient-input-wrapper">
    
    <label class="block text-sm font-medium text-gray-700 mb-1">
        Add Ingredient
    </label>
    
    <input 
        type="text" 
        name="ingredient_raw"
        placeholder="e.g., 2 cups chicken breast, diced"
        hx-get="/ingredients/suggest"
        hx-trigger="keyup changed delay:300ms"
        hx-target="#ingredient-suggestions"
        hx-indicator="#ingredient-spinner"
        @focus="showSuggestions = true"
        @input="selectedIngredient = null"
        class="w-full p-3 border rounded-lg text-base">
    
    <div id="ingredient-spinner" class="htmx-indicator mt-1">
        <span class="text-sm text-gray-500">🔍 Finding ingredients...</span>
    </div>
    
    <div id="ingredient-suggestions" 
         x-show="showSuggestions" 
         @click.outside="showSuggestions = false"
         class="absolute bg-white border shadow-lg max-h-60 overflow-y-auto z-50 w-full mt-1 rounded-lg">
    </div>
    
    <!-- Hidden fields for form submission -->
    <input type="hidden" name="ingredient_id" x-model="selectedIngredient">
</div>
```

### Parsed Ingredient Display

Server response for selected/parsed ingredients:

```html
<div class="ingredient-row bg-green-50 border border-green-200 rounded-lg p-4 mb-3" 
     data-ingredient-id="{{.Ingredient.ID}}">
    
    <div class="flex items-start justify-between gap-3">
        <div class="flex-1 min-w-0">
            <div class="font-medium text-green-800">{{.Ingredient.Name}}</div>
            <div class="text-sm text-gray-600 mt-1">
                {{if .Quantity}}{{.Quantity}}{{end}}
                {{if .Unit}} {{.Unit}}{{end}}
                {{if .Preparation}}, {{.Preparation}}{{end}}
            </div>
            
            {{if .Substitutes}}
            <details class="mt-2">
                <summary class="text-xs text-blue-600 cursor-pointer">
                    View substitutes
                </summary>
                <div class="text-xs text-gray-600 mt-1">
                    Can substitute: {{range .Substitutes}}{{.Name}}{{if not (last .)}} • {{end}}{{end}}
                </div>
            </details>
            {{end}}
        </div>
        
        {{if lt .Confidence 0.9}}
        <div class="bg-yellow-100 text-yellow-800 px-2 py-1 rounded text-xs">
            Did you mean "{{.Ingredient.Name}}"?
            <button hx-post="/ingredients/confirm" 
                    hx-vals='{"ingredient_id": {{.Ingredient.ID}}}'
                    hx-target="closest .ingredient-row"
                    class="underline ml-1">
                Yes
            </button>
        </div>
        {{end}}
        
        <button type="button" 
                hx-delete="/recipes/ingredient/{{.ID}}"
                hx-target="closest .ingredient-row"
                hx-swap="outerHTML"
                hx-confirm="Remove this ingredient?"
                class="text-red-600 hover:text-red-800 p-1 min-h-[44px]">
            <span class="sr-only">Remove ingredient</span>
            ✕
        </button>
    </div>
    
    <!-- Hidden form fields -->
    <input type="hidden" name="ingredients[{{.Index}}][ingredient_id]" value="{{.Ingredient.ID}}">
    <input type="hidden" name="ingredients[{{.Index}}][quantity]" value="{{.Quantity}}">
    <input type="hidden" name="ingredients[{{.Index}}][unit]" value="{{.Unit}}">
    <input type="hidden" name="ingredients[{{.Index}}][preparation]" value="{{.Preparation}}">
    <input type="hidden" name="ingredients[{{.Index}}][raw_text]" value="{{.RawText}}">
</div>
```

## Alpine.js State Management Patterns

### Modal Management

```html
<div x-data="{ 
    modalOpen: false,
    modalData: null 
}" @open-modal.window="modalOpen = true; modalData = $event.detail">
    
    <!-- Modal trigger -->
    <button @click="$dispatch('open-modal', {type: 'recipe', id: 123})"
            class="btn-primary">
        View Recipe
    </button>
    
    <!-- Modal -->
    <div x-show="modalOpen" 
         x-transition:enter="ease-out duration-300"
         x-transition:enter-start="opacity-0"
         x-transition:enter-end="opacity-100"
         @keydown.escape="modalOpen = false"
         class="fixed inset-0 bg-black bg-opacity-50 z-50">
        
        <div class="flex items-center justify-center min-h-screen p-4">
            <div @click.outside="modalOpen = false"
                 class="bg-white rounded-lg shadow-xl max-w-lg w-full max-h-[90vh] overflow-y-auto">
                <div id="modal-content"
                     hx-get="/modals/recipe"
                     hx-vals="js:{id: modalData?.id}"
                     hx-trigger="open-modal from:window">
                </div>
            </div>
        </div>
    </div>
</div>
```

### Form Validation State

```html
<form x-data="{
    errors: {},
    isSubmitting: false
}" @htmx:before-request="isSubmitting = true"
   @htmx:after-request="isSubmitting = false"
   hx-post="/recipes">
    
    <div class="form-field">
        <label>Recipe Title</label>
        <input type="text" 
               name="title" 
               required
               @blur="validateField('title', $el.value)"
               :class="errors.title ? 'border-red-500' : 'border-gray-300'"
               class="w-full p-3 border rounded-lg">
        <div x-show="errors.title" x-text="errors.title" 
             class="text-red-600 text-sm mt-1"></div>
    </div>
    
    <button type="submit" 
            :disabled="isSubmitting"
            :class="isSubmitting ? 'opacity-50 cursor-not-allowed' : ''"
            class="btn-primary">
        <span x-show="!isSubmitting">Save Recipe</span>
        <span x-show="isSubmitting">Saving...</span>
    </button>
</form>
```

## Mobile-First Considerations

### Touch Targets

```css
/* Ensure all interactive elements meet 44px minimum */
.btn, .form-control, .clickable {
    min-height: 44px;
    min-width: 44px;
}

/* Touch-friendly spacing */
.touch-target {
    padding: 12px;
    margin: 4px 0;
}
```

### Responsive HTMX Attributes

```html
<!-- Different endpoints for mobile vs desktop -->
<div hx-get="/recipes/list"
     hx-vals="js:{
         view: window.innerWidth < 768 ? 'mobile' : 'desktop',
         limit: window.innerWidth < 768 ? 5 : 10
     }">
</div>
```

### Virtual Keyboard Optimization

```html
<!-- Numeric inputs for quantities -->
<input type="number" 
       inputmode="decimal" 
       pattern="[0-9]*\.?[0-9]*"
       placeholder="1.5">

<!-- Search optimization -->
<input type="search" 
       autocomplete="off" 
       autocorrect="off" 
       autocapitalize="off">
```

## Performance Patterns

### Lazy Loading

```html
<div hx-get="/recipes/details/{{.ID}}"
     hx-trigger="intersect once"
     hx-indicator="#loading-{{.ID}}">
    <div id="loading-{{.ID}}" class="htmx-indicator">
        <div class="animate-pulse bg-gray-200 h-32 rounded"></div>
    </div>
</div>
```

### Request Deduplication

```html
<!-- Prevent duplicate requests during rapid interactions -->
<button hx-post="/recipes/favorite"
        hx-disabled-elt="this"
        hx-swap="outerHTML">
    ♡ Favorite
</button>
```

## Error Handling Patterns

### Graceful Degradation

```html
<form hx-post="/recipes" hx-target="#form-result">
    <!-- Form works with or without JavaScript -->
    <div id="form-result"></div>
    
    <noscript>
        <div class="bg-blue-50 p-3 rounded mb-4">
            <p class="text-sm">JavaScript is disabled. The form will work but some features may be limited.</p>
        </div>
    </noscript>
    
    <button type="submit" class="btn-primary">
        Save Recipe
    </button>
</form>
```

### Error States

```html
<div hx-post="/api/action"
     hx-target="#result"
     hx-on::htmx:response-error="
         document.getElementById('error-message').style.display = 'block';
         document.getElementById('error-message').textContent = 'Something went wrong. Please try again.';
     ">
    
    <div id="error-message" 
         class="bg-red-50 border border-red-200 text-red-800 p-3 rounded mb-4" 
         style="display: none;">
    </div>
    
    <div id="result"></div>
</div>
```

## Testing Considerations

### HTMX Testing

```html
<!-- Add test attributes for easier testing -->
<button hx-post="/recipes/save"
        data-testid="save-recipe-btn"
        data-hx-test="save-recipe">
    Save Recipe
</button>
```

### Alpine.js Testing

```html
<!-- Expose state for testing -->
<div x-data="recipeForm()" 
     x-init="window.testHelpers = window.testHelpers || {}; window.testHelpers.recipeForm = $data">
    <!-- Form content -->
</div>
```

## Integration Guidelines

1. **HTMX First**: Use HTMX for server communication, Alpine.js for client state
2. **Progressive Enhancement**: Start with working HTML forms, enhance with HTMX/Alpine.js
3. **Consistent Patterns**: Reuse these patterns across similar features
4. **Mobile Priority**: Test all interactions on touch devices
5. **Accessibility**: Ensure keyboard navigation and screen reader compatibility

## Next Steps

- Create component library based on these patterns
- Build recipe form using ingredient input patterns
- Test mobile experience on actual devices
- Document accessibility testing checklist
