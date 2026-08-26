package llm

import (
	"fmt"
	"strings"
)

type PersonaEngine struct {
	Client *Client
}

func NewPersonaEngine(client *Client) *PersonaEngine {
	return &PersonaEngine{Client: client}
}

// ProcessUserMessage handles one full turn with a SINGLE LLM call: the model
// returns its state delta, private perception, texted reply, and a realistic
// delay in one unified JSON payload (see BuildProcessTurnPrompt).
func (e *PersonaEngine) ProcessUserMessage(ctx TurnContext) (*PersonaResponse, error) {
	systemPrompt := BuildPersonaSystemPrompt(
		ctx.Persona,
		ctx.ScenarioName,
		ctx.ScenarioDesc,
		ctx.Objective,
		ctx.StartingCtx,
		ctx.Medium,
	)

	processPrompt := BuildProcessTurnPrompt(ctx.History, ctx.UserMessage, ctx.State)

	messages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: processPrompt},
	}

	result, err := e.Client.ChatCompletionJSONWithMaxTokens(messages, 0.7, ProcessTurnMaxTokens)
	if err != nil {
		return nil, fmt.Errorf("process turn failed: %w", err)
	}

	return ParseProcessTurnResult(result, ctx.State)
}

// ParseProcessTurnResult converts the unified turn JSON payload into a
// PersonaResponse. The reply is required; every other field degrades
// gracefully (missing deltas keep the current state clamped, missing or
// negative delays become 0). Fractional seconds are truncated.
func ParseProcessTurnResult(result map[string]any, current PersonaState) (*PersonaResponse, error) {
	reply, err := ReplyFromResult(result)
	if err != nil {
		return nil, err
	}

	newState, _ := parseStateDelta(current, result["state_delta"])

	response := &PersonaResponse{
		Reply:    reply,
		NewState: *newState,
	}
	if v, ok := result["perception"].(string); ok {
		response.Perception = strings.TrimSpace(v)
	}
	if v, ok := result["private_note"].(string); ok {
		response.PrivateNote = strings.TrimSpace(v)
	}
	if v, ok := result["delay_seconds"].(float64); ok {
		delay := int(v)
		if delay < 0 {
			delay = 0
		}
		const maxDelaySeconds = 6 * 60 * 60
		if delay > maxDelaySeconds {
			delay = maxDelaySeconds
		}
		response.DelaySeconds = delay
	}
	return response, nil
}

func (e *PersonaEngine) GenerateOpening(config PersonaConfig, scenarioDesc, startingCtx string) (string, error) {
	systemPrompt := BuildPersonaSystemPrompt(
		config,
		"",
		scenarioDesc,
		"",
		startingCtx,
		"text_message",
	)

	openingPrompt := "Generate your opening message for this scenario. Return a JSON object with:\n- \"reply\": your opening text message"

	messages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: openingPrompt},
	}

	result, err := e.Client.ChatCompletionJSON(messages, 0.7)
	if err != nil {
		return "", fmt.Errorf("opening generation failed: %w", err)
	}

	return ReplyFromResult(result)
}

// ReplyFromResult validates the one field required for a visible persona message.
func ReplyFromResult(result map[string]any) (string, error) {
	reply, ok := result["reply"].(string)
	reply = strings.TrimSpace(reply)
	if !ok || reply == "" {
		return "", fmt.Errorf("LLM response is missing a non-empty reply")
	}
	return reply, nil
}

func parseStateDelta(current PersonaState, delta any) (*PersonaState, error) {
	state := current

	deltaMap, ok := delta.(map[string]any)
	if !ok {
		return &state, nil
	}

	if v, ok := deltaMap["engagement"].(float64); ok {
		state.Engagement = clamp(state.Engagement+v, 0, 10)
	}
	if v, ok := deltaMap["trust"].(float64); ok {
		state.Trust = clamp(state.Trust+v, 0, 10)
	}
	if v, ok := deltaMap["comfort"].(float64); ok {
		state.Comfort = clamp(state.Comfort+v, 0, 10)
	}
	if v, ok := deltaMap["curiosity"].(float64); ok {
		state.Curiosity = clamp(state.Curiosity+v, 0, 10)
	}
	if v, ok := deltaMap["respect"].(float64); ok {
		state.Respect = clamp(state.Respect+v, 0, 10)
	}
	if v, ok := deltaMap["resistance"].(float64); ok {
		state.Resistance = clamp(state.Resistance+v, 0, 10)
	}
	if v, ok := deltaMap["irritation"].(float64); ok {
		state.Irritation = clamp(state.Irritation+v, 0, 10)
	}
	if v, ok := deltaMap["warmth"].(float64); ok {
		state.Warmth = clamp(state.Warmth+v, 0, 10)
	}
	if v, ok := deltaMap["playfulness"].(float64); ok {
		state.Playfulness = clamp(state.Playfulness+v, 0, 10)
	}
	if v, ok := deltaMap["pressure"].(float64); ok {
		state.Pressure = clamp(state.Pressure+v, 0, 10)
	}
	if v, ok := deltaMap["perceived_neediness"].(float64); ok {
		state.PerceivedNeediness = clamp(state.PerceivedNeediness+v, 0, 10)
	}
	if v, ok := deltaMap["momentum"].(float64); ok {
		state.Momentum = clamp(state.Momentum+v, 0, 10)
	}

	return &state, nil
}

func clamp(val, min, max float64) float64 {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
