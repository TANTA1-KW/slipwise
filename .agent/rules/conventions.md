---
description: Coding conventions and workflow guardrails for Slipwise.
---

# Coding & Workflow Conventions

- **Domain Boundaries (`internal/`)**: Keep domain logic separated within `internal/auth`, `internal/config`, `internal/slip`, and `internal/webhook`. Avoid circular dependencies between domain packages.
- **Embedded Assets (`static/`)**: `main.go` embeds `static/*` into the Go binary. When making frontend changes in `frontend/` that need to be served by the Go binary, rebuild frontend assets (`npm run build` in `frontend/`).
- **Configuration & Secrets**: Never hardcode credentials or commit local config files containing secrets. Use `config.sample.toml` as the reference for new configuration keys.
- **Localization (`i18n/`)**: Keep translation keys synchronized across localization JSON files in `i18n/` when adding or updating user-facing text.
- **Verification**: Run relevant Go tests (`go test ./...`) or frontend builds (`npm run build` in `frontend/`) after making code changes.
