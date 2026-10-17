package llm

type PersonaState struct {
	Engagement         float64 `json:"engagement"`
	Trust              float64 `json:"trust"`
	Comfort            float64 `json:"comfort"`
	Curiosity          float64 `json:"curiosity"`
	Respect            float64 `json:"respect"`
	Resistance         float64 `json:"resistance"`
	Irritation         float64 `json:"irritation"`
	Warmth             float64 `json:"warmth"`
	Playfulness        float64 `json:"playfulness"`
	Pressure           float64 `json:"pressure"`
	PerceivedNeediness float64 `json:"perceived_neediness"`
	Momentum           float64 `json:"momentum"`
}

// PersonaResponse is the unified result of processing one user turn: the
// persona's texted reply plus its private internal analysis, produced by a
// single LLM call (see BuildProcessTurnPrompt).
type PersonaResponse struct {
	Reply        string       `json:"reply"`
	NewState     PersonaState `json:"new_state"`
	Perception   string       `json:"perception"`
	PrivateNote  string       `json:"private_note"`
	DelaySeconds int          `json:"delay_seconds"`
}

// MemoryEvent is one durable fact the persona remembers across sessions,
// persisted in the memory_events collection and played back into prompts.
type MemoryEvent struct {
	Type       string `json:"type"`
	Content    string `json:"content"`
	Importance int    `json:"importance"`
}

type PersonaMemory struct {
	KnownFacts        []string      `json:"known_facts"`
	OpenLoops         []string      `json:"open_loops"`
	ObservedPatterns  []string      `json:"observed_patterns"`
	PersonaPerception string        `json:"persona_perception"`
	Events            []MemoryEvent `json:"events"`
}

func (m *PersonaMemory) HasContent() bool {
	if m == nil {
		return false
	}
	return len(m.KnownFacts) > 0 || len(m.OpenLoops) > 0 || len(m.ObservedPatterns) > 0 ||
		m.PersonaPerception != "" || len(m.Events) > 0
}

type PersonaConfig struct {
	Name            string
	PersonalityType string
	PublicProfile   string
	PrivateProfile  string
	VoiceSample     string
	StablePattern   string
	Boundaries      []string
	StartingState   PersonaState
	ResponsePolicy  string
	Memory          *PersonaMemory

	Age        int    // persona's age in years (0 = unknown)
	Generation string // gen_z | millennial | gen_x | boomer
	UserAge    int    // the human player's age (0 = unknown)
}

type ConversationMessage struct {
	Role    string
	Content string
}

type TurnContext struct {
	Persona      PersonaConfig
	ScenarioName string
	ScenarioDesc string
	Objective    string
	StartingCtx  string
	Medium       string
	State        PersonaState
	History      []ConversationMessage
	UserMessage  string
}
