Here is the complete technical specification for **Spec 2: Mid-Session Coach Engine, Live Hints & Conversation Review**.

# Spec 2: Mid-Session Coach Engine, Live Hints & Conversation Review

### 1. Mid-Session "Ask Coach" Hint Engine (`POST /session/{id}/hint`)

**Current Deficit:** Users have no way to request tactical help or text suggestions mid-conversation when stuck.

**Technical Specification:**

- **Route Registration (`handlers/routes.go`):**
    
    - Register route `POST /session/{id}/hint`.
        
- **Handler Implementation (`handlers/sessions.go` - `getCoachHintHandler`):**
    
    - Require active session authentication and ownership.
        
    - Load active practice context (`history`, `current_state_json`, `objective`, `scenario`).
        
    - Invoke the LLM with a 250-token cap using `BuildCoachHintPrompt`.
        
    - **Fallback Handling:** If the LLM call fails or times out, return a soft HTML alert instead of an error status code:
        
        HTML
        
        ```
        <div class="alert alert-warning text-xs mt-2" id="coach-hint-box">
          <span>💡 The coach couldn't generate a hint right now. Try again in a moment!</span>
        </div>
        ```
        
- **Prompt Construction (`llm/prompts.go` - `BuildCoachHintPrompt`):**
    
    Plaintext
    
    ```
    You are an expert texting coach assisting a user in real time.
    Scenario: [Scenario Name]
    User Goal: [Objective]
    Current Persona Feelings: Warmth: [Warmth]/10, Irritation: [Irritation]/10, Resistance: [Resistance]/10
    
    Analyze the recent conversation and provide a 1-2 sentence tactical recommendation on what strategy or angle the user should try next.
    CRITICAL RULE: Do NOT write the exact text for them. Give directional advice. Skip intros, greetings, and meta-commentary.
    ```
    
- **UI Trigger (`templates/chat.html`):**
    
    - Add the HTMX trigger button and container above the input form:
        
        HTML
        
        ```
        <div id="coach-hint-container" aria-live="polite"></div>
        <button type="button" 
                hx-post="/session/{{.Session.Id}}/hint" 
                hx-target="#coach-hint-container" 
                hx-indicator="#hint-spinner" 
                class="btn btn-xs btn-outline btn-info gap-1 mb-2">
            <span id="hint-spinner" class="loading loading-spinner loading-xs htmx-indicator"></span>
            💡 Ask Coach
        </button>
        ```
        

### 2. Live Micro-Coaching in Training Mode

**Current Deficit:** Training mode styling is defined, but `sendMessageHandler` remains silent during live texting.

**Technical Specification:**

- **Turn Analysis Check (`handlers/sessions.go` - `sendMessageHandler`):**
    
    - Inspect session mode (`session.GetString("mode") == "training"`).
        
    - Evaluate state deltas from the analysis pass.
        
    - **Trigger Conditions:** Trigger an inline coach note if:
        
        - `warmth` delta drops $\le -2$.
            
        - `irritation` rises $> 5$.
            
        - `perceived_neediness` or `pressure` rises $> 6$.
            
- **Inline Response Formatting:**
    
    - When triggered, append an inline info bubble directly to the HTMX turn response payload:
        
        HTML
        
        ```
        <div class="chat chat-start">
            <div class="chat-header text-xs text-info mb-1">Coach Note</div>
            <div class="chat-bubble chat-bubble-info text-xs">
                {{.CoachFeedback}}
            </div>
        </div>
        ```
        

### 3. One-Tap Drill Replay Mechanism (`POST /session/{id}/replay`)

**Current Deficit:** Users must manually re-select scenarios and personas from the dashboard after reading a debrief.

**Technical Specification:**

- **Route & Handler (`handlers/routes.go` & `handlers/sessions.go`):**
    
    - Register `POST /session/{id}/replay`.
        
    - Implement `replaySessionHandler`:
        
        1. Retrieve `scenario`, `persona`, and `mode` from the source session.
            
        2. Create a new active `sessions` record in PocketBase.
            
        3. Initialize default starting state and generate the opening persona message if required (`initiator == "persona"`).
            
        4. Set `HX-Redirect` header to `/session/{new_session_id}`.
            
- **Debrief UI Callout (`templates/debrief.html`):**
    
    - Render a primary action button at the bottom of the debrief page:
        
        HTML
        
        ```
        <button hx-post="/session/{{.Session.Id}}/replay" 
                class="btn btn-primary btn-sm sm:btn-md gap-2">
            🔄 Replay This Drill
        </button>
        ```
        

### 4. Debrief Conversation Review Enhancements

**Current Deficit:** Debriefs summarize performance but do not display turn-by-turn history with persona internal thoughts.

**Technical Specification:**

- **Transcript Audit Accordion (`templates/debrief.html`):**
    
    - Add a collapsible DaisyUI accordion section under the debrief summary displaying full transcript history.
        
    - Render persona private perceptions (`persona_private_perception_md`) alongside persona messages to show what the persona was secretly thinking during each turn.
        

### 5. Agentic Execution Checklist for OpenCode

1. **`handlers/routes.go`**: Register `POST /session/{id}/hint` and `POST /session/{id}/replay`.
    
2. **`llm/prompts.go`**: Add `BuildCoachHintPrompt` with preamble suppression rules.
    
3. **`handlers/sessions.go`**:
    
    - Implement `getCoachHintHandler` with fallback error rendering.
        
    - Update `sendMessageHandler` to append `chat-bubble-info` notes in Training Mode when state thresholds are breached.
        
    - Implement `replaySessionHandler`.
        
4. **`templates/chat.html`**: Add `#coach-hint-container` and the "💡 Ask Coach" HTMX button.
    
5. **`templates/debrief.html`**: Add the "🔄 Replay This Drill" button and transcript review accordion.
    
6. **Tests**: Add unit tests in `handlers_test.go` verifying that hint requests, training mode feedback triggers, and replay routes execute properly.
