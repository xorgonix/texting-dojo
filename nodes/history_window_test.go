package nodes

import (
	"fmt"
	"testing"
)

// TestHistoryWindowCapsAndOrders proves the sliding window: with more than
// TurnHistoryWindow messages persisted, the turn context sees exactly the
// latest N in chronological order, while the full history loader still
// returns everything for debrief/memory.
func TestHistoryWindowCapsAndOrders(t *testing.T) {
	app, sessionID := newMessageTestApp(t)

	const total = 22
	for i := 1; i <= total; i++ {
		speaker := "user"
		if i%2 == 0 {
			speaker = "persona"
		}
		if _, err := SaveMessage(app, sessionID, speaker, "", fmt.Sprintf("msg-%02d", i)); err != nil {
			t.Fatalf("seed message %d: %v", i, err)
		}
	}

	window, err := BuildConversationHistoryWindow(app, sessionID, TurnHistoryWindow)
	if err != nil {
		t.Fatalf("BuildConversationHistoryWindow error = %v", err)
	}
	if len(window) != TurnHistoryWindow {
		t.Fatalf("window length = %d, want %d", len(window), TurnHistoryWindow)
	}
	first, last := window[0], window[len(window)-1]
	if first.Content != "msg-11" || last.Content != "msg-22" {
		t.Errorf("window spans %q..%q, want msg-11..msg-22 (latest %d, chronological)",
			first.Content, last.Content, TurnHistoryWindow)
	}

	full, err := BuildConversationHistory(app, sessionID)
	if err != nil {
		t.Fatalf("BuildConversationHistory error = %v", err)
	}
	if len(full) != total {
		t.Fatalf("full history length = %d, want %d", len(full), total)
	}
	if full[0].Content != "msg-01" || full[total-1].Content != "msg-22" {
		t.Errorf("full history spans %q..%q, want msg-01..msg-22 chronological",
			full[0].Content, full[total-1].Content)
	}
}
