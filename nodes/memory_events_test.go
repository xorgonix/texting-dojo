package nodes

import (
	"fmt"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// TestLoadPersonaMemoryHydratesActiveEvents proves durable memory_events are
// played back into the persona prompt memory and stale/superseded ones are not.
func TestLoadPersonaMemoryHydratesActiveEvents(t *testing.T) {
	app, sessionID := newMessageTestApp(t)
	session, err := app.FindRecordById("sessions", sessionID)
	if err != nil {
		t.Fatal(err)
	}

	eventsCol := mustCollection(t, app, "memory_events")
	mkEvent := func(eventType, content string, status string, importance int) {
		t.Helper()
		rec := core.NewRecord(eventsCol)
		rec.Set("session", sessionID)
		rec.Set("user", session.GetString("user"))
		rec.Set("persona", session.GetString("persona"))
		rec.Set("event_type", eventType)
		rec.Set("content_md", content)
		rec.Set("importance", importance)
		rec.Set("status", status)
		if err := app.Save(rec); err != nil {
			t.Fatalf("save memory event: %v", err)
		}
	}

	mkEvent("mistake", "Double-texted three times in a row", "active", 8)
	mkEvent("boundary", "Do not comment on his job", "active", 9)
	mkEvent("strength", "Great listener", "archived", 10)

	memory := LoadPersonaMemory(app, session)
	if len(memory.Events) != 2 {
		t.Fatalf("events = %#v, want exactly the 2 active events", memory.Events)
	}
	if memory.Events[0].Type != "boundary" {
		t.Fatalf("top event = %#v, want the importance-9 boundary event first", memory.Events[0])
	}
	if !memory.HasContent() {
		t.Fatal("memory with events reported no content")
	}
}

// TestCreateMemoryEventDeduplicatesSameContent proves the cadence refresh does
// not pile up identical active events every five turns.
func TestCreateMemoryEventDeduplicatesSameContent(t *testing.T) {
	app, sessionID := newMessageTestApp(t)
	session, err := app.FindRecordById("sessions", sessionID)
	if err != nil {
		t.Fatal(err)
	}

	event := map[string]any{
		"type":       "mistake",
		"content":    "  Double-texted three times in a row  ",
		"importance": float64(8),
	}
	createMemoryEvent(app, sessionID, session.GetString("user"), session.GetString("persona"), event)
	createMemoryEvent(app, sessionID, session.GetString("user"), session.GetString("persona"), event)

	records, err := app.FindRecordsByFilter(
		"memory_events",
		"user = {:userId} && persona = {:personaId} && status = 'active'",
		"", 0, 0,
		map[string]any{"userId": session.GetString("user"), "personaId": session.GetString("persona")},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("memory_events rows = %d, want 1 after dedupe", len(records))
	}
	if records[0].GetString("content_md") != "Double-texted three times in a row" {
		t.Fatalf("content_md = %q, want trimmed content", records[0].GetString("content_md"))
	}
}

// TestBuildPracticeContextSetsUserAge proves the demographic prompt branch can
// fire by verifying PersonaConfig.UserAge is fed from the user record.
func TestBuildPracticeContextSetsUserAge(t *testing.T) {
	app, sessionID := newMessageTestApp(t)
	session, err := app.FindRecordById("sessions", sessionID)
	if err != nil {
		t.Fatal(err)
	}

	user, err := app.FindRecordById("users", session.GetString("user"))
	if err != nil {
		t.Fatal(err)
	}
	user.Set("age", 47)
	if err := app.Save(user); err != nil {
		t.Fatal(err)
	}

	persona := mustCollection(t, app, "personas")
	personaRec := core.NewRecord(persona)
	personaRec.Set("name", fmt.Sprintf("age-persona-%d", time.Now().UnixNano()))
	personaRec.Set("slug", fmt.Sprintf("age-persona-%d", time.Now().UnixNano()))
	personaRec.Set("status", "active")
	if err := app.Save(personaRec); err != nil {
		t.Fatal(err)
	}
	session.Set("persona", personaRec.Id)
	if err := app.Save(session); err != nil {
		t.Fatal(err)
	}

	scenario, err := app.FindRecordById("scenarios", session.GetString("scenario"))
	if err != nil {
		t.Fatal(err)
	}

	ctx, err := BuildPracticeContext(app, session, personaRec, scenario)
	if err != nil {
		t.Fatal(err)
	}
	if ctx.PersonaConfig.UserAge != 47 {
		t.Fatalf("UserAge = %d, want 47", ctx.PersonaConfig.UserAge)
	}
}
