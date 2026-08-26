package nodes

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"texting-dojo/models"
)

// newMessageTestApp boots an isolated PocketBase test app with this project's
// collections registered plus one fully-linked practice session to attach
// messages to.
func newMessageTestApp(t *testing.T) (core.App, string) {
	t.Helper()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Cleanup() })

	if err := models.RegisterCollections(app); err != nil {
		t.Fatalf("RegisterCollections() error = %v", err)
	}

	usersCol, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	user := core.NewRecord(usersCol)
	user.Set("email", fmt.Sprintf("seq-%d@example.com", time.Now().UnixNano()))
	user.Set("password", "sup3rSecr3t!pass")
	if err := app.Save(user); err != nil {
		t.Fatalf("save user: %v", err)
	}

	scenario := core.NewRecord(mustCollection(t, app, "scenarios"))
	scenario.Set("name", "Seq Scenario")
	scenario.Set("slug", fmt.Sprintf("seq-scenario-%d", time.Now().UnixNano()))
	scenario.Set("status", "active")
	if err := app.Save(scenario); err != nil {
		t.Fatalf("save scenario: %v", err)
	}

	persona := core.NewRecord(mustCollection(t, app, "personas"))
	persona.Set("name", "Seq Persona")
	persona.Set("slug", fmt.Sprintf("seq-persona-%d", time.Now().UnixNano()))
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
	if err := app.Save(session); err != nil {
		t.Fatalf("save session: %v", err)
	}

	return app, session.Id
}

func mustCollection(t *testing.T, app core.App, name string) *core.Collection {
	t.Helper()
	col, err := app.FindCollectionByNameOrId(name)
	if err != nil {
		t.Fatalf("find collection %s: %v", name, err)
	}
	return col
}

// TestSaveMessageConcurrentSequencesAreUnique proves sequence allocation is
// atomic: N concurrent SaveMessage calls for one session must produce exactly
// the sequences 1..N with no duplicates and no lost writes.
func TestSaveMessageConcurrentSequencesAreUnique(t *testing.T) {
	app, sessionID := newMessageTestApp(t)

	const writers = 16
	type result struct {
		seq int
		err error
	}
	results := make(chan result, writers)

	var wg sync.WaitGroup
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			record, err := SaveMessage(app, sessionID, "user", "", fmt.Sprintf("message-%d", i))
			if err != nil {
				results <- result{err: err}
				return
			}
			results <- result{seq: record.GetInt("sequence")}
		}(i)
	}
	wg.Wait()
	close(results)

	seen := map[int]bool{}
	for r := range results {
		if r.err != nil {
			t.Fatalf("SaveMessage failed: %v", r.err)
		}
		if seen[r.seq] {
			t.Fatalf("duplicate sequence %d allocated concurrently", r.seq)
		}
		seen[r.seq] = true
	}
	for want := 1; want <= writers; want++ {
		if !seen[want] {
			t.Errorf("sequence %d missing from allocated set", want)
		}
	}
}
