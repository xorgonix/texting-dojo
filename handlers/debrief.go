package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"

	"texting-dojo/flows"
	"texting-dojo/internal/debuglog"
	"texting-dojo/llm"
	"texting-dojo/nodes"

	"github.com/pocketbase/pocketbase/core"
)

type DebriefResult struct {
	RecordID           string
	OverallResult      string        `json:"overall_result"`
	CoachSummary       string        `json:"coach_summary"`
	PersonaPerspective string        `json:"persona_perspective"`
	Strengths          []string      `json:"strengths"`
	Weaknesses         []string      `json:"weaknesses"`
	RecommendedReplay  string        `json:"recommended_replay"`
	Conversation       []MessageView `json:"conversation"`
}

func generateDebrief(app core.App, engine *llm.PersonaEngine, sessionId string) (*DebriefResult, error) {
	debrief, err := flows.Debrief(app, engine, sessionId)
	if err != nil {
		return nil, err
	}
	result := &DebriefResult{
		RecordID:           debrief.RecordID,
		OverallResult:      debrief.OverallResult,
		CoachSummary:       debrief.CoachSummary,
		PersonaPerspective: debrief.PersonaPerspective,
		Strengths:          debrief.Strengths,
		Weaknesses:         debrief.Weaknesses,
		RecommendedReplay:  debrief.RecommendedReplay,
		Conversation:       conversationMessages(debrief.Conversation),
	}
	hydratePerceptions(app, sessionId, result.Conversation)
	return result, nil
}

func conversationMessages(history []llm.ConversationMessage) []MessageView {
	messages := make([]MessageView, 0, len(history))
	for _, message := range history {
		messages = append(messages, MessageView{Speaker: message.Role, Content: message.Content})
	}
	return messages
}

// hydratePerceptions attaches each persona message's stored private perception
// (persona_private_perception_md) so the debrief transcript can show what the
// persona was secretly thinking at that point in the conversation.
func hydratePerceptions(app core.App, sessionId string, messages []MessageView) {
	records, err := app.FindRecordsByFilter(
		"messages",
		"session = {:sessionId}",
		"sequence",
		200, 0,
		map[string]any{"sessionId": sessionId},
	)
	if err != nil {
		app.Logger().Error("Failed to load messages for debrief perceptions", "error", err, "sessionId", sessionId)
		return
	}

	perceptions := make(map[string]string, len(records))
	for _, r := range records {
		perception := strings.TrimSpace(r.GetString("persona_private_perception_md"))
		if perception == "" {
			continue
		}
		key := r.GetString("speaker") + "|" + r.GetString("content")
		perceptions[key] = perception
	}

	for i := range messages {
		if messages[i].Speaker != "persona" {
			continue
		}
		if perception, ok := perceptions["persona|"+messages[i].Content]; ok {
			messages[i].PrivatePerception = perception
		}
	}
}

func debriefPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			e.Response.Header().Set("HX-Redirect", "/login")
			return e.String(http.StatusUnauthorized, "")
		}

		sessionId := e.Request.PathValue("id")
		session, err := loadOwnedSession(app, sessionId, user.Id)
		if err != nil {
			if isHTMX(e) {
				e.Response.Header().Set("HX-Redirect", "/dashboard")
				return e.String(http.StatusForbidden, "")
			}
			return renderErrorPage(e, app, "Session Not Found", "This session doesn't exist or was removed.", "/dashboard", "Back to Dashboard")
		}

		persona, scenario, err := loadPracticeRecords(app, session)
		if err != nil {
			app.Logger().Error("Failed to load practice records for debrief page", "sessionId", sessionId, "error", err)
			if isHTMX(e) {
				e.Response.Header().Set("HX-Redirect", "/dashboard")
				return e.String(http.StatusNotFound, "")
			}
			return renderErrorPage(e, app, "Session Not Found", "This session doesn't exist or was removed.", "/dashboard", "Back to Dashboard")
		}

		reportID := e.Request.URL.Query().Get("report")
		filter := "session = {:sessionId}"
		params := map[string]any{"sessionId": sessionId}
		if reportID != "" {
			filter = "id = {:reportId} && session = {:sessionId}"
			params["reportId"] = reportID
		}
		debuglog.Printf("debrief: loading saved report session_id=%s report_id=%s", sessionId, reportID)
		records, err := app.FindRecordsByFilter(
			"debriefs",
			filter,
			"id",
			1, 0,
			params,
		)
		if err != nil {
			app.Logger().Error("Failed to load debrief records", "error", err, "sessionId", sessionId)
		}

		if len(records) == 0 {
			return e.Redirect(http.StatusSeeOther, "/session/"+sessionId)
		}

		var debrief *DebriefView
		if len(records) > 0 {
			debriefRecord := records[0]
			var strengths []string
			var weaknesses []string
			var snapshot []llm.ConversationMessage
			if jsonErr := json.Unmarshal([]byte(debriefRecord.GetString("strengths_json")), &strengths); jsonErr != nil {
				app.Logger().Error("Failed to parse strengths_json", "error", jsonErr)
			}
			if jsonErr := json.Unmarshal([]byte(debriefRecord.GetString("weaknesses_json")), &weaknesses); jsonErr != nil {
				app.Logger().Error("Failed to parse weaknesses_json", "error", jsonErr)
			}
			snapshotAvailable := debriefRecord.GetString("conversation_snapshot_json") != ""
			if snapshotAvailable {
				if jsonErr := json.Unmarshal([]byte(debriefRecord.GetString("conversation_snapshot_json")), &snapshot); jsonErr != nil {
					app.Logger().Error("Failed to parse conversation_snapshot_json", "error", jsonErr, "sessionId", sessionId)
					snapshotAvailable = false
				}
			}
			currentHistory, historyErr := nodes.BuildConversationHistory(app, sessionId)
			if historyErr != nil {
				app.Logger().Error("Failed to load current conversation for debrief", "error", historyErr, "sessionId", sessionId)
			}
			if !snapshotAvailable {
				snapshot = currentHistory
			}
			messageCount := int(debriefRecord.GetInt("conversation_message_count"))
			if messageCount == 0 {
				messageCount = len(snapshot)
			}

			debrief = &DebriefView{
				OverallResult:      debriefRecord.GetString("overall_result"),
				CoachSummary:       debriefRecord.GetString("coach_summary_md"),
				PersonaPerspective: debriefRecord.GetString("persona_perspective_md"),
				Strengths:          strengths,
				Weaknesses:         weaknesses,
				RecommendedReplay:  debriefRecord.GetString("recommended_replay_md"),
				Conversation:       conversationMessages(snapshot),
				MessageCount:       messageCount,
				SnapshotAvailable:  snapshotAvailable,
				NeedsUpdate:        !snapshotAvailable || len(currentHistory) > messageCount,
			}
			hydratePerceptions(app, sessionId, debrief.Conversation)
		}

		return RenderPage(e, "debrief.html", &DebriefPageView{
			Title:   "Session Debrief",
			Content: "debrief",
			User:    user,
			Session: sessionView(session, persona, scenario),
			Debrief: debrief,
		})
	}
}

func generateDebriefHandler(app core.App, engine *llm.PersonaEngine) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, "<div class='alert alert-error'>Please log in</div>")
		}

		sessionId := e.Request.PathValue("id")
		_, err := loadOwnedSession(app, sessionId, user.Id)
		if err != nil {
			if errors.Is(err, ErrForbiddenSession) {
				return e.HTML(http.StatusForbidden, "<div class='alert alert-error'>Not your session</div>")
			}
			return e.HTML(http.StatusNotFound, "<div class='alert alert-error'>Session not found</div>")
		}

		debuglog.Printf("debrief: request accepted session_id=%s user_id=%s", sessionId, user.Id)
		debrief, err := generateDebrief(app, engine, sessionId)
		if err != nil {
			debuglog.Printf("debrief: request failed session_id=%s user_id=%s error=%v", sessionId, user.Id, err)
			app.Logger().Error("Failed to generate debrief", "error", err, "sessionId", sessionId, "userId", user.Id)
			e.Response.Header().Set("HX-Retarget", "#debrief-error")
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Failed to generate the debrief. Please try again.</div>")
		}

		debuglog.Printf("debrief: rendering completed report session_id=%s", sessionId)
		return e.HTML(http.StatusOK, renderDebriefResult(debrief))
	}
}

func generateDebriefFromChatHandler(app core.App, engine *llm.PersonaEngine) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			e.Response.Header().Set("HX-Retarget", "#chat-error")
			return e.HTML(http.StatusUnauthorized, "<div class='alert alert-error'>Please log in</div>")
		}

		sessionId := e.Request.PathValue("id")
		if _, err := loadOwnedSession(app, sessionId, user.Id); err != nil {
			e.Response.Header().Set("HX-Retarget", "#chat-error")
			if errors.Is(err, ErrForbiddenSession) {
				return e.HTML(http.StatusForbidden, "<div class='alert alert-error'>Not your session</div>")
			}
			return e.HTML(http.StatusNotFound, "<div class='alert alert-error'>Session not found</div>")
		}

		debuglog.Printf("debrief: chat request accepted session_id=%s user_id=%s", sessionId, user.Id)
		debrief, err := generateDebrief(app, engine, sessionId)
		if err != nil {
			debuglog.Printf("debrief: chat request failed session_id=%s user_id=%s error=%v", sessionId, user.Id, err)
			app.Logger().Error("Failed to generate chat debrief", "error", err, "sessionId", sessionId, "userId", user.Id)
			e.Response.Header().Set("HX-Retarget", "#chat-error")
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Failed to generate the debrief. Please try again.</div>")
		}

		debuglog.Printf("debrief: chat request completed; redirecting to saved report session_id=%s", sessionId)
		e.Response.Header().Set("HX-Redirect", "/session/"+sessionId+"/debrief?report="+debrief.RecordID)
		return e.String(http.StatusOK, "")
	}
}
func renderDebriefResult(debrief *DebriefResult) string {
	if debrief == nil {
		return `<div id="debrief-result" class="alert alert-error">The debrief was empty. Please try again.</div>`
	}

	badgeClass, label := "badge-error", "Needs Work"
	switch debrief.OverallResult {
	case "success":
		badgeClass, label = "badge-success", "Success"
	case "partial":
		badgeClass, label = "badge-warning", "Partial Success"
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<div id="debrief-result" class="space-y-6"><div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title">Overall Result</h2><div class="badge %s badge-lg">%s</div></div></div>`, badgeClass, label)
	fmt.Fprintf(&b, `<div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title">Coach Summary</h2><div class="prose prose-sm max-w-none">%s</div></div></div>`, html.EscapeString(debrief.CoachSummary))
	fmt.Fprintf(&b, `<div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title">Persona's Perspective</h2><p class="text-sm text-base-content/80 italic">%s</p></div></div>`, html.EscapeString(debrief.PersonaPerspective))
	b.WriteString(`<div class="grid grid-cols-1 md:grid-cols-2 gap-4"><div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title text-success">Strengths</h2><ul class="list-disc list-inside space-y-1">`)
	for _, value := range debrief.Strengths {
		fmt.Fprintf(&b, `<li class="text-sm">%s</li>`, html.EscapeString(value))
	}
	b.WriteString(`</ul></div></div><div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title text-warning">Areas for Improvement</h2><ul class="list-disc list-inside space-y-1">`)
	for _, value := range debrief.Weaknesses {
		fmt.Fprintf(&b, `<li class="text-sm">%s</li>`, html.EscapeString(value))
	}
	b.WriteString(`</ul></div></div></div>`)
	fmt.Fprintf(&b, `<div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title">What to Practice Next</h2><p class="text-sm">%s</p></div></div>`, html.EscapeString(debrief.RecommendedReplay))
	b.WriteString(renderConversationSnapshot(debrief.Conversation))
	b.WriteString(`</div>`)
	return b.String()
}

func renderConversationSnapshot(messages []MessageView) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title">Conversation Reviewed</h2><p class="text-sm text-base-content/60">This report is based on %d saved user/persona messages.</p>`, len(messages))
	fmt.Fprintf(&b, `<details class="collapse collapse-arrow bg-base-100 mt-2"><summary class="collapse-title text-sm font-medium min-h-0 py-3">Full Transcript Audit</summary><div class="collapse-content"><div class="space-y-2">`)
	for _, message := range messages {
		label := "Persona"
		if message.Speaker == "user" {
			label = "You"
		}
		fmt.Fprintf(&b, `<div class="rounded bg-base-200 p-3 text-sm"><span class="font-semibold">%s:</span> %s`, label, html.EscapeString(message.Content))
		if message.Speaker == "persona" && message.PrivatePerception != "" {
			fmt.Fprintf(&b, `<p class="mt-1 text-xs italic text-base-content/55">💭 Secretly thinking: "%s"</p>`, html.EscapeString(message.PrivatePerception))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div></div></details></div></div>`)
	return b.String()
}
