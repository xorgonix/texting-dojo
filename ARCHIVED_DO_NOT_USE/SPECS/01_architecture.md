# Architecture Spec

## High-level architecture

```
Browser
  ↓
Go Web App / Router
  ↓
PocketBase
  ↓
Go Pocket Flow orchestration
  ↓
LLM provider
  ↓
PocketBase
  ↓
Browser
```

## Responsibilities

## Browser

Renders server templates and HTMX fragments.

Uses:

- HTML
- HTMX
- small Alpine.js helpers
- DaisyUI v5 CDN

The browser must not contain LLM API keys.

## Go Web App

Responsible for:

- routing
- rendering templates
- handling user actions
- calling PocketBase
- invoking flow functions
- returning HTMX fragments
- server-side validation

## PocketBase

Responsible for:

- user auth
- data storage
- admin UI
- collections
- sessions/messages/personas/scenarios
- scheduled persona messages
- memory records
- debriefs

## Go Pocket Flow

Use a small workflow style, not a large framework.

Primary flows:

```
persona_turn_flow
persona_event_flow
session_debrief_flow
memory_update_flow
scheduled_message_dispatch_flow
```

## LLM provider

Called only from server-side Go code.

The LLM should return structured JSON for turn analysis, state deltas, persona replies, and optional follow-up events.

---

# Frontend approach

Do not build a full SPA.

Use server-rendered templates with HTMX.

## Full-page Go templates

- dashboard
- new session
- chat session shell
- debrief screen
- login/register if not using PocketBase UI directly

## HTMX fragments

- message list
- new user message post
- persona reply result
- scheduled message polling result
- debrief result
- training feedback fragment

## Alpine.js use

Alpine is allowed only for local behavior:

- auto-scroll
- typing indicator
- send button disabled state
- basic modal toggles
- small client-side timers

Do not make Alpine the primary app state manager.

## DaisyUI

Use DaisyUI v5 via CDN for speed.

Recommended UI elements:

- navbar
- cards
- chat bubbles
- buttons
- badges
- drawer/sidebar if useful
- modal for scenario/persona details

---

# Chat behavior

The chat interface must render a stream of messages ordered by `sequence`.

Do not assume paired user/persona turns.

Messages may come from:

```
user
persona
coach
system
```

Persona messages may occur:

- at session start
- as direct replies
- as double-texts
- as delayed follow-ups
- as re-engagement messages
- as scenario events

The UI must support persona messages appearing even when the user has not just sent a message.

---

# Scheduling approach

For week one:

- Use PocketBase/Go cron-style scheduler or simple polling dispatch.
- Add `scheduled_messages`.
- A scheduled dispatcher checks for due pending persona messages.
- When due, insert a persona message into `messages`.

True background robustness is not required for MVP, but the model must support it.

---

# Development priority

Build in this order:

1. PocketBase schema
2. seed content
3. auth/dashboard
4. session creation
5. message stream UI
6. persona_turn_flow
7. persona_event_flow
8. scheduled messages
9. debrief flow
10. polish/testing