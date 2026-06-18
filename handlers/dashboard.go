package handlers

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

func dashboardHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)

		var sessions []map[string]any
		if user != nil {
			records, _ := app.FindRecordsByFilter(
				"sessions",
				"user = {:userId}",
				"-started_at",
				10, 0,
				map[string]any{"userId": user.Id},
			)
			for _, r := range records {
				sessions = append(sessions, map[string]any{
					"Id":     r.Id,
					"Status": r.GetString("status"),
					"Mode":   r.GetString("mode"),
				})
			}
		}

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

		data := map[string]any{
			"title":     "Dashboard",
			"content":   "dashboard",
			"user":      user,
			"sessions":  sessions,
			"scenarios": scenarios,
		}
		html, err := renderTemplate("layout.html", data)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
		}
		return e.HTML(http.StatusOK, html)
	}
}
