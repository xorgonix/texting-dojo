package handlers

import (
	"strings"
	"testing"

	"texting-dojo/flows"
	"texting-dojo/llm"
)

func TestRenderCoachBubbleUsesMessageStreamStyle(t *testing.T) {
	html := renderCoachBubble("Try a specific invitation.", "Is this too vague?")
	for _, want := range []string{"chat-start", "Coach", "no-tail", "Try a specific invitation.", "About: Is this too vague?"} {
		if !strings.Contains(html, want) {
			t.Errorf("coach bubble missing %q", want)
		}
	}
	if strings.Contains(html, "alert") {
		t.Error("coach bubble should not render as an alert")
	}
}
func TestShouldGeneratePersonaOpening(t *testing.T) {
	tests := []struct {
		initiator string
		want      bool
	}{
		{initiator: "user", want: false},
		{initiator: "persona", want: true},
		{initiator: "", want: false},
	}

	for _, test := range tests {
		if got := shouldGeneratePersonaOpening(test.initiator); got != test.want {
			t.Errorf("shouldGeneratePersonaOpening(%q) = %t, want %t", test.initiator, got, test.want)
		}
	}
}

func TestTrainingCoachFeedback(t *testing.T) {
	tests := []struct {
		name   string
		result *flows.TurnResult
		want   bool
	}{
		{name: "high irritation", result: &flows.TurnResult{PersonaState: llm.PersonaState{Irritation: 6}}, want: true},
		{name: "warmth drops by two", result: &flows.TurnResult{WarmthDelta: -2}, want: true},
		{name: "high pressure", result: &flows.TurnResult{PersonaState: llm.PersonaState{Pressure: 7}}, want: true},
		{name: "high perceived neediness", result: &flows.TurnResult{PersonaState: llm.PersonaState{PerceivedNeediness: 6.5}}, want: true},
		{name: "healthy turn", result: &flows.TurnResult{PersonaState: llm.PersonaState{Irritation: 3}, WarmthDelta: -1}, want: false},
	}
	for _, test := range tests {
		if got := trainingCoachFeedback(test.result) != ""; got != test.want {
			t.Errorf("%s: coach feedback present = %t, want %t", test.name, got, test.want)
		}
	}
}

func TestTrainingCoachFeedbackMentionsPressure(t *testing.T) {
	feedback := trainingCoachFeedback(&flows.TurnResult{PersonaState: llm.PersonaState{Pressure: 7}})
	if !strings.Contains(feedback, "pushy") || !strings.Contains(feedback, "room") {
		t.Errorf("pressure feedback = %q, want pushy/room guidance", feedback)
	}
}
