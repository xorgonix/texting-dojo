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
		{name: "people.html", data: &PeoplePageView{Title: "People", Content: "people"}},
		{name: "reviews.html", data: &ReviewsPageView{Title: "Reviews", Content: "reviews"}},
	}

	for _, page := range pages {
		t.Run(page.name, func(t *testing.T) {
			html, err := renderTemplate(page.name, page.data)
			if err != nil {
				t.Fatalf("renderTemplate() error = %v", err)
			}
			if !strings.Contains(html, "Primary navigation") {
				t.Fatalf("rendered page does not include the global navigation")
			}
			for _, want := range []string{"mobile-nav-trigger", "desktop-nav", "id=\"mobile-nav\"", "data-lucide=\"menu\""} {
				if !strings.Contains(html, want) {
					t.Errorf("rendered page missing responsive navigation marker %q", want)
				}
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
		"Starting idea:",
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

func TestNewSessionTemplateRendersTabsCardsModalAndDifficultyStates(t *testing.T) {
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
	groups := []PersonaGroupView{
		{Key: "dating", Title: "Dating Practice", Personas: []PersonaView{{Id: "p1", Name: "O'Neil", BestFor: "Warm follow-up", TextingHabit: "Fast replies", PublicProfile: "It's thoughtful.", VoiceSample: "Hi", StablePattern: "Checks in"}}},
		{Key: "review_board", Title: "Review Board"},
		{Key: "book_review", Title: "Book Review"},
		{Key: "editor", Title: "Editor Notes"},
	}
	html, err := renderTemplate("new_session.html", &NewSessionPageView{
		Title: "New Session", Content: "new_session",
		Scenarios: []ScenarioView{
			{Name: "Easy", Id: "s1", Difficulty: 4},
			{Name: "Medium", Id: "s2", Difficulty: 6},
			{Name: "Hard", Id: "s3", Difficulty: 8},
		},
		PersonaGroups: groups,
	})
	if err != nil {
		t.Fatalf("renderTemplate(new_session.html) error = %v", err)
	}
	for _, want := range []string{
		"role=\"tablist\"", "tabs tabs-box overflow-x-auto w-full flex-nowrap mb-4",
		"activeTab = 'dating'", "x-ref=\"personaModal\"", "id=\"persona_modal\"",
		"grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3",
		"badge-success", "badge-warning", "badge-error", "btn btn-xs btn-ghost",
		"\u0027", // JavaScript-escaped apostrophe in the Alpine click handler.
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered new-session template missing %q", want)
		}
	}
}

func TestChatTemplateRendersCompactMobileChatFlow(t *testing.T) {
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
		Title:    "Chat",
		Content:  "chat",
		Session:  SessionView{Id: "session123", Status: "active", Mode: "training", Initiator: "persona", PersonaName: "Zoe", Objective: "Practice a natural opening."},
		Messages: []MessageView{{Speaker: "persona", Content: "Hey there."}},
	})
	if err != nil {
		t.Fatalf("renderTemplate(chat.html) error = %v", err)
	}
	for _, want := range []string{
		"h-[calc(100dvh-5rem)]", "Scenario details", "setTimeout(() => showMessage = true, 900)",
		"x-show=\"!showMessage\"", "x-show=\"showMessage\"", "max-width: 85%", "Ask the coach", "Question for your coach", "hx-post=\"/session/session123/coach\"", "id=\"typing-anchor\"", "hx-target=\"#typing-anchor\"", "hx-swap=\"beforebegin\"", "queueMessage()", "data-lucide=\"send-horizontal\"", "ending", "data-session-id=\"session123\"", "this.$root.querySelector('[data-session-id]')",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered mobile chat missing %q", want)
		}
	}
}

func TestReplayActionAndMobileDashboardMetricsRender(t *testing.T) {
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
	debriefHTML, err := renderTemplate("debrief.html", &DebriefPageView{
		Title: "Debrief", Content: "debrief", Session: SessionView{Id: "session123"},
		Debrief: &DebriefView{
			Conversation:      []MessageView{{Speaker: "user", Content: "A saved message"}},
			MessageCount:      1,
			SnapshotAvailable: true,
		},
	})
	if err != nil {
		t.Fatalf("renderTemplate(debrief.html) error = %v", err)
	}
	for _, want := range []string{"Conversation Reviewed", "This saved report is based on 1 user/persona messages.", "A saved message"} {
		if !strings.Contains(debriefHTML, want) {
			t.Errorf("rendered debrief missing transcript content %q", want)
		}
	}
	if !strings.Contains(debriefHTML, "hx-post=\"/session/session123/replay\"") || !strings.Contains(debriefHTML, "hx-disabled-elt=\"this\"") || !strings.Contains(debriefHTML, "Replay this practice") {
		t.Error("rendered debrief missing replay action")
	}

	dashboardHTML, err := renderTemplate("dashboard.html", &DashboardPageView{Title: "Dashboard", Content: "dashboard"})
	if err != nil {
		t.Fatalf("renderTemplate(dashboard.html) error = %v", err)
	}
	for _, want := range []string{"Recent sessions", "New practice", "Your library", "min-h-[44px]"} {
		if !strings.Contains(dashboardHTML, want) {
			t.Errorf("rendered dashboard missing %q", want)
		}
	}
}

func TestDashboardPracticeLogIsCompactAndInformative(t *testing.T) {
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
	html, err := renderTemplate("dashboard.html", &DashboardPageView{
		Title: "Dashboard", Content: "dashboard",
		Sessions: []SessionSummaryView{{
			Id: "session123", ScenarioName: "Warm reply", PersonaName: "Brooke",
			Status: "active", Mode: "simulation", MessageCount: 8,
			LastSpeaker: "persona", LastMessage: "That sounds fun.",
		}},
	})
	if err != nil {
		t.Fatalf("renderTemplate(dashboard.html) error = %v", err)
	}
	for _, want := range []string{"8 messages", "That sounds fun.", "Continue", "Archive", "Archived", "/session/session123/archive"} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered dashboard log missing %q", want)
		}
	}
}
