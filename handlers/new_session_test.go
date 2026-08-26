package handlers

import (
	"strings"
	"testing"
)

// TestNewSessionDefaultsModeToSimulation guards the mode-selection cleanup:
// the radio picker is gone and a hidden simulation default rides along so the
// form still posts a valid mode without user confusion.
func TestNewSessionDefaultsModeToSimulation(t *testing.T) {
	changeToRepoRoot(t)
	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}

	out, err := renderTemplate("new_session.html", &NewSessionPageView{
		Title:   "New Session",
		Content: "new_session",
	})
	if err != nil {
		t.Fatalf("renderTemplate(new_session.html) error = %v", err)
	}

	if strings.Contains(out, `type="radio" name="mode"`) {
		t.Error("mode radio selection should be removed from new_session.html")
	}
	if !strings.Contains(out, `type="hidden" name="mode" value="simulation"`) {
		t.Error("missing hidden mode=simulation default input")
	}
}
