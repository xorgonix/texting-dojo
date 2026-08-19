package handlers

import (
	"os"
	"strings"
	"testing"
)

func TestNavigationTemplatesRender(t *testing.T) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(workingDirectory)

	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}

	pages := []struct {
		name string
		data any
	}{
		{name: "dashboard.html", data: &DashboardPageView{Title: "Dashboard", Content: "dashboard"}},
		{name: "new_session.html", data: &NewSessionPageView{Title: "New Session", Content: "new_session"}},
	}

	for _, page := range pages {
		t.Run(page.name, func(t *testing.T) {
			html, err := renderTemplate(page.name, page.data)
			if err != nil {
				t.Fatalf("renderTemplate() error = %v", err)
			}
			if !strings.Contains(html, "New Session") {
				t.Fatalf("rendered page does not include the global New Session navigation")
			}
		})
	}
}
func TestChatTemplateExplainsUserInitiatedStartAndTracksPollCursor(t *testing.T) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(workingDirectory)

	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}
	html, err := renderTemplate("chat.html", &ChatPageView{
		Title:   "Chat",
		Content: "chat",
		Session: SessionView{
			Id:                "session123",
			Status:            "active",
			Initiator:         "user",
			UserOpeningPrompt: "Ask about their work.",
		},
		LastSequence: 7,
	})
	if err != nil {
		t.Fatalf("renderTemplate(chat.html) error = %v", err)
	}
	for _, want := range []string{
		"This exercise starts with you; nothing has been sent yet.",
		"Optional starting idea:",
		"window.sessionPollAfter",
		"hx-vals='js:{after: window.sessionPollAfter}'",
		"aria-live=\"polite\"",
		"aria-label=\"Message to ",
		"autocomplete=\"off\"",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered chat missing %q", want)
		}
	}
}
