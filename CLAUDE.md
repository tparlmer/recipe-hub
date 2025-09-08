# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Recipe Hub is a Go-based web application for recipe sharing and management. The project follows an "elegant monolith" architecture pattern where the entire application compiles to a single binary. The frontend uses server-side rendering with HTMX for hypermedia-driven interactions.

## Architecture Philosophy

- **Anti-fragile Architecture**: Prioritizes simplicity and reduced failure surface area
- **Monolith over Microservices**: Single deployable binary for ease of deployment and reduced complexity
- **Server-side Rendering**: Uses HTMX-powered hypermedia API instead of SPA architecture
- **Feature Modules**: Features are organized as services following Go-Kit philosophy with feature toggles for modularity

## Development Commands

Since this is a Go project with minimal setup:

```bash
# Build the application
go build -o recipe-hub

# Run the application
go run main.go

# Run tests (when available)
go test ./...

# Format code
go fmt ./...

# Vet code for issues
go vet ./...
```

## Core Data Model

The application centers around a Recipe struct with the following key components:
- Ingredients with quantities, substitutes, and allergen flags
- Numbered instruction steps
- Equipment/utensils requirements
- Rich content support (videos, images, notes)
- Configurable recipe forms that can grow from basic to full-featured

## Documentation Structure

The `docs/` directory contains:
- `adr/`: Architecture Decision Records
- `architecture-and-design/`: Technical design documents and data models
- `product-and-strategy/`: Product vision and feature planning

## Mission

Recipe Hub aims to be "the most feature rich and crash resistant recipe and cooking application available on the internet" with a focus on enabling food creators to monetize their recipes through various export formats (PDF, EPUB, JSON).

## Important: UTF-8 Encoding Requirements

When creating or editing any file in this repository, especially CLAUDE.md files:

1. **ALWAYS use standard ASCII characters for arrows and symbols**:
   - Use `->` or `→` (Unicode U+2192) for right arrows
   - Use `<-` or `←` (Unicode U+2190) for left arrows  
   - Use `=>` for implies/fat arrow
   - Avoid any non-standard or ambiguous Unicode characters

2. **NEVER use special characters that might not render properly**:
   - Avoid em-dashes, use `--` instead
   - Use standard quotes `"` and `'` instead of smart quotes
   - Use standard ASCII for diagrams and flowcharts

3. **Test file encoding**:
   - All files must be valid UTF-8
   - IDE tools like Zed, VS Code, and others must be able to read the files
   - If unsure, stick to basic ASCII characters (0-127)

4. **Common problem characters to avoid**:
   - Broken arrow: � (often appears when copy-pasting)
   - Smart quotes: "" '' 
   - Em/en dashes: — –
   - Special spaces: non-breaking spaces, zero-width spaces

This ensures all documentation remains accessible across different development environments and IDEs.