package nodes

import (
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// newPersonaForTest adds an active persona record to the harness app.
func newPersonaForTest(t *testing.T, app core.App) *core.Record {
	t.Helper()
	persona := core.NewRecord(mustCollection(t, app, "personas"))
	persona.Set("name", "Delay Persona")
	persona.Set("slug", "delay-persona")
	persona.Set("status", "active")
	if err := app.Save(persona); err != nil {
		t.Fatalf("save persona: %v", err)
	}
	return persona
}

func TestScheduleDelayedReply(t *testing.T) {
	app, sessionID := newMessageTestApp(t)

	persona := newPersonaForTest(t, app)

	record, err := ScheduleDelayedReply(app, sessionID, persona.Id, "queued reply text", "private thought", 60)
	if err != nil {
		t.Fatalf("ScheduleDelayedReply error = %v", err)
	}

	if record.GetString("message_type") != "delayed_reply" {
		t.Errorf("message_type = %q, want delayed_reply", record.GetString("message_type"))
	}
	if record.GetString("status") != "pending" {
		t.Errorf("status = %q, want pending", record.GetString("status"))
	}
	if record.GetString("content") != "queued reply text" {
		t.Errorf("content = %q", record.GetString("content"))
	}
	if record.GetString("persona_private_perception_md") != "private thought" {
		t.Errorf("perception not stored on scheduled row")
	}

	scheduledFor := record.GetDateTime("scheduled_for").Time()
	minWait := time.Now().UTC().Add(55 * time.Second)
	maxWait := time.Now().UTC().Add(80 * time.Second)
	if scheduledFor.Before(minWait) || scheduledFor.After(maxWait) {
		t.Errorf("scheduled_for = %s, want between %s and %s (60s base + jitter)",
			scheduledFor.Format(time.RFC3339), minWait.Format(time.RFC3339), maxWait.Format(time.RFC3339))
	}
}

func TestDeliverScheduledReplyVerbatim(t *testing.T) {
	app, sessionID := newMessageTestApp(t)
	persona := newPersonaForTest(t, app)

	scheduled, err := ScheduleDelayedReply(app, sessionID, persona.Id, "the pre-generated reply", "hidden perception", -1)
	if err != nil {
		t.Fatalf("ScheduleDelayedReply error = %v", err)
	}

	message, err := DeliverScheduledReply(app, scheduled)
	if err != nil {
		t.Fatalf("DeliverScheduledReply error = %v", err)
	}

	if message.GetString("speaker") != "persona" {
		t.Errorf("speaker = %q, want persona", message.GetString("speaker"))
	}
	if message.GetString("message_kind") != "persona_reply" {
		t.Errorf("message_kind = %q, want persona_reply", message.GetString("message_kind"))
	}
	if message.GetString("content") != "the pre-generated reply" {
		t.Errorf("content = %q, want verbatim pre-generated reply", message.GetString("content"))
	}
	if message.GetString("persona_private_perception_md") != "hidden perception" {
		t.Errorf("perception = %q, want copied onto message", message.GetString("persona_private_perception_md"))
	}
	if scheduled.GetString("status") != "sent" {
		t.Errorf("scheduled status = %q, want sent", scheduled.GetString("status"))
	}
	if scheduled.GetString("created_message") != message.Id {
		t.Errorf("created_message = %q, want %q", scheduled.GetString("created_message"), message.Id)
	}
}

func TestDeliverScheduledReplyCancelsWhenSessionInactive(t *testing.T) {
	app, sessionID := newMessageTestApp(t)
	persona := newPersonaForTest(t, app)

	session, err := app.FindRecordById("sessions", sessionID)
	if err != nil {
		t.Fatal(err)
	}
	session.Set("status", "completed")
	if err := app.Save(session); err != nil {
		t.Fatal(err)
	}

	scheduled, err := ScheduleDelayedReply(app, sessionID, persona.Id, "too late", "", -1)
	if err != nil {
		t.Fatalf("ScheduleDelayedReply error = %v", err)
	}

	if _, err := DeliverScheduledReply(app, scheduled); err == nil {
		t.Fatal("DeliverScheduledReply should error for inactive session")
	}
	if !strings.EqualFold(scheduled.GetString("status"), "cancelled") {
		t.Errorf("scheduled status = %q, want cancelled", scheduled.GetString("status"))
	}
}

