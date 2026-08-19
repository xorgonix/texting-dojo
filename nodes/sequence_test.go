package nodes

import "testing"

func TestNextMessageSequence(t *testing.T) {
	cases := []struct {
		name string
		last int
		want int
	}{
		{name: "first message", last: 0, want: 1},
		{name: "legacy zero sequence", last: -1, want: 1},
		{name: "next message", last: 1, want: 2},
		{name: "later message", last: 42, want: 43},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := nextMessageSequence(tc.last); got != tc.want {
				t.Fatalf("nextMessageSequence(%d) = %d, want %d", tc.last, got, tc.want)
			}
		})
	}
}
