package handlers

import (
	"github.com/pocketbase/pocketbase/core"
)

type LegalPageView struct {
	Title   string
	Content string
	User    *core.Record
}

func privacyPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		return RenderPage(e, "privacy.html", &LegalPageView{
			Title:   "Privacy Policy",
			Content: "privacy",
			User:    GetAuthRecord(e, app),
		})
	}
}

func termsPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		return RenderPage(e, "terms.html", &LegalPageView{
			Title:   "Terms of Service",
			Content: "terms",
			User:    GetAuthRecord(e, app),
		})
	}
}
