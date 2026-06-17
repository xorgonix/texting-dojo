package handlers

import (
	"encoding/json"
	"log"
	"time"

	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

type Scheduler struct {
	app    core.App
	engine *llm.PersonaEngine
	ticker *time.Ticker
	stop   chan struct{}
}

func NewScheduler(app core.App, engine *llm.PersonaEngine) *Scheduler {
	return &Scheduler{
		app:    app,
		engine: engine,
		stop:   make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.ticker = time.NewTicker(30 * time.Second)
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
	sessionId := record.GetString("session")
	session, err := s.app.FindRecordById("sessions", sessionId)
	if err != nil {
		s.markFailed(record, "session not found")
		return
	}

	if session.GetString("status") != "active" {
		s.markExpired(record, "session ended")
		return
	}

	content := record.GetString("content")
	if content == "" {
		s.markExpired(record, "no content")
		return
	}

	history, _ := buildConversationHistory(s.app, sessionId)

	personaId := record.GetString("persona")
	persona, err := s.app.FindRecordById("personas", personaId)
	if err != nil {
		s.markFailed(record, "persona not found")
		return
	}

	currentState := parsePersonaState(session.GetString("current_state_json"))

	var boundaries []string
	if boundariesJSON := persona.GetString("boundaries_json"); boundariesJSON != "" {
		json.Unmarshal([]byte(boundariesJSON), &boundaries)
	}

	ctx := llm.TurnContext{
		Persona: llm.PersonaConfig{
			Name:            persona.GetString("name"),
			PersonalityType: persona.GetString("personality_type"),
			PublicProfile:   persona.GetString("public_profile"),
			PrivateProfile:  persona.GetString("private_profile_md"),
			VoiceSample:     persona.GetString("voice_sample_md"),
			Boundaries:      boundaries,
			StartingState:   currentState,
			ResponsePolicy:  persona.GetString("response_policy_md"),
		},
		ScenarioName: "",
		ScenarioDesc: "",
		Objective:    session.GetString("objective"),
		StartingCtx:  "",
		Medium:       "text_message",
		State:        currentState,
		History:      history,
		UserMessage:  content,
	}

	resp, err := s.engine.ProcessUserMessage(ctx)
	if err != nil {
		s.markFailed(record, err.Error())
		return
	}

	msgCol, _ := s.app.FindCollectionByNameOrId("messages")
	msg := core.NewRecord(msgCol)
	msg.Set("session", sessionId)
	msg.Set("speaker", "persona")
	msg.Set("content", resp.Reply)
	msg.Set("sequence", len(history))
	msg.Set("sent_at", "")
	msg.Set("message_kind", record.GetString("message_type"))
	s.app.Save(msg)

	session.Set("current_state_json", stateToJSON(resp.NewState))
	s.app.Save(session)

	record.Set("status", "sent")
	record.Set("created_message", msg.Id)
	s.app.Save(record)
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
	scheduledFor := time.Now().UTC().Add(time.Duration(delayMinutes) * time.Minute).Format(time.RFC3339)

	col, err := app.FindCollectionByNameOrId("scheduled_messages")
	if err != nil {
		return err
	}

	record := core.NewRecord(col)
	record.Set("session", sessionId)
	record.Set("persona", personaId)
	record.Set("message_type", messageType)
	record.Set("status", "pending")
	record.Set("scheduled_for", scheduledFor)
	record.Set("content", content)

	return app.Save(record)
}
