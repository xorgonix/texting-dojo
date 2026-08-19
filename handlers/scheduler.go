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
}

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
	log.Println("Scheduler started")
}

func (s *Scheduler) Stop() {
	close(s.stop)
}

func (s *Scheduler) processDueMessages() {
	now := time.Now().UTC().Format(time.RFC3339)

	records, err := s.app.FindRecordsByFilter(
		"scheduled_messages",
		"status = 'pending' && scheduled_for <= {:now}",
		"scheduled_for",
		10, 0,
		map[string]any{"now": now},
	)
	if err != nil || len(records) == 0 {
		return
	}

	for _, record := range records {
		s.processScheduledMessage(record)
	}
}

func (s *Scheduler) processScheduledMessage(record *core.Record) {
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

func ScheduleFollowUp(app core.App, sessionId, personaId, messageType, content string, delayMinutes int) error {
	_, err := nodes.ScheduleFollowUp(app, sessionId, personaId, messageType, content, delayMinutes)
	return err
}
