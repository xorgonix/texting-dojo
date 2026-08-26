package nodes

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

var ErrSessionContextMissing = errors.New("session context missing")

// TurnHistoryWindow caps how many recent messages the turn prompt sees.
// Long-term context flows through injected persona memory instead of raw
// chat logs, so the LLM never drowns in obsolete transcript.
const TurnHistoryWindow = 12

type PracticeContext struct {
	Session       *core.Record
	Persona       *core.Record
	Scenario      *core.Record
	History       []llm.ConversationMessage
	Boundaries    []string
	CurrentState  llm.PersonaState
	PersonaConfig llm.PersonaConfig
	ScenarioName  string
	ScenarioDesc  string
	Objective     string
	StartingCtx   string
	Medium        string
}

type TurnState struct {
	SessionID          string
	UserID             string
	Content            string
	PersistUserMessage bool
	AllowFollowUp      bool
	UserMessageKind    string
	PersonaMessageKind string
	ScheduledMessage   *core.Record
	Context            PracticeContext
}

func LoadOwnedSession(app core.App, sessionId, userId string) (*core.Record, error) {
	session, err := app.FindRecordById("sessions", sessionId)
	if err != nil {
		return nil, err
	}
	if userId != "" && session.GetString("user") != userId {
		return nil, fmt.Errorf("forbidden")
	}
	return session, nil
}

func LoadPracticeRecords(app core.App, session *core.Record) (*core.Record, *core.Record, error) {
	persona, err := app.FindRecordById("personas", session.GetString("persona"))
	if err != nil {
		return nil, nil, err
	}

	scenario, err := app.FindRecordById("scenarios", session.GetString("scenario"))
	if err != nil {
		return nil, nil, err
	}

	return persona, scenario, nil
}

// BuildConversationHistory loads the FULL chronological conversation (all
// user+persona messages). Used by debrief and memory extraction, which must
// see everything.
func BuildConversationHistory(app core.App, sessionId string) ([]llm.ConversationMessage, error) {
	return buildConversationHistorySlice(app, sessionId, 0)
}

// BuildConversationHistoryWindow loads only the most recent `limit`
// conversation messages in chronological order: fetch newest-first by
// sequence, then reverse. Used for turn prompts so context stays bounded.
func BuildConversationHistoryWindow(app core.App, sessionId string, limit int) ([]llm.ConversationMessage, error) {
	if limit <= 0 {
		limit = TurnHistoryWindow
	}
	return buildConversationHistorySlice(app, sessionId, limit)
}

func buildConversationHistorySlice(app core.App, sessionId string, limit int) ([]llm.ConversationMessage, error) {
	sort := "sequence"
	if limit > 0 {
		sort = "-sequence"
	}
	records, err := app.FindRecordsByFilter(
		"messages",
		"session = {:sessionId}",
		sort,
		limit, 0,
		map[string]any{"sessionId": sessionId},
	)
	if err != nil {
		return nil, err
	}

	var history []llm.ConversationMessage
	for _, r := range records {
		speaker := r.GetString("speaker")
		if !isConversationSpeaker(speaker) {
			continue
		}
		history = append(history, llm.ConversationMessage{
			Role:    speaker,
			Content: r.GetString("content"),
		})
	}
	if limit > 0 {
		slices.Reverse(history)
	}
	return history, nil
}

func isConversationSpeaker(speaker string) bool {
	return speaker == "user" || speaker == "persona"
}

func conversationTranscript(history []llm.ConversationMessage) string {
	var b strings.Builder
	for _, message := range history {
		fmt.Fprintf(&b, "%s: %s\n", message.Role, message.Content)
	}
	return b.String()
}

func ParsePersonaState(stateJSON string) llm.PersonaState {
	var state llm.PersonaState
	if stateJSON == "" {
		return state
	}
	_ = json.Unmarshal([]byte(stateJSON), &state)
	return state
}

func StateToJSON(state llm.PersonaState) string {
	b, _ := json.Marshal(state)
	return string(b)
}

func NextMessageSequence(app core.App, sessionId string) int {
	records, err := app.FindRecordsByFilter(
		"messages",
		"session = {:sessionId}",
		"-sequence",
		1, 0,
		map[string]any{"sessionId": sessionId},
	)
	if err != nil || len(records) == 0 {
		return 1
	}
	return nextMessageSequence(int(records[0].GetInt("sequence")))
}

func nextMessageSequence(lastSequence int) int {
	if lastSequence < 1 {
		return 1
	}
	return lastSequence + 1
}

func PersonaPersonalityType(set string) string {
	switch set {
	case "review_board":
		return "review board reviewer"
	case "book_review":
		return "book reviewer"
	case "editor":
		return "editor"
	default:
		return "dating practice persona"
	}
}

func ParseBoundaries(persona *core.Record) []string {
	var boundaries []string
	if persona == nil {
		return boundaries
	}
	if boundariesJSON := persona.GetString("boundaries_json"); boundariesJSON != "" {
		_ = json.Unmarshal([]byte(boundariesJSON), &boundaries)
	}
	return boundaries
}

func BuildPersonaConfig(persona *core.Record, state llm.PersonaState) llm.PersonaConfig {
	if persona == nil {
		return llm.PersonaConfig{StartingState: state}
	}
	return llm.PersonaConfig{
		Name:            persona.GetString("name"),
		PersonalityType: PersonaPersonalityType(persona.GetString("persona_set")),
		PublicProfile:   persona.GetString("public_profile_md"),
		PrivateProfile:  persona.GetString("private_profile_md"),
		VoiceSample:     persona.GetString("voice_sample_md"),
		StablePattern:   persona.GetString("stable_pattern_md"),
		Boundaries:      ParseBoundaries(persona),
		StartingState:   state,
		ResponsePolicy:  persona.GetString("response_policy_md"),

		Age:        int(persona.GetFloat("age")),
		Generation: persona.GetString("generation"),
	}
}

func BuildPracticeContext(app core.App, session *core.Record, persona *core.Record, scenario *core.Record) (PracticeContext, error) {
	if session == nil || persona == nil || scenario == nil {
		return PracticeContext{}, ErrSessionContextMissing
	}

	history, err := BuildConversationHistoryWindow(app, session.Id, TurnHistoryWindow)
	if err != nil {
		return PracticeContext{}, err
	}

	currentState := ParsePersonaState(session.GetString("current_state_json"))
	scenarioName := scenario.GetString("name")
	scenarioDesc := scenario.GetString("description")
	objective := session.GetString("objective")
	startingCtx := scenario.GetString("starting_context_md")
	medium := scenario.GetString("medium")
	if medium == "" {
		medium = "text_message"
	}

	personaConfig := BuildPersonaConfig(persona, currentState)
	personaConfig.Memory = LoadPersonaMemory(app, session)

	return PracticeContext{
		Session:       session,
		Persona:       persona,
		Scenario:      scenario,
		History:       history,
		Boundaries:    ParseBoundaries(persona),
		CurrentState:  currentState,
		PersonaConfig: personaConfig,
		ScenarioName:  scenarioName,
		ScenarioDesc:  scenarioDesc,
		Objective:     objective,
		StartingCtx:   startingCtx,
		Medium:        medium,
	}, nil
}

// LoadPersonaMemory hydrates what the persona knows about the user for prompt
// injection. Session-scoped memory supplies facts, open loops, and perception;
// cross-session persona memory contributes observed patterns and a fallback
// summary when no session perception exists yet.
func LoadPersonaMemory(app core.App, session *core.Record) *llm.PersonaMemory {
	memory := &llm.PersonaMemory{}

	if records, err := app.FindRecordsByFilter(
		"session_memories",
		"session = {:sessionId}",
		"-last_updated_sequence",
		1, 0,
		map[string]any{"sessionId": session.Id},
	); err == nil && len(records) > 0 {
		r := records[0]
		memory.KnownFacts = ParseJSONStringSlice(r.GetString("known_facts_json"))
		memory.OpenLoops = ParseJSONStringSlice(r.GetString("open_loops_json"))
		memory.ObservedPatterns = ParseJSONStringSlice(r.GetString("user_patterns_json"))
		memory.PersonaPerception = strings.TrimSpace(r.GetString("persona_perception_md"))
	}

	if session.GetString("user") != "" {
		if records, err := app.FindRecordsByFilter(
			"persona_user_memories",
			"user = {:userId} && persona = {:personaId}",
			"-confidence",
			1, 0,
			map[string]any{"userId": session.GetString("user"), "personaId": session.GetString("persona")},
		); err == nil && len(records) > 0 {
			r := records[0]
			for _, pattern := range ParseJSONStringSlice(r.GetString("observed_patterns_json")) {
				if !slices.Contains(memory.ObservedPatterns, pattern) {
					memory.ObservedPatterns = append(memory.ObservedPatterns, pattern)
				}
			}
			if memory.PersonaPerception == "" {
				memory.PersonaPerception = strings.TrimSpace(r.GetString("summary_md"))
			}
		}
	}

	return memory
}

func ParseJSONStringSlice(raw string) []string {
	if raw == "" {
		return nil
	}
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil
	}
	return values
}

func BuildSessionTurnState(app core.App, sessionId string, userId string, requireOwnership bool) (TurnState, error) {
	var session *core.Record
	var err error
	if requireOwnership {
		session, err = LoadOwnedSession(app, sessionId, userId)
	} else {
		session, err = app.FindRecordById("sessions", sessionId)
	}
	if err != nil {
		return TurnState{}, err
	}

	if session.GetString("status") != "active" {
		return TurnState{}, fmt.Errorf("session inactive")
	}

	persona, scenario, err := LoadPracticeRecords(app, session)
	if err != nil {
		return TurnState{}, err
	}

	ctx, err := BuildPracticeContext(app, session, persona, scenario)
	if err != nil {
		return TurnState{}, err
	}

	return TurnState{
		SessionID:          sessionId,
		UserID:             userId,
		Content:            "",
		PersistUserMessage: true,
		AllowFollowUp:      true,
		UserMessageKind:    "user_message",
		PersonaMessageKind: "persona_reply",
		Context:            ctx,
	}, nil
}

func BuildScheduledTurnState(app core.App, scheduledMessage *core.Record) (TurnState, error) {
	if scheduledMessage == nil {
		return TurnState{}, ErrSessionContextMissing
	}

	sessionId := scheduledMessage.GetString("session")
	session, err := app.FindRecordById("sessions", sessionId)
	if err != nil {
		return TurnState{}, err
	}

	if session.GetString("status") != "active" {
		return TurnState{}, fmt.Errorf("session inactive")
	}

	persona, scenario, err := LoadPracticeRecords(app, session)
	if err != nil {
		return TurnState{}, err
	}

	ctx, err := BuildPracticeContext(app, session, persona, scenario)
	if err != nil {
		return TurnState{}, err
	}

	messageType := scheduledMessage.GetString("message_type")
	if messageType == "" {
		messageType = "follow_up"
	}

	return TurnState{
		SessionID:          sessionId,
		Content:            scheduledMessage.GetString("content"),
		PersistUserMessage: false,
		AllowFollowUp:      false,
		UserMessageKind:    messageType,
		PersonaMessageKind: messageType,
		ScheduledMessage:   scheduledMessage,
		Context:            ctx,
	}, nil
}

func ResultString(m map[string]any, key, defaultVal string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultVal
}

func ResultStringSlice(m map[string]any, key string) []string {
	raw, ok := m[key].([]any)
	if !ok {
		return nil
	}

	result := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

func AnySliceToStringSlice(values []any) []string {
	result := make([]string, 0, len(values))
	for _, v := range values {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

func JSONStringSlice(values []string) string {
	b, _ := json.Marshal(values)
	return string(b)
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

func ParseStateDelta(current llm.PersonaState, delta any) *llm.PersonaState {
	state := current

	deltaMap, ok := delta.(map[string]any)
	if !ok {
		return &state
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

	return &state
}

func NormalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
