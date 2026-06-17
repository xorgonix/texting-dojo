# Texting with Intention — Week One MVP

## Project

Build the first MVP for **Texting with Intention**, the first product under the broader **Communication with Intention** platform.

## Public positioning

**Texting with Intention**  
**Practice before you hit send.**

This is an AI-assisted communication training environment. It helps users rehearse important text-message conversations before they happen in real life.

This is not a dating service, matchmaking platform, social network, adult chat service, or pickup tool. The app does not introduce users to other users. It helps users practice communication when they already have a reason to speak with someone.

## Core user loop

```
User signs in
→ chooses a scenario
→ chooses a persona
→ practices texting
→ persona responds realistically
→ system stores message stream and state
→ user receives optional coaching/debrief
```

## Week-one goal

Prove the core simulation loop:

```
User message
→ persona interprets it
→ hidden state updates
→ persona responds believably
→ user can learn from the exchange
```

## MVP must include

- user accounts
- scenario selection
- persona selection
- chat/texting interface
- message stream storage
- persona replies through LLM flow
- persona-initiated messages support
- basic debrief generation
- PocketBase collections
- Go server/routes/templates
- HTMX chat interactions
- DaisyUI v5 styling

## MVP should avoid

- full SPA architecture
- payments
- voice
- business/email/speech modules
- user-created personas
- toxic personas
- complex analytics dashboard
- vector memory as a hard dependency

## Stack

- Go application/router
- Go templates
- PocketBase for auth/database/admin
- Go Pocket Flow style workflow orchestration
- HTMX for partial updates
- Alpine.js only for small local UI behaviors
- DaisyUI v5 via CDN
- LLM API called server-side only