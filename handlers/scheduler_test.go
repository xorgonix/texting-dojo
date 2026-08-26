package handlers

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"texting-dojo/models"
)

func newSchedulerHarness(t *testing.T) core.App {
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
	user.Set("email", fmt.Sprintf("sched-%d@example.com", time.Now().UnixNano()))
	user.Set("password", "sup3rSecr3t!pass")
	if err := app.Save(user); err != nil {
		t.Fatal(err)
	}

	scenarioCol, _ := app.FindCollectionByNameOrId("scenarios")
	scenario := core.NewRecord(scenarioCol)
	scenario.Set("name", "Sched Scenario")
	scenario.Set("slug", fmt.Sprintf("sched-%d", time.Now().UnixNano()))
	scenario.Set("status", "active")
	if err := app.Save(scenario); err != nil {
		t.Fatal(err)
	}

	personaCol, _ := app.FindCollectionByNameOrId("personas")
	persona := core.NewRecord(personaCol)
	persona.Set("name", "Sched Persona")
	persona.Set("slug", fmt.Sprintf("sched-p-%d", time.Now().UnixNano()))
	persona.Set("status", "active")
	if err := app.Save(persona); err != nil {
		t.Fatal(err)
	}

	sessionCol, _ := app.FindCollectionByNameOrId("sessions")
	session := core.NewRecord(sessionCol)
	session.Set("user", user.Id)
	session.Set("scenario", scenario.Id)
	session.Set("persona", persona.Id)
	session.Set("mode", "simulation")
	session.Set("status", "active")
	if err := app.Save(session); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {})
	_ = session

	return app
}

func seedScheduled(t *testing.T, app core.App, status string, dueOffset time.Duration) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId("scheduled_messages")
	if err != nil {
		t.Fatal(err)
	}
	record := core.NewRecord(col)
	record.Set("message_type", "delayed_reply")
	record.Set("status", status)
	record.Set("scheduled_for", time.Now().UTC().Add(dueOffset).Format(time.RFC3339))
	record.Set("content", "queued text for " + status)
	if err := app.Save(record); err != nil {
		t.Fatalf("seed scheduled (%s): %v", status, err)
	}
	return record
}

// TestClaimDueMessagesAtomic proves the claim step: only due pending rows are
// flipped to processing (persisted), future rows and non-pending rows are left
// untouched, and a second claim pass finds nothing new.
func TestClaimDueMessagesAtomic(t *testing.T) {
	app := newSchedulerHarness(t)

	dueA := seedScheduled(t, app, "pending", -30*time.Second)
	dueB := seedScheduled(t, app, "pending", -1*time.Second)
	future := seedScheduled(t, app, "pending", 5*time.Minute)
	sent := seedScheduled(t, app, "sent", -60*time.Second)

	now := time.Now().UTC()
	claimed := claimDueMessages(app, now)

	claimedIDs := map[string]bool{}
	for _, r := range claimed {
		claimedIDs[r.Id] = true
		t.Logf("claimed id=%s status=%s scheduled_for=%s content=%q", r.Id[:6], r.GetString("status"), r.GetString("scheduled_for"), r.GetString("content"))
	}
	if len(claimed) != 2 {
		t.Fatalf("claimed = %d rows, want 2 (dueA,dueB)", len(claimed))
	}
	if !claimedIDs[dueA.Id] || !claimedIDs[dueB.Id] {
		t.Error("claim did not include both due pending rows")
	}
	for _, r := range claimed {
		if r.GetString("status") != "processing" {
			t.Errorf("claimed row %s status = %q, want processing", r.Id, r.GetString("status"))
		}
	}

	// Persisted state check.
	for id, wantStatus := range map[string]string{
		dueA.Id: "processing", dueB.Id: "processing",
		future.Id: "pending", sent.Id: "sent",
	} {
		row, err := app.FindRecordById("scheduled_messages", id)
		if err != nil {
			t.Fatalf("reload %s: %v", id, err)
		}
		if got := row.GetString("status"); got != wantStatus {
			t.Errorf("row %s persisted status = %q, want %q", id[:6], got, wantStatus)
		}
	}

	// Second tick must find nothing new to claim.
	if again := claimDueMessages(app, now); len(again) != 0 {
		t.Errorf("second claim returned %d rows, want 0", len(again))
	}
}

// TestSchedulerSourceHasNoAbandonSweeper guards the FIXES.md lifecycle
// decision at the source level: sessions stay open indefinitely, so the
// scheduler must not contain any abandoned-session sweeper.
func TestSchedulerSourceHasNoAbandonSweeper(t *testing.T) {
	raw, err := os.ReadFile("scheduler.go")
	if err != nil {
		t.Fatalf("read scheduler.go: %v", err)
	}
	source := string(raw)
	for _, banned := range []string{"cleanAbandonedSessions", "abandonedSessionMaxAge", `"abandoned"`} {
		if strings.Contains(source, banned) {
			t.Errorf("scheduler still references abandoned-session sweeping via %q", banned)
		}
	}
}

