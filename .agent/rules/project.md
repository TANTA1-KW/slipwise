---
description: SlipWise project architecture, directory layout, and local development commands.
---

# SlipWise project overview

SlipWise uses a Go backend (`go 1.26` with Fiber v2) and a Next.js 16 App Router frontend (`react ^19.0.0`, Tailwind CSS 4, TypeScript).

## Directory structure

The repository contains these paths:

- `main.go` embeds `static/*` into the Go binary and calls `cmd.Execute`.
- `cmd/server.go` loads configuration and starts the Fiber HTTP server.
- `internal/config/` loads runtime configuration from environment variables.
- `internal/domain/` defines pure domain types and business rules.
- `internal/httpapi/` defines the Fiber app, middleware, `/api/v1` routes, and embedded static file fallback.
- `frontend/` holds the Next.js App Router workspace (`next.config.ts`, `tsconfig.json`, `src/app/`, `src/components/`).
- `i18n/` holds localization JSON files (`en-US.json`, `th-TH.json`).
- `static/` holds static files embedded into the Go binary.
- `docker-compose.yml` defines local PostgreSQL and Redis services.
- `config.sample.toml` and `.env.example` document configuration keys.

## Common commands

Use these commands from the repository root unless noted:

- Start PostgreSQL and Redis with `docker compose up -d`.
- Start the Go Fiber backend with `go run .`.
- Run Go tests with `go test ./...`.
- Start the Next.js development server from `frontend/` with `npm run dev`.
- Build the Next.js application from `frontend/` with `npm run build`.
