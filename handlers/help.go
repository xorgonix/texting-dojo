package handlers

import "github.com/pocketbase/pocketbase/core"

func helpPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		return RenderPage(e, "help.html", &HelpPageView{
			Title:   "Help",
			Content: "help",
			User:    GetAuthRecord(e, app),
		})
	}
}
