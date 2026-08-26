package handlers

import (
	"net/http"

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

// faviconSVGHandler serves the brand favicon as SVG. Browsers accept SVG at
// this path when an <link rel="icon"> fallback is also present in layout.
func faviconSVGHandler(e *core.RequestEvent) error {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="8" fill="#4f6df5"/><path d="M8 11a3 3 0 0 1 3-3h10a3 3 0 0 1 3 3v7a3 3 0 0 1-3 3h-6l-4.2 3.4c-.66.53-1.8.13-1.8-.75z" fill="white"/></svg>`
	e.Response.Header().Set("Content-Type", "image/svg+xml")
	return e.String(http.StatusOK, svg)
}

// rootOrNotFoundHandler serves the marketing landing page for "/" and the
// branded 404 page for any other unmatched GET path.
func rootOrNotFoundHandler(app core.App) func(e *core.RequestEvent) error {
	landing := landingPageHandler(app)
	notFound := notFoundPageHandler(app)
	return func(e *core.RequestEvent) error {
		if e.Request.URL.Path == "/" || e.Request.URL.Path == "" {
			return landing(e)
		}
		return notFound(e)
	}
}

// notFoundPageHandler renders the branded error page for unmatched GETs with a
// proper 404 status code.
func notFoundPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		pageHTML, err := renderTemplate("error.html", &ErrorPageView{
			Title:     "Page Not Found",
			Content:   "error",
			User:      GetAuthRecord(e, app),
			Message:   "The page you're looking for doesn't exist or was moved.",
			BackLink:  "/",
			BackLabel: "Back to Home",
		})
		if err != nil {
			app.Logger().Error("Failed to render 404 page", "error", err)
			return e.HTML(http.StatusNotFound, "<div class='alert alert-error'>Page not found.</div>")
		}
		return e.HTML(http.StatusNotFound, pageHTML)
	}
}
