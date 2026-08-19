package handlers

import (
	"strings"
	"testing"
)

func TestRenderDebriefResultProducesVisibleEscapedReport(t *testing.T) {
	html := renderDebriefResult(&DebriefResult{
		OverallResult:      "success",
		CoachSummary:       "You asked a <good> question.",
		PersonaPerspective: "I felt heard.",
		Strengths:          []string{"Specific follow-up"},
		Weaknesses:         []string{"Avoid double texts"},
		RecommendedReplay:  "Practice a concise opener.",
	})

	for _, want := range []string{
		`id="debrief-result"`, "Overall Result", "Success", "Coach Summary",
		"You asked a &lt;good&gt; question.", "Persona's Perspective", "Strengths",
		"Areas for Improvement", "What to Practice Next",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered debrief result missing %q", want)
		}
	}
}
