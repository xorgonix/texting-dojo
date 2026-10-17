package handlers

import (
	"os"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/tests"

	"texting-dojo/llm"
)

func changeToRepoRoot(t *testing.T) string {
	t.Helper()
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if chdirErr := os.Chdir(".."); chdirErr != nil {
		t.Fatal(chdirErr)
	}
	t.Cleanup(func() { _ = os.Chdir(workingDirectory) })
	return workingDirectory
}

func TestDemoStateRoundTrip(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	original := &DemoState{
		TurnCount: 2,
		History: []llm.ConversationMessage{
			{Role: "user", Content: "hey"},
			{Role: "persona", Content: "hey! you get points for originality"},
		},
	}

	token, err := encodeDemoState(app, original)
	if err != nil {
		t.Fatalf("encodeDemoState() error = %v", err)
	}

	decoded, err := decodeDemoState(app, token)
	if err != nil {
		t.Fatalf("decodeDemoState() error = %v", err)
	}
	if decoded.TurnCount != original.TurnCount {
		t.Errorf("decoded TurnCount = %d, want %d", decoded.TurnCount, original.TurnCount)
	}
	if len(decoded.History) != len(original.History) {
		t.Fatalf("decoded history length = %d, want %d", len(decoded.History), len(original.History))
	}
	for i, msg := range original.History {
		if decoded.History[i].Role != msg.Role || decoded.History[i].Content != msg.Content {
			t.Errorf("decoded history[%d] = %q/%q, want %q/%q", i, decoded.History[i].Role, decoded.History[i].Content, msg.Role, msg.Content)
		}
	}
}

func TestDecodeDemoStateRejectsTamperedToken(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	token, err := encodeDemoState(app, &DemoState{TurnCount: 1})
	if err != nil {
		t.Fatalf("encodeDemoState() error = %v", err)
	}
	tampered := token[:len(token)-2] + "xx"

	if _, err := decodeDemoState(app, tampered); err == nil {
		t.Fatal("decodeDemoState() accepted a tampered token")
	}
}

func TestIsDemoGateTurn(t *testing.T) {
	cases := []struct {
		turnCount int
		want      bool
	}{
		{turnCount: 0, want: false},
		{turnCount: 1, want: false},
		{turnCount: 2, want: false},
		{turnCount: 3, want: true},
		{turnCount: 5, want: true},
	}
	for _, tc := range cases {
		if got := isDemoGateTurn(tc.turnCount); got != tc.want {
			t.Errorf("isDemoGateTurn(%d) = %t, want %t", tc.turnCount, got, tc.want)
		}
	}
}

func TestLandingTemplateRendersMarketingSections(t *testing.T) {
	changeToRepoRoot(t)

	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}
	html, err := renderTemplate("landing.html", &LandingPageView{
		Title:   "Practice before you hit send",
		Content: "landing",
		Personas: []PersonaView{
			{Name: "Tessa", TextingHabit: "Calls out generic texting", VoiceSample: "ok but who texts 'hey' in 2026"},
		},
	})
	if err != nil {
		t.Fatalf("renderTemplate(landing.html) error = %v", err)
	}
	for _, want := range []string{
		"Stop losing matches to",
		"Start the 60-second drill",
		"mockup-phone",
		"hx-post=\"/demo/turn\"",
		"id=\"demo-chat\"",
		"Real reactions", "Zero risk", "Instant coaching",
		"The Modern Dating Playbook", "$97",
		"Tessa", "Calls out generic texting",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("landing page missing %q", want)
		}
	}
}

func TestDatingSalesTemplateRendersConversionSections(t *testing.T) {
	changeToRepoRoot(t)

	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}
	html, err := renderTemplate("sales_dating.html", &SalesPageView{Title: "The Modern Dating Playbook", Content: "sales_dating"})
	if err != nil {
		t.Fatalf("renderTemplate(sales_dating.html) error = %v", err)
	}
	for _, want := range []string{
		"What Should I Text Back?",
		"The Silent Feedback Loop",
		"Module 1", "Module 4",
		"$97", "30-Day Money-Back Guarantee",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("sales page missing %q", want)
		}
	}
}

func TestDemoGatePartialRendersEnrollmentOverlay(t *testing.T) {
	changeToRepoRoot(t)

	html, err := renderFragment("partials/demo_gate.html", &DemoGateView{PersonaName: "Tessa"})
	if err != nil {
		t.Fatalf("renderFragment(demo_gate) error = %v", err)
	}
	for _, want := range []string{"blur-md", "/course/dating", "free messages", "demo-composer"} {
		if !strings.Contains(html, want) {
			t.Errorf("demo gate partial missing %q", want)
		}
	}
}
