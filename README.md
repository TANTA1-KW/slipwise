# Slipwise

Modular Monolith + Single-Binary architecture (Go backend + embedded Vue 3 multi-app frontend).

## Structure

- `main.go` — Single-binary entry point (`go:embed static/*`)
- `cmd/` — CLI & HTTP server startup
- `internal/` — Domain-driven Go packages (`auth`, `config`, `slip`, `webhook`)
- `frontend/` — Multi-app Vue 3 workspace (`apps/main`, `apps/widget`, `src/`)
- `i18n/` — Localization JSON files
- `static/` — Built frontend assets embedded into the Go binary
- `docker-compose.yml` — PostgreSQL & Redis for local development

## Quick Start

```bash
# 1. Start PostgreSQL & Redis
docker compose up -d

# 2. Run Go server
go run .
```
