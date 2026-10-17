package handlers

import (
	"strings"
	"testing"
)

// TestSessionSetupCardsWrapSafely guards the card-overflow remediation: long
// scenario/persona names and descriptions must wrap (break-words + relaxed
// leading) instead of clipping, and radio inputs must not shrink.
func TestSessionSetupCardsWrapSafely(t *testing.T) {
	changeToRepoRoot(t)
	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}

	out, err := renderTemplate("new_session.html", &NewSessionPageView{
		Title:     "New Session",
		Content:   "new_session",
		Scenarios: []ScenarioView{{Id: "s1", Name: "A very long scenario name that must wrap", Description: "Long description text that should wrap across lines instead of clipping."}},
		PersonaGroups: []PersonaGroupView{{Key: "dating", Title: "Dating", Personas: []PersonaView{{
			Id: "p1", Name: "Persona With A Long Name", BestFor: "Banter and energy", TextingHabit: "Fast replies",
		}}}},
	})
	if err != nil {
		t.Fatalf("renderTemplate(new_session.html) error = %v", err)
	}
	for _, want := range []string{"break-words leading-snug", "break-words leading-normal", "radio-primary shrink-0", "items-stretch"} {
		if !strings.Contains(out, want) {
			t.Errorf("new_session.html missing wrap class %q", want)
		}
	}

	dash, err := renderTemplate("dashboard.html", &DashboardPageView{
		Title:    "Practice",
		Content:  "dashboard",
		Sessions: []SessionSummaryView{{Id: "sess1", ScenarioName: "Another Long Scenario Title For Wrapping"}},
	})
	if err != nil {
		t.Fatalf("renderTemplate(dashboard.html) error = %v", err)
	}
	if !strings.Contains(dash, "break-words leading-snug") {
		t.Error("dashboard.html session titles missing break-words leading-snug")
	}
}
