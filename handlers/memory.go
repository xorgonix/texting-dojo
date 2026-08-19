package handlers

import (
	"texting-dojo/llm"
	"texting-dojo/nodes"

	"github.com/pocketbase/pocketbase/core"
)

type MemoryUpdateResult struct {
	SessionSummary    string        `json:"session_summary"`
	KnownFacts        []string      `json:"known_facts"`
	OpenLoops         []string      `json:"open_loops"`
	UserPatterns      []string      `json:"user_patterns"`
	PersonaPerception string        `json:"persona_perception"`
	MemoryEvents      []MemoryEvent `json:"memory_events"`
}

type MemoryEvent struct {
	Type       string `json:"type"`
	Content    string `json:"content"`
	Importance int    `json:"importance"`
}

func updateSessionMemory(app core.App, engine *llm.PersonaEngine, sessionId string) error {
	return nodes.UpdateSessionMemory(app, engine, sessionId)
}

func updatePersonaUserMemory(app core.App, engine *llm.PersonaEngine, sessionId string) error {
	return nodes.UpdatePersonaUserMemory(app, engine, sessionId)
}
