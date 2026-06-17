# PocketBase Database Schema

Use PocketBase collections.

PocketBase built-in `users` collection handles account authentication.

---

# `archetypes`

Reusable persona behavior patterns.

Fields:

```
name: text, required
slug: text, required, unique
description: editor/text
domain: text, default "social_texting"
base_state_json: json
response_policy_md: editor/text
triggers_json: json
turnoffs_json: json
scoring_sensitivities_json: json
difficulty_min: number
difficulty_max: number
status: select ["draft", "active", "archived"]
```

---

# `variations`

Configured subtype of an archetype.

Fields:

```
archetype: relation -> archetypes, required
name: text, required
slug: text, required, unique
description: editor/text
context_json: json
voice_modifiers_json: json
state_modifiers_json: json
trigger_modifiers_json: json
difficulty_adjustment: number
status: select ["draft", "active", "archived"]
```

---

# `personas`

Actual simulated texting personas.

Fields:

```
variation: relation -> variations, required
name: text, required
slug: text, required, unique
public_profile_md: editor/text
private_profile_md: editor/text
voice_sample_md: editor/text
boundaries_json: json
starting_state_json: json
allowed_mediums_json: json
allowed_scenarios: relation -> scenarios, multiple
created_by: relation -> users, optional
visibility: select ["system", "private", "shared"], default "system"
status: select ["draft", "active", "archived"]
```

For week one, use only `visibility = system`.

---

# `scenarios`

Training situations.

Fields:

```
name: text, required
slug: text, required, unique
description: editor/text
medium: text, default "text_message"
domain: text, default "social_texting"
initiator: select ["user", "persona"], default "user"
user_objective: editor/text
starting_context_md: editor/text
user_opening_prompt_md: editor/text
persona_opening_message: editor/text
difficulty: number
success_conditions_json: json
failure_conditions_json: json
suggested_archetypes: relation -> archetypes, multiple
status: select ["draft", "active", "archived"]
```

If `initiator = user`, show `user_opening_prompt_md`.

If `initiator = persona`, create/display a persona opener when the session starts.

---

# `sessions`

One practice conversation.

Fields:

```
user: relation -> users, required
scenario: relation -> scenarios, required
persona: relation -> personas, required
mode: select ["simulation", "training"], default "simulation"
initiator: select ["user", "persona"], default "user"
current_state_json: json
session_summary_md: editor/text
status: select ["active", "completed", "abandoned"], default "active"
started_at: date
ended_at: date
```

---

# `messages`

Message stream for a session.

Do not use paired turns. Store every message separately.

Fields:

```
session: relation -> sessions, required
sequence: number, required
speaker: select ["user", "persona", "coach", "system"], required
message_kind: select [
  "user_message",
  "persona_opener",
  "persona_reply",
  "persona_follow_up",
  "persona_double_text",
  "persona_re_engagement",
  "coach_note",
  "system_note"
]
content: editor/text, required
in_response_to: relation -> messages, optional
scheduled_message: relation -> scheduled_messages, optional
analysis_json: json
state_before_json: json
state_delta_json: json
state_after_json: json
persona_private_perception_md: editor/text
coach_feedback_md: editor/text
llm_model: text
tokens_in: number
tokens_out: number
estimated_cost: number
```

The UI renders messages by `sequence`.

---

# `scheduled_messages`

Pending persona-initiated messages.

Fields:

```
session: relation -> sessions, required
persona: relation -> personas, required
message_type: select [
  "opener",
  "follow_up",
  "double_text",
  "re_engagement",
  "delayed_reply",
  "scenario_event"
]
status: select ["pending", "sent", "cancelled", "expired"], default "pending"
scheduled_for: date, optional
trigger_condition_json: json
content: editor/text
generation_prompt_md: editor/text
created_message: relation -> messages, optional
```

For MVP, due messages can be dispatched by a simple periodic job or checked on page load/poll.

---

# `debriefs`

Session feedback.

Fields:

```
session: relation -> sessions, required
overall_result: text
coach_summary_md: editor/text
persona_perspective_md: editor/text
strengths_json: json
weaknesses_json: json
recommended_replay_md: editor/text
```

---

# `session_memories`

Rolling memory for a session.

Fields:

```
session: relation -> sessions, required
summary_md: editor/text
known_facts_json: json
open_loops_json: json
user_patterns_json: json
persona_perception_md: editor/text
last_updated_sequence: number
```

---

# `persona_user_memories`

Longer-term memory between user and persona/archetype.

Fields:

```
user: relation -> users
persona: relation -> personas, optional
archetype: relation -> archetypes, optional
memory_scope: select ["persona", "archetype", "global_texting"]
summary_md: editor/text
observed_patterns_json: json
strengths_json: json
recurring_issues_json: json
coach_notes_md: editor/text
confidence: number
```

---

# `memory_events`

Append-only notable observations.

Fields:

```
user: relation -> users
session: relation -> sessions
persona: relation -> personas
archetype: relation -> archetypes
event_type: select ["pattern", "preference", "mistake", "strength", "boundary", "scenario_result"]
content_md: editor/text
importance: number
confidence: number
status: select ["active", "superseded", "archived"]
```

---

# Optional later: `memory_embeddings`

Use only if sqlite-vec or another local vector option is added.

Fields:

```
memory_event: relation -> memory_events
source_collection: text
source_id: text
embedding_model: text
metadata_json: json
```

Actual vector storage may live in a separate SQLite extension table rather than PocketBase JSON.

---

# `flow_runs`

Optional but useful for metrics.

```
flow_name: text
flow_version: text
user: relation -> users
session: relation -> sessions
status: select ["started", "completed", "failed"]
started_at: date
ended_at: date
duration_ms: number
provider: text
model: text
tokens_in: number
tokens_out: number
estimated_cost: number
error_message: text
metadata_json: json
```

---

# `flow_steps`

Optional but useful for metrics.

```
flow_run: relation -> flow_runs
step_name: text
step_order: number
step_type: text
status: select ["started", "completed", "failed"]
duration_ms: number
tokens_in: number
tokens_out: number
estimated_cost: number
metadata_json: json
```