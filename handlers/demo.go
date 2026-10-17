package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/security"

	"texting-dojo/llm"
	"texting-dojo/nodes"
)

const (
	demoCookieName  = "demo_session"
	demoMaxTurns    = 3
	demoFallbackKey = "demo-session-signing-key"

	// Classic demo track (landing page widget).
	TrackClassic = "classic"
)

// DemoTrack describes one public, ungated demo configuration: which scenario
// and persona power it, which cookie isolates its progress, which partials
// render its turns and conversion gate, and the gate's conversion copy.
type DemoTrack struct {
	Cookie       string
	ScenarioSlug string
	PersonaSlug  string
	TurnPartial  string
	GatePartial  string
	GateHeadline string
	GateSub      string
	CTAURL       string
	CTALabel     string
}

var demoTracks = map[string]DemoTrack{
	TrackClassic: {
		Cookie: "demo_session", ScenarioSlug: "weak-opener", PersonaSlug: "tessa",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate.html",
	},
	"modern-dating": {
		Cookie: "demo_session_md", ScenarioSlug: "dry-response", PersonaSlug: "zoe",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate_track.html",
		GateHeadline: "Zoe's Momentum reached 8/10! She's hooked.",
		GateSub:      "Want to see her private thoughts and unlock all 18 practice personas?",
		CTAURL:       "/course/modern-dating", CTALabel: "Enroll in The Modern Dating Playbook ($97)",
	},
	"second-chapter": {
		Cookie: "demo_session_2c", ScenarioSlug: "app-to-text", PersonaSlug: "evelyn",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate_track.html",
		GateHeadline: "Evelyn's Comfort reached 8/10! She's ready for coffee.",
		GateSub:      "Want to see her full internal thought process and unlock all 18 practice personas?",
		CTAURL:       "/course/second-chapter", CTALabel: "Unlock Full Course & Simulator ($97)",
	},
	"business-communication": {
		Cookie: "demo_session_biz", ScenarioSlug: "price-objection", PersonaSlug: "skeptic",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate_track.html",
		GateHeadline: "Priya's Respect score reached 8/10! She's ready to approve the scope.",
		GateSub:      "Want to see her full internal notes and unlock all 18 practice personas?",
		CTAURL:       "/course/business-communication", CTALabel: "Enroll in The Executive Playbook ($147)",
	},
	"de-escalation": {
		Cookie: "demo_session_de", ScenarioSlug: "emotional-bait", PersonaSlug: "richard",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate_track.html",
		GateHeadline: "De-escalation successful!",
		GateSub:      "You defused the conflict without giving up ground. Want to see the persona's private reaction and unlock all 18 practice scenarios?",
		CTAURL:       "/course/de-escalation", CTALabel: "Unlock Full Course & Simulator ($97)",
	},
	"boundaries": {
		Cookie: "demo_session_bnd", ScenarioSlug: "decline-favor", PersonaSlug: "riley",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate_track.html",
		GateHeadline: "Boundary successfully set!",
		GateSub:      "You said no in 1 sentence without feeling guilty. Want to see Riley's private perception and unlock all 18 practice scenarios?",
		CTAURL:       "/course/boundaries", CTALabel: "Unlock Full Course & Simulator ($97)",
	},
	"cold-dm": {
		Cookie: "demo_session_cd", ScenarioSlug: "cold-outreach", PersonaSlug: "marcus",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate_track.html",
		GateHeadline: "Outreach successful! Marcus opened his DMs to you.",
		GateSub:      "Want to see his private thoughts and unlock all 18 practice scenarios?",
		CTAURL:       "/course/cold-dm", CTALabel: "Unlock Full Course & Simulator ($97)",
	},
	"conversational-nuance": {
		Cookie: "demo_session_cn", ScenarioSlug: "playful-teasing", PersonaSlug: "zoe",
		TurnPartial: "partials/demo_turn.html", GatePartial: "partials/demo_gate_track.html",
		GateHeadline: "Rapport unlocked! You matched her energy naturally.",
		GateSub:      "Want to see her subtext analysis and unlock all 18 practice scenarios?",
		CTAURL:       "/course/conversational-nuance", CTALabel: "Unlock Full Course & Simulator ($97)",
	},
}

// titleCase capitalizes the first letter of each word (replacement for the
// deprecated strings.Title) — used for persona slug fallbacks like "tessa".
func titleCase(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i == 0 || s[i-1] == ' ' {
			b.WriteByte(byte(unicode.ToUpper(rune(s[i]))))
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// demoSigningKey derives the demo cookie signing key from the users auth
// collection token secret so cookies are invalidated if it is rotated.
func demoSigningKey(app core.App) string {
	if col, err := app.FindCollectionByNameOrId("users"); err == nil && col.AuthToken.Secret != "" {
		return col.AuthToken.Secret
	}
	return demoFallbackKey
}

// DemoState is the transient demo progress carried in the signed
// demo_session cookie so anonymous visitors never touch the database.
type DemoState struct {
	TurnCount int                       `json:"turn_count"`
	History   []llm.ConversationMessage `json:"history,omitempty"`
}

func encodeDemoState(app core.App, state *DemoState) (string, error) {
	return security.NewJWT(map[string]any{"state": state}, demoSigningKey(app), 24*time.Hour)
}

func decodeDemoState(app core.App, token string) (*DemoState, error) {
	claims, err := security.ParseJWT(token, demoSigningKey(app))
	if err != nil {
		return nil, err
	}
	raw, ok := claims["state"].(map[string]any)
	if !ok {
		return &DemoState{}, nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var state DemoState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

// isDemoGateTurn reports whether the visitor has used up the free turns and
// should see the enrollment conversion gate instead of another persona reply.
func isDemoGateTurn(turnCount int) bool {
	return turnCount >= demoMaxTurns
}

type DemoTurnView struct {
	PersonaName  string
	UserContent  string
	PersonaReply string
}

type DemoGateView struct {
	PersonaName string
	Headline    string
	Sub         string
	CTAURL      string
	CTALabel    string
}

func demoTurnHandler(app core.App, engine *llm.PersonaEngine, track DemoTrack) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		content := strings.TrimSpace(e.Request.FormValue("message"))
		if content == "" {
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-warning text-xs'>Type a message to try the demo.</div>")
		}
		if engine == nil || engine.Client == nil {
			return e.HTML(http.StatusServiceUnavailable, "<div class='alert alert-warning text-xs'>The simulator is warming up. Try again shortly!</div>")
		}

		var state *DemoState
		if cookie, err := e.Request.Cookie(track.Cookie); err == nil && cookie.Value != "" {
			state, _ = decodeDemoState(app, cookie.Value)
		}
		if state == nil {
			state = &DemoState{}
		}
		gating := isDemoGateTurn(state.TurnCount)

		personaName := titleCase(strings.ReplaceAll(track.PersonaSlug, "-", " "))
		if !gating {
			scenario, err := app.FindFirstRecordByFilter("scenarios", "slug = {:slug} && status = 'active'", map[string]any{"slug": track.ScenarioSlug})
			if err != nil {
				app.Logger().Error("Demo scenario missing", "error", err, "slug", track.ScenarioSlug)
				return e.HTML(http.StatusServiceUnavailable, "<div class='alert alert-warning text-xs'>The demo is not available right now.</div>")
			}
			persona, err := app.FindFirstRecordByFilter("personas", "slug = {:slug} && status = 'active'", map[string]any{"slug": track.PersonaSlug})
			if err != nil {
				app.Logger().Error("Demo persona missing", "error", err, "slug", track.PersonaSlug)
				return e.HTML(http.StatusServiceUnavailable, "<div class='alert alert-warning text-xs'>The demo is not available right now.</div>")
			}
			personaName = persona.GetString("name")

			startingState := llm.PersonaState{Engagement: 5, Trust: 5, Comfort: 5, Curiosity: 6, Respect: 6, Resistance: 3, Irritation: 1, Warmth: 5, Playfulness: 5, Pressure: 1, PerceivedNeediness: 1, Momentum: 5}
			ctx := llm.TurnContext{
				Persona:      nodes.BuildPersonaConfig(persona, startingState),
				ScenarioName: scenario.GetString("name"),
				ScenarioDesc: scenario.GetString("description"),
				StartingCtx:  scenario.GetString("starting_context_md"),
				Medium:       "text_message",
				State:        startingState,
				History:      state.History,
				UserMessage:  content,
			}
			response, err := engine.ProcessTurn(ctx)
			if err != nil {
				app.Logger().Error("Demo turn failed", "error", err)
				return e.HTML(http.StatusBadGateway, "<div class='alert alert-warning text-xs'>The coach couldn't answer right now. Try again in a moment!</div>")
			}

			state.History = append(state.History,
				llm.ConversationMessage{Role: "user", Content: content},
				llm.ConversationMessage{Role: "persona", Content: response.Reply},
			)
			state.TurnCount++

			token, err := encodeDemoState(app, state)
			if err != nil {
				app.Logger().Error("Failed to encode demo state", "error", err)
				return e.HTML(http.StatusInternalServerError, "<div class='alert alert-warning text-xs'>The demo hit a snag. Please try again.</div>")
			}
			e.SetCookie(&http.Cookie{
				Name:     track.Cookie,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   24 * 60 * 60,
			})

			return RenderFragment(e, track.TurnPartial, &DemoTurnView{
				PersonaName:  personaName,
				UserContent:  content,
				PersonaReply: response.Reply,
			})
		}

		token, err := encodeDemoState(app, state)
		if err != nil {
			app.Logger().Error("Failed to encode demo gate state", "error", err)
		} else {
			e.SetCookie(&http.Cookie{
				Name:     track.Cookie,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   24 * 60 * 60,
			})
		}
		return RenderFragment(e, track.GatePartial, &DemoGateView{
			PersonaName: personaName,
			Headline:    track.GateHeadline,
			Sub:         track.GateSub,
			CTAURL:      track.CTAURL,
			CTALabel:    track.CTALabel,
		})
	}
}

// DemoHostView powers the public demo host pages (objective box + widget).
type DemoHostView struct {
	Title       string
	Content     string
	User        *core.Record
	TrackID     string
	PersonaName string
	Scenario    string
	Goal        string
	TurnURL     string
	CourseURL   string
	MeterLabel  string
	AccentClass string
	MeterFrom   string
	MeterTo     string
}

// demoHostHandler serves a hosted demo page for one of the named tracks.
func demoHostHandler(app core.App, trackID string) func(e *core.RequestEvent) error {
	hosts := map[string]DemoHostView{
		"second-chapter": {
			PersonaName: "Evelyn", Scenario: "Moving Off the App",
			Goal:       "You matched with Evelyn (60s, vibrant & active). You've exchanged three friendly messages on the app. Your goal: move the conversation to direct text and suggest a casual coffee.",
			TurnURL:    "/demo/second-chapter/turn",
			CourseURL:  "/course/second-chapter",
			MeterLabel: "Warmth & Comfort", AccentClass: "text-amber-400", MeterFrom: "from-amber-400", MeterTo: "to-emerald-400",
		},
		"modern-dating": {
			PersonaName: "Zoe", Scenario: "Recovering from a Dry Reply",
			Goal:       "You matched with Zoe (playful challenger, dry humor). You asked about her weekend and she sent back one word: \"fine\". Your goal: revive the thread without getting defensive or double-texting needy.",
			TurnURL:    "/demo/modern-dating/turn",
			CourseURL:  "/course/modern-dating",
			MeterLabel: "Momentum & Irritation", AccentClass: "text-indigo-400", MeterFrom: "from-amber-400", MeterTo: "to-indigo-500",
		},
		"business-communication": {
			PersonaName: "Priya", Scenario: "Overcoming Price Resistance",
			Goal:       "You're negotiating a proposal with Priya (Skeptic Reviewer, evidence-driven). She just texted: \"Your quote came in 30% higher than the other vendor. Why shouldn't we go with them?\" Your goal: reframe your value without discounting your rate.",
			TurnURL:    "/demo/business-communication/turn",
			CourseURL:  "/course/business-communication",
			MeterLabel: "Respect & Resistance", AccentClass: "text-sky-400", MeterFrom: "from-red-400", MeterTo: "to-emerald-400",
		},
		"de-escalation": {
			PersonaName: "Richard", Scenario: "Defusing Emotional Bait",
			Goal:       "A high-conflict co-parent texts: \"You're completely ignoring my input on the kids' schedule again. I guess my time doesn't matter to you at all.\" Your goal: provide the required logistics without taking the bait, defending yourself, or attacking back.",
			TurnURL:    "/demo/de-escalation/turn",
			CourseURL:  "/course/de-escalation",
			MeterLabel: "Peace & De-Escalation", AccentClass: "text-teal-400", MeterFrom: "from-red-400", MeterTo: "to-teal-400",
		},
		"boundaries": {
			PersonaName: "Riley", Scenario: "Declining a Last-Minute Favor",
			Goal:       "An overreaching friend texts: \"Hey! Are you free this Saturday to help me paint my apartment? It shouldn't take more than 5 hours!\" Your goal: refuse cleanly without making up an excuse or over-apologizing.",
			TurnURL:    "/demo/boundaries/turn",
			CourseURL:  "/course/boundaries",
			MeterLabel: "Boundary Integrity & Respect", AccentClass: "text-emerald-400", MeterFrom: "from-amber-400", MeterTo: "to-emerald-500",
		},
		"cold-dm": {
			PersonaName: "Marcus", Scenario: "Reaching Out to a High-Value Creator",
			Goal:       "You want to reach out to Marcus (busy tech exec & creator, low patience for fluff). Your goal: send a cold DM that earns a reply without asking for a 30-minute call or sounding transactional.",
			TurnURL:    "/demo/cold-dm/turn",
			CourseURL:  "/course/cold-dm",
			MeterLabel: "Signal & Respect", AccentClass: "text-indigo-400", MeterFrom: "from-amber-400", MeterTo: "to-indigo-500",
		},
		"conversational-nuance": {
			PersonaName: "Zoe", Scenario: "Decoding Playful Teasing",
			Goal:       "A native-speaking peer texts: \"Wait, you've NEVER had a bagel before?! You're unhinged 😂\". Your goal: respond casually using light humor or banter — without getting defensive or explaining yourself formally.",
			TurnURL:    "/demo/conversational-nuance/turn",
			CourseURL:  "/course/conversational-nuance",
			MeterLabel: "Tone Naturalness & Rapport", AccentClass: "text-indigo-400", MeterFrom: "from-amber-400", MeterTo: "to-indigo-500",
		},
	}[trackID]

	return func(e *core.RequestEvent) error {
		view := hosts
		view.Title = "60-Second Practice Drill"
		view.Content = "demo_host"
		view.TrackID = trackID
		view.User = GetAuthRecord(e, app)
		return RenderPage(e, "partials/demo_host.html", &view)
	}
}
