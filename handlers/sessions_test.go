package handlers

import "testing"

func TestShouldGeneratePersonaOpening(t *testing.T) {
	tests := []struct {
		initiator string
		want      bool
	}{
		{initiator: "user", want: false},
		{initiator: "persona", want: true},
		{initiator: "", want: false},
	}

	for _, test := range tests {
		if got := shouldGeneratePersonaOpening(test.initiator); got != test.want {
			t.Errorf("shouldGeneratePersonaOpening(%q) = %t, want %t", test.initiator, got, test.want)
		}
	}
}
