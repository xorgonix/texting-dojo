package handlers

import (
	"net/http"

	"texting-dojo/internal/debuglog"

	"github.com/pocketbase/pocketbase/core"
)

func deleteDataPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		return RenderPage(e, "delete_data.html", &AuthPageView{
			Title:   "Delete Your Data",
			Content: "delete_data",
			User:    GetAuthRecord(e, app),
		})
	}
}

// deleteAccountHandler performs a transactional cascade purge of everything
// belonging to the logged-in user: enrollments, sessions (with their
// messages, scheduled messages, debriefs, memories and flow runs), cross-
// session memories, memory events, and finally the user record itself.
func deleteAccountHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, "<div class='alert alert-error'>Please log in first.</div>")
		}

		if err := app.RunInTransaction(func(txApp core.App) error {
			if err := deleteRecordsForOwner(txApp, "user_enrollments", "user", user.Id); err != nil {
				return err
			}
			if err := deleteRecordsForOwner(txApp, "persona_user_memories", "user", user.Id); err != nil {
				return err
			}
			if err := deleteRecordsForOwner(txApp, "memory_events", "user", user.Id); err != nil {
				return err
			}

			sessions, err := txApp.FindRecordsByFilter(
				"sessions",
				"user = {:userId}",
				"",
				0, 0,
				map[string]any{"userId": user.Id},
			)
			if err != nil {
				return err
			}
			for _, session := range sessions {
				if err := deleteSessionCascade(txApp, session.Id); err != nil {
					return err
				}
				if err := txApp.Delete(session); err != nil {
					return err
				}
			}

			freshUser, err := txApp.FindRecordById("users", user.Id)
			if err != nil {
				return err
			}
			debuglog.Printf("account: deleting user_id=%s", user.Id)
			return txApp.Delete(freshUser)
		}); err != nil {
			app.Logger().Error("Failed to delete account", "error", err, "userId", user.Id)
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Could not delete your account. Nothing was removed — please try again.</div>")
		}

		clearAuthCookie(e)
		return redirectOrHXRedirect(e, "/")
	}
}

// deleteSessionCascade removes all child records of a session. The session
// record itself must be deleted by the caller.
func deleteSessionCascade(app core.App, sessionID string) error {
	if err := deleteRecordsForSession(app, "messages", sessionID); err != nil {
		return err
	}
	if err := deleteRecordsForSession(app, "scheduled_messages", sessionID); err != nil {
		return err
	}
	if err := deleteRecordsForSession(app, "debriefs", sessionID); err != nil {
		return err
	}
	if err := deleteRecordsForSession(app, "session_memories", sessionID); err != nil {
		return err
	}
	if err := deleteRecordsForSession(app, "memory_events", sessionID); err != nil {
		return err
	}

	runs, err := app.FindRecordsByFilter("flow_runs", "session = {:sessionId}", "", 500, 0, map[string]any{"sessionId": sessionID})
	if err != nil {
		return err
	}
	for _, run := range runs {
		steps, err := app.FindRecordsByFilter("flow_steps", "flow_run = {:flowRunId}", "", 500, 0, map[string]any{"flowRunId": run.Id})
		if err != nil {
			return err
		}
		for _, step := range steps {
			if err := app.Delete(step); err != nil {
				return err
			}
		}
		if err := app.Delete(run); err != nil {
			return err
		}
	}
	return nil
}

func deleteRecordsForOwner(app core.App, collection, ownerField, userId string) error {
	records, err := app.FindRecordsByFilter(collection, ownerField+" = {:ownerId}", "", 500, 0, map[string]any{"ownerId": userId})
	if err != nil {
		return err
	}
	for _, record := range records {
		if err := app.Delete(record); err != nil {
			return err
		}
	}
	return nil
}
