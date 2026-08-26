package flows

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"texting-dojo/llm"
	"texting-dojo/models"
)

// newTurnHarness boots an isolated PocketBase app wired to a stub LLM that
// always answers with a fixed unified turn payload.
func newTurnHarness(t *testing.T, replyJSON string) (core.App, *llm.PersonaEngine, string) {
	t.Helper()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Cleanup() })

	if err := models.RegisterCollections(app); err != nil {
		t.Fatalf("RegisterCollections() error = %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "```json\n" + replyJSON + "\n```"},
			}},
			"usage": map[string]any{"prompt_tokens": 11, "completion_tokens": 7},
		})
	}))
	t.Cleanup(server.Close)
	engine := llm.NewPersonaEngine(llm.NewClient(server.URL, "", "stub-model", 10*time.Second))

	usersCol, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	user := core.NewRecord(usersCol)
	user.Set("email", fmt.Sprintf("flow-%d@example.com", time.Now().UnixNano()))
	user.Set("password", "sup3rSecr3t!pass")
	if err := app.Save(user); err != nil {
		t.Fatalf("save user: %v", err)
	}

	scenario := core.NewRecord(mustCollection(t, app, "scenarios"))
	scenario.Set("name", "Flow Scenario")
	scenario.Set("slug", fmt.Sprintf("flow-%d", time.Now().UnixNano()))
	scenario.Set("initiator", "user")
	scenario.Set("status", "active")
	if err := app.Save(scenario); err != nil {
		t.Fatalf("save scenario: %v", err)
	}

	persona := core.NewRecord(mustCollection(t, app, "personas"))
	persona.Set("name", "Flow Persona")
	persona.Set("slug", fmt.Sprintf("flow-p-%d", time.Now().UnixNano()))
	persona.Set("status", "active")
	if err := app.Save(persona); err != nil {
		t.Fatalf("save persona: %v", err)
	}

	session := core.NewRecord(mustCollection(t, app, "sessions"))
	session.Set("user", user.Id)
	session.Set("scenario", scenario.Id)
	session.Set("persona", persona.Id)
	session.Set("mode", "simulation")
	session.Set("status", "active")
	session.Set("current_state_json", `{"warmth":5}`)
	if err := app.Save(session); err != nil {
		t.Fatalf("save session: %v", err)
	}

	return app, engine, session.Id
}

func mustCollection(t *testing.T, app core.App, name string) *core.Collection {
	t.Helper()
	col, err := app.FindCollectionByNameOrId(name)
	if err != nil {
		t.Fatalf("find collection %s: %v", name, err)
	}
	return col
}

// TestTextingTurnQueuesReplyInsteadOfSending proves the non-blocking send
// contract from FIXES.md: the user's message persists immediately, the
// persona's reply is NOT written as a message, and exactly one pending
// delayed_reply carries the pre-generated text for later delivery.
func TestTextingTurnQueuesReplyInsteadOfSending(t *testing.T) {
	app, engine, sessionID := newTurnHarness(t,
		`{"state_delta": {"warmth": 1}, "perception": "curious about them", "reply": "stubbed persona reply", "delay_seconds": 4}`)

	result, err := TextingTurn(app, engine, sessionID, "", "hello there")
	if err != nil {
		t.Fatalf("TextingTurn error = %v", err)
	}

	if result.UserMessageRecordID == "" {
		t.Error("user message was not persisted")
	}
	if result.PersonaReply != "" {
		t.Errorf("PersonaReply = %q, want empty (delivery is deferred)", result.PersonaReply)
	}
	if result.ScheduledReplyID == "" {
		t.Fatal("no delayed_reply was scheduled")
	}

	personaMsgs, _ := app.FindRecordsByFilter("messages", "session = {:s} && speaker = 'persona'", "", 100, 0, map[string]any{"s": sessionID})
	if len(personaMsgs) != 0 {
		t.Errorf("persona messages saved = %d, want 0 (must wait for scheduled delivery)", len(personaMsgs))
	}

	pending, _ := app.FindRecordsByFilter("scheduled_messages", "session = {:s}", "", 100, 0, map[string]any{"s": sessionID})
	if len(pending) != 1 {
		t.Fatalf("scheduled rows = %d, want 1", len(pending))
	}
	row := pending[0]
	if row.GetString("message_type") != "delayed_reply" || row.GetString("status") != "pending" {
		t.Errorf("row type/status = %q/%q, want delayed_reply/pending", row.GetString("message_type"), row.GetString("status"))
	}
	if row.GetString("content") != "stubbed persona reply" {
		t.Errorf("queued content = %q, want pre-generated reply verbatim", row.GetString("content"))
	}

	// Session state advances immediately even though the visible message waits.
	session, _ := app.FindRecordById("sessions", sessionID)
	state := session.GetString("current_state_json")
	if !containsWarmth(state, 6) {
		t.Errorf("current_state_json = %s, want warmth advanced 5->6", state)
	}
}

// TestTextingTurnRecordsFlowRunTelemetry proves every turn LLM call lands a
// telemetry row in flow_runs with model, token counts, latency, and status.
func TestTextingTurnRecordsFlowRunTelemetry(t *testing.T) {
	app, engine, sessionID := newTurnHarness(t,
		`{"state_delta": {}, "perception": "p", "reply": "telemetry reply", "delay_seconds": 4}`)

	if _, err := TextingTurn(app, engine, sessionID, "", "hi again"); err != nil {
		t.Fatalf("TextingTurn error = %v", err)
	}

	runs, _ := app.FindRecordsByFilter("flow_runs", "session = {:s}", "", 10, 0, map[string]any{"s": sessionID})
	if len(runs) != 1 {
		t.Fatalf("flow_runs rows = %d, want 1", len(runs))
	}
	run := runs[0]
	if run.GetString("status") != "completed" {
		t.Errorf("status = %q, want completed", run.GetString("status"))
	}
	if run.GetString("model") != "stub-model" {
		t.Errorf("model = %q, want stub-model", run.GetString("model"))
	}
	if run.GetInt("tokens_in") != 11 || run.GetInt("tokens_out") != 7 {
		t.Errorf("tokens = %d in / %d out, want 11/7", run.GetInt("tokens_in"), run.GetInt("tokens_out"))
	}
	if run.GetInt("duration_ms") < 0 {
		t.Error("negative duration")
	}
}

func containsWarmth(stateJSON string, want float64) bool {
	var parsed struct {
		Warmth float64 `json:"warmth"`
	}
	if err := json.Unmarshal([]byte(stateJSON), &parsed); err != nil {
		return false
	}
	return parsed.Warmth == want
}
