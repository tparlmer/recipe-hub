# Recipe Hub Experiment Log

This is a living document that tracks all experiments conducted during Recipe Hub development. Each experiment should be logged here with results and decisions.

---

## 2024-01-26: Search Plugin Architecture

### Hypothesis
A plugin-based architecture will allow rapid feature development without affecting core functionality.

### Method
- Built search feature as self-contained plugin
- Used event bus for loose coupling
- Embedded templates within plugin

### Results
✅ **Success**
- Clean separation achieved
- No imports between plugins
- Easy to enable/disable
- ~500 lines of code total

### Decision
Adopt plugin architecture for all non-core features.

### Artifacts
- [Search Plugin Code](/prototype/plugins/search/)
- [Plugin Patterns Doc](/docs/architecture-and-design/plugin-patterns.md)

---

## 2024-01-24: Three-Table Ingredient System

### Hypothesis
Separating user input, normalized data, and fuzzy matching into three tables will provide the best balance of flexibility and structure.

### Method
- Created three-table schema
- Built prototype with natural language parsing
- Tested with real recipe data

### Results
✅ **Success**
- 90% of ingredients parsed correctly
- Typos handled well (chickn → chicken)
- Review queue works for edge cases
- Sub-10ms parsing time

### Decision
Implement three-table system in production with PostgreSQL upgrades.

### Artifacts
- [Prototype Code](/prototype/main.go)
- [Data Model Doc](/docs/architecture-and-design/data-model-brainstorming.md)

---

## 2024-01-24: Fuzzy Matching Approaches

### Hypothesis
Simple LIKE queries will be sufficient for ingredient matching in the prototype.

### Method
Tested three approaches:
1. Exact string matching
2. LIKE with wildcards
3. Levenshtein distance (not implemented)

### Results
🟡 **Partial Success**
- LIKE queries work for 80% of cases
- Misses some obvious matches (tomato vs tomatoes)
- Performance acceptable for prototype

### Decision
Use LIKE for prototype, upgrade to PostgreSQL trigrams for production.

---

## 2024-01-26: Event Bus Implementation

### Hypothesis
A simple in-memory event bus will suffice for plugin communication.

### Method
- Created goroutine-based pub/sub system
- Async event handling
- No persistence or replay

### Results
✅ **Success**
- Works well for prototype
- Clean API
- No race conditions in testing

### Decision
Keep simple implementation, consider Redis pub/sub for production if needed.

---

## 2024-01-26: SQLite vs PostgreSQL for Prototypes

### Hypothesis
SQLite is sufficient for all prototype development.

### Method
Evaluated based on:
- Setup complexity
- Feature availability
- Performance needs
- Migration path

### Results
✅ **Success**
- Zero setup overhead
- Adequate features for prototypes
- Easy to reset/share
- Clear migration path to PostgreSQL

### Decision
Use SQLite for all prototypes, PostgreSQL for production.

---

## Template for New Experiments

## YYYY-MM-DD: Experiment Name

### Hypothesis
What we believe will happen.

### Method
How we tested it.

### Results
✅ **Success** | 🟡 **Partial Success** | ❌ **Failure**
What actually happened.

### Decision
What we decided based on results.

### Artifacts
- [Link to code]
- [Link to detailed documentation]

---

## Experiment Ideas Backlog

1. **HTMX Partial Updates**: Test different strategies for updating page sections
2. **Image Storage**: Local filesystem vs S3 vs CDN
3. **Authentication**: Session-based vs JWT vs OAuth
4. **Caching Strategy**: In-memory vs Redis vs edge caching
5. **Search Ranking**: TF-IDF vs simple matching vs ML-based
6. **Mobile Performance**: Service worker vs traditional caching
7. **Recipe Scaling**: Linear vs intelligent scaling algorithms
8. **Notification System**: Email vs in-app vs push
9. **Subscription Model**: Stripe vs Paddle vs custom
10. **API Design**: REST vs GraphQL vs HTMX-only