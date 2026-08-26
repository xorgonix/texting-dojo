# OpenCode Master Execution Directive: Texting Dojo (Rehearse) Upgrade

You are acting as an autonomous senior Go/PocketBase software engineer. Your task is to refactor, upgrade, and expand the existing **Texting Dojo (Rehearse)** codebase based on the system source code and the specifications located in the FIXES.md file in the  `UPDATE/` directory.

---


Here is the step-by-step implementation plan to merge your LLM calls, fix message delays, handle sequence numbers atomically, and load dynamic persona states.

**1. Merge Analysis and Generation into a Single LLM Prompt**

Combine analysis and response drafting into a single JSON call inside `llm/prompts.go` and `llm/engine.go` to cut API latency in half.

* **Update Prompt Output Schema (`llm/prompts.go`):** Instruct the system prompt to return a unified JSON payload:
```json
{
  "state_delta": { "engagement": 1, "warmth": 1, "irritation": -1 },
  "perception": "Private internal thought about user message",
  "reply": "Persona's actual text message reply",
  "delay_seconds": 15
}

```


* **Simplify `nodes/turn.go` Workflow:** Replace `NewAnalyzeUserMessageNode` and `NewGeneratePersonaReplyNode` with a single `NewProcessTurnNode` in `flows/turn.go`.

**2. Implement Non-Blocking UI with Persona-Driven Delays**

Make text responses feel organic by separating user sending from persona replying.

* **Update `sendMessageHandler` (`handlers/sessions.go`):**
* Save the user's incoming message.
* Queue the persona reply in `scheduled_messages` using the model's generated `delay_seconds` (factoring in a small random jitter).
* Immediately return **only** the user's message HTML bubble to the frontend.


* **Leverage Existing Polling (`/session/{id}/poll`):** The client's HTMX polling loop will fetch and render the persona's response as soon as its `scheduled_for` timestamp expires.

**3. Load Dynamic Persona Starting States**

Remove the hardcoded initial state block in `createSessionHandler` (`handlers/sessions.go`).

* Change the state initialization to read directly from the database record:
```go
startingStateJSON := persona.GetString("starting_state_json")
startingState := parsePersonaState(startingStateJSON)
session.Set("current_state_json", stateToJSON(startingState))

```



**4. Ensure Atomic Sequence Numbers with DB Transactions**

Prevent race conditions and duplicate sequences by executing message inserts inside a PocketBase transaction lock.

* **Update `SaveMessage` (`nodes/turn.go`):**
```go
func SaveMessage(app core.App, sessionID, speaker, kind, content string) (*core.Record, error) {
    var record *core.Record
    err := app.RunInTransaction(func(txApp core.App) error {
        var lastSeq int
        err := txApp.DB().
            Select("COALESCE(MAX(sequence), 0)").
            From("messages").
            Where(dbx.HashExp{"session": sessionID}).
            Row(&lastSeq)
        if err != nil {
            return err
        }

        col, err := txApp.FindCollectionByNameOrId("messages")
        if err != nil {
            return err
        }

        record = core.NewRecord(col)
        record.Set("session", sessionID)
        record.Set("speaker", speaker)
        record.Set("content", content)
        record.Set("sequence", lastSeq+1)
        if kind != "" {
            record.Set("message_kind", kind)
        }
        return txApp.Save(record)
    })
    return record, err
}

```



**5. Clean Up Mode Selection UI**

To prevent user confusion while coaching feedback nodes are disabled:

* **Update `templates/new_session.html`:** Remove or comment out the "Mode" radio selection block and default the hidden form value `mode` to `"simulation"`.



You are completely right about real-world texting semantics. Nobody formally signs off or ends a text thread with a goodbye—conversations pause, sit idle for days, and resume naturally. Tying memory extraction exclusively to an explicit session termination button breaks the reality of how people communicate.

Here is the supplementary technical instruction set to handle background memory updates, sliding history windows, full 12-register emotional prompt injection, telemetry logging, and scheduler lock guards.

---

**1. Incremental Memory Extraction & Real-World Session Lifecycle**

* **Modify Memory Triggering (`nodes/turn.go`):** Remove the assumption that memory only updates when a session ends. In `NewQueueMemoryUpdateNode` (or right after saving a persona reply), check the conversation message count. Trigger memory consolidation asynchronously in a goroutine every 4 to 6 turns:
```go
// Inside turn processing after persona reply is saved:
if len(state.Context.History)%6 == 0 {
    go func(sID string) {
        _ = UpdateSessionMemory(app, engine, sID)
        _ = UpdatePersonaUserMemory(app, engine, sID)
    }(state.SessionID)
}

```


* **Keep Sessions Open:** Do not build auto-close timeouts or kill active sessions when a browser disconnects. Let threads remain active indefinitely until the user manually triggers a full session debrief.

---

**2. Bounded Context Window (Sliding History)**

* **Update History Retrieval (`nodes/shared.go`):** In `BuildConversationHistory`, reduce the message fetch limit from 100 to 12. Retrieve the latest 12 messages sorted by sequence descending, then reverse the array to chronological order.
```go
records, err := app.FindRecordsByFilter(
    "messages",
    "session = {:sessionId}",
    "-sequence", // Sort newest first
    12, 0,       // Cap sliding window to 12 messages
    map[string]any{"sessionId": sessionId},
)

```


* **Rely on Injected Memory:** Let long-term details flow through the injected memory prompt rather than flooding the raw prompt context with obsolete chat logs.

---

**3. Complete 12-Register Emotional Prompting**

* **Update Prompt Formatter (`llm/prompts.go`):** Expand `BuildPersonaSystemPrompt` and `BuildPersonaReplyPrompt` to render all 12 `PersonaState` metrics rather than a truncated subset.
```go
b.WriteString("## Your Current Emotional State\n")
b.WriteString(fmt.Sprintf("- Engagement: %.0f/10 | Trust: %.0f/10 | Comfort: %.0f/10\n", state.Engagement, state.Trust, state.Comfort))
b.WriteString(fmt.Sprintf("- Curiosity: %.0f/10 | Respect: %.0f/10 | Resistance: %.0f/10\n", state.Curiosity, state.Respect, state.Resistance))
b.WriteString(fmt.Sprintf("- Irritation: %.0f/10 | Warmth: %.0f/10 | Playfulness: %.0f/10\n", state.Irritation, state.Warmth, state.Playfulness))
b.WriteString(fmt.Sprintf("- Pressure: %.0f/10 | Perceived Neediness: %.0f/10 | Momentum: %.0f/10\n\n", state.Pressure, state.PerceivedNeediness, state.Momentum))

```



---

**4. Telemetry & Flow Metadata Logging (`flow_runs` / `flow_steps`)**

* **Write Execution Records (`nodes/turn.go`):** Record telemetry whenever an LLM call completes. Insert an entry into PocketBase's `flow_runs` collection tracking tokens, latency, and model name.
```go
func recordFlowRun(app core.App, sessionID, flowName, model string, tokensIn, tokensOut int, durationMs int64) {
    col, err := app.FindCollectionByNameOrId("flow_runs")
    if err != nil { return }

    rec := core.NewRecord(col)
    rec.Set("session", sessionID)
    rec.Set("flow_name", flowName)
    rec.Set("status", "completed")
    rec.Set("model", model)
    rec.Set("tokens_in", tokensIn)
    rec.Set("tokens_out", tokensOut)
    rec.Set("duration_ms", durationMs)
    _ = app.Save(rec)
}

```



---

**5. Atomic Scheduler Locks to Prevent Double-Sends**

* **Claim Messages Before Processing (`handlers/scheduler.go`):** Update `processDueMessages` to claim pending scheduled items inside an atomic transaction by switching their status to `processing` before kicking off LLM work.
```go
func (s *Scheduler) processDueMessages() {
    now := time.Now().UTC().Format(time.RFC3339)

    var claimedRecords []*core.Record
    _ = s.app.RunInTransaction(func(txApp core.App) error {
        records, err := txApp.FindRecordsByFilter(
            "scheduled_messages",
            "status = 'pending' && scheduled_for <= {:now}",
            "scheduled_for",
            10, 0,
            map[string]any{"now": now},
        )
        if err != nil || len(records) == 0 { return err }

        for _, r := range records {
            r.Set("status", "processing")
            if err := txApp.Save(r); err == nil {
                claimedRecords = append(claimedRecords, r)
            }
        }
        return nil
    })

    for _, r := range claimedRecords {
        s.processScheduledMessage(r)
    }
}

```


UI changes:  
**UI/UX, Visual Layout, and Commercial Polish Instructions**

---

### **1. Togglable "Vibe Inspector" (X-Ray Drawer)**

Add a user-controlled Inspector panel in `templates/chat.html` that exposes the persona's inner `perception` and the 12 live emotional registers without cluttering the primary chat interface.

* **Alpine.js State & Header Toggle:**
Add `showInspector: false` to the Alpine.js component scope in `templates/chat.html`. Add a toggle button in the header bar:
```html
<button @click="showInspector = !showInspector" 
        class="btn btn-sm btn-outline gap-2"
        :class="{ 'btn-active btn-primary': showInspector }">
    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"/></svg>
    <span>Vibe Inspector</span>
</button>

```


* **Color-Coded Register Drawer:**
Create a collapsible top panel or slide-over drawer below the header rendering the 12 registers in three categorized color groups:
* **Connection (Green):** Warmth, Trust, Comfort, Engagement
* **Energy (Blue):** Playfulness, Curiosity, Momentum
* **Friction (Red/Orange):** Irritation, Resistance, Pressure, Perceived Neediness


```html
<div x-show="showInspector" x-collapse x-cloak class="bg-base-300/50 border-b border-base-300 p-4 space-y-4">
    <!-- Persona Inner Thought -->
    <div x-show="latestPerception" class="bg-base-100 rounded-xl p-3 border border-primary/20 shadow-sm">
        <div class="text-xs font-bold uppercase tracking-wider text-primary mb-1">Persona's Mind</div>
        <p class="text-sm italic text-base-content/80" x-text="latestPerception"></p>
    </div>

    <!-- 12-Register Grid -->
    <div class="grid grid-cols-2 md:grid-cols-3 gap-3 text-xs">
        <!-- Connection Group -->
        <div class="space-y-1.5 bg-base-100 p-2.5 rounded-lg border border-success/20">
            <div class="font-bold text-success">Connection</div>
            <div>Warmth: <span x-text="state.warmth"></span>/10</div>
            <div>Trust: <span x-text="state.trust"></span>/10</div>
            <div>Comfort: <span x-text="state.comfort"></span>/10</div>
            <div>Engagement: <span x-text="state.engagement"></span>/10</div>
        </div>
        <!-- Energy Group -->
        <div class="space-y-1.5 bg-base-100 p-2.5 rounded-lg border border-info/20">
            <div class="font-bold text-info">Energy</div>
            <div>Playfulness: <span x-text="state.playfulness"></span>/10</div>
            <div>Curiosity: <span x-text="state.curiosity"></span>/10</div>
            <div>Momentum: <span x-text="state.momentum"></span>/10</div>
        </div>
        <!-- Friction Group -->
        <div class="space-y-1.5 bg-base-100 p-2.5 rounded-lg border border-warning/20">
            <div class="font-bold text-warning">Friction</div>
            <div>Irritation: <span x-text="state.irritation"></span>/10</div>
            <div>Resistance: <span x-text="state.resistance"></span>/10</div>
            <div>Pressure: <span x-text="state.pressure"></span>/10</div>
            <div>Neediness: <span x-text="state.perceived_neediness"></span>/10</div>
        </div>
    </div>
</div>

```



---

### **2. Card Overflow & Layout Bug Remediation**

Fix cramped containers, line collisions, and text truncations across all layout files.

* **Audit DaisyUI Stat & Scenario Cards (`templates/dashboard.html` & `templates/new_session.html`):**
Replace fixed line heights or rigid bounds with flexible layouts and explicit text-wrap constraints:
```html
<!-- Ensure all card headings and long descriptions wrap properly without clipping boundaries -->
<div class="card bg-base-200 shadow-sm border border-base-300 h-full flex flex-col justify-between">
    <div class="card-body p-5 space-y-2">
        <h3 class="card-title text-base font-bold break-words leading-snug">
            {{.Name}}
        </h3>
        <p class="text-sm text-base-content/70 leading-normal break-words overflow-hidden text-ellipsis">
            {{.Description}}
        </p>
    </div>
</div>

```


* **Fix Overlapping Stat Boxes (`templates/dashboard.html`):**
Ensure metric cards stack vertically on small screens and wrap text smoothly:
```html
<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
    <div class="stat bg-base-200 rounded-2xl border border-base-300 p-4">
        <div class="stat-title text-xs font-semibold uppercase tracking-wider text-base-content/60 break-words">
            Completion Rate
        </div>
        <div class="stat-value text-2xl lg:text-3xl mt-1 text-primary">
            {{.CompletionRate}}%
        </div>
    </div>
</div>

```



---

### **3. Realistic Smartphone Interface Wrapper**

Wrap the chat view inside a realistic phone mockup container to increase emotional immersion.

* **Apply Phone Frame Styling (`templates/chat.html`):**
```html
<div class="max-w-md mx-auto h-[calc(100dvh-5rem)] flex flex-col bg-base-100 rounded-[2.5rem] border-[6px] border-base-300 shadow-2xl overflow-hidden my-2">
    <!-- Top Speaker Status Bar -->
    <div class="bg-base-200 px-6 py-3 border-b border-base-300 flex items-center gap-3">
        <div class="avatar placeholder">
            <div class="bg-neutral text-neutral-content rounded-full w-9">
                <span class="text-xs font-bold">{{slice .Session.PersonaName 0 1}}</span>
            </div>
        </div>
        <div class="flex-1 min-w-0">
            <h2 class="font-bold text-sm truncate">{{.Session.PersonaName}}</h2>
            <p class="text-xs text-base-content/60 truncate" x-text="isTyping ? 'typing...' : 'Active now'"></p>
        </div>
    </div>

    <!-- Messages Stream -->
    <div id="messages" class="flex-1 overflow-y-auto p-4 space-y-3 bg-base-100/50">
        ...
    </div>
</div>

```


* **Message Clustering:**
In `templates/chat.html`, hide redundant avatar headers when consecutive messages originate from the same speaker:
```html
{{range $i, $msg := .Messages}}
<div class="chat {{if eq $msg.Speaker "user"}}chat-end{{else}}chat-start{{end}}">
    <div class="chat-bubble {{if eq $msg.Speaker "user"}}chat-bubble-primary{{else}}chat-bubble-neutral{{end}} text-sm">
        {{$msg.Content}}
    </div>
</div>
{{end}}

```



---

### **4. Enhanced Persona Cards & Dashboard Progress Charts**

* **Upgrade Persona Selection Grid (`templates/new_session.html`):**
Add visual badges, voice preview chips, and trait tags to persona selection cards:
```html
<label class="flex flex-col justify-between p-4 bg-base-200 border-2 border-base-300 rounded-2xl cursor-pointer hover:border-primary transition-all has-[:checked]:border-primary has-[:checked]:bg-primary/5">
    <div class="space-y-2">
        <div class="flex items-center justify-between">
            <span class="font-bold text-base">{{.Name}}</span>
            <span class="badge badge-sm badge-outline">{{.BestFor}}</span>
        </div>
        <p class="text-xs text-base-content/70 leading-relaxed">{{.PublicProfile}}</p>
        {{if .VoiceSample}}
        <div class="bg-base-100 rounded-lg p-2 text-xs italic text-base-content/80 border border-base-300">
            "{{.VoiceSample}}"
        </div>
        {{end}}
    </div>
    <input type="radio" name="persona" value="{{.Id}}" class="sr-only" required />
</label>

```


* **Add Skill Trend Snapshot (`templates/dashboard.html`):**
Render clear skill progress bars representing conversation mastery:
```html
<div class="card bg-base-200 border border-base-300 shadow-sm p-5 space-y-4">
    <h3 class="font-bold text-lg">Skill Progression</h3>
    <div class="space-y-3 text-xs">
        <div>
            <div class="flex justify-between mb-1 font-semibold">
                <span>Banter & Recovery</span>
                <span>78%</span>
            </div>
            <progress class="progress progress-primary w-full" value="78" max="100"></progress>
        </div>
        <div>
            <div class="flex justify-between mb-1 font-semibold">
                <span>Sincerity & Depth</span>
                <span>62%</span>
            </div>
            <progress class="progress progress-secondary w-full" value="62" max="100"></progress>
        </div>
    </div>
</div>

```



---

### **5. Subtle Audio Feedback**

Add lightweight Web Audio API sound cues for sent and received messages in `templates/chat.html`:

```javascript
const audioCtx = new (window.AudioContext || window.webkitAudioContext)();

function playChime(freq, type) {
    if (audioCtx.state === 'suspended') audioCtx.resume();
    const osc = audioCtx.createOscillator();
    const gain = audioCtx.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, audioCtx.currentTime);
    gain.gain.setValueAtTime(0.05, audioCtx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, audioCtx.currentTime + 0.2);
    osc.connect(gain);
    gain.connect(audioCtx.destination);
    osc.start();
    osc.stop(audioCtx.currentTime + 0.2);
}

// Trigger playChime(520, 'sine') when user sends message
// Trigger playChime(880, 'triangle') when persona reply arrives via poll

```

**Age & Generational Voice Integration Instructions**

**1. Database Schema & Seed Model Updates (`models/schema.go`, `models/seed.go`)**

* **Persona Schema:** Add `age` (`NumberField`) and `generation` (`SelectField`: `gen_z`, `millennial`, `gen_x`, `boomer`) to `personasCollection`.
* **User Profile Schema:** Ensure user records track `age` (`NumberField`) so personas adapt their responses based on who they are texting.
* **Scenario Schema:** Add `age_range_min` and `age_range_max` (`NumberFields`) to `scenariosCollection` to enable demographic drill filtering.
* **Seed Data:** Update `models/seed.go` to populate age and generational profiles across all default personas (e.g., Riley: 22 / Gen-Z, Emma: 28 / Millennial, Asha: 54 / Gen-X).

---

**2. Demographic Prompt Modulation (`llm/prompts.go`, `llm/types.go`)**

* **Expand LLM Structs:** Update `PersonaConfig` and `TurnContext` in `llm/types.go`:
```go
type PersonaConfig struct {
    // ... existing fields ...
    Age        int
    Generation string
    UserAge    int
}

```


* **Inject Generational Rules (`llm/prompts.go`):** Update `BuildPersonaSystemPrompt` to explicitly condition vocabulary, formatting, and life context:
```go
b.WriteString(fmt.Sprintf("## Demographic Profile\n"))
b.WriteString(fmt.Sprintf("You are %d years old (%s). You are texting with a %d-year-old user.\n\n", config.Age, config.Generation, config.UserAge))

b.WriteString("## Age & Generational Texting Rules\n")
b.WriteString("1. Match the syntax, punctuation habits, slang, and emoji style typical of a " + fmt.Sprintf("%d", config.Age) + "-year-old.\n")
b.WriteString("2. Reflect life priorities, work pressure, and availability consistent with your age demographic.\n")
b.WriteString("3. Evaluate age gaps or generational rapport naturally in your internal perception.\n\n")

```



---

**3. Frontend UI & Demographic Filtering (`templates/new_session.html`, `templates/chat.html`)**

* **Persona Selection Badges (`templates/new_session.html`):** Display age badges prominently on every persona card:
```html
<div class="flex items-center gap-2">
    <span class="font-bold text-base">{{.Name}}, {{.Age}}</span>
    <span class="badge badge-sm badge-outline">{{.Generation}}</span>
</div>

```


* **Age Cohort Filter (`templates/new_session.html`):** Add Alpine.js quick-filter tabs on the selection page (`All`, `Gen-Z (18-26)`, `Millennial (27-42)`, `Gen-X / Boomer (43+)`) to let users quickly target specific practice demographics.
* **Inspector Panel Demographic Readout (`templates/chat.html`):** Render the age dynamic inside the Vibe Inspector drawer (`"Emma (28) ↔ You (35)"`) to make generational context transparent during practice.




once you have thought this thru and created a place to accomplish these things, let me know and i will put you in build mode.    Do each todo item, test the work, and it it passes, thyen start on the next  task item.
