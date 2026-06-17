package handlers

import (
	"encoding/json"
	"fmt"
	"log"

	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

type MemoryUpdateResult struct {
	SessionSummary     string            `json:"session_summary"`
	KnownFacts         []string          `json:"known_facts"`
	OpenLoops          []string          `json:"open_loops"`
	UserPatterns       []string          `json:"user_patterns"`
	PersonaPerception  string            `json:"persona_perception"`
	MemoryEvents       []MemoryEvent     `json:"memory_events"`
}

type MemoryEvent struct {
	Type       string `json:"type"`
	Content    string `json:"content"`
	Importance int    `json:"importance"`
}

func updateSessionMemory(app core.App, sessionId string) error {
	session, err := app.FindRecordById("sessions", sessionId)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	history, err := buildConversationHistory(app, sessionId)
	if err != nil || len(history) == 0 {
		return fmt.Errorf("no history to process")
	}

	finalState := parsePersonaState(session.GetString("current_state_json"))

	prompt := llm.BuildMemoryUpdatePrompt(history, finalState, len(history))

	messages := []llm.ChatMessage{
		{Role: "system", Content: "You are analyzing a texting conversation to extract memorable information. Be concise and factual."},
		{Role: "user", Content: prompt},
	}

	result, err := personaEngine.Client.ChatCompletionJSON(messages, 0.2)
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

	factsJSON, _ := json.Marshal(toStringArray(knownFacts))
	record.Set("known_facts_json", string(factsJSON))

	loopsJSON, _ := json.Marshal(toStringArray(openLoops))
	record.Set("open_loops_json", string(loopsJSON))

	patternsJSON, _ := json.Marshal(toStringArray(userPatterns))
	record.Set("user_patterns_json", string(patternsJSON))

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

	app.Save(record)
}

func updatePersonaUserMemory(app core.App, sessionId string) error {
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
			"summary":            existingRecords[0].GetString("summary_md"),
			"observed_patterns":  existingRecords[0].GetString("observed_patterns_json"),
			"strengths":          existingRecords[0].GetString("strengths_json"),
			"recurring_issues":   existingRecords[0].GetString("recurring_issues_json"),
		}
	}

	history, _ := buildConversationHistory(app, sessionId)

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

	result, err := personaEngine.Client.ChatCompletionJSON(messages, 0.2)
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

	patternsJSON, _ := json.Marshal(toStringArray(patterns))
	record.Set("observed_patterns_json", string(patternsJSON))

	strengthsJSON, _ := json.Marshal(toStringArray(strengths))
	record.Set("strengths_json", string(strengthsJSON))

	issuesJSON, _ := json.Marshal(toStringArray(issues))
	record.Set("recurring_issues_json", string(issuesJSON))

	return app.Save(record)
}

func toStringArray(arr []any) []string {
	result := make([]string, 0, len(arr))
	for _, v := range arr {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}
