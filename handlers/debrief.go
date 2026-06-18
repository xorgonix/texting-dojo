package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

type DebriefResult struct {
	OverallResult      string   `json:"overall_result"`
	CoachSummary       string   `json:"coach_summary"`
	PersonaPerspective string   `json:"persona_perspective"`
	Strengths          []string `json:"strengths"`
	Weaknesses         []string `json:"weaknesses"`
	RecommendedReplay  string   `json:"recommended_replay"`
}

func generateDebrief(app core.App, sessionId string) (*DebriefResult, error) {
	session, err := app.FindRecordById("sessions", sessionId)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	_, err = app.FindRecordById("personas", session.GetString("persona"))
	if err != nil {
		return nil, fmt.Errorf("persona not found: %w", err)
	}

	scenario, err := app.FindRecordById("scenarios", session.GetString("scenario"))
	if err != nil {
		return nil, fmt.Errorf("scenario not found: %w", err)
	}

	history, err := buildConversationHistory(app, sessionId)
	if err != nil {
		return nil, fmt.Errorf("failed to load history: %w", err)
	}

	finalState := parsePersonaState(session.GetString("current_state_json"))

	prompt := llm.BuildDebriefPrompt(
		scenario.GetString("name"),
		session.GetString("objective"),
		history,
		finalState,
	)

	messages := []llm.ChatMessage{
		{Role: "system", Content: "You are a dating coach analyzing a texting practice session. Be constructive, specific, and encouraging."},
		{Role: "user", Content: prompt},
	}

	result, err := personaEngine.Client.ChatCompletionJSON(messages, 0.3)
	if err != nil {
		return nil, fmt.Errorf("LLM call failed: %w", err)
	}

	debrief := &DebriefResult{
		OverallResult:      getString(result, "overall_result", "partial"),
		CoachSummary:       getString(result, "coach_summary", ""),
		PersonaPerspective: getString(result, "persona_perspective", ""),
		Strengths:          getStringArray(result, "strengths"),
		Weaknesses:         getStringArray(result, "weaknesses"),
		RecommendedReplay:  getString(result, "recommended_replay", ""),
	}

	col, _ := app.FindCollectionByNameOrId("debriefs")
	record := core.NewRecord(col)
	record.Set("session", sessionId)
	record.Set("overall_result", debrief.OverallResult)
	record.Set("coach_summary_md", debrief.CoachSummary)
	record.Set("persona_perspective_md", debrief.PersonaPerspective)

	strengthsJSON, _ := json.Marshal(debrief.Strengths)
	record.Set("strengths_json", string(strengthsJSON))

	weaknessesJSON, _ := json.Marshal(debrief.Weaknesses)
	record.Set("weaknesses_json", string(weaknessesJSON))

	record.Set("recommended_replay_md", debrief.RecommendedReplay)

	if err := app.Save(record); err != nil {
		return nil, fmt.Errorf("failed to save debrief: %w", err)
	}

	return debrief, nil
}

func getString(m map[string]any, key, defaultVal string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultVal
}

func getStringArray(m map[string]any, key string) []string {
	if arr, ok := m[key].([]any); ok {
		result := make([]string, 0, len(arr))
		for _, v := range arr {
			if s, ok := v.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}

func debriefPageHandler(app core.App) func(e *core.RequestEvent) error {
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
			"debriefs",
			"session = {:sessionId}",
			"-created",
			1, 0,
			map[string]any{"sessionId": sessionId},
		)

		type debriefView struct {
			OverallResult      string
			CoachSummary       string
			PersonaPerspective string
			Strengths          []string
			Weaknesses         []string
			RecommendedReplay  string
		}

		var debrief *debriefView
		if len(records) > 0 {
			debriefRecord := records[0]
			var strengths []string
			var weaknesses []string
			json.Unmarshal([]byte(debriefRecord.GetString("strengths_json")), &strengths)
			json.Unmarshal([]byte(debriefRecord.GetString("weaknesses_json")), &weaknesses)

			debrief = &debriefView{
				OverallResult:      debriefRecord.GetString("overall_result"),
				CoachSummary:       debriefRecord.GetString("coach_summary_md"),
				PersonaPerspective: debriefRecord.GetString("persona_perspective_md"),
				Strengths:          strengths,
				Weaknesses:         weaknesses,
				RecommendedReplay:  debriefRecord.GetString("recommended_replay_md"),
			}
		}

		sessionData := map[string]any{
			"Id":           session.Id,
			"Status":       session.GetString("status"),
			"Mode":         session.GetString("mode"),
			"PersonaName":  persona.GetString("name"),
			"ScenarioName": scenario.GetString("name"),
		}

		data := map[string]any{
			"title":   "Session Debrief",
			"content": "debrief",
			"user":    user,
			"session": sessionData,
			"debrief": debrief,
		}
		html, err := renderTemplate("layout.html", data)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
		}
		return e.HTML(http.StatusOK, html)
	}
}

func generateDebriefHandler(app core.App) func(e *core.RequestEvent) error {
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

		_, err = generateDebrief(app, sessionId)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, fmt.Sprintf("<div class='alert alert-error'>Failed to generate debrief: %s</div>", err.Error()))
		}

		e.Response.Header().Set("HX-Redirect", "/session/"+sessionId+"/debrief")
		return e.String(http.StatusOK, "")
	}
}
