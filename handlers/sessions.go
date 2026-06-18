package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

func newSessionPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		scenarioRecords, _ := app.FindRecordsByFilter(
			"scenarios",
			"status = 'active'",
			"difficulty",
			20, 0,
			nil,
		)

		type scenarioView struct {
			Id          string
			Name        string
			Description string
			Initiator   string
			Difficulty  float64
		}
		var scenarios []scenarioView
		for _, r := range scenarioRecords {
			scenarios = append(scenarios, scenarioView{
				Id:          r.Id,
				Name:        r.GetString("name"),
				Description: r.GetString("description"),
				Initiator:   r.GetString("initiator"),
				Difficulty:  r.GetFloat("difficulty"),
			})
		}

		personaRecords, _ := app.FindRecordsByFilter(
			"personas",
			"status = 'active'",
			"name",
			20, 0,
			nil,
		)

		type personaView struct {
			Id              string
			Name            string
			PublicProfile   string
			PersonalityType string
		}
		var personas []personaView
		for _, r := range personaRecords {
			personas = append(personas, personaView{
				Id:              r.Id,
				Name:            r.GetString("name"),
				PublicProfile:   r.GetString("public_profile"),
				PersonalityType: r.GetString("personality_type"),
			})
		}

		data := map[string]any{
			"title":     "New Session",
			"content":   "new_session",
			"user":      GetAuthRecord(e, app),
			"scenarios": scenarios,
			"personas":  personas,
		}
		html, err := renderTemplate("layout.html", data)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
		}
		return e.HTML(http.StatusOK, html)
	}
}

func createSessionHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, "<div class='alert alert-error'>Please log in</div>")
		}

		scenarioId := e.Request.FormValue("scenario")
		personaId := e.Request.FormValue("persona")
		mode := e.Request.FormValue("mode")

		if mode != "simulation" && mode != "training" {
			mode = "simulation"
		}

		scenario, err := app.FindRecordById("scenarios", scenarioId)
		if err != nil {
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-error'>Invalid scenario</div>")
		}

		persona, err := app.FindRecordById("personas", personaId)
		if err != nil {
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-error'>Invalid persona</div>")
		}

		col, _ := app.FindCollectionByNameOrId("sessions")
		session := core.NewRecord(col)
		session.Set("user", user.Id)
		session.Set("scenario", scenarioId)
		session.Set("persona", personaId)
		session.Set("mode", mode)
		session.Set("status", "active")
		session.Set("objective", scenario.GetString("objective"))

		if err := app.Save(session); err != nil {
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Failed to create session</div>")
		}

		startingState := llm.PersonaState{
			Engagement:    5,
			Trust:         5,
			Comfort:       5,
			Curiosity:     6,
			Respect:       6,
			Resistance:    3,
			Irritation:    1,
			Warmth:        5,
			Playfulness:   5,
			Pressure:      1,
			PerceivedNeediness: 1,
			Momentum:      5,
		}

		var boundaries []string
		if boundariesJSON := persona.GetString("boundaries_json"); boundariesJSON != "" {
			json.Unmarshal([]byte(boundariesJSON), &boundaries)
		}

		stateJSON := stateToJSON(startingState)
		session.Set("current_state_json", stateJSON)

	 opening, err := personaEngine.GenerateOpening(
			llm.PersonaConfig{
				Name:            persona.GetString("name"),
				PersonalityType: persona.GetString("personality_type"),
				PublicProfile:   persona.GetString("public_profile"),
				PrivateProfile:  persona.GetString("private_profile_md"),
				VoiceSample:     persona.GetString("voice_sample_md"),
				Boundaries:      boundaries,
				StartingState:   startingState,
				ResponsePolicy:  persona.GetString("response_policy_md"),
			},
			scenario.GetString("description"),
			scenario.GetString("starting_context_md"),
		)
		if err == nil && opening != "" {
			msgCol, _ := app.FindCollectionByNameOrId("messages")
		 openingMsg := core.NewRecord(msgCol)
		 openingMsg.Set("session", session.Id)
		 openingMsg.Set("speaker", "persona")
		 openingMsg.Set("content", opening)
		 openingMsg.Set("sequence", 0)
		 openingMsg.Set("sent_at", "")
		 app.Save(openingMsg)
		}

		e.Response.Header().Set("HX-Redirect", "/session/"+session.Id)
		return e.String(http.StatusOK, "")
	}
}

func chatPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			e.Response.Header().Set("HX-Redirect", "/login")
			return e.String(http.StatusUnauthorized, "")
		}

		sessionId := e.Request.PathValue("id")
		session, err := app.FindRecordById("sessions", sessionId)
		if err != nil {
			e.Response.Header().Set("HX-Redirect", "/")
			return e.String(http.StatusNotFound, "")
		}

		if session.GetString("user") != user.Id {
			e.Response.Header().Set("HX-Redirect", "/")
			return e.String(http.StatusForbidden, "")
		}

		persona, _ := app.FindRecordById("personas", session.GetString("persona"))
		scenario, _ := app.FindRecordById("scenarios", session.GetString("scenario"))

		records, _ := app.FindRecordsByFilter(
			"messages",
			"session = {:sessionId}",
			"sequence",
			100, 0,
			map[string]any{"sessionId": sessionId},
		)

		type messageView struct {
			Content string
			Speaker string
		}
		var messages []messageView
		var lastSequence int
		for _, r := range records {
			messages = append(messages, messageView{
				Content: r.GetString("content"),
				Speaker: r.GetString("speaker"),
			})
			lastSequence = int(r.GetInt("sequence"))
		}

		sessionData := map[string]any{
			"Id":           session.Id,
			"Status":       session.GetString("status"),
			"Mode":         session.GetString("mode"),
			"Objective":    session.GetString("objective"),
			"PersonaName":  persona.GetString("name"),
			"ScenarioName": scenario.GetString("name"),
		}

		data := map[string]any{
			"title":        "Chat",
			"content":      "chat",
			"user":         user,
			"session":      sessionData,
			"messages":     messages,
			"lastSequence": lastSequence,
		}
		html, err := renderTemplate("layout.html", data)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
		}
		return e.HTML(http.StatusOK, html)
	}
}

func sendMessageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, "<div class='alert alert-error'>Please log in</div>")
		}

		sessionId := e.Request.PathValue("id")
		content := e.Request.FormValue("content")

		session, err := app.FindRecordById("sessions", sessionId)
		if err != nil {
			return e.HTML(http.StatusNotFound, "<div class='alert alert-error'>Session not found</div>")
		}

		if session.GetString("user") != user.Id {
			return e.HTML(http.StatusForbidden, "<div class='alert alert-error'>Not your session</div>")
		}

		if session.GetString("status") != "active" {
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-error'>Session ended</div>")
		}

		persona, _ := app.FindRecordById("personas", session.GetString("persona"))
		scenario, _ := app.FindRecordById("scenarios", session.GetString("scenario"))

		col, _ := app.FindCollectionByNameOrId("messages")
		msg := core.NewRecord(col)
		msg.Set("session", sessionId)
		msg.Set("speaker", "user")
		msg.Set("content", content)
		msg.Set("sequence", 0)
		msg.Set("sent_at", "")
		app.Save(msg)

		history, _ := buildConversationHistory(app, sessionId)

		currentState := parsePersonaState(session.GetString("current_state_json"))

		var boundaries []string
		if boundariesJSON := persona.GetString("boundaries_json"); boundariesJSON != "" {
			json.Unmarshal([]byte(boundariesJSON), &boundaries)
		}

		ctx := llm.TurnContext{
			Persona: llm.PersonaConfig{
				Name:            persona.GetString("name"),
				PersonalityType: persona.GetString("personality_type"),
				PublicProfile:   persona.GetString("public_profile"),
				PrivateProfile:  persona.GetString("private_profile_md"),
				VoiceSample:     persona.GetString("voice_sample_md"),
				Boundaries:      boundaries,
				StartingState:   currentState,
				ResponsePolicy:  persona.GetString("response_policy_md"),
			},
			ScenarioName: scenario.GetString("name"),
			ScenarioDesc: scenario.GetString("description"),
			Objective:    session.GetString("objective"),
			StartingCtx:  scenario.GetString("starting_context_md"),
			Medium:       "text_message",
			State:        currentState,
			History:      history,
			UserMessage:  content,
		}

		resp, err := personaEngine.ProcessUserMessage(ctx)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, fmt.Sprintf("<div class='alert alert-error'>Failed to generate reply: %s</div>", err.Error()))
		}

		session.Set("current_state_json", stateToJSON(resp.NewState))
		app.Save(session)

		personaMsg := core.NewRecord(col)
		personaMsg.Set("session", sessionId)
		personaMsg.Set("speaker", "persona")
		personaMsg.Set("content", resp.Reply)
		personaMsg.Set("sequence", len(history))
		personaMsg.Set("sent_at", "")
		personaMsg.Set("message_kind", "persona_reply")
		app.Save(personaMsg)

		if resp.ScheduledDelay > 0 {
			ScheduleFollowUp(
				app,
				sessionId,
				persona.Id,
				"follow_up",
				resp.Reply,
				resp.ScheduledDelay,
			)
		}

		html := fmt.Sprintf(`<div class="chat chat-end">
			<div class="chat-header text-sm text-base-content/60 mb-1">You</div>
			<div class="chat-bubble chat-bubble-primary">%s</div>
		</div>
		<div class="chat chat-start">
			<div class="chat-header text-sm text-base-content/60 mb-1">%s</div>
			<div class="chat-bubble">%s</div>
		</div>`, content, persona.GetString("name"), resp.Reply)

		return e.HTML(http.StatusOK, html)
	}
}

func pollMessagesHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.String(http.StatusOK, "")
		}

		sessionId := e.Request.PathValue("id")
		session, err := app.FindRecordById("sessions", sessionId)
		if err != nil {
			return e.String(http.StatusOK, "")
		}

		if session.GetString("user") != user.Id {
			return e.String(http.StatusOK, "")
		}

		if session.GetString("status") != "active" {
			return e.String(http.StatusOK, "")
		}

		afterSeq := e.Request.URL.Query().Get("after")
		if afterSeq == "" {
			afterSeq = "0"
		}

		records, _ := app.FindRecordsByFilter(
			"messages",
			"session = {:sessionId} && sequence > {:afterSeq} && speaker = 'persona'",
			"sequence",
			10, 0,
			map[string]any{"sessionId": sessionId, "afterSeq": afterSeq},
		)

		if len(records) == 0 {
			return e.String(http.StatusOK, "")
		}

		persona, _ := app.FindRecordById("personas", session.GetString("persona"))

		var html string
		for _, r := range records {
			html += fmt.Sprintf(`<div class="chat chat-start">
				<div class="chat-header text-sm text-base-content/60 mb-1">%s</div>
				<div class="chat-bubble">%s</div>
			</div>`, persona.GetString("name"), r.GetString("content"))
		}

		return e.HTML(http.StatusOK, html)
	}
}

func endSessionHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, "<div class='alert alert-error'>Please log in</div>")
		}

		sessionId := e.Request.PathValue("id")
		session, err := app.FindRecordById("sessions", sessionId)
		if err != nil {
			return e.HTML(http.StatusNotFound, "<div class='alert alert-error'>Session not found</div>")
		}

		if session.GetString("user") != user.Id {
			return e.HTML(http.StatusForbidden, "<div class='alert alert-error'>Not your session</div>")
		}

		session.Set("status", "completed")
		app.Save(session)

		go func() {
			updateSessionMemory(app, sessionId)
			updatePersonaUserMemory(app, sessionId)
		}()

		e.Response.Header().Set("HX-Redirect", "/")
		return e.String(http.StatusOK, "")
	}
}
