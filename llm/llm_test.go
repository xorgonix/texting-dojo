package llm

import (
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client := NewClient("http://localhost:1234", "test-key", "test-model", 60*time.Second)
	if client.BaseURL != "http://localhost:1234" {
		t.Errorf("Expected BaseURL 'http://localhost:1234', got '%s'", client.BaseURL)
	}
	if client.APIKey != "test-key" {
		t.Errorf("Expected APIKey 'test-key', got '%s'", client.APIKey)
	}
	if client.Model != "test-model" {
		t.Errorf("Expected Model 'test-model', got '%s'", client.Model)
	}
	if client.HTTPClient.Timeout != 60*time.Second {
		t.Errorf("Expected 60s timeout, got %s", client.HTTPClient.Timeout)
	}
}

func TestBuildPersonaSystemPrompt(t *testing.T) {
	config := PersonaConfig{Name: "Emma", PersonalityType: "Warm", PublicProfile: "Friendly and upbeat"}
	if prompt := BuildPersonaSystemPrompt(config, "First Date", "You just matched", "Be yourself", "Fresh match", "text_message"); prompt == "" {
		t.Fatal("BuildPersonaSystemPrompt returned empty string")
	}
}

func TestBuildPersonaSystemPromptIncludesMemorySection(t *testing.T) {
	config := PersonaConfig{
		Name:            "Emma",
		PersonalityType: "Warm",
		PublicProfile:   "Friendly and upbeat",
		Memory: &PersonaMemory{
			KnownFacts:        []string{"Works as a nurse"},
			OpenLoops:         []string{"Promised a hiking photo"},
			ObservedPatterns:  []string{"Asks good follow-up questions"},
			PersonaPerception: "Warming up, still cautious",
		},
	}
	prompt := BuildPersonaSystemPrompt(config, "First Date", "You just matched", "Be yourself", "Fresh match", "text_message")

	for _, want := range []string{
		"## What You Know About This Person",
		"- Works as a nurse",
		"- Promised a hiking photo",
		"- Asks good follow-up questions",
		"Your Private Impression: Warming up, still cautious",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("system prompt missing memory content %q", want)
		}
	}

	noMemoryConfig := config
	noMemoryConfig.Memory = nil
	bare := BuildPersonaSystemPrompt(noMemoryConfig, "First Date", "You just matched", "Be yourself", "Fresh match", "text_message")
	if strings.Contains(bare, "What You Know About This Person") {
		t.Error("system prompt rendered memory section without memory")
	}
}

// TestBuildProcessTurnPromptUnifiedSchema verifies the merged single-call
// prompt: all 12 emotional registers rendered in grouped rows, every required
// JSON key present, and the preamble-suppression rule intact.
func TestBuildProcessTurnPromptUnifiedSchema(t *testing.T) {
	history := []ConversationMessage{
		{Role: "user", Content: "Hey!"},
		{Role: "persona", Content: "hey you"},
	}
	state := PersonaState{Engagement: 7, Trust: 6, Comfort: 5, Curiosity: 8, Respect: 5, Resistance: 2, Irritation: 1, Warmth: 7, Playfulness: 6, Pressure: 1, PerceivedNeediness: 3, Momentum: 6}
	prompt := BuildProcessTurnPrompt(history, "How was your weekend?", state)

	for _, want := range []string{
		"state_delta", "perception", "\"reply\"", "delay_seconds",
		"Engagement: 7/10 | Trust: 6/10 | Comfort: 5/10",
		"Curiosity: 8/10 | Respect: 5/10 | Resistance: 2/10",
		"Irritation: 1/10 | Warmth: 7/10 | Playfulness: 6/10",
		"Pressure: 1/10 | Perceived Neediness: 3/10 | Momentum: 6/10",
		"user: Hey!",
		"persona: hey you",
		"Their New Message",
		"How was your weekend?",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("process turn prompt missing %q", want)
		}
	}
	if !strings.Contains(prompt, "conversational preamble") && !strings.Contains(prompt, "meta-commentary") {
		t.Error("process turn prompt missing preamble suppression rule")
	}
}

func TestBuildDebriefPrompt(t *testing.T) {
	history := []ConversationMessage{{Role: "user", Content: "Hello"}, {Role: "persona", Content: "Hi there!"}}
	if prompt := BuildDebriefPrompt("First Date", "Be yourself", history, PersonaState{Engagement: 7, Trust: 7}); prompt == "" {
		t.Fatal("BuildDebriefPrompt returned empty string")
	}
}

func TestBuildMemoryUpdatePrompt(t *testing.T) {
	history := []ConversationMessage{{Role: "user", Content: "I love hiking"}, {Role: "persona", Content: "That's cool!"}}
	if prompt := BuildMemoryUpdatePrompt(history, PersonaState{Engagement: 8, Trust: 7}, 2); prompt == "" {
		t.Fatal("BuildMemoryUpdatePrompt returned empty string")
	}
}

func TestBuildCoachHintPrompt(t *testing.T) {
	prompt := BuildCoachHintPrompt(
		[]ConversationMessage{{Role: "user", Content: "hey"}, {Role: "persona", Content: "hi"}},
		PersonaState{Warmth: 4, Irritation: 6},
		"Recover from a dry response",
		"Keep the conversation moving",
	)
	for _, want := range []string{"tactical 1-2 sentence recommendation", "Recover from a dry response", "Warmth: 4/10", "persona: hi"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("coach hint prompt missing %q", want)
		}
	}
}

func TestBuildCoachQuestionPrompt(t *testing.T) {
	prompt := BuildCoachQuestionPrompt(
		"Am I coming on too strong?",
		[]ConversationMessage{{Role: "user", Content: "hey"}, {Role: "persona", Content: "hi"}},
		PersonaState{Warmth: 4, Irritation: 6},
		"Recover from a dry response",
		"Keep the conversation moving",
	)
	for _, want := range []string{"Am I coming on too strong?", "Answer the user's question directly", "Recover from a dry response", "persona: hi"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("coach question prompt missing %q", want)
		}
	}
}
