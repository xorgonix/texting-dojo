# Execution Plan — Texting Dojo Upgrade (Specs 1–6)

Source: `UPDATES/start.md` directive. Spec 2.md repaired by user on 2026-08-25 to be
the Coach Engine spec; Spec 3.md remains a duplicate of the same content (the mobile
UI spec described in start.md was never provided).

## Status: ALL SPECS IMPLEMENTED ✅

Commits (in order):
- `f1e7852` wip: baseline before spec 1-6 upgrade work
- `dc9cc81` feat(coach): debrief transcript audit with persona thoughts and pressure coaching triggers
- `3aea3b6` feat(marketing): public landing page, dating course sales page and gated three-turn demo
- `1eb9e11` feat(lms): course collections, Bunny signed video delivery, payment webhook and lesson deep-links
- `72f2a6b` feat(compliance): legal pages, cookie notice, account cascade deletion, rate limiting and session maintenance
- `cb40da5` fix(coach): allow hints in every active session mode

## Spec 1 — Core Memory Pipeline & Prompt Integration ✅

- [x] 1a. `llm/types.go`: `PersonaMemory` struct + `PersonaConfig.Memory`.
      (Spec's `TurnContext` type doesn't exist here; memory threads via
      `PracticeContext.PersonaConfig` instead.)
- [x] 1b. `nodes/shared.go`: `LoadPersonaMemory` hydrates from `session_memories`
      + `persona_user_memories` inside `BuildPracticeContext`.
- [x] 1c. `llm/prompts.go`: "What You Know About This Person" section +
      preamble-suppression CRITICAL RULE in system & reply prompts.
- [x] 1d. `flows.TextingTurn` → `nodes.MaybeRefreshMemoriesAsync` (every 5 user
      turns, async) + per-session mutex lock + `last_updated_sequence` stale-write
      guard; memory records are now upserted (were duplicated before).
- [x] 1e. Persona replies capped at `llm.PersonaReplyMaxTokens` (300); coach
      hint/question calls use the same cap.
- [x] 1f. Tests: prompt memory section, preamble rule, JSON slice parsing,
      HasContent (`llm/llm_test.go`, `nodes/memory_test.go`).

## Spec 2 — Coach Engine, Live Hints & Conversation Review ✅

Mostly pre-existing (hint/coach/replay routes, training feedback). Added:
- [x] 2a. Debrief "Full Transcript Audit" accordion with per-message
      `persona_private_perception_md` ("💭 Secretly thinking") — both template
      path and HTMX snapshot renderer; `hydratePerceptions` matches by speaker+content.
- [x] 2b. Pressure/perceived_neediness >6 micro-coaching trigger; soft 💡 fallback
      alert on hint failure; hints allowed in all modes.

## Spec 4 (file) — Marketing Site, Sales Page, Demo Widget ✅

- [x] 4a. `GET /` renders `landing.html` for guests; authed users → `/dashboard`.
- [x] 4b. Hero, pillars, persona lineup (emma/zoe/tessa/liam/marcus), pricing grid.
- [x] 4c. `GET /course/dating` sales page (problem, curriculum accordion, $97 stack, guarantee).
- [x] 4d. `POST /demo/turn`: JWT-signed `demo_session` cookie (keyed to users auth
      secret), fixed weak-opener/tessa, turn-3 blurred conversion gate partial.
      Demo history lives in the cookie; no DB writes for anonymous visitors.
- [x] Tests: state roundtrip, tampered-token rejection, gate logic, landing/sales/
      gate template rendering (`handlers/marketing_test.go`).

## Spec 5 (file) — LMS, Bunny Tokens, Payment Webhooks ✅

- [x] 5a. Collections courses/modules/lessons/user_enrollments (+relations) and
      seed of The Modern Dating Playbook (4 modules × 3 lessons mapped to scenario slugs).
- [x] 5b. Config `payment.webhook_secret`, `bunny.library_id/token_key/embed_base_url`;
      `config.example.json` updated.
- [x] 5c. `internal/security/bunny.go`: SHA-256 `GenerateBunnyToken` + embed URL builder;
      handler supports custom embed base URL; empty config ⇒ setup notice instead of iframe.
- [x] 5d. `POST /api/webhooks/payment`: constant-time signature check against
      webhook_secret, transactional user auto-provisioning (verified, random password)
      + active enrollment upsert.
- [x] 5e. `GET /course` overview; `GET /course/{slug}` → first lesson redirect;
      `GET /course/{course_slug}/{lesson_slug}` enrollment-gated lesson viewer with
      2-hour signed URLs; course.html + lesson.html templates.
- [x] 5f. Deep-linking `/session/new?scenario=&persona=` radio preselection;
      navbar "My Courses"; tests for Bunny token math.

## Spec 6 (file) — Compliance, Security, Maintenance ✅

- [x] 6a. `/privacy`, `/terms`, `/delete-data` pages; essential-cookie toast banner
      (Alpine + localStorage dismiss); "Account settings" menu item.
- [x] 6b. `POST /account/delete`: single-transaction cascade (enrollments,
      persona memories, memory events, all sessions + children incl. flow runs/steps,
      user record), clears auth cookie.
- [x] 6c. Sliding-window rate limiter (30 turns/hour/user) on message endpoint →
      429 HTMX warning.
- [x] 6d. Conservative harassment moderation filter (whitespace-normalized match)
      → 422 soft warning; persona conduct-boundary disengagement rule in system prompt.
- [x] 6e. Abandoned-session cleaner in scheduler: every 6h, active sessions untouched
      >48h → status abandoned.
- [x] 6f. Tests: limiter sliding-window behavior incl. expiry, moderation cases.

## Deviations & notes

- SQLite backups/Litestream = deployment configuration, intentionally not app code.
- Spec's `cmd/server/main.go` doesn't exist; cleaner lives in the existing scheduler.
- Spec's `TurnContext` type didn't exist; memory rides on `PersonaConfig`.
- Demo widget keeps conversation history inside the signed cookie (stateless server);
  swap to DB-backed demo sessions if it needs longer transcripts.
