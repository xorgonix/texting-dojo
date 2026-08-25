package nodes

import (
	"reflect"
	"testing"

	"texting-dojo/llm"
)

func TestParseJSONStringSlice(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{name: "empty", raw: "", want: nil},
		{name: "array", raw: `["a","b"]`, want: []string{"a", "b"}},
		{name: "not json", raw: "oops", want: nil},
		{name: "wrong type", raw: `["a",5]`, want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ParseJSONStringSlice(tc.raw); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ParseJSONStringSlice(%q) = %#v, want %#v", tc.raw, got, tc.want)
			}
		})
	}
}

func TestPersonaMemoryHasContent(t *testing.T) {
	if (*llm.PersonaMemory)(nil).HasContent() {
		t.Fatal("nil memory reported content")
	}
	empty := &llm.PersonaMemory{}
	if empty.HasContent() {
		t.Fatal("empty memory reported content")
	}
	withFact := &llm.PersonaMemory{KnownFacts: []string{"likes hiking"}}
	if !withFact.HasContent() {
		t.Fatal("memory with a fact reported no content")
	}
	withPerception := &llm.PersonaMemory{PersonaPerception: "guarded but warming up"}
	if !withPerception.HasContent() {
		t.Fatal("memory with perception reported no content")
	}
}
