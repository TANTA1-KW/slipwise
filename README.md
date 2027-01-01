# SlipWise

SlipWise is a personal expense tracker built with a Go Fiber backend and a Next.js App Router frontend.

## Repository layout

The repository contains these paths:

- `main.go` embeds `static/*` into the Go binary and calls `cmd.Execute`.
- `cmd/` starts the Fiber HTTP server.
- `internal/config/` loads runtime configuration from environment variables.
- `internal/domain/` holds domain types and business rules without framework dependencies.
- `internal/httpapi/` configures Fiber middleware, `/api/v1` routes, and static file serving.
- `frontend/` holds the Next.js 16 App Router workspace (`src/app/` and `src/components/`).
- `i18n/` stores English (`en-US.json`) and Thai (`th-TH.json`) translation files.
- `static/` holds static files embedded into the Go binary.
- `docker-compose.yml` defines local PostgreSQL and Redis containers.

## Local development

Start the local containers, the Go backend, and the Next.js development server:

1. Start PostgreSQL and Redis with `docker compose up -d`.
2. Start the Go Fiber server on port 8080 with `go run .`.
3. Change to `frontend/` and start the Next.js server on port 3000 with `npm run dev`.

## Verification

Run the Go tests from the repository root:

```bash
go test ./...
```

Run the production frontend build from `frontend/`:

```bash
npm run build
```
