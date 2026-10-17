package handlers

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"texting-dojo/internal/debuglog"
	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

func RegisterRoutes(app core.App, services *AppServices) {
	if services != nil && services.Scheduler != nil {
		services.Scheduler.Start()
	}
	var engine *llm.PersonaEngine
	if services != nil {
		engine = services.Engine
	}

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Router.BindFunc(func(e *core.RequestEvent) error {
			// Gate the PocketBase superuser dashboard to loopback clients: the
			// server binds 0.0.0.0, so remote LAN machines get a plain 404
			// instead of the powerful /_/ admin UI.
			if strings.HasPrefix(e.Request.URL.Path, "/_/") && !isLoopbackRequest(e) {
				return e.HTML(http.StatusNotFound, "Not found.")
			}
			started := time.Now()
			isPollRequest := e.Request.Method == http.MethodGet && strings.HasSuffix(e.Request.URL.Path, "/poll")
			if !isPollRequest {
				debuglog.Printf("http: started method=%s path=%s referer=%q htmx=%t", e.Request.Method, e.Request.URL.Path, e.Request.Referer(), isHTMX(e))
			}
			defer func() {
				if r := recover(); r != nil {
					e.App.Logger().Error("Recovered from panic", "error", fmt.Sprint(r), "path", e.Request.URL.Path)
					debuglog.Printf("http: panic method=%s path=%s error=%v", e.Request.Method, e.Request.URL.Path, r)
					_ = e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Something went wrong. Please try again.</div>")
				}
			}()
			err := e.Next()
			if err != nil {
				debuglog.Printf("http: failed method=%s path=%s duration=%s error=%v", e.Request.Method, e.Request.URL.Path, time.Since(started).Round(time.Millisecond), err)
			} else if !isPollRequest {
				debuglog.Printf("http: completed method=%s path=%s duration=%s", e.Request.Method, e.Request.URL.Path, time.Since(started).Round(time.Millisecond))
			}
			return err
		})

		// Public routes
		e.Router.GET("/course/dating", datingSalesPageHandler(e.App))
		e.Router.POST("/demo/turn", demoTurnHandler(e.App, engine, demoTracks[TrackClassic]))

		// Course tracks — each registers landing, demo host, demo turn,
		// guide, curriculum, and stories from the shared def maps.
		for _, trackID := range []string{
			"modern-dating", "second-chapter", "business-communication",
			"de-escalation", "boundaries", "cold-dm", "conversational-nuance",
		} {
			id := trackID
			e.Router.GET("/course/"+id, landingHandler(e.App, id))
			e.Router.GET("/demo/"+id, demoHostHandler(e.App, id))
			e.Router.POST("/demo/"+id+"/turn", demoTurnHandler(e.App, engine, demoTracks[id]))
		}
		e.Router.GET("/guide/etiquette", guideHandler(e.App, "etiquette"))
		e.Router.GET("/guide/vibe-check", guideHandler(e.App, "vibe-check"))
		e.Router.GET("/guide/business-etiquette", guideHandler(e.App, "business-etiquette"))
		e.Router.GET("/guide/de-escalation", guideHandler(e.App, "de-escalation-guide"))
		e.Router.GET("/guide/boundaries", guideHandler(e.App, "boundaries-guide"))
		e.Router.GET("/guide/cold-dm", guideHandler(e.App, "cold-dm-guide"))
		e.Router.GET("/guide/conversational-nuance", guideHandler(e.App, "conversational-nuance-guide"))
		e.Router.GET("/course/modern-dating/curriculum", curriculumHandler(e.App, "modern-dating"))
		e.Router.GET("/course/second-chapter/curriculum", curriculumHandler(e.App, "second-chapter"))
		e.Router.GET("/course/business-communication/curriculum", curriculumHandler(e.App, "business-communication"))
		e.Router.GET("/course/de-escalation/curriculum", curriculumHandler(e.App, "de-escalation"))
		e.Router.GET("/course/boundaries/curriculum", curriculumHandler(e.App, "boundaries"))
		e.Router.GET("/course/cold-dm/curriculum", curriculumHandler(e.App, "cold-dm"))
		e.Router.GET("/course/conversational-nuance/curriculum", curriculumHandler(e.App, "conversational-nuance"))
		e.Router.GET("/stories", storiesHandler(e.App, "second-chapter"))
		e.Router.GET("/stories/modern-dating", storiesHandler(e.App, "modern-dating"))
		e.Router.GET("/stories/business-communication", storiesHandler(e.App, "business-communication"))
		e.Router.GET("/stories/de-escalation", storiesHandler(e.App, "de-escalation"))
		e.Router.GET("/stories/boundaries", storiesHandler(e.App, "boundaries"))
		e.Router.GET("/stories/cold-dm", storiesHandler(e.App, "cold-dm"))
		e.Router.GET("/stories/conversational-nuance", storiesHandler(e.App, "conversational-nuance"))

		// Launch hygiene: crawler rules + favicon (kills constant 404 log spam)
		e.Router.GET("/robots.txt", func(e *core.RequestEvent) error {
			e.Response.Header().Set("Content-Type", "text/plain; charset=utf-8")
			return e.String(http.StatusOK, "User-agent: *\nAllow: /\nDisallow: /api/\nDisallow: /_/\n")
		})
		e.Router.GET("/favicon.ico", faviconSVGHandler)

		// Root + friendly branded 404 via a single catch-all (registered last;
		// ServeMux gives explicit patterns precedence over the wildcard).
		e.Router.GET("/{path...}", rootOrNotFoundHandler(e.App))

		e.Router.GET("/login", loginPageHandler)
		e.Router.POST("/login", loginHandler(e.App))
		e.Router.GET("/register", registerPageHandler)
		e.Router.POST("/register", registerHandler(e.App))
		e.Router.GET("/logout", logoutHandler)
		e.Router.GET("/help", helpPageHandler(e.App))
		e.Router.GET("/privacy", privacyPageHandler(e.App))
		e.Router.GET("/terms", termsPageHandler(e.App))
		e.Router.GET("/delete-data", deleteDataPageHandler(e.App))
		e.Router.POST("/account/delete", deleteAccountHandler(e.App))
		e.Router.GET("/forgot-password", staticTrackPage(e.App, "forgot_password.html", "Reset Your Password", "forgot_password"))
		e.Router.GET("/login-success", loginSuccessPageHandler(e.App))
		e.Router.GET("/register-success", registerSuccessPageHandler(e.App))

		// Protected routes
		e.Router.GET("/welcome", welcomePageHandler(e.App))
		e.Router.GET("/dashboard", dashboardHandler(e.App))
		e.Router.GET("/people", peoplePageHandler(e.App))
		e.Router.GET("/debriefs", reviewsPageHandler(e.App))
		e.Router.GET("/reviews", reviewsPageHandler(e.App))
		e.Router.GET("/session/new", newSessionPageHandler(e.App))
		e.Router.POST("/session/new", createSessionHandler(e.App, engine))
		e.Router.GET("/session/{id}", chatPageHandler(e.App))
		e.Router.POST("/session/{id}/message", sendMessageHandler(e.App, engine))
		e.Router.POST("/session/{id}/hint", getCoachHintHandler(e.App, engine))
		e.Router.POST("/session/{id}/coach", askCoachHandler(e.App, engine))
		e.Router.POST("/session/{id}/end", endSessionHandler(e.App, engine))
		e.Router.GET("/session/{id}/poll", pollMessagesHandler(e.App))
		e.Router.GET("/session/{id}/debrief", debriefPageHandler(e.App))
		e.Router.POST("/session/{id}/generate-debrief", generateDebriefFromChatHandler(e.App, engine))
		e.Router.POST("/session/{id}/debrief", generateDebriefHandler(e.App, engine))
		e.Router.POST("/session/{id}/replay", replaySessionHandler(e.App, engine))
		e.Router.POST("/session/{id}/archive", archiveSessionHandler(e.App, true))
		e.Router.POST("/session/{id}/restore", archiveSessionHandler(e.App, false))
		e.Router.POST("/session/{id}/delete", deleteSessionHandler(e.App))
		e.Router.POST("/session/{id}/share", shareSessionHandler(e.App))

		// Public read-only shared dialogs (sent to friends)
		e.Router.GET("/s/{token}", sharedDialogPageHandler(e.App))

		// Account settings (change email / password)
		e.Router.GET("/account", accountPageHandler(e.App))
		e.Router.POST("/account/email", changeEmailHandler(e.App))
		e.Router.POST("/account/password", changePasswordHandler(e.App))

		// Course LMS
		e.Router.GET("/course", courseOverviewHandler(e.App))
		e.Router.POST("/api/webhooks/payment", paymentWebhookHandler(e.App, services.Config))
		e.Router.GET("/course/{course_slug}", courseOpenHandler(e.App, services.Config))
		e.Router.GET("/course/{course_slug}/{lesson_slug}", lessonPageHandler(e.App, services.Config))

		return e.Next()
	})
}

// isLoopbackRequest reports whether the request came from the machine itself.
func isLoopbackRequest(e *core.RequestEvent) bool {
	host, _, err := net.SplitHostPort(e.Request.RemoteAddr)
	if err != nil {
		host = e.Request.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// parsePersonaState and stateToJSON live here because the handlers package's
// tests exercise them; production code uses nodes.ParsePersonaState/nodes state
// helpers.

func parsePersonaState(stateJSON string) llm.PersonaState {
	var state llm.PersonaState
	if stateJSON == "" {
		return state
	}
	json.Unmarshal([]byte(stateJSON), &state)
	return state
}

func stateToJSON(state llm.PersonaState) string {
	b, _ := json.Marshal(state)
	return string(b)
}
