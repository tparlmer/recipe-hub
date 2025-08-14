# Recipe Hub Prototypes

This directory contains documentation for all Recipe Hub prototypes. Each prototype explores a specific feature or architectural pattern before integration into the main application.

## Active Prototypes

### 001 - Three-Table Ingredient System
**Status**: ✅ Implemented  
**Location**: `/prototype/main.go`  
**Description**: Demonstrates natural language ingredient parsing with fuzzy matching and confidence scoring.

**Key Features**:
- User input preservation
- Fuzzy ingredient matching
- Review queue for unmapped items
- Confidence-based mapping

[View Documentation →](001-ingredient-system/README.md)

### 002 - Recipe Search Plugin
**Status**: ✅ Implemented  
**Location**: `/prototype/plugins/search/`  
**Description**: Full-text recipe search with faceted filtering, demonstrating the plugin architecture.

**Key Features**:
- Token-based search
- Faceted filtering
- Real-time indexing
- Event-driven updates

[View Documentation →](002-search-plugin/README.md)

### 003 - Meal Planning Plugin
**Status**: 📋 Planned  
**Description**: Weekly meal planning with calendar interface and shopping list generation.

[View Documentation →](003-meal-planning/README.md)

## Prototype Lifecycle

```mermaid
graph LR
    A[Idea] --> B[Prototype]
    B --> C[Experiment]
    C --> D{Success?}
    D -->|Yes| E[Graduate to Main]
    D -->|No| F[Document Learnings]
    F --> A
    E --> G[Production Feature]
```

## Creating a New Prototype

1. **Create directory**: `docs/prototypes/NNN-feature-name/`
2. **Copy template**: Use [templates/prototype-template.md](templates/prototype-template.md)
3. **Document goals**: Clear problem statement and success criteria
4. **Build prototype**: In `/prototype/` directory
5. **Track experiments**: Log what you try and learn
6. **Plan integration**: Document how to merge into main app

## Prototype Standards

### Documentation Requirements
- Clear problem statement
- Success criteria
- Architecture decisions
- Integration plan
- Learnings summary

### Code Requirements
- Self-contained in `/prototype/`
- Minimal dependencies
- Clear separation from production code
- README with setup instructions

### Graduation Criteria
- [ ] Solves stated problem
- [ ] Performance acceptable
- [ ] Architecture documented
- [ ] Integration plan approved
- [ ] Tests written

## Index by Feature Area

### Data Management
- [001 - Ingredient System](001-ingredient-system/) - Three-table architecture

### Search & Discovery
- [002 - Search Plugin](002-search-plugin/) - Full-text search with facets

### Planning & Organization
- [003 - Meal Planning](003-meal-planning/) - Calendar-based meal planning

### Social Features
- _Coming soon_

### Export & Monetization
- _Coming soon_

## Lessons Learned

### What Works Well
1. **Plugin architecture** - Clean separation, easy testing
2. **Event-driven updates** - Loose coupling between features
3. **Embedded templates** - Self-contained plugins

### Common Pitfalls
1. **Over-engineering** - Start simple, iterate
2. **Skipping documentation** - Document as you build
3. **Tight coupling** - Use events and interfaces

## Resources

- [Prototype Template](templates/prototype-template.md)
- [Experiment Report Template](templates/experiment-template.md)
- [Integration Checklist](templates/integration-checklist.md)
- [Plugin Development Guide](/docs/architecture-and-design/plugin-patterns.md)