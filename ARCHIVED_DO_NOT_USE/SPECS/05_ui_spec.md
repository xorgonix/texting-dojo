# UI Spec

Use Go templates + HTMX + small Alpine + DaisyUI v5 CDN.

## Pages

### Dashboard

Shows:
- start new practice
- recent sessions
- available scenarios

### New Session

User selects:
- scenario
- persona
- mode: simulation or training

### Chat Session

Shows:
- scenario title
- user objective
- persona card summary
- chat message stream
- input box
- send button
- end session button
- generate debrief button

Chat must render message stream by sequence.

Do not assume user/persona pairs.

## Message bubbles

Use DaisyUI chat bubbles.

Speaker styles:
- user: right-aligned
- persona: left-aligned
- coach: system/info style
- system: muted

## HTMX interactions

- POST user message
- return updated message fragment
- poll for pending persona messages
- generate debrief
- end session

## Alpine interactions

Allowed:
- auto-scroll to bottom
- typing indicator
- disable send while submitting
- simple countdown/delay display

Do not make Alpine the main state manager.