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

func TestPersonaEngineProcessTurnSingleMergedCall(t *testing.T) {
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
		calls++
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": "```json\n{\"state_delta\": {\"engagement\": -1, \"warmth\": 1}, \"perception\": \"They are checking whether I am still around.\", \"reply\": \"still here — I was starting to think you forgot about me 😄\", \"delay_seconds\": 12.0}\n```"}}},
		})
	}))
	defer server.Close()

	engine := NewPersonaEngine(NewClient(server.URL, "", "test-model", time.Second))
	result, err := engine.ProcessTurn(TurnContext{
		Persona:      PersonaConfig{Name: "Emma", PersonalityType: "dating practice persona"},
		ScenarioName: "Respond after a delay",
		ScenarioDesc: "A casual texting scenario.",
		Objective:    "Reconnect naturally.",
		StartingCtx:  "You have not texted for two days.",
		Medium:       "text_message",
		State:        PersonaState{Engagement: 5, Warmth: 4},
		UserMessage:  "test",
	})
	if err != nil {
		t.Fatalf("ProcessTurn returned error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("LLM calls = %d, want 1 (merged analysis+reply)", calls)
	}
	if result.Reply != "still here — I was starting to think you forgot about me 😄" {
		t.Fatalf("reply = %q", result.Reply)
	}
	if result.NewState.Engagement != 4 || result.NewState.Warmth != 5 {
		t.Fatalf("new state = %+v, want engagement=4 warmth=5", result.NewState)
	}
	if result.Perception != "They are checking whether I am still around." {
		t.Fatalf("perception = %q", result.Perception)
	}
	if result.DelaySeconds != 12 {
		t.Fatalf("delay seconds = %d, want 12", result.DelaySeconds)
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

func TestChatCompletionRetriesOnTransientErrorThenSucceeds(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		calls++
		if calls <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		json.NewEncoder(w).Encode(SUCCESSChatResponse("model is fine again"))
	}))
	defer server.Close()

	client := NewClient(server.URL, "", "test-model", 5*time.Second)
	resp, err := client.ChatCompletion([]ChatMessage{{Role: "user", Content: "hi"}}, 0.7, 100)
	if err != nil {
		t.Fatalf("ChatCompletion with transient 503s returned error: %v", err)
	}
	if resp.Choices[0].Message.Content != "model is fine again" {
		t.Fatalf("content = %q", resp.Choices[0].Message.Content)
	}
	if calls != 3 {
		t.Fatalf("LLM calls = %d, want 3 (two 503s + success)", calls)
	}
}

func TestChatCompletionDoesNotRetryOnClientError(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		calls++
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewClient(server.URL, "", "test-model", 5*time.Second)
	_, err := client.ChatCompletion([]ChatMessage{{Role: "user", Content: "hi"}}, 0.7, 100)
	if err == nil {
		t.Fatal("ChatCompletion with a 400 returned no error")
	}
	if calls != 1 {
		t.Fatalf("LLM calls = %d, want 1 (400 must not be retried)", calls)
	}
}

func TestChatCompletionJSONRetriesTruncatedPayloadWithHigherCap(t *testing.T) {
	var caps []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var request ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		caps = append(caps, request.MaxTokens)
		if request.MaxTokens == 2048 {
			json.NewEncoder(w).Encode(SUCCESSChatResponseFmt(`{"reply": "trunca`, `"length"`))
			return
		}
		json.NewEncoder(w).Encode(SUCCESSChatResponseFmt(`{"reply": "whole payload now"}`, `"stop"`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "", "test-model", 5*time.Second)
	result, err := client.ChatCompletionJSON([]ChatMessage{{Role: "user", Content: "hi"}}, 0.7)
	if err != nil {
		t.Fatalf("ChatCompletionJSON with a truncated payload returned error: %v", err)
	}
	if result["reply"] != "whole payload now" {
		t.Fatalf("reply = %v, want the retried payload", result["reply"])
	}
	if len(caps) != 2 || caps[0] != DefaultJSONMaxTokens || caps[1] != 2*DefaultJSONMaxTokens {
		t.Fatalf("max_tokens sequence = %v, want [%d %d]", caps, DefaultJSONMaxTokens, 2*DefaultJSONMaxTokens)
	}
}

func TestChatCompletionJSONDoesNotRetryTruncationBeyondBoundedCap(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		calls++
		json.NewEncoder(w).Encode(SUCCESSChatResponseFmt(`{`, `"length"`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "", "test-model", 5*time.Second)
	_, _, err := client.ChatCompletionJSONWithUsage([]ChatMessage{{Role: "user", Content: "hi"}}, 0.7, MaxJSONRetryTokens)
	if err == nil {
		t.Fatal("expected an error for a payload truncated at the bounded cap")
	}
	if calls != 1 {
		t.Fatalf("LLM calls = %d, want 1 (cap already at the retry bound)", calls)
	}
}

// SUCCESSChatResponse builds an OpenAI-shaped response with the given content
// and finish_reason="stop".
func SUCCESSChatResponse(content string) map[string]any {
	return SUCCESSChatResponseFmt(content, `"stop"`)
}

// SUCCESSChatResponseFmt is SUCCESSChatResponse with an explicit
// finish_reason literal (caller supplies the quoting).
func SUCCESSChatResponseFmt(content, finishReason string) map[string]any {
	return map[string]any{
		"choices": []any{map[string]any{
			"message":       map[string]any{"role": "assistant", "content": content},
			"finish_reason": json.RawMessage(finishReason),
		}},
	}
}
