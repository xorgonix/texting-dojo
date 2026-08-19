package handlers

import (
	"sort"

	"github.com/pocketbase/pocketbase/core"
)

func peoplePageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, err := RequireAuth(e, app)
		if err != nil {
			return err
		}
		sessions, err := app.FindRecordsByFilter("sessions", "user = {:userId}", "-started_at", 500, 0, map[string]any{"userId": user.Id})
		if err != nil {
			app.Logger().Error("people: failed to load sessions", "error", err, "userId", user.Id)
		}

		byPersona := map[string]*PersonPracticeView{}
		for _, session := range sessions {
			personaID := session.GetString("persona")
			if personaID == "" {
				continue
			}
			person, exists := byPersona[personaID]
			if !exists {
				persona, personaErr := app.FindRecordById("personas", personaID)
				if personaErr != nil {
					app.Logger().Error("people: failed to load persona", "error", personaErr, "personaId", personaID)
					continue
				}
				scenarioName := "Practice session"
				if scenario, scenarioErr := app.FindRecordById("scenarios", session.GetString("scenario")); scenarioErr == nil {
					scenarioName = scenario.GetString("name")
				}
				person = &PersonPracticeView{
					PersonaId:     personaID,
					PersonaName:   persona.GetString("name"),
					PersonaSet:    persona.GetString("persona_set"),
					LastScenario:  scenarioName,
					LastStatus:    session.GetString("status"),
					LastStartedAt: session.GetString("started_at"),
					LastSessionId: session.Id,
				}
				byPersona[personaID] = person
			}
			person.SessionCount++
		}

		people := make([]PersonPracticeView, 0, len(byPersona))
		for _, person := range byPersona {
			people = append(people, *person)
		}
		sort.Slice(people, func(i, j int) bool { return people[i].SessionCount > people[j].SessionCount })
		return RenderPage(e, "people.html", &PeoplePageView{Title: "People", Content: "people", User: user, People: people})
	}
}

func reviewsPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, err := RequireAuth(e, app)
		if err != nil {
			return err
		}
		sessions, err := app.FindRecordsByFilter("sessions", "user = {:userId}", "-started_at", 500, 0, map[string]any{"userId": user.Id})
		if err != nil {
			app.Logger().Error("reviews: failed to load sessions", "error", err, "userId", user.Id)
		}

		reviews := make([]ReviewListItem, 0)
		for _, session := range sessions {
			debriefs, debriefErr := app.FindRecordsByFilter("debriefs", "session = {:sessionId}", "-created", 1, 0, map[string]any{"sessionId": session.Id})
			if debriefErr != nil || len(debriefs) == 0 {
				continue
			}
			personaName := "Unknown person"
			if persona, personaErr := app.FindRecordById("personas", session.GetString("persona")); personaErr == nil {
				personaName = persona.GetString("name")
			}
			scenarioName := "Practice session"
			if scenario, scenarioErr := app.FindRecordById("scenarios", session.GetString("scenario")); scenarioErr == nil {
				scenarioName = scenario.GetString("name")
			}
			reviews = append(reviews, ReviewListItem{SessionId: session.Id, ScenarioName: scenarioName, PersonaName: personaName, Outcome: debriefs[0].GetString("overall_result"), CreatedAt: debriefs[0].GetString("created")})
		}
		return RenderPage(e, "reviews.html", &ReviewsPageView{Title: "Debriefs", Content: "reviews", User: user, Reviews: reviews})
	}
}
