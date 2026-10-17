# AGENTS.md

## Run & test
- Run: `go run . serve`. The app refuses any other args — server address, debug, and
  scheduler settings come only from `config.json` (copy from `config.example.json`;
  unknown JSON fields cause startup failure).
- Tests: `go test ./...` (stdlib only). Single package: `go test ./llm/`.
- Smoke test: `pwsh -NoProfile -File scripts/verify.ps1` — boots the server, checks
  `/`, `/login`, `/register`, `/help`, the hero demo mockup, and one POST `/demo/turn`
  (502 = LLM down but graceful, still a pass), then tears down. `-SkipDemo` skips the
  LLM turn. It refuses to run if the port is already listening — stop the instance
  instead of force-killing.
- Backup: `pwsh -NoProfile -File scripts/backup.ps1` zips `pb_data/` into `backups/`
  (keeps 7; `backups/` is gitignored). Refuses to run while an instance is listening.
- NEVER just stop the `go` process when you started `go run . serve`: kill the whole
  process tree (the actual `texting-dojo` child binary outlives `go` and leaves a
  stale instance bound to the port that serves stale templates).

## Architecture
- Single Go module wrapping PocketBase v0.39 as a library (`pocketbase.New()` in main.go).
- Request flow: `handlers/` (HTMX routes + templates in `templates/`) → `flows/`
  (PocketFlowGo pipelines, e.g. `TextingTurn`) → `nodes/` (pipeline steps) →
  `llm/` (OpenAI-compatible client targeting LM Studio; prompts live in `llm/prompts.go`).
- Collections: no migrations. Schema is registered and seeded on every bootstrap via
  `models.RegisterCollections` / `models.SeedContent` (main.go OnBootstrap hook).
  Full component/sequence/ER diagrams live in `docs/SYSTEM.md`.
- Background scheduler in `handlers/scheduler.go` sends delayed persona messages;
  interval set by `scheduler.poll_interval_seconds` in config.
- `llm.use_server_host: true` rewrites the LLM base URL host to the machine's LAN IPv4,
  keeping the original port — fails startup without a usable LAN IP.
- Debug logging goes through `internal/debuglog` (gated by `debug` in config), not plain `log`.
- Account settings page `/account` (`handlers/account.go`): email/password change
  requires the current password and rotates the auth token key (other sessions
  signed out); handlers are rate-limited (8/15min). The PB `/_/` dashboard is
  loopback-gated in `handlers/routes.go`. No email recovery exists.

## Gotchas
- `github.com/lalolv/PocketFlowGo` resolves via a go.mod `replace` to the local
  untracked `PocketFlowGo-main/PocketFlowGo-main/` — builds fail without it.
- `UPDATES/` contains current specs (Spec 1–6) plus PocketBase/DaisyUI reference docs.
  `UPDATES/SPEC_multilingual.md` is a requirements map for future work, not an
  execution directive. Ignore `ARCHIVED_DO_NOT_USE/` entirely; it's stale.
- Files like `nodes/turn.go.9222902108548010993` are editor backup artifacts, not source.
- Commits use conventional style: `feat: ...` / `fix: ...`.
