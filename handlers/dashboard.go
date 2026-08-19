package handlers

import (
	"github.com/pocketbase/pocketbase/core"
)

func loadDashboardData(app core.App, user *core.Record, showArchived bool) *DashboardPageView {
	filter := "user = {:userId} && status != 'archived'"
	if showArchived {
		filter = "user = {:userId} && status = 'archived'"
	}
	records, err := app.FindRecordsByFilter(
		"sessions",
		filter,
		"-started_at",
		10, 0,
		map[string]any{"userId": user.Id},
	)
	if err != nil {
		app.Logger().Error("dashboard: failed to load sessions for user", "userId", user.Id, "error", err)
	}
	archivedRecords, archivedErr := app.FindRecordsByFilter(
		"sessions",
		"user = {:userId} && status = 'archived'",
		"",
		500, 0,
		map[string]any{"userId": user.Id},
	)
	if archivedErr != nil {
		app.Logger().Error("dashboard: failed to count archived sessions for user", "userId", user.Id, "error", archivedErr)
	}
	var sessions []SessionSummaryView
	var completedSessions int
	var activeSessions int
	var feedbackSessions int
	var successCount int
	var partialCount int
	var needsWorkCount int
	var latestObjective string
	var latestOutcome string
	var latestCoachSummary string
	var latestReplay string
	for _, r := range records {
		status := r.GetString("status")
		switch status {
		case "completed":
			completedSessions++
		case "active":
			activeSessions++
		}

		var scenarioName string
		scenario, scenarioErr := app.FindRecordById("scenarios", r.GetString("scenario"))
		if scenarioErr != nil {
			app.Logger().Error("dashboard: failed to load scenario", "scenarioId", r.GetString("scenario"), "sessionId", r.Id, "error", scenarioErr)
		} else if scenario != nil {
			scenarioName = scenario.GetString("name")
		}

		var personaName string
		persona, personaErr := app.FindRecordById("personas", r.GetString("persona"))
		if personaErr != nil {
			app.Logger().Error("dashboard: failed to load persona", "personaId", r.GetString("persona"), "sessionId", r.Id, "error", personaErr)
		} else if persona != nil {
			personaName = persona.GetString("name")
		}

		if latestObjective == "" {
			latestObjective = r.GetString("objective")
		}

		messageRecords, messageErr := app.FindRecordsByFilter(
			"messages",
			"session = {:sessionId}",
			"-sequence",
			100, 0,
			map[string]any{"sessionId": r.Id},
		)
		if messageErr != nil {
			app.Logger().Error("dashboard: failed to load messages", "sessionId", r.Id, "error", messageErr)
		}
		messageCount := 0
		lastMessage := ""
		lastSpeaker := ""
		for _, message := range messageRecords {
			speaker := message.GetString("speaker")
			if speaker != "user" && speaker != "persona" {
				continue
			}
			messageCount++
			if lastMessage == "" {
				lastMessage = message.GetString("content")
				lastSpeaker = speaker
			}
		}

		debriefRecords, debriefErr := app.FindRecordsByFilter(
			"debriefs",
			"session = {:sessionId}",
			"-created",
			1, 0,
			map[string]any{"sessionId": r.Id},
		)
		if debriefErr != nil {
			app.Logger().Error("dashboard: failed to load debrief", "sessionId", r.Id, "error", debriefErr)
		} else if len(debriefRecords) > 0 {
			feedbackSessions++
			debrief := debriefRecords[0]
			outcome := debrief.GetString("overall_result")
			switch outcome {
			case "success":
				successCount++
			case "partial":
				partialCount++
			case "needs_work":
				needsWorkCount++
			}

			if latestOutcome == "" {
				latestOutcome = outcome
				latestCoachSummary = debrief.GetString("coach_summary_md")
				latestReplay = debrief.GetString("recommended_replay_md")
			}
		}

		var hasDebrief bool
		var debriefOutcome string
		if len(debriefRecords) > 0 {
			hasDebrief = true
			debriefOutcome = debriefRecords[0].GetString("overall_result")
		}
		sessions = append(sessions, SessionSummaryView{
			Id:             r.Id,
			Status:         status,
			Mode:           r.GetString("mode"),
			ScenarioName:   scenarioName,
			PersonaName:    personaName,
			MessageCount:   messageCount,
			LastMessage:    lastMessage,
			LastSpeaker:    lastSpeaker,
			HasDebrief:     hasDebrief,
			DebriefOutcome: debriefOutcome,
		})
	}

	scenarioRecords, err := app.FindRecordsByFilter(
		"scenarios",
		"status = 'active'",
		"difficulty",
		20, 0,
		nil,
	)
	if err != nil {
		app.Logger().Error("dashboard: failed to load active scenarios", "userId", user.Id, "error", err)
	}

	var scenarios []ScenarioView
	for _, r := range scenarioRecords {
		scenarios = append(scenarios, ScenarioView{
			Id:          r.Id,
			Name:        r.GetString("name"),
			Description: r.GetString("description"),
			Initiator:   r.GetString("initiator"),
			Difficulty:  r.GetFloat("difficulty"),
		})
	}

	trendLabel := "Keep practicing"
	switch {
	case successCount > needsWorkCount && successCount > 0:
		trendLabel = "Trending up"
	case partialCount > 0 && successCount == 0:
		trendLabel = "Building consistency"
	case needsWorkCount > successCount:
		trendLabel = "Focus on fundamentals"
	}

	completionRate := 0
	feedbackCoverage := 0
	if len(records) > 0 {
		completionRate = (completedSessions * 100) / len(records)
		feedbackCoverage = (feedbackSessions * 100) / len(records)
	}

	return &DashboardPageView{
		Title:              "Dashboard",
		Content:            "dashboard",
		User:               user,
		Sessions:           sessions,
		ShowArchived:       showArchived,
		ArchivedSessions:   len(archivedRecords),
		Scenarios:          scenarios,
		TotalSessions:      len(records),
		CompletedSessions:  completedSessions,
		ActiveSessions:     activeSessions,
		FeedbackSessions:   feedbackSessions,
		CompletionRate:     completionRate,
		FeedbackCoverage:   feedbackCoverage,
		SuccessCount:       successCount,
		PartialCount:       partialCount,
		NeedsWorkCount:     needsWorkCount,
		TrendLabel:         trendLabel,
		LatestObjective:    latestObjective,
		LatestOutcome:      latestOutcome,
		LatestCoachSummary: latestCoachSummary,
		LatestReplay:       latestReplay,
	}
}

func dashboardHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, err := RequireAuth(e, app)
		if err != nil {
			return err
		}

		return RenderPage(e, "dashboard.html", loadDashboardData(app, user, e.Request.URL.Query().Get("view") == "archived"))
	}
}
