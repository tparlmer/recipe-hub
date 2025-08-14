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