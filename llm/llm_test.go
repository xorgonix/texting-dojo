package llm

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewClient("http://localhost:1234", "test-key", "test-model")
	if client.BaseURL != "http://localhost:1234" {
		t.Errorf("Expected BaseURL 'http://localhost:1234', got '%s'", client.BaseURL)
	}
	if client.APIKey != "test-key" {
		t.Errorf("Expected APIKey 'test-key', got '%s'", client.APIKey)
	}
	if client.Model != "test-model" {
		t.Errorf("Expected Model 'test-model', got '%s'", client.Model)
	}
}

func TestBuildPersonaSystemPrompt(t *testing.T) {
	config := PersonaConfig{
		Name:            "Emma",
		PersonalityType: "Warm",
		PublicProfile:   "Friendly and upbeat",
	}

	prompt := BuildPersonaSystemPrompt(config, "First Date", "You just matched", "Be yourself", "Fresh match", "text_message")
	if prompt == "" {
		t.Fatal("BuildPersonaSystemPrompt returned empty string")
	}
}

func TestBuildAnalysisPrompt(t *testing.T) {
	history := []ConversationMessage{
		{Role: "user", Content: "Hey!"},
	}

	state := PersonaState{Engagement: 5, Trust: 5}

	prompt := BuildAnalysisPrompt(history, "Hello there!", state)
	if prompt == "" {
		t.Fatal("BuildAnalysisPrompt returned empty string")
	}
}

func TestBuildPersonaReplyPrompt(t *testing.T) {
	config := PersonaConfig{
		Name: "Emma",
	}

	history := []ConversationMessage{
		{Role: "user", Content: "Hey!"},
	}

	state := PersonaState{Engagement: 7, Warmth: 8}

	prompt := BuildPersonaReplyPrompt(config, state, history, "Hey!")
	if prompt == "" {
		t.Fatal("BuildPersonaReplyPrompt returned empty string")
	}
}

func TestBuildDebriefPrompt(t *testing.T) {
	history := []ConversationMessage{
		{Role: "user", Content: "Hello"},
		{Role: "persona", Content: "Hi there!"},
	}

	state := PersonaState{Engagement: 7, Trust: 6}

	prompt := BuildDebriefPrompt("First Date", "Be yourself", history, state)
	if prompt == "" {
		t.Fatal("BuildDebriefPrompt returned empty string")
	}
}

func TestBuildMemoryUpdatePrompt(t *testing.T) {
	history := []ConversationMessage{
		{Role: "user", Content: "I love hiking"},
		{Role: "persona", Content: "That's cool!"},
	}

	state := PersonaState{Engagement: 8, Trust: 7}

	prompt := BuildMemoryUpdatePrompt(history, state, 2)
	if prompt == "" {
		t.Fatal("BuildMemoryUpdatePrompt returned empty string")
	}
}
