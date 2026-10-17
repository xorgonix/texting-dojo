package handlers

import (
	"net/http"
	"strings"
	"time"

	"texting-dojo/internal/debuglog"
	"texting-dojo/internal/security"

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

// accountSettingLimiter throttles credential-change attempts per user so a
// stolen session cannot brute-force the current-password check.
var accountSettingLimiter = security.NewRateLimiter(8, 15*time.Minute)

type AccountPageView struct {
	Title    string
	Content  string
	User     *core.Record
	BadField string // highlights the form needing after a redirect, if any
}

func accountPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if _, err := RequireAuth(e, app); err != nil {
			return err
		}
		return RenderPage(e, "account.html", &AccountPageView{
			Title:    "Account Settings",
			Content:  "account",
			User:     GetAuthRecord(e, app),
			BadField: e.Request.URL.Query().Get("form"),
		})
	}
}

// changeEmailHandler updates the account email after verifying the current
// password. Saving an auth record with a new password/email rotates the token
// key, so all existing sessions are invalidated and a fresh login cookie is
// issued to keep the current one alive.
func changeEmailHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, acctAlert("error", "Please log in first."))
		}
		if !accountSettingLimiter.Allow("account:" + user.Id) {
			return e.HTML(http.StatusTooManyRequests, acctAlert("warning", "Too many attempts. Please wait a few minutes."))
		}

		newEmail := strings.TrimSpace(e.Request.FormValue("email"))
		currentPassword := e.Request.FormValue("password")

		if !user.ValidatePassword(currentPassword) {
			return e.HTML(http.StatusBadRequest, acctAlert("error", "Current password is incorrect. Nothing was changed."))
		}
		if !strings.Contains(newEmail, "@") || len(newEmail) > 254 {
			return e.HTML(http.StatusBadRequest, acctAlert("error", "Enter a valid email address."))
		}

		fresh, err := app.FindRecordById("users", user.Id)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, acctAlert("error", "Could not verify your account. Try again."))
		}
		if strings.EqualFold(fresh.Email(), newEmail) {
			return e.HTML(http.StatusBadRequest, acctAlert("warning", "That is already your email."))
		}
		fresh.SetEmail(newEmail)
		if err := app.Save(fresh); err != nil {
			app.Logger().Error("Email change failed", "error", err, "userId", user.Id)
			if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "already exists") {
				return e.HTML(http.StatusBadRequest, acctAlert("error", "That email is already in use by another account."))
			}
			return e.HTML(http.StatusBadRequest, acctAlert("error", "Could not update your email. Try again."))
		}

		issueFreshAuthCookie(app, e, fresh)
		debuglog.Printf("account: email changed user_id=%s", user.Id)
		return e.HTML(http.StatusOK, `<div id="account-feedback" hx-swap-oob="innerHTML">`+acctAlert("success", "Email updated. All other sessions were signed out.")+`</div>`+refreshNavEmail(fresh.Email()))
	}
}

// changePasswordHandler follows the same pattern as changeEmailHandler but for
// passwords, with a confirmation field and a minimum length of 8.
func changePasswordHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user := GetAuthRecord(e, app)
		if user == nil {
			return e.HTML(http.StatusUnauthorized, acctAlert("error", "Please log in first."))
		}
		if !accountSettingLimiter.Allow("account:" + user.Id) {
			return e.HTML(http.StatusTooManyRequests, acctAlert("warning", "Too many attempts. Please wait a few minutes."))
		}

		currentPassword := e.Request.FormValue("password")
		newPassword := e.Request.FormValue("new_password")
		newPasswordConfirm := e.Request.FormValue("new_password_confirm")

		if !user.ValidatePassword(currentPassword) {
			return e.HTML(http.StatusBadRequest, acctAlert("error", "Current password is incorrect. Nothing was changed."))
		}
		if len(newPassword) < 8 {
			return e.HTML(http.StatusBadRequest, acctAlert("error", "New password must be at least 8 characters."))
		}
		if newPassword != newPasswordConfirm {
			return e.HTML(http.StatusBadRequest, acctAlert("error", "New passwords do not match."))
		}

		fresh, err := app.FindRecordById("users", user.Id)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, acctAlert("error", "Could not verify your account. Try again."))
		}
		fresh.SetPassword(newPassword)
		if err := app.Save(fresh); err != nil {
			app.Logger().Error("Password change failed", "error", err, "userId", user.Id)
			return e.HTML(http.StatusBadRequest, acctAlert("error", "Could not update your password. Try again."))
		}

		issueFreshAuthCookie(app, e, fresh)
		debuglog.Printf("account: password changed user_id=%s", user.Id)
		return e.HTML(http.StatusOK, acctAlert("success", "Password updated. All other sessions were signed out."))
	}
}

// issueFreshAuthCookie swaps in a new login token after a password or email
// change rotated the record's token key.
func issueFreshAuthCookie(app core.App, e *core.RequestEvent, user *core.Record) {
	token, err := user.NewAuthToken()
	if err != nil {
		app.Logger().Error("Token generation failed after credential change", "error", err)
		return
	}
	setAuthCookie(e, token)
}

// acctAlert renders a compact daisyUI alert fragment for HTMX form feedback.
func acctAlert(kind, message string) string {
	return `<div class="alert alert-` + kind + ` alert-sm text-sm"><span>` + message + `</span></div>`
}

func refreshNavEmail(newEmail string) string {
	return `<span id="nav-email" hx-swap-oob="innerHTML">` + newEmail + `</span>`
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
