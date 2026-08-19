package nodes

import "testing"

func TestIsConversationSpeaker(t *testing.T) {
	for _, test := range []struct {
		speaker string
		want    bool
	}{
		{speaker: "user", want: true},
		{speaker: "persona", want: true},
		{speaker: "coach", want: false},
		{speaker: "system", want: false},
		{speaker: "", want: false},
	} {
		if got := isConversationSpeaker(test.speaker); got != test.want {
			t.Errorf("isConversationSpeaker(%q) = %t, want %t", test.speaker, got, test.want)
		}
	}
}
