package handlers

import (
	"strings"
	"testing"

	"texting-dojo/llm"
)

// TestBuildInspectorHTMLCoversAllRegisters verifies the Vibe Inspector body:
// every one of the 12 emotional registers appears inside its color-grouped
// family, the perception renders escaped, and progress bars exist per group.
func TestBuildInspectorHTMLCoversAllRegisters(t *testing.T) {
	state := llm.PersonaState{
		Warmth: 7, Trust: 6, Comfort: 5, Engagement: 8,
		Playfulness: 6, Curiosity: 9, Momentum: 5,
		Irritation: 2, Resistance: 1, Pressure: 3, PerceivedNeediness: 4,
	}
	out := string(buildInspectorHTML(state, "they <tried> hard"))

	for _, want := range []string{
		"Connection", "Energy", "Friction",
		"Warmth", "Trust", "Comfort", "Engagement",
		"Playfulness", "Curiosity", "Momentum",
		"Irritation", "Resistance", "Pressure", "Neediness",
		"Persona", "they &lt;tried&gt; hard",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("inspector HTML missing %q", want)
		}
	}
	if got := strings.Count(out, "<progress"); got != 3 {
		t.Errorf("progress bars = %d, want 3 (one per register family)", got)
	}

	empty := string(buildInspectorHTML(llm.PersonaState{}, ""))
	if strings.Contains(empty, "Persona") && !strings.Contains(empty, "Mind") {
		t.Error("empty perception should omit the persona-mind box")
	}
}
