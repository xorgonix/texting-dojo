# Execution Plan — Texting Dojo Upgrade (Specs 1–6)

Source: `UPDATES/start.md` directive. Spec 2.md repaired by user on 2026-08-25 to be
the Coach Engine spec (was a duplicate of Spec 1); old "Spec 3.md" is still a duplicate
of the coach-engine content — per start.md it should become "Mobile UI Refactoring".
Awaiting repair or confirmation before treating Spec 3 as mobile UI work.

## Spec 1 — Core Memory Pipeline & Prompt Integration

- [ ] 1a. `llm/types.go`: add `PersonaMemory` struct; expose on `PersonaConfig.Memory`.
      (Spec's `TurnContext` type does not exist in this codebase; memory is threaded
      via `PracticeContext.PersonaConfig` instead.)
- [ ] 1b. `nodes/shared.go`: hydrate memory in `BuildPracticeContext` from
      `session_memories` + `persona_user_memories` (parse the three JSON arrays +
      perception/summary).
- [ ] 1c. `llm/prompts.go`: render "What You Know About This Person" section when
      memory present; add preamble-suppression CRITICAL RULE to system + reply prompts.
- [ ] 1d. Mid-session indexing: cadence check (`turnCount % 5 == 0`) after persona reply
      save in `flows.TextingTurn`, async goroutine; concurrency guard via
      `last_updated_sequence` comparison in `UpdateSessionMemory`.
- [ ] 1e. Explicit max-token caps: persona replies 300, coach hint/question 300.
- [ ] 1f. Tests: memory renders in prompts; guard logic.

## Spec 2 — Coach Engine, Live Hints & Conversation Review, Live Hints & Review

- [ ] 2a. Debrief transcript accordion with per-message `persona_private_perception_md`
      (hint/replay/training-feedback already implemented — verified).
- [ ] 2b. Add pressure/perceived_neediness >6 triggers to training micro-coaching.

## Spec 4 (content) — Marketing Site, Sales Page, Demo Widget

- [ ] 4a. `GET /` renders landing page for guests; redirect authed users to /dashboard.
- [ ] 4b. `templates/landing.html` (hero, pillars, personas, pricing).
- [ ] 4c. `GET /course/dating` + `templates/sales_dating.html`.
- [ ] 4d. `POST /demo/turn` with `demo_session` cookie, fixed weak-opener/tessa,
      turn-3 conversion gate partial.

## Spec 5 (content) — LMS, Bunny Tokens, Payment Webhooks

- [ ] 5a. Collections: courses, modules, lessons, user_enrollments (+relations).
- [ ] 5b. Config: payment.webhook_secret, bunny.library_id/token_key/embed_base_url;
      update config.example.json.
- [ ] 5c. `internal/security/bunny.go`: GenerateBunnyToken (SHA-256) + embed URL.
- [ ] 5d. `handlers/payments.go`: POST /api/webhooks/payment (verify secret,
      upsert user, activate enrollment).
- [ ] 5e. `handlers/course.go`: GET /course, GET /course/{course_slug}/{lesson_slug}
      w/ enrollment checks + 2h signed URLs; templates lesson.html + course.html.
- [ ] 5f. Deep-linking: /session/new?scenario=&persona= preselect; navbar My Courses.

## Spec 6 (content) — Compliance, Security, Maintenance

- [ ] 6a. /privacy /terms /delete-data pages; cookie toast banner; navbar account menu.
- [ ] 6b. POST /account/delete transactional cascade purge.
- [ ] 6c. Sliding-window rate limiter (30 turns/hr/user) on message endpoint.
- [ ] 6d. Input moderation filter + persona conduct-boundary rule.
- [ ] 6e. Abandoned session cleaner (every 6h, active >48h → abandoned) in scheduler.
- [ ] 6f. SQLite backup = deploy-time concern (Litestream/PB backups), not app code.

## Loop rules

Per task: implement → `go build ./... && go vet ./... && go test ./...` → atomic
conventional commit. Pause and ask user on spec ambiguity or breaking conflicts.
