package security

import (
	"testing"
	"time"
)

func TestRateLimiterEnforcesSlidingWindow(t *testing.T) {
	now := time.Now()
	limiter := NewRateLimiter(3, time.Hour)
	limiter.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if !limiter.Allow("user1") {
			t.Fatalf("Allow() #%d = false, want true", i+1)
		}
	}
	if limiter.Allow("user1") {
		t.Fatal("Allow() after limit = true, want false")
	}

	// Different key is unaffected.
	if !limiter.Allow("user2") {
		t.Fatal("Allow(user2) = false, want true")
	}

	// Sliding window: entries expire as time passes.
	now = now.Add(61 * time.Minute)
	if !limiter.Allow("user1") {
		t.Fatal("Allow() after window expiry = false, want true")
	}
}

func TestModerateInputBlocksHarassment(t *testing.T) {
	cases := []struct {
		name    string
		content string
		blocked bool
	}{
		{name: "normal message", content: "Hey! How was your weekend?", blocked: false},
		{name: "harsh but allowed", content: "that was a stupid thing to say lol", blocked: false},
		{name: "explicit abuse", content: "why don't you just kill yourself", blocked: true},
		{name: "threat", content: "I will find you and I will hurt you", blocked: true},
		{name: "whitespace evasion", content: "go   die", blocked: true},
	}

	for _, tc := range cases {
		verdict := ModerateInput(tc.content)
		if verdict.Blocked != tc.blocked {
			t.Errorf("%s: Blocked = %t, want %t (reason=%q)", tc.name, verdict.Blocked, tc.blocked, verdict.Reason)
		}
		if verdict.Blocked && verdict.Reason == "" {
			t.Errorf("%s: blocked without a reason", tc.name)
		}
	}
}
