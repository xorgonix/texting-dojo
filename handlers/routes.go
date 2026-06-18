package handlers

import (
	"encoding/json"

	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

var personaEngine *llm.PersonaEngine
var scheduler *Scheduler

func InitLLMClient() {
	client := llm.NewClient(
		"http://192.168.1.138:1234",
		"lm-studio",
		"gemma-4-12b-it-aeon-abliterated-k4",
	)
	personaEngine = llm.NewPersonaEngine(client)
}

func RegisterRoutes(app core.App) {
	scheduler = NewScheduler(app, personaEngine)
	scheduler.Start()

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Router.GET("/", dashboardHandler(e.App))
		e.Router.GET("/login", loginPageHandler)
		e.Router.POST("/login", loginHandler(e.App))
		e.Router.GET("/register", registerPageHandler)
		e.Router.POST("/register", registerHandler(e.App))
		e.Router.GET("/logout", logoutHandler)
		e.Router.GET("/registered", registeredPageHandler(e.App))
		e.Router.GET("/logged-in", loggedInPageHandler(e.App))
		e.Router.GET("/session/new", newSessionPageHandler(e.App))
		e.Router.POST("/session/new", createSessionHandler(e.App))
		e.Router.GET("/session/{id}", chatPageHandler(e.App))
		e.Router.POST("/session/{id}/message", sendMessageHandler(e.App))
		e.Router.POST("/session/{id}/end", endSessionHandler(e.App))
		e.Router.GET("/session/{id}/poll", pollMessagesHandler(e.App))
		e.Router.GET("/session/{id}/debrief", debriefPageHandler(e.App))
		e.Router.POST("/session/{id}/debrief", generateDebriefHandler(e.App))
		return e.Next()
	})
}

func buildConversationHistory(app core.App, sessionId string) ([]llm.ConversationMessage, error) {
	records, err := app.FindRecordsByFilter(
		"messages",
		"session = {:sessionId}",
		"sequence",
		100, 0,
		map[string]any{"sessionId": sessionId},
	)
	if err != nil {
		return nil, err
	}

	var history []llm.ConversationMessage
	for _, r := range records {
		history = append(history, llm.ConversationMessage{
			Role:    r.GetString("speaker"),
			Content: r.GetString("content"),
		})
	}
	return history, nil
}

func parsePersonaState(stateJSON string) llm.PersonaState {
	var state llm.PersonaState
	if stateJSON == "" {
		return state
	}
	json.Unmarshal([]byte(stateJSON), &state)
	return state
}

func stateToJSON(state llm.PersonaState) string {
	b, _ := json.Marshal(state)
	return string(b)
}
