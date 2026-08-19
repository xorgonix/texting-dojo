package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseJSONObjectAcceptsMarkdownFencedJSON(t *testing.T) {
	content := "```json\n{\n  \"score\": {\"clarity\": 3},\n  \"state_delta\": {\"engagement\": -1},\n  \"perception\": \"They are checking whether I am still around.\",\n  \"private_notes\": \"Keep it light.\"\n}\n```"

	result, err := parseJSONObject(content)
	if err != nil {
		t.Fatalf("parseJSONObject returned error for Markdown-fenced JSON: %v", err)
	}
	if got := result["perception"]; got != "They are checking whether I am still around." {
		t.Fatalf("perception = %v, want parsed content", got)
	}
	stateDelta, ok := result["state_delta"].(map[string]any)
	if !ok || stateDelta["engagement"] != float64(-1) {
		t.Fatalf("state_delta was not parsed correctly: %#v", result["state_delta"])
	}
}

func TestParseJSONObjectAcceptsCompleteJSONInAnUnclosedMarkdownFence(t *testing.T) {
	result, err := parseJSONObject("```json\n{\"reply\": \"hello\"}")
	if err != nil || result["reply"] != "hello" {
		t.Fatalf("expected complete JSON inside an unclosed fence to parse, got %#v, %v", result, err)
	}
}

func TestPersonaEngineProcessUserMessageWithMarkdownFencedJSON(t *testing.T) {
	responses := []string{
		"```json\n{\"score\": {\"clarity\": 3, \"warmth\": 1}, \"state_delta\": {\"engagement\": -1}, \"perception\": \"They are checking whether I am still around.\", \"private_notes\": \"Keep it light.\"}\n```",
		"```json\n{\"reply\": \"still here — I was starting to think you forgot about me 😄\", \"scheduled_delay_minutes\": 0}\n```",
	}
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected LLM request: %s %s", r.Method, r.URL.Path)
		}
		defer r.Body.Close()
		var request ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if len(request.Messages) != 2 {
			t.Fatalf("messages = %d, want 2", len(request.Messages))
		}
		if calls >= len(responses) {
			t.Fatalf("unexpected extra LLM call %d", calls+1)
		}
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": responses[calls]}}},
		})
		calls++
	}))
	defer server.Close()

	engine := NewPersonaEngine(NewClient(server.URL, "", "test-model", time.Second))
	result, err := engine.ProcessUserMessage(TurnContext{
		Persona:      PersonaConfig{Name: "Emma", PersonalityType: "dating practice persona"},
		ScenarioName: "Respond after a delay",
		ScenarioDesc: "A casual texting scenario.",
		Objective:    "Reconnect naturally.",
		StartingCtx:  "You have not texted for two days.",
		Medium:       "text_message",
		State:        PersonaState{Engagement: 5},
		UserMessage:  "test",
	})
	if err != nil {
		t.Fatalf("ProcessUserMessage returned error: %v", err)
	}
	if calls != 2 {
		t.Fatalf("LLM calls = %d, want 2 (analysis then reply)", calls)
	}
	if result.Reply != "still here — I was starting to think you forgot about me 😄" {
		t.Fatalf("reply = %q", result.Reply)
	}
	if result.NewState.Engagement != 4 {
		t.Fatalf("engagement = %v, want 4", result.NewState.Engagement)
	}
}

func TestReplyFromResultRequiresNonEmptyReply(t *testing.T) {
	for _, result := range []map[string]any{
		{},
		{"reply": "   "},
		{"reply": 7},
	} {
		if _, err := ReplyFromResult(result); err == nil {
			t.Fatalf("ReplyFromResult(%#v) returned no error", result)
		}
	}

	reply, err := ReplyFromResult(map[string]any{"reply": "  Hello there  "})
	if err != nil || reply != "Hello there" {
		t.Fatalf("ReplyFromResult valid reply = %q, %v", reply, err)
	}
}

func TestParseJSONObjectRejectsNull(t *testing.T) {
	if _, err := parseJSONObject("null"); err == nil {
		t.Fatal("parseJSONObject(null) returned no error")
	}
}
