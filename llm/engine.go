package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

type PersonaEngine struct {
	Client *Client
}

func NewPersonaEngine(client *Client) *PersonaEngine {
	return &PersonaEngine{Client: client}
}

func (e *PersonaEngine) ProcessUserMessage(ctx TurnContext) (*PersonaResponse, error) {
	systemPrompt := BuildPersonaSystemPrompt(
		ctx.Persona,
		ctx.ScenarioName,
		ctx.ScenarioDesc,
		ctx.Objective,
		ctx.StartingCtx,
		ctx.Medium,
	)

	analysisPrompt := BuildAnalysisPrompt(ctx.History, ctx.UserMessage, ctx.State)

	analysisMessages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: analysisPrompt},
	}

	analysisResult, err := e.Client.ChatCompletionJSON(analysisMessages, 0.3)
	if err != nil {
		return nil, fmt.Errorf("analysis failed: %w", err)
	}

	newState, _ := parseStateDelta(ctx.State, analysisResult["state_delta"])
	score, _ := parseScore(analysisResult["score"])
	perception, _ := analysisResult["perception"].(string)
	privateNotes, _ := analysisResult["private_notes"].(string)

	replyPrompt := BuildPersonaReplyPrompt(ctx.Persona, *newState, ctx.History, ctx.UserMessage)

	replyMessages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: replyPrompt},
	}

	replyResult, err := e.Client.ChatCompletionJSON(replyMessages, 0.7)
	if err != nil {
		return nil, fmt.Errorf("reply generation failed: %w", err)
	}

	reply, err := ReplyFromResult(replyResult)
	if err != nil {
		return nil, fmt.Errorf("reply generation failed: %w", err)
	}
	scheduledDelay, _ := replyResult["scheduled_delay_minutes"].(float64)

	return &PersonaResponse{
		Reply:          reply,
		NewState:       *newState,
		Perception:     perception,
		Score:          *score,
		PrivateNotes:   privateNotes,
		ScheduledDelay: int(scheduledDelay),
	}, nil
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

func parseScore(score any) (*MessageScore, error) {
	var result MessageScore

	scoreBytes, err := json.Marshal(score)
	if err != nil {
		return &result, nil
	}

	err = json.Unmarshal(scoreBytes, &result)
	return &result, err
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
