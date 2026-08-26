package handlers

import (
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/security"
)

type ShareDialogView struct {
	Title        string
	Content      string
	User         *core.Record
	PersonaName  string
	ScenarioName string
	Messages     []MessageView
}

// shareLinkFragment is swapped into the debrief page after generating a link.
func shareLinkFragment(token string) string {
	return `<div class="flex flex-col sm:flex-row gap-2 items-stretch sm:items-center" x-data="{ copied: false }">` +
		`<input readonly value="/s/` + token + `" x-ref="shareurl" aria-label="Share link"` +
		` class="input input-bordered input-sm flex-1 font-mono text-xs" />` +
		`<button type="button" class="btn btn-sm btn-primary shrink-0" x-on:click="` +
		`navigator.clipboard.writeText(window.location.origin + '/s/` + token + `').then(() => { copied = true; setTimeout(() => copied = false, 2000) })">` +
		`<span x-text="copied ? 'Copied!' : 'Copy link'"></span></button></div>`
}

// shareSessionHandler issues (once) and returns the public share link for a
// session the caller owns.
func shareSessionHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, "<div class='alert alert-error'>Please log in</div>")
		}
		session, err := loadOwnedSession(app, e.Request.PathValue("id"), user.Id)
		if err != nil {
			return e.HTML(http.StatusNotFound, "<div class='alert alert-error'>Session not found</div>")
		}

		token := session.GetString("share_token")
		if token == "" {
			token = security.RandomString(14)
			session.Set("share_token", token)
			if err := app.Save(session); err != nil {
				app.Logger().Error("Failed to save share token", "error", err, "sessionId", session.Id)
				return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Could not create the share link. Please try again.</div>")
			}
		}

		return e.HTML(http.StatusOK, shareLinkFragment(token))
	}
}

// sharedDialogPageHandler serves the public, read-only dialog page. Only
// user/persona message text is shown — no coach notes, no private persona
// thoughts, no scores.
func sharedDialogPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		token := strings.TrimSpace(e.Request.PathValue("token"))
		if token == "" {
			return notFoundPageHandler(app)(e)
		}
		sessions, err := app.FindRecordsByFilter(
			"sessions",
			"share_token = {:token}",
			"",
			1, 0,
			map[string]any{"token": token},
		)
		if err != nil || len(sessions) == 0 {
			return notFoundPageHandler(app)(e)
		}
		session := sessions[0]

		personaName, scenarioName := "Practice dialog", ""
		if persona, err := app.FindRecordById("personas", session.GetString("persona")); err == nil {
			personaName = persona.GetString("name")
		}
		if scenario, err := app.FindRecordById("scenarios", session.GetString("scenario")); err == nil {
			scenarioName = scenario.GetString("name")
		}

		records, err := app.FindRecordsByFilter(
			"messages",
			"session = {:sessionId} && (speaker = 'user' || speaker = 'persona')",
			"sequence",
			200, 0,
			map[string]any{"sessionId": session.Id},
		)
		if err != nil {
			app.Logger().Error("Failed to load shared messages", "error", err, "sessionId", session.Id)
		}
		messages := make([]MessageView, 0, len(records))
		for _, r := range records {
			messages = append(messages, MessageView{
				Speaker: r.GetString("speaker"),
				Content: r.GetString("content"),
			})
		}

		view := &ShareDialogView{
			Title:        "A practice dialog from Rehearse",
			Content:      "shared_dialog",
			PersonaName:  personaName,
			ScenarioName: scenarioName,
			Messages:     messages,
		}
		return RenderPage(e, "share.html", view)
	}
}
