package handlers

import (
	"testing"

	"texting-dojo/llm"
)

func TestPersonaState(t *testing.T) {
	state := llm.PersonaState{
		Engagement: 5,
		Trust:      5,
		Comfort:    5,
	}

	stateJSON := stateToJSON(state)
	if stateJSON == "" {
		t.Fatal("stateToJSON returned empty string")
	}

	parsed := parsePersonaState(stateJSON)
	if parsed.Engagement != 5 {
		t.Errorf("Expected Engagement 5, got %f", parsed.Engagement)
	}
}

func TestPersonaStateDefaults(t *testing.T) {
	state := parsePersonaState("")
	if state.Engagement != 0 {
		t.Errorf("Expected default Engagement 0, got %f", state.Engagement)
	}
}

func TestBuildPersonaSystemPrompt(t *testing.T) {
	config := llm.PersonaConfig{
		Name:            "Test Person",
		PersonalityType: "Friendly",
		PublicProfile:   "A nice person",
	}

	prompt := llm.BuildPersonaSystemPrompt(config, "Test Scenario", "A test", "Be nice", "You just met", "text_message")
	if prompt == "" {
		t.Fatal("BuildPersonaSystemPrompt returned empty string")
	}
}

func TestBuildDebriefPrompt(t *testing.T) {
	history := []llm.ConversationMessage{
		{Role: "user", Content: "Hello"},
		{Role: "persona", Content: "Hi there!"},
	}

	state := llm.PersonaState{Engagement: 7, Trust: 6}

	prompt := llm.BuildDebriefPrompt("Test Scenario", "Be friendly", history, state)
	if prompt == "" {
		t.Fatal("BuildDebriefPrompt returned empty string")
	}
}

func TestResultString(t *testing.T) {
	m := map[string]any{
		"key": "value",
	}

	result := resultString(m, "key", "default")
	if result != "value" {
		t.Errorf("Expected 'value', got '%s'", result)
	}

	result = resultString(m, "missing", "default")
	if result != "default" {
		t.Errorf("Expected 'default', got '%s'", result)
	}
}

func TestResultStringSlice(t *testing.T) {
	m := map[string]any{
		"arr": []any{"a", "b", "c"},
	}

	result := resultStringSlice(m, "arr")
	if len(result) != 3 {
		t.Errorf("Expected 3 items, got %d", len(result))
	}

	result = resultStringSlice(m, "missing")
	if len(result) != 0 {
		t.Errorf("Expected 0 items, got %d", len(result))
	}
}
