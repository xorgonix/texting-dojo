package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/security"

	"texting-dojo/llm"
	"texting-dojo/nodes"
)

const (
	demoCookieName   = "demo_session"
	demoMaxTurns     = 3
	demoScenarioSlug = "weak-opener"
	demoPersonaSlug  = "tessa"
	demoFallbackKey  = "demo-session-signing-key"
)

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
	PersonaName string
	UserContent string
	PersonaReply string
}

type DemoGateView struct {
	PersonaName string
}

func demoTurnHandler(app core.App, engine *llm.PersonaEngine) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		content := strings.TrimSpace(e.Request.FormValue("message"))
		if content == "" {
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-warning text-xs'>Type a message to try the demo.</div>")
		}
		if engine == nil || engine.Client == nil {
			return e.HTML(http.StatusServiceUnavailable, "<div class='alert alert-warning text-xs'>The simulator is warming up. Try again shortly!</div>")
		}

		var state *DemoState
		if cookie, err := e.Request.Cookie(demoCookieName); err == nil && cookie.Value != "" {
			state, _ = decodeDemoState(app, cookie.Value)
		}
		if state == nil {
			state = &DemoState{}
		}
		gating := isDemoGateTurn(state.TurnCount)

		personaName := "Tessa"
		if !gating {
			scenario, err := app.FindFirstRecordByFilter("scenarios", "slug = {:slug} && status = 'active'", map[string]any{"slug": demoScenarioSlug})
			if err != nil {
				app.Logger().Error("Demo scenario missing", "error", err, "slug", demoScenarioSlug)
				return e.HTML(http.StatusServiceUnavailable, "<div class='alert alert-warning text-xs'>The demo is not available right now.</div>")
			}
			persona, err := app.FindFirstRecordByFilter("personas", "slug = {:slug} && status = 'active'", map[string]any{"slug": demoPersonaSlug})
			if err != nil {
				app.Logger().Error("Demo persona missing", "error", err, "slug", demoPersonaSlug)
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
			response, err := engine.ProcessUserMessage(ctx)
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
				Name:     demoCookieName,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   24 * 60 * 60,
			})

			return RenderFragment(e, "partials/demo_turn.html", &DemoTurnView{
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
				Name:     demoCookieName,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   24 * 60 * 60,
			})
		}
		return RenderFragment(e, "partials/demo_gate.html", &DemoGateView{PersonaName: personaName})
	}
}
