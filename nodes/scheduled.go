package nodes

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"texting-dojo/internal/debuglog"
)

// delayedReplyBaseSeconds is the minimum natural pause before any persona
// reply lands, so even an "instant" answer never feels machine-gun.
const delayedReplyBaseSeconds = 3

// maxDelayedReplySeconds mirrors the LLM-side delay clamp (6h).
const maxDelayedReplySeconds = 6 * 60 * 60

// ScheduleDelayedReply queues a pre-generated persona reply for delivery at
// now + delaySeconds + small random jitter. The jitter keeps repeated replies
// from landing on suspiciously exact intervals; the base floor keeps even
// zero-delay answers from appearing mechanically instant.
func ScheduleDelayedReply(app core.App, sessionID, personaID, content, perception string, delaySeconds int) (*core.Record, error) {
	base := delaySeconds
	if base < delayedReplyBaseSeconds {
		base = delayedReplyBaseSeconds
	}
	if base > maxDelayedReplySeconds {
		base = maxDelayedReplySeconds
	}
	jitter := rand.IntN(base/4 + 1)
	total := base + jitter
	if total > maxDelayedReplySeconds {
		total = maxDelayedReplySeconds
	}

	col, err := app.FindCollectionByNameOrId("scheduled_messages")
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(col)
	record.Set("session", sessionID)
	record.Set("persona", personaID)
	record.Set("message_type", "delayed_reply")
	record.Set("status", "pending")
	record.Set("scheduled_for", time.Now().UTC().Add(time.Duration(total)*time.Second).Format(time.RFC3339))
	record.Set("content", content)
	if perception != "" {
		record.Set("persona_private_perception_md", perception)
	}
	if err := app.Save(record); err != nil {
		return nil, err
	}
	debuglog.Printf("schedule: queued delayed_reply session_id=%s deliver_in=%ds", sessionID, total)
	return record, nil
}

// DeliverScheduledReply persists a due pre-generated reply as a real persona
// message (verbatim - no extra LLM call), copies the stored perception onto
// it, and marks the scheduled row sent. Sessions that went inactive while the
// reply was waiting get their row cancelled instead.
func DeliverScheduledReply(app core.App, scheduled *core.Record) (*core.Record, error) {
	sessionID := scheduled.GetString("session")

	session, err := app.FindRecordById("sessions", sessionID)
	if err != nil {
		_ = cancelScheduled(app, scheduled)
		return nil, fmt.Errorf("load session: %w", err)
	}
	if session.GetString("status") != "active" {
		_ = cancelScheduled(app, scheduled)
		return nil, fmt.Errorf("session inactive")
	}

	message, err := SaveMessage(app, sessionID, "persona", "persona_reply", scheduled.GetString("content"))
	if err != nil {
		return nil, err
	}
	if perception := scheduled.GetString("persona_private_perception_md"); perception != "" {
		message.Set("persona_private_perception_md", perception)
		if err := app.Save(message); err != nil {
			debuglog.Printf("schedule: failed to copy perception message_id=%s error=%v", message.Id, err)
		}
	}

	scheduled.Set("created_message", message.Id)
	scheduled.Set("status", "sent")
	if err := app.Save(scheduled); err != nil {
		return message, fmt.Errorf("mark scheduled sent: %w", err)
	}
	return message, nil
}

func cancelScheduled(app core.App, scheduled *core.Record) error {
	scheduled.Set("status", "cancelled")
	return app.Save(scheduled)
}
