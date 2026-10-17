package llm

import (
	"strings"
	"testing"
)

func TestBuildPersonaSystemPromptInjectsResponsePolicy(t *testing.T) {
	prompt := BuildPersonaSystemPrompt(PersonaConfig{
		Name:           "Tessa",
		ResponsePolicy: "Alternate between engaged and distant.",
	}, "Scenario", "desc", "", "", "text_message")

	if !strings.Contains(prompt, "## How You Respond\n\nAlternate between engaged and distant.\n\n") {
		t.Fatalf("response policy section missing from prompt:\n%s", prompt)
	}
}

func TestBuildPersonaSystemPromptOmitsResponsePolicyWhenEmpty(t *testing.T) {
	prompt := BuildPersonaSystemPrompt(PersonaConfig{Name: "Tessa"}, "S", "d", "", "", "text_message")
	if strings.Contains(prompt, "How You Respond") {
		t.Fatalf("empty response policy should not render a section:\n%s", prompt)
	}
}

func TestBuildPersonaSystemPromptRendersMemoryEvents(t *testing.T) {
	prompt := BuildPersonaSystemPrompt(PersonaConfig{
		Name: "Tessa",
		Memory: &PersonaMemory{
			KnownFacts: []string{"likes hiking"},
			Events: []MemoryEvent{
				{Type: "mistake", Content: "Double-texted three times in a row", Importance: 8},
				{Type: "boundary", Content: "Do not comment on her job", Importance: 9},
			},
		},
	}, "Scenario", "desc", "", "", "text_message")

	for _, want := range []string{
		"## What You Know About This Person",
		"Facts Learned:",
		"- likes hiking",
		"History With This Person (from previous sessions):",
		"Past mistake: Double-texted three times in a row",
		"Boundary trigger: Do not comment on her job",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
}

func TestMemoryEventLabelCoversAllEventTypes(t *testing.T) {
	for _, eventType := range []string{"pattern", "preference", "mistake", "strength", "boundary", "scenario_result"} {
		if got := memoryEventLabel(eventType); got == "" {
			t.Fatalf("memoryEventLabel(%q) is empty", eventType)
		}
	}
}
