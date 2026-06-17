# Flow Specs

Use Go Pocket Flow style orchestration.

## persona_turn_flow

Input:
- session_id
- user_message

Steps:
1. Store user message.
2. Load session/persona/scenario/state.
3. Load recent messages.
4. Load session memory.
5. Build prompt.
6. Call LLM.
7. Validate JSON.
8. Store persona reply.
9. Update session state.
10. Optionally schedule persona event.
11. Optionally store coach note.
12. Update memory if needed.
13. Return HTMX fragment.

## persona_event_flow

Used for:
- opener
- follow-up
- double text
- delayed reply
- re-engagement
- scenario event

Input:
- session_id
- event_type

Output:
- persona message
- optional state delta

## scheduled_message_dispatch_flow

Runs periodically.

Steps:
1. Find pending scheduled_messages due now.
2. Create corresponding persona messages.
3. Mark scheduled messages as sent.
4. Emit metrics.

## session_debrief_flow

Input:
- session_id

Steps:
1. Load full session.
2. Summarize arc.
3. Identify strengths.
4. Identify weaknesses.
5. Generate persona perspective.
6. Recommend replay.
7. Store debrief.

## memory_update_flow

Runs every few turns or at session end.

Creates/updates:
- session_memories
- memory_events
- persona_user_memories