package handlers

import (
	"strings"
	"testing"
)

// TestChatPhoneFrameClusteringAndAudio verifies the smartphone wrapper, the
// speaker status bar, message clustering (no repeated same-speaker headers),
// and the Web Audio chime wiring with its mute toggle.
func TestChatPhoneFrameClusteringAndAudio(t *testing.T) {
	changeToRepoRoot(t)
	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}

	view := &ChatPageView{
		Title:   "Chat",
		Content: "chat",
		Session: SessionView{Id: "sess123", PersonaName: "Zoe", ScenarioName: "Dry Reply", Mode: "simulation"},
		Messages: []MessageView{
			{Content: "first user line", Speaker: "user", ShowHeader: true},
			{Content: "second user line", Speaker: "user", ShowHeader: false},
		},
	}
	out, err := renderTemplate("chat.html", view)
	if err != nil {
		t.Fatalf("renderTemplate(chat.html) error = %v", err)
	}

	// Phone frame + status bar.
	for _, want := range []string{"rounded-[2.5rem]", "border-[6px]", "shadow-2xl"} {
		if !strings.Contains(out, want) {
			t.Errorf("chat.html missing phone-frame class %q", want)
		}
	}
	if !strings.Contains(out, ">Z</span>") {
		t.Error("speaker status bar missing persona initial from slice helper")
	}

	// Clustering: exactly one 'You' header for two consecutive user messages.
	if got := strings.Count(out, ">You</div>"); got != 1 {
		t.Errorf("'You' headers = %d, want 1 (consecutive same-speaker headers cluster)", got)
	}

	// Audio cues + mute persistence.
	for _, want := range []string{"playChime(520, 'sine')", "playChime(880, 'triangle')", "rehearse_muted", "toggleMute()"} {
		if !strings.Contains(out, want) {
			t.Errorf("chat.html missing audio wiring %q", want)
		}
	}
}
