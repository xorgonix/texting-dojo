package nodes

import (
	"testing"
)

// TestShouldRefreshMemoriesCadence locks the memory-indexing cadence contract:
// background consolidation fires every MemoryIndexingCadence (5) user turns —
// inside FIXES.md's 4-6 window — and never on turn 0.
func TestShouldRefreshMemoriesCadence(t *testing.T) {
	if MemoryIndexingCadence < 4 || MemoryIndexingCadence > 6 {
		t.Fatalf("MemoryIndexingCadence = %d, must stay within spec range 4-6", MemoryIndexingCadence)
	}

	for _, tc := range []struct {
		turns int
		want  bool
	}{
		{turns: 0, want: false},
		{turns: 1, want: false},
		{turns: 4, want: false},
		{turns: 5, want: true},
		{turns: 6, want: false},
		{turns: 7, want: false},
		{turns: 10, want: true},
	} {
		if got := ShouldRefreshMemories(tc.turns); got != tc.want {
			t.Errorf("ShouldRefreshMemories(%d) = %v, want %v", tc.turns, got, tc.want)
		}
	}
}
