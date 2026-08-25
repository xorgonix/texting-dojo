# AGENTS.md

## Run & test
- Run: `go run . serve`. The app refuses any other args — server address, debug, and
  scheduler settings come only from `config.json` (copy from `config.example.json`;
  unknown JSON fields cause startup failure).
- Tests: `go test ./...` (stdlib only). Single package: `go test ./llm/`.

## Architecture
- Single Go module wrapping PocketBase v0.39 as a library (`pocketbase.New()` in main.go).
- Request flow: `handlers/` (HTMX routes + templates in `templates/`) → `flows/`
  (PocketFlowGo pipelines, e.g. `TextingTurn`) → `nodes/` (pipeline steps) →
  `llm/` (OpenAI-compatible client targeting LM Studio; prompts live in `llm/prompts.go`).
- Collections: no migrations. Schema is registered and seeded on every bootstrap via
  `models.RegisterCollections` / `models.SeedContent` (main.go OnBootstrap hook).
- Background scheduler in `handlers/scheduler.go` sends delayed persona messages;
  interval set by `scheduler.poll_interval_seconds` in config.
- `llm.use_server_host: true` rewrites the LLM base URL host to the machine's LAN IPv4,
  keeping the original port — fails startup without a usable LAN IP.
- Debug logging goes through `internal/debuglog` (gated by `debug` in config), not plain `log`.

## Gotchas
- `github.com/lalolv/PocketFlowGo` resolves via a go.mod `replace` to the local
  untracked `PocketFlowGo-main/PocketFlowGo-main/` — builds fail without it.
- `UPDATES/` contains current specs (Spec 1–6) plus PocketBase/DaisyUI reference docs.
  Ignore `ARCHIVED_DO_NOT_USE/` entirely; it's stale.
- Files like `nodes/turn.go.9222902108548010993` are editor backup artifacts, not source.
- Commits use conventional style: `feat: ...` / `fix: ...`.
