# System architecture — Texting with Intention

Last updated: 2026-10-17. This document is the map of the running system:
components, request flow, data model, and operational tooling. Code-level
shortcuts live in [`AGENTS.md`](../AGENTS.md); user-facing behavior lives in
[`USER_MANUAL.md`](../USER_MANUAL.md).

## The stack in one paragraph

A single Go binary wrapping **PocketBase v0.39** as a library: PocketBase
supplies the database (SQLite), auth, record layer, and admin dashboard; the
app layers practice-domain logic on top. The HTTP surface is **HTMX** — every
route in `handlers/` serves HTML fragments from `templates/`, so the browser
never sees JSON and never leaves the render loop. Conversation turns are
executed by **PocketFlowGo** pipelines (`flows/`) built from node steps
(`nodes/`), whose only external dependency is the LLM client in `llm/`
targeting an **OpenAI-compatible server** (LM Studio by default). Everything is
configured from one `config.json`; unknown fields fail startup.

## Component diagram

```mermaid
graph TD
    subgraph browser["Browser"]
        UI["HTMX pages + poll loop<br/>chat, dashboard, debrief, demos"]
    end

    subgraph zoneServer["Go server process"]
        subgraph zoneHTTP["HTTP layer"]
            H["handlers/<br/>routes, auth, account, demo,<br/>marketing, sessions, share"]
            T["templates/<br/>34 HTML templates + partials"]
        end
        F["flows/<br/>TextingTurn, DelayedFollowUp,<br/>EndSession, Debrief"]
        N["nodes/<br/>turn pipeline steps, memory,<br/>sequences, scheduled helpers"]
        L["llm/<br/>PersonaEngine + Client<br/>prompts, retry, JSON repair"]
        SCH["handlers/scheduler.go<br/>background poll loop"]
        SEC["internal/security<br/>HMAC demo state, share tokens"]
        CFG["internal/config<br/>strict config.json"]
        DBG["internal/debuglog<br/>gated debug output"]
        REC["nodes/turn.go recordFlowRun<br/>flow_runs telemetry"]
        PB["PocketBase core<br/>collections, records, SQLite"]
    end

    LMS["LM Studio or any<br/>OpenAI-compatible server<br/>/v1/chat/completions"]
    BS["Bunny Stream<br/>(lesson videos)"]
    PAY["Payment provider<br/>(sales webhooks)"]

    UI -- "htmx requests & form posts" --> H
    H -- "renders" --> T
    H -- "user message / scheduled turn" --> F
    F --> N
    N -- "llm.TurnContext" --> L
    L -- "1 call per turn<br/>retry + backoff" --> LMS
    SCH -- "DeliverScheduledReply /<br/>DelayedFollowUp" --> F
    SCH -- "claim due messages" --> PB
    N --> PB
    H --> PB
    L --> PB
    REC --> PB
    H -- "lesson embeds" --> BS
    H -- "verified via webhook secret" --> PAY
    CFG -.-> H
    SEC -.-> H
    DBG -.-> L
```

## Life of one user turn

```mermaid
sequenceDiagram
    autonumber
    participant U as User browser
    participant S as sendMessageHandler
    participant P as SaveUserMessageNode
    participant T as ProcessTurnNode
    participant E as PersonaEngine (llm)
    participant M as SchedulePersonaReplyNode
    participant Sch as Scheduler
    participant V as poll handler

    U->>S: POST message (htmx)
    S->>P: persist user message
    Note over P: MAX(sequence)+1 allocated<br/>inside one transaction
    S->>T: TurnState (persona, history window, state)
    T->>E: ProcessTurnWithUsage(TurnContext)
    E->>E: 1 LLM call: state delta + perception<br/>reply + delay_seconds (retry on transient errors)
    E-->>T: PersonaResponse + token telemetry
    T->>T: record flow_runs row (fail-safe)
    T->>M: advance session state, queue reply
    Note over M: scheduled_messages row<br/>status=pending, scheduled_for=now+delay
    S-->>U: user bubble (HTMX fragment)

    V->>Sch: GET /session/{id}/poll (every few s)
    Note over Sch: claims due rows (status=processing),<br/>never double-sends
    Sch->>Sch: DeliverScheduledReply → persona message
    V-->>U: persona bubble (typing pause + message)
```

The turn is **one LLM call**: the model returns its state delta, private
perception, texted reply, and a realistic delay in a single JSON payload
(`llm.BuildProcessTurnPrompt`). Two HTTP-level safety nets sit in
`llm/client.go`: transient transport errors / 5xx / 429 get retried with
jittered backoff, and a JSON payload that dies under
`finish_reason=length` is retried once with a doubled token cap (bounded at
4096). When the LLM is unreachable the turn fails gracefully — the user gets a
"coach couldn't answer" fragment, never a stack trace.

## Data model (ER)

PocketBase owns `users` (auth, with `age`). Everything else is a base
collection created by `models.RegisterCollections` on every bootstrap — there
are no migrations; schema history is code history.

```mermaid
erDiagram
    USERS ||--o{ SESSIONS : "owns"
    SCENARIOS ||--o{ SESSIONS : "hosts"
    PERSONAS ||--o{ SESSIONS : "plays"
    PERSONAS }o--o{ SCENARIOS : "allowed_scenarios"
    ARCHETYPES ||--o{ VARIATIONS : "varied by"
    VARIATIONS ||--o{ PERSONAS : "specializes"

    SESSIONS ||--o{ MESSAGES : "contains"
    MESSAGES }o--|| MESSAGES : "in_response_to"
    MESSAGES }o--o| SCHEDULED_MESSAGES : "delivered from"
    SESSIONS ||--o{ SCHEDULED_MESSAGES : "queues"
    PERSONAS ||--o{ SCHEDULED_MESSAGES : "would send"
    SCHEDULED_MESSAGES }o--o| MESSAGES : "created_message"

    SESSIONS ||--o| DEBRIEFS : "produces"
    SESSIONS ||--o| SESSION_MEMORIES : "remembers within"
    USERS ||--o{ PERSONA_USER_MEMORIES : "observed by"
    PERSONAS ||--o{ PERSONA_USER_MEMORIES : "observes"
    USERS ||--o{ MEMORY_EVENTS : "accumulates"
    PERSONAS ||--o{ MEMORY_EVENTS : "keyed by"
    SESSIONS ||--o{ MEMORY_EVENTS : "learned in"
    ARCHETYPES ||--o{ MEMORY_EVENTS : "optionally typed by"
    USERS }o--o| FLOW_RUNS : "triggers"
    SESSIONS }o--o| FLOW_RUNS : "measures"
    FLOW_RUNS ||--o{ FLOW_STEPS : "steps"

    COURSES ||--o{ MODULES : "contains"
    MODULES ||--o{ LESSONS : "orders"
    SCENARIOS }o--o| LESSONS : "practice with"
    USERS ||--o{ USER_ENROLLMENTS : "holds"
    COURSES ||--o{ USER_ENROLLMENTS : "grants"

    USERS {
        string id PK
        int age
    }
    ARCHETYPES {
        string name
        string slug
        json base_state_json
        json scoring_sensitivities_json
        number difficulty_min
        number difficulty_max
        string status
    }
    VARIATIONS {
        string name
        json voice_modifiers_json
        json state_modifiers_json
        number difficulty_adjustment
    }
    SCENARIOS {
        string name
        string slug
        string medium
        string domain
        string initiator
        string starting_context_md
        number age_range_min
        number age_range_max
        json success_conditions_json
        json failure_conditions_json
    }
    PERSONAS {
        string name
        string persona_set "dating | conflict | review_board | book_review | editor"
        number age
        string generation
        string voice_sample_md
        json boundaries_json
        json starting_state_json
        string visibility "system | private | shared"
    }
    SESSIONS {
        string mode "simulation | training"
        string initiator
        string objective
        json current_state_json
        string status "active | completed | abandoned | archived"
        string share_token "optional read-only share link"
    }
    MESSAGES {
        number sequence "per-session, atomic"
        string speaker "user | persona | coach | system"
        string message_kind
        string content
        json state_delta_json
        string persona_private_perception_md
    }
    SCHEDULED_MESSAGES {
        string message_type "opener | follow_up | double_text | re_engagement | delayed_reply | scenario_event"
        string status "pending | processing | sent | cancelled | expired"
        date scheduled_for
        string content
        string persona_private_perception_md
    }
    DEBRIEFS {
        string overall_result
        string coach_summary_md
        string persona_perspective_md
        json conversation_snapshot_json
    }
    SESSION_MEMORIES {
        string summary_md
        json known_facts_json
        json open_loops_json
        json user_patterns_json
    }
    PERSONA_USER_MEMORIES {
        string memory_scope
        string summary_md
        json observed_patterns_json
        number confidence
    }
    MEMORY_EVENTS {
        string event_type "pattern | preference | mistake | strength | boundary | scenario_result"
        string content_md
        number importance
        string status "active | superseded | archived"
    }
    FLOW_RUNS {
        string flow_name
        string status "started | completed | failed"
        number duration_ms
        string model
        number tokens_in
        number tokens_out
    }
    FLOW_STEPS {
        string step_name
        number step_order
        number duration_ms
    }
    COURSES {
        string title
        number price_cents
        string status
    }
    MODULES {
        string title
        number order
    }
    LESSONS {
        string title
        string bunny_video_id
        string slug
    }
    USER_ENROLLMENTS {
        string status "active | canceled | refunded"
        date enrolled_at
    }
```

### Memory in the model

Memory lives at three scopes, in relevance order at prompt time: the last 12
messages (`messages`, the history window), the session's `session_memories`
row (facts, open loops, persona perception), and durable cross-session
`memory_events` for the user/persona pair (top-10 by importance, plus
`persona_user_memories` observed patterns). End-of-session memory refresh runs
asynchronously after the session closes.

## Collections quick reference

| Collection | Written by | Lifespan |
| --- | --- | --- |
| `sessions` | sessions handlers, flows | practice conversations |
| `messages` | turn nodes, share hint | full transcript, ordered by `sequence` |
| `scheduled_messages` | SchedulePersonaReply, scheduler | the delayed-delivery queue |
| `debriefs` | debrief flow | one per completed session |
| `session_memories` | memory extraction flow | refreshed during/after session |
| `persona_user_memories`, `memory_events` | memory flows | long-lived persona knowledge |
| `flow_runs`, `flow_steps` | process-turn node | LLM cost/latency telemetry |
| `courses`, `modules`, `lessons`, `user_enrollments` | PB admin, sales hooks | paid instruction content |
| `archetypes`, `variations` | PB admin | persona generation templates |

## Operations

- **Run:** `go run . serve` — the only flag-bearing entry is the command name;
  all behavior lives in `config.json` (`server.http_address`, `llm.*`
  incl. `use_server_host` LAN rewrite, `debug`, `scheduler.poll_interval_seconds`,
  `payment.webhook_secret`, `bunny.*`).
- **Smoke test:** `pwsh -NoProfile -File scripts/verify.ps1` boots the server,
  checks public routes + hero demo mockup + one turn (502 = LLM down yet
  graceful = pass), tears down the whole process tree.
- **Backup:** `pwsh -NoProfile -File scripts/backup.ps1` zips `pb_data/` (the
  entire database) into `backups/`, keeping 7, and refuses to snapshot a live
  instance. See the script header for the `schtasks` scheduling one-liner.
- **CI:** every push and PR runs build, `go vet ./...`, `go test ./...` on the
  GitHub runner; the untracked go.mod `replace` target is materialized by
  cloning `lalolv/PocketFlowGo` upstream (byte-identical to the local snapshot).
- **Telemetry:** one `flow_runs` row per turn LLM call — tokens in/out,
  latency, model, failure messages. Telemetry failures never break a turn.
- **Security model:** ownership checked on every session/message read;
  rate limiters: login 10/15min, signup 5/hr, account settings 8/15min,
  messaging 30/hr; credential change rotates the auth token key (forces all
  other sessions out); `/_/` admin is loopback-gated; share tokens allow
  read-only conversation links; demo state is HMAC-signed; payment webhooks
  are rejected until `payment.webhook_secret` is set.

## Known soft spots (deliberate, documented)

- Token caps (`ProcessTurnMaxTokens` 2048 etc.) are judgment-sized, not
  measured — the `Truncated` flag on `CallTelemetry` exists to make that
  measurable.
- The only true end-to-end turn test is a live `verify.ps1` against a running
  LLM; CI validates the rest.
- Multi-language support is planned but not started
  (`UPDATES/SPEC_multilingual.md`).
