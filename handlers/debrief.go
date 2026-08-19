package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"

	"texting-dojo/flows"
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

func generateDebrief(app core.App, engine *llm.PersonaEngine, sessionId string) (*DebriefResult, error) {
	debrief, err := flows.Debrief(app, engine, sessionId)
	if err != nil {
		return nil, err
	}
	return &DebriefResult{
		OverallResult:      debrief.OverallResult,
		CoachSummary:       debrief.CoachSummary,
		PersonaPerspective: debrief.PersonaPerspective,
		Strengths:          debrief.Strengths,
		Weaknesses:         debrief.Weaknesses,
		RecommendedReplay:  debrief.RecommendedReplay,
	}, nil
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

		records, err := app.FindRecordsByFilter(
			"debriefs",
			"session = {:sessionId}",
			"-created",
			1, 0,
			map[string]any{"sessionId": sessionId},
		)
		if err != nil {
			app.Logger().Error("Failed to load debrief records", "error", err, "sessionId", sessionId)
		}

		var debrief *DebriefView
		if len(records) > 0 {
			debriefRecord := records[0]
			var strengths []string
			var weaknesses []string
			if jsonErr := json.Unmarshal([]byte(debriefRecord.GetString("strengths_json")), &strengths); jsonErr != nil {
				app.Logger().Error("Failed to parse strengths_json", "error", jsonErr)
			}
			if jsonErr := json.Unmarshal([]byte(debriefRecord.GetString("weaknesses_json")), &weaknesses); jsonErr != nil {
				app.Logger().Error("Failed to parse weaknesses_json", "error", jsonErr)
			}

			debrief = &DebriefView{
				OverallResult:      debriefRecord.GetString("overall_result"),
				CoachSummary:       debriefRecord.GetString("coach_summary_md"),
				PersonaPerspective: debriefRecord.GetString("persona_perspective_md"),
				Strengths:          strengths,
				Weaknesses:         weaknesses,
				RecommendedReplay:  debriefRecord.GetString("recommended_replay_md"),
			}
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

		debrief, err := generateDebrief(app, engine, sessionId)
		if err != nil {
			app.Logger().Error("Failed to generate debrief", "error", err, "sessionId", sessionId, "userId", user.Id)
			e.Response.Header().Set("HX-Retarget", "#debrief-error")
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Failed to generate the debrief. Please try again.</div>")
		}

		return e.HTML(http.StatusOK, renderDebriefResult(debrief))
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
	fmt.Fprintf(&b, `<div class="card bg-base-200 shadow-sm"><div class="card-body"><h2 class="card-title">What to Practice Next</h2><p class="text-sm">%s</p></div></div></div>`, html.EscapeString(debrief.RecommendedReplay))
	return b.String()
}
