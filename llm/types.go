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

type MessageScore struct {
	Clarity            float64 `json:"clarity"`
	Warmth             float64 `json:"warmth"`
	Specificity        float64 `json:"specificity"`
	Confidence         float64 `json:"confidence"`
	Pressure           float64 `json:"pressure"`
	Respect            float64 `json:"respect"`
	Brevity            float64 `json:"brevity"`
	QuestionQuality    float64 `json:"question_quality"`
	ToneMatch          float64 `json:"tone_match"`
	MediumFit          float64 `json:"medium_fit"`
	Playfulness        float64 `json:"playfulness"`
	EmotionalIntensity float64 `json:"emotional_intensity"`
}

type PersonaResponse struct {
	Reply          string       `json:"reply"`
	NewState       PersonaState `json:"new_state"`
	Perception     string       `json:"perception"`
	Score          MessageScore `json:"score"`
	PrivateNotes   string       `json:"private_notes"`
	ScheduledDelay int          `json:"scheduled_delay_minutes"`
}

type PersonaMemory struct {
	KnownFacts        []string `json:"known_facts"`
	OpenLoops         []string `json:"open_loops"`
	ObservedPatterns  []string `json:"observed_patterns"`
	PersonaPerception string   `json:"persona_perception"`
}

func (m *PersonaMemory) HasContent() bool {
	if m == nil {
		return false
	}
	return len(m.KnownFacts) > 0 || len(m.OpenLoops) > 0 || len(m.ObservedPatterns) > 0 || m.PersonaPerception != ""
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
