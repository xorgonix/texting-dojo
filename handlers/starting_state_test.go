package handlers

import (
	"testing"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

// personaWithStartingState spins up an isolated test app and returns a persona
// record whose starting_state_json carries the given payload.
func personaWithStartingState(t *testing.T, raw string) *core.Record {
	t.Helper()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Cleanup() })

	col := core.NewBaseCollection("personas")
	col.Fields.Add(
		&core.TextField{Name: "name"},
		&core.TextField{Name: "slug"},
		&core.JSONField{Name: "starting_state_json"},
	)
	if err := app.Save(col); err != nil {
		t.Fatalf("save personas collection: %v", err)
	}

	record := core.NewRecord(col)
	record.Set("name", "Test Persona")
	record.Set("slug", "test-persona")
	if raw != "" {
		record.Set("starting_state_json", raw)
	}
	if err := app.Save(record); err != nil {
		t.Fatalf("save persona: %v", err)
	}

	reloaded, err := app.FindFirstRecordByFilter("personas", "slug = {:slug}", dbx.Params{"slug": "test-persona"})
	if err != nil {
		t.Fatalf("reload persona: %v", err)
	}
	return reloaded
}

func TestInitialStateFor(t *testing.T) {
	t.Run("uses persona starting_state_json when configured", func(t *testing.T) {
		persona := personaWithStartingState(t, `{"engagement":8,"warmth":2,"irritation":6}`)
		got := initialStateFor(persona)
		if got.Engagement != 8 || got.Warmth != 2 || got.Irritation != 6 {
			t.Fatalf("initialStateFor() = %+v, want engagement=8 warmth=2 irritation=6", got)
		}
	})

	t.Run("falls back to baseline on missing field", func(t *testing.T) {
		persona := personaWithStartingState(t, "")
		if got := initialStateFor(persona); got != defaultStartingState() {
			t.Fatalf("initialStateFor() = %+v, want default baseline", got)
		}
	})

	t.Run("falls back to baseline on invalid JSON", func(t *testing.T) {
		persona := personaWithStartingState(t, `{not json`)
		if got := initialStateFor(persona); got != defaultStartingState() {
			t.Fatalf("initialStateFor() = %+v, want default baseline", got)
		}
	})

	t.Run("falls back to baseline on all-zero state", func(t *testing.T) {
		persona := personaWithStartingState(t, `{}`)
		if got := initialStateFor(persona); got != defaultStartingState() {
			t.Fatalf("initialStateFor() = %+v, want default baseline", got)
		}
	})

	t.Run("nil persona yields baseline", func(t *testing.T) {
		if got := initialStateFor(nil); got != defaultStartingState() {
			t.Fatalf("initialStateFor(nil) = %+v, want default baseline", got)
		}
	})
}
