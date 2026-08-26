package handlers

import (
	"log"
	"time"

	"texting-dojo/flows"
	"texting-dojo/llm"
	"texting-dojo/nodes"

	"github.com/pocketbase/pocketbase/core"
)

type Scheduler struct {
	app      core.App
	engine   *llm.PersonaEngine
	ticker   *time.Ticker
	interval time.Duration
	stop     chan struct{}

	maintenanceTicker *time.Ticker
}

// abandonedSessionMaxAge is how long a session can stay untouched in the
// active state before background maintenance marks it as abandoned.
const abandonedSessionMaxAge = 48 * time.Hour

// maintenanceInterval controls how often the abandoned-session cleaner runs.
const maintenanceInterval = 6 * time.Hour

func NewScheduler(app core.App, engine *llm.PersonaEngine, interval time.Duration) *Scheduler {
	return &Scheduler{
		app:      app,
		engine:   engine,
		interval: interval,
		stop:     make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.ticker = time.NewTicker(s.interval)
	go func() {
		for {
			select {
			case <-s.ticker.C:
				s.processDueMessages()
			case <-s.stop:
				s.ticker.Stop()
				return
			}
		}
	}()

	s.maintenanceTicker = time.NewTicker(maintenanceInterval)
	go func() {
		for {
			select {
			case <-s.maintenanceTicker.C:
				s.cleanAbandonedSessions()
			case <-s.stop:
				s.maintenanceTicker.Stop()
				return
			}
		}
	}()

	log.Println("Scheduler started")
}

func (s *Scheduler) Stop() {
	close(s.stop)
}

// cleanAbandonedSessions marks long-inactive sessions as abandoned so
// dashboards stay clean and stale sessions stop polling.
func (s *Scheduler) cleanAbandonedSessions() {
	cutoff := time.Now().UTC().Add(-abandonedSessionMaxAge).Format(time.RFC3339)

	sessions, err := s.app.FindRecordsByFilter(
		"sessions",
		"status = 'active' && updated < {:cutoff}",
		"",
		200, 0,
		map[string]any{"cutoff": cutoff},
	)
	if err != nil {
		log.Printf("Abandoned session cleanup failed: %v", err)
		return
	}
	if len(sessions) == 0 {
		return
	}

	count := 0
	for _, session := range sessions {
		session.Set("status", "abandoned")
		if err := s.app.Save(session); err != nil {
			log.Printf("Failed to abandon session %s: %v", session.Id, err)
			continue
		}
		count++
	}
	log.Printf("Marked %d inactive session(s) as abandoned", count)
}

// claimDueMessages atomically flips due pending messages to "processing"
// inside a single transaction so overlapping ticks (or a second instance)
// can never claim and send the same reply twice. Only records successfully
// transitioned within the transaction are returned for processing.
//
// NB: the cutoff is passed as time.Time (not an RFC3339 string) because
// PocketBase stores dates as "2006-01-02 15:04:05.SSSZ"; comparing against
// a 'T'-separated string would sort lexicographically wrong (' ' < 'T')
// and match future rows.
func claimDueMessages(app core.App, now time.Time) []*core.Record {
	var claimed []*core.Record
	_ = app.RunInTransaction(func(txApp core.App) error {
		records, err := txApp.FindRecordsByFilter(
			"scheduled_messages",
			"status = 'pending' && scheduled_for <= {:now}",
			"scheduled_for",
			10, 0,
			map[string]any{"now": now.Format("2006-01-02 15:04:05.000Z")},
		)
		if err != nil || len(records) == 0 {
			return err
		}
		for _, record := range records {
			record.Set("status", "processing")
			if err := txApp.Save(record); err == nil {
				claimed = append(claimed, record)
			}
		}
		return nil
	})
	return claimed
}

func (s *Scheduler) processDueMessages() {
	for _, record := range claimDueMessages(s.app, time.Now().UTC()) {
		s.processScheduledMessage(record)
	}
}

func (s *Scheduler) processScheduledMessage(record *core.Record) {
	// Pre-generated replies are delivered verbatim; legacy follow-up types
	// still regenerate through the LLM flow.
	if record.GetString("message_type") == "delayed_reply" {
		if _, err := nodes.DeliverScheduledReply(s.app, record); err != nil {
			s.markFailed(record, err.Error())
		}
		return
	}
	if _, err := flows.DelayedFollowUp(s.app, s.engine, record.Id); err != nil {
		s.markFailed(record, err.Error())
	}
}

func (s *Scheduler) markFailed(record *core.Record, reason string) {
	record.Set("status", "cancelled")
	s.app.Save(record)
}

func (s *Scheduler) markExpired(record *core.Record, reason string) {
	record.Set("status", "expired")
	s.app.Save(record)
}
