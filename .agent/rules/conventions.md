---
description: Coding conventions and workflow guardrails for SlipWise.
---

# Coding and workflow conventions

Follow these rules when changing Go, Next.js, or configuration files:

- Keep `internal/domain/` free of HTTP and database dependencies. Put Fiber handlers and middleware in `internal/httpapi/`, and keep configuration loading in `internal/config/`.
- Avoid circular imports between packages under `internal/`.
- Keep `main.go` embedding `static/*` valid whenever you change static assets.
- Never hardcode credentials or commit local files that contain secrets. Document new configuration keys in `config.sample.toml` and `.env.example`.
- Keep translation keys synchronized across `i18n/en-US.json` and `i18n/th-TH.json` when you add or change user-facing text.
- Run `go test ./...` after Go changes and `npm run build` in `frontend/` after frontend changes.
