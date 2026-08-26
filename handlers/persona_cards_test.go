package handlers

import (
	"strings"
	"testing"
)

// TestPersonaCardsShowVoiceAndSkillBarsRender verifies the persona card
// upgrade (voice chip, profile preview) and the dashboard Skill Progression
// card built from real completion/coverage stats.
func TestPersonaCardsShowVoiceAndSkillBarsRender(t *testing.T) {
	changeToRepoRoot(t)
	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}

	newSession, err := renderTemplate("new_session.html", &NewSessionPageView{
		Title:   "New Session",
		Content: "new_session",
		PersonaGroups: []PersonaGroupView{{Key: "dating", Title: "Dating", Personas: []PersonaView{{
			Id: "p1", Name: "Zoe", PublicProfile: "Dry wit, fast comebacks.",
			VoiceSample: "lol okay, that was almost clever.", BestFor: "Banter", TextingHabit: "Fast",
		}}}},
	})
	if err != nil {
		t.Fatalf("render new_session: %v", err)
	}
	for _, want := range []string{"Dry wit, fast comebacks.", "&ldquo;lol okay, that was almost clever.", "line-clamp-2"} {
		if !strings.Contains(newSession, want) {
			t.Errorf("persona card missing %q", want)
		}
	}

	dash, err := renderTemplate("dashboard.html", &DashboardPageView{
		Title: "Practice", Content: "dashboard",
		CompletionRate: 72, FeedbackCoverage: 55,
		SuccessCount: 8, PartialCount: 3, NeedsWorkCount: 1,
		Sessions: []SessionSummaryView{{Id: "s", ScenarioName: "X"}},
	})
	if err != nil {
		t.Fatalf("render dashboard: %v", err)
	}
	for _, want := range []string{"Skill Progression", `value="72"`, `value="55"`, "Practice completion", "Debrief coverage"} {
		if !strings.Contains(dash, want) {
			t.Errorf("dashboard skill card missing %q", want)
		}
	}
}
