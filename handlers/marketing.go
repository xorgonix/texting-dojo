package handlers

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

type LandingPageView struct {
	Title    string
	Content  string
	User     *core.Record
	Personas []PersonaView
}

type SalesPageView struct {
	Title   string
	Content string
	User    *core.Record
}

// landingPersonaSlugs are the personas showcased on the public landing page.
var landingPersonaSlugs = map[string]bool{
	"emma": true, "zoe": true, "tessa": true, "liam": true, "marcus": true,
}

func landingPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if isLoggedIn(e, app) {
			return e.Redirect(http.StatusSeeOther, "/dashboard")
		}

		var personas []PersonaView
		records, err := app.FindRecordsByFilter(
			"personas",
			"persona_set = 'dating' && status = 'active'",
			"name",
			20, 0,
			nil,
		)
		if err != nil {
			app.Logger().Error("Failed to load personas for landing page", "error", err)
		}
		for _, r := range records {
			slug := r.GetString("slug")
			if !landingPersonaSlugs[slug] {
				continue
			}
			personas = append(personas, PersonaView{
				Name:         r.GetString("name"),
				TextingHabit: personaTextingHabit("dating", slug),
				VoiceSample:  r.GetString("voice_sample_md"),
			})
		}

		return RenderPage(e, "landing.html", &LandingPageView{
			Title:    "Practice before you hit send",
			Content:  "landing",
			User:     GetAuthRecord(e, app),
			Personas: personas,
		})
	}
}

func datingSalesPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		return RenderPage(e, "sales_dating.html", &SalesPageView{
			Title:   "The Modern Dating Playbook",
			Content: "sales_dating",
			User:    GetAuthRecord(e, app),
		})
	}
}
