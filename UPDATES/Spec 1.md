---
created: 2026-08-25T13:37:36-04:00
modified: 2026-08-25T13:44:54-04:00
updated: 2026-08-25T13:44
---
This specification details the architectural updates required to integrate user memory into live LLM prompts, trigger periodic mid-session memory indexing, and enforce token budget safety.

---
````
1
## Spec 1: Core Memory Pipeline & Prompt Integration Engine

### 1. Memory Context Injection into Prompts

**Current Deficit:** The system extracts `session_memories` and `persona_user_memories` into PocketBase, but these records are never retrieved or injected into the prompt context during active messaging turns.

**Technical Changes Required:**

* **Data Struct Extensions (`llm/types.go`):**
* Update `PersonaConfig` and `TurnContext` to include structured memory fields:


```go
type PersonaMemory struct {
    KnownFacts        []string `json:"known_facts"`
    OpenLoops         []string `json:"open_loops"`
    ObservedPatterns  []string `json:"observed_patterns"`
    PersonaPerception string   `json:"persona_perception"`
}

```




* **Database Querying (`nodes/shared.go` / `handlers/sessions.go`):**
* In `BuildPracticeContext`, query `persona_user_memories` for the active `user` and `persona`.


* Query `session_memories` for the active `session`.


* Parse `known_facts_json`, `open_loops_json`, and `observed_patterns_json` and attach them to the `PracticeContext`.




* **Prompt Assembly (`llm/prompts.go`):**
* Update `BuildPersonaSystemPrompt` to render a dedicated memory section if memory items are present:


```text
## What You Know About This Person
- Facts Learned: [Known Facts]
- Open Topics/Unresolved: [Open Loops]
- Observed Communication Habits: [Observed Patterns]
- Your Private Impression: [Persona Perception]

```





---

### 2. Mid-Session Periodic Memory Indexing

**Current Deficit:** Memory updating (`updateSessionMemory` and `updatePersonaUserMemory`) only fires inside `NewQueueMemoryUpdateNode` when `EndSession` is explicitly triggered. Long conversations lose context as earlier messages fall outside the history window.

**Technical Changes Required:**

* **Periodic Trigger Logic (`flows/turn.go` / `nodes/turn.go`):**
* Update `TextingTurn` flow to inspect the current conversation turn count.


* Trigger background memory indexing asynchronously every **5 turns** without delaying the HTTP response:


```go
if turnCount > 0 && turnCount%5 == 0 {
    go func() {
        _ = nodes.UpdateSessionMemory(app, engine, sessionID)
        _ = nodes.UpdatePersonaUserMemory(app, engine, sessionID)
    }()
}

```




* **Concurrency Guard:**
* Add a atomic lock or sequence check (`last_updated_sequence`) in `session_memories` to prevent concurrent background memory LLM jobs from overlapping if messages are sent rapidly.





---

### 3. Token Cap & Output Truncation Guardrails

**Current Deficit:** Completion requests capped at 180 tokens result in `finish_reason="length"` when the LLM outputs conversational preamble before delivering its answer.

**Technical Changes Required:**

* **Token Cap Elevation (`llm/client.go` / `handlers/sessions.go`):**
* Raise the completion limit for persona replies and coach hints from `180` to **`250–300` max tokens**.




* **System Prompt Preamble Suppression (`llm/prompts.go`):**
* Add strict output formatting instructions to `BuildPersonaSystemPrompt` and `BuildPersonaReplyPrompt`:


> *"CRITICAL RULE: Never include intros, greetings, meta-commentary, or conversational preamble (e.g., do not say 'Sure, here is my text:'). Output ONLY the direct text message reply."*
> 





---

### 4. Agentic Execution Checklist for OpenCode

1. **`llm/types.go`**: Add `PersonaMemory` struct to `PersonaConfig` and `TurnContext`.


2. **`nodes/shared.go`**: Extend `BuildPracticeContext` to query `session_memories` and `persona_user_memories` from PocketBase and hydrate `PersonaMemory`.


3. **`llm/prompts.go`**: Update `BuildPersonaSystemPrompt` to append the memory context block and the preamble suppression rule.


4. **`nodes/turn.go`**: Add cadence check (`turnCount % 5 == 0`) inside `NewSavePersonaReplyNode` or `TextingTurn` to trigger asynchronous background memory updates.


5. **`llm/client.go` & `handlers/sessions.go**`: Update default `maxTokens` on chat completion calls to `250`.


6. **Tests**: Update `llm_test.go` and `handlers_test.go` to verify that memory blocks render in prompts and completion requests receive the updated token limits.



---

