package handlers

import (
	"errors"

	"github.com/pocketbase/pocketbase/core"
)

var ErrForbiddenSession = errors.New("forbidden")

func loadOwnedSession(app core.App, sessionId, userId string) (*core.Record, error) {
	session, err := app.FindRecordById("sessions", sessionId)
	if err != nil {
		return nil, err
	}
	if session.GetString("user") != userId {
		return nil, ErrForbiddenSession
	}
	return session, nil
}

func loadPracticeRecords(app core.App, session *core.Record) (*core.Record, *core.Record, error) {
	persona, err := app.FindRecordById("personas", session.GetString("persona"))
	if err != nil {
		return nil, nil, err
	}

	scenario, err := app.FindRecordById("scenarios", session.GetString("scenario"))
	if err != nil {
		return nil, nil, err
	}

	return persona, scenario, nil
}

func sessionView(session *core.Record, persona *core.Record, scenario *core.Record) SessionView {
	return SessionView{
		Id:                session.Id,
		Status:            session.GetString("status"),
		Mode:              session.GetString("mode"),
		Objective:         session.GetString("objective"),
		PersonaName:       persona.GetString("name"),
		ScenarioName:      scenario.GetString("name"),
		Initiator:         scenario.GetString("initiator"),
		UserOpeningPrompt: scenario.GetString("user_opening_prompt_md"),
	}
}
