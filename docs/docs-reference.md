# Recipe Platform Documentation Structure

## `/docs` Directory Organization

### 📋 Product & Strategy
- **`product-vision.md`** - High-level vision, target users, market positioning
- **`user-research.md`** - Interview notes, personas, user journey maps
- **`feature-roadmap.md`** - MVP → V2 → V3 feature evolution
- **`competitive-analysis.md`** - How we compare to AllRecipes, Food Network, etc.
- **`metrics-goals.md`** - Success metrics, KPIs to track

### 🏗️ Architecture & Design
- **`architecture-overview.md`** - High-level system design, service boundaries
- **`service-interfaces.md`** - Go service contracts and interfaces
- **`plugin-patterns.md`** - Extensibility patterns and examples
- **`data-model.md`** - Database schema, relationships, migrations strategy
- **`hypermedia-contracts.md`** - HTMX/Hyperview API specifications
- **`performance-targets.md`** - Speed goals, scaling assumptions

### 💡 Domain Knowledge
- **`recipe-modeling.md`** - How we represent recipes, ingredients, quantities
- **`forking-strategy.md`** - Git-inspired features without Git complexity
- **`scaling-algorithms.md`** - Quantity scaling rules and edge cases
- **`search-taxonomy.md`** - Tags, categories, search field definitions
- **`social-features.md`** - Stars, follows, discovery mechanisms

### 🔧 Technical Implementation
- **`development-setup.md`** - Local dev environment, dependencies
- **`coding-standards.md`** - Go style guide, naming conventions
- **`testing-strategy.md`** - Unit/integration/e2e test approaches
- **`deployment-guide.md`** - Single binary deployment process
- **`monitoring-logging.md`** - Observability strategy

### 📱 UI/UX Guidelines
- **`design-system.md`** - Colors, typography, component patterns
- **`mobile-first-principles.md`** - Touch targets, responsive patterns
- **`htmx-patterns.md`** - Common HTMX interaction patterns
- **`accessibility-standards.md`** - WCAG compliance checklist

### 🚀 Operations & Growth
- **`launch-checklist.md`** - Pre-launch validation steps
- **`feature-flags.md`** - Feature toggle strategy and current flags
- **`analytics-plan.md`** - What to measure and why
- **`security-guidelines.md`** - Auth, data privacy, input validation

### 📚 Decision Records
- **`adr/`** - Architecture Decision Records directory
  - `001-monolith-vs-microservices.md`
  - `002-htmx-over-spa.md` 
  - `003-simplified-git-model.md`
  - `004-plugin-architecture-approach.md`

### 🔄 Living Documents
- **`weekly-learnings.md`** - User feedback, technical discoveries
- **`technical-debt.md`** - Known issues, refactoring needs
- **`experiment-log.md`** - A/B tests, feature experiments, results

## Document Templates

### ADR Template
```markdown
# ADR-XXX: [Decision Title]

## Status
Proposed/Accepted/Deprecated

## Context
What forces are at play? What's the situation?

## Decision
What did we decide?

## Consequences
What becomes easier/harder? Trade-offs?
```

### Feature Spec Template
```markdown
# Feature: [Name]

## User Problem
What job-to-be-done does this solve?

## Success Metrics
How do we know this works?

## Technical Approach
Service changes, data model impact

## Rollout Plan
Feature flags, gradual release strategy
```

## Maintenance Strategy

- **Weekly**: Update `weekly-learnings.md` with new insights
- **Per Feature**: Create ADR for significant decisions
- **Monthly**: Review and update roadmap based on learnings
- **Quarterly**: Audit docs for outdated information

This structure grows with your project and serves both human and AI collaborators effectively.