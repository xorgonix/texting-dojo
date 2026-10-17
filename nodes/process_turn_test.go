package nodes

import (
	"testing"

	"texting-dojo/llm"
)

func TestParseProcessTurnResult(t *testing.T) {
	t.Run("full payload applies deltas, perception, and delay", func(t *testing.T) {
		current := llm.PersonaState{Engagement: 5, Warmth: 4, Irritation: 2}
		result, err := llm.ParseProcessTurnResult(map[string]any{
			"state_delta":   map[string]any{"engagement": float64(1), "warmth": float64(2), "irritation": float64(-1)},
			"perception":    "  Testing whether I bite.  ",
			"reply":         "hey :) what's up",
			"delay_seconds": float64(18.9),
		}, current)
		if err != nil {
			t.Fatalf("ParseProcessTurnResult error = %v", err)
		}
		if result.Reply != "hey :) what's up" {
			t.Errorf("reply = %q", result.Reply)
		}
		if result.NewState.Engagement != 6 || result.NewState.Warmth != 6 || result.NewState.Irritation != 1 {
			t.Errorf("new state = %+v, want engagement=6 warmth=6 irritation=1", result.NewState)
		}
		if result.Perception != "Testing whether I bite." {
			t.Errorf("perception = %q", result.Perception)
		}
		if result.DelaySeconds != 18 {
			t.Errorf("delay seconds = %d, want 18 (fractional truncated)", result.DelaySeconds)
		}
	})

	t.Run("missing reply is an error", func(t *testing.T) {
		for _, payload := range []map[string]any{
			{},
			{"reply": "   "},
			{"reply": 42},
		} {
			if _, err := llm.ParseProcessTurnResult(payload, llm.PersonaState{}); err == nil {
				t.Errorf("ParseProcessTurnResult(%#v) returned no error", payload)
			}
		}
	})

	t.Run("empty delta keeps current state", func(t *testing.T) {
		current := llm.PersonaState{Engagement: 7, Momentum: 3}
		result, err := llm.ParseProcessTurnResult(map[string]any{"reply": "ok"}, current)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.NewState.Engagement != 7 || result.NewState.Momentum != 3 {
			t.Errorf("state mutated without delta: %+v", result.NewState)
		}
	})

	t.Run("negative delay clamps to zero", func(t *testing.T) {
		result, err := llm.ParseProcessTurnResult(map[string]any{"reply": "hi", "delay_seconds": float64(-5)}, llm.PersonaState{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.DelaySeconds != 0 {
			t.Errorf("delay seconds = %d, want 0", result.DelaySeconds)
		}
	})

	t.Run("absurd delay caps at six hours", func(t *testing.T) {
		result, err := llm.ParseProcessTurnResult(map[string]any{"reply": "hi", "delay_seconds": float64(999999)}, llm.PersonaState{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.DelaySeconds != 6*60*60 {
			t.Errorf("delay seconds = %d, want %d", result.DelaySeconds, 6*60*60)
		}
	})
}
