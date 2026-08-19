package nodes

import (
	"fmt"
	"log"
	"time"

	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

func ScheduleFollowUp(app core.App, sessionId, personaId, messageType, content string, delayMinutes int) (*core.Record, error) {
	col, err := app.FindCollectionByNameOrId("scheduled_messages")
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(col)
	record.Set("session", sessionId)
	record.Set("persona", personaId)
	record.Set("message_type", messageType)
	record.Set("status", "pending")
	record.Set("scheduled_for", time.Now().UTC().Add(time.Duration(delayMinutes)*time.Minute).Format(time.RFC3339))
	record.Set("content", content)

	if err := app.Save(record); err != nil {
		return nil, err
	}
	return record, nil
}

func UpdateSessionMemory(app core.App, engine *llm.PersonaEngine, sessionId string) error {
	session, err := app.FindRecordById("sessions", sessionId)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	history, err := BuildConversationHistory(app, sessionId)
	if err != nil || len(history) == 0 {
		return fmt.Errorf("no history to process")
	}

	finalState := ParsePersonaState(session.GetString("current_state_json"))

	prompt := llm.BuildMemoryUpdatePrompt(history, finalState, len(history))
	messages := []llm.ChatMessage{
		{Role: "system", Content: "You are analyzing a texting conversation to extract memorable information. Be concise and factual."},
		{Role: "user", Content: prompt},
	}

	result, err := engine.Client.ChatCompletionJSON(messages, 0.2)
	if err != nil {
		return fmt.Errorf("LLM call failed: %w", err)
	}

	summary, _ := result["session_summary"].(string)
	perception, _ := result["persona_perception"].(string)
	knownFacts, _ := result["known_facts"].([]any)
	openLoops, _ := result["open_loops"].([]any)
	userPatterns, _ := result["user_patterns"].([]any)
	events, _ := result["memory_events"].([]any)

	col, _ := app.FindCollectionByNameOrId("session_memories")
	record := core.NewRecord(col)
	record.Set("session", sessionId)
	record.Set("summary_md", summary)
	record.Set("persona_perception_md", perception)
	record.Set("last_updated_sequence", len(history))
	record.Set("known_facts_json", JSONStringSlice(AnySliceToStringSlice(knownFacts)))
	record.Set("open_loops_json", JSONStringSlice(AnySliceToStringSlice(openLoops)))
	record.Set("user_patterns_json", JSONStringSlice(AnySliceToStringSlice(userPatterns)))

	if err := app.Save(record); err != nil {
		return fmt.Errorf("failed to save session memory: %w", err)
	}

	for _, e := range events {
		if eventMap, ok := e.(map[string]any); ok {
			createMemoryEvent(app, sessionId, session.GetString("user"), session.GetString("persona"), eventMap)
		}
	}

	log.Printf("Memory updated for session %s", sessionId)
	return nil
}

func createMemoryEvent(app core.App, sessionId, userId, personaId string, event map[string]any) {
	eventType, _ := event["type"].(string)
	content, _ := event["content"].(string)
	importance, _ := event["importance"].(float64)

	validTypes := map[string]bool{
		"pattern": true, "preference": true, "mistake": true,
		"strength": true, "boundary": true, "scenario_result": true,
	}
	if !validTypes[eventType] {
		eventType = "pattern"
	}

	col, _ := app.FindCollectionByNameOrId("memory_events")
	record := core.NewRecord(col)
	record.Set("session", sessionId)
	record.Set("user", userId)
	record.Set("persona", personaId)
	record.Set("event_type", eventType)
	record.Set("content_md", content)
	record.Set("importance", int(importance))
	record.Set("confidence", 7)
	record.Set("status", "active")

	_ = app.Save(record)
}

func UpdatePersonaUserMemory(app core.App, engine *llm.PersonaEngine, sessionId string) error {
	session, err := app.FindRecordById("sessions", sessionId)
	if err != nil {
		return err
	}

	userId := session.GetString("user")
	personaId := session.GetString("persona")

	existingRecords, _ := app.FindRecordsByFilter(
		"persona_user_memories",
		"user = {:userId} && persona = {:personaId}",
		"-confidence",
		1, 0,
		map[string]any{"userId": userId, "personaId": personaId},
	)

	var existingMemory map[string]any
	if len(existingRecords) > 0 {
		existingMemory = map[string]any{
			"summary":           existingRecords[0].GetString("summary_md"),
			"observed_patterns": existingRecords[0].GetString("observed_patterns_json"),
			"strengths":         existingRecords[0].GetString("strengths_json"),
			"recurring_issues":  existingRecords[0].GetString("recurring_issues_json"),
		}
	}

	history, _ := BuildConversationHistory(app, sessionId)
	prompt := fmt.Sprintf("Update what this persona knows about this user based on their conversation.\n\nPrevious memory: %v\n\nNew conversation:\n", existingMemory)
	for _, msg := range history {
		role := "User"
		if msg.Role == "persona" {
			role = "Persona"
		}
		prompt += fmt.Sprintf("%s: %s\n", role, msg.Content)
	}
	prompt += "\nReturn a JSON object with:\n"
	prompt += "- \"summary\": 1-2 sentence summary of what this persona knows about the user\n"
	prompt += "- \"observed_patterns\": array of communication patterns\n"
	prompt += "- \"strengths\": array of things the user does well\n"
	prompt += "- \"recurring_issues\": array of areas for improvement\n"

	messages := []llm.ChatMessage{
		{Role: "system", Content: "You are helping a persona remember what they know about a user."},
		{Role: "user", Content: prompt},
	}

	result, err := engine.Client.ChatCompletionJSON(messages, 0.2)
	if err != nil {
		return err
	}

	summary, _ := result["summary"].(string)
	patterns, _ := result["observed_patterns"].([]any)
	strengths, _ := result["strengths"].([]any)
	issues, _ := result["recurring_issues"].([]any)

	col, _ := app.FindCollectionByNameOrId("persona_user_memories")
	record := core.NewRecord(col)
	record.Set("user", userId)
	record.Set("persona", personaId)
	record.Set("memory_scope", "persona")
	record.Set("summary_md", summary)
	record.Set("confidence", 7)
	record.Set("observed_patterns_json", JSONStringSlice(AnySliceToStringSlice(patterns)))
	record.Set("strengths_json", JSONStringSlice(AnySliceToStringSlice(strengths)))
	record.Set("recurring_issues_json", JSONStringSlice(AnySliceToStringSlice(issues)))

	return app.Save(record)
}
