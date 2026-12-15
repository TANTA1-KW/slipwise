---
description: Slipwise project architecture, directory layout, and local development commands.
---

# Slipwise Project Overview

Slipwise uses a **Modular Monolith + Single-Binary** architecture with a Go backend (`go 1.26`) and an embedded Vue 3 multi-app frontend (`vue ^3.5.0`, `vite ^6.0.0`).

## Directory Structure

- `main.go` — Single-binary entry point (`go:embed static/*`)
- `cmd/` — CLI and HTTP server startup
- `internal/` — Domain-driven Go packages:
  - `internal/auth`
  - `internal/config`
  - `internal/slip`
  - `internal/webhook`
- `frontend/` — Multi-app Vue 3 workspace (`apps/main`, `apps/widget`, `src/`, `vite.config.js`)
- `i18n/` — Localization JSON files
- `static/` — Built frontend assets embedded into the Go binary
- `docker-compose.yml` — PostgreSQL & Redis for local development
- `config.sample.toml` — Sample configuration template

## Common Commands

- Start local dependencies (PostgreSQL & Redis):
  `docker compose up -d`
- Run Go backend:
  `go run .`
- Run frontend dev server (from `frontend/`):
  `npm run dev`
- Build frontend assets into `static/` (from `frontend/`):
  `npm run build`
