package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

func renderAuthPage(e *core.RequestEvent, title, content, errMsg string) error {
	return RenderPage(e, content+".html", &AuthPageView{
		Title:        title,
		Content:      content,
		ErrorMessage: errMsg,
	})
}

func loginPageHandler(e *core.RequestEvent) error {
	return renderAuthPage(e, "Login", "login", "")
}

func loginHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		email := e.Request.FormValue("email")
		password := e.Request.FormValue("password")

		records, err := app.FindRecordsByFilter("users", "email = {:email}", "", 1, 0, map[string]any{"email": email})
		if err != nil || len(records) == 0 {
			return renderAuthPage(e, "Login", "login", "Invalid email or password")
		}

		record := records[0]
		if !record.ValidatePassword(password) {
			return renderAuthPage(e, "Login", "login", "Invalid email or password")
		}

		token, err := record.NewAuthToken()
		if err != nil {
			app.Logger().Error("Token generation failed", "error", err)
			return renderAuthPage(e, "Login", "login", "Login failed. Please try again.")
		}

		setAuthCookie(e, token)

		return e.Redirect(http.StatusSeeOther, "/login-success")
	}
}

func loginSuccessPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, err := RequireAuth(e, app)
		if err != nil {
			return err
		}

		return RenderPage(e, "logged_in.html", &SuccessPageView{
			Title:   "Logged In",
			Content: "logged_in",
			User:    user,
		})
	}
}

func registerPageHandler(e *core.RequestEvent) error {
	return renderAuthPage(e, "Register", "register", "")
}

func registerHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		name := e.Request.FormValue("name")
		email := e.Request.FormValue("email")
		password := e.Request.FormValue("password")
		passwordConfirm := e.Request.FormValue("passwordConfirm")

		if password != passwordConfirm {
			return renderAuthPage(e, "Register", "register", "Passwords do not match")
		}

		if len(password) < 8 {
			return renderAuthPage(e, "Register", "register", "Password must be at least 8 characters")
		}

		if name == "" || email == "" {
			return renderAuthPage(e, "Register", "register", "Name and email are required")
		}

		col, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			app.Logger().Error("Users collection not found", "error", err)
			return renderAuthPage(e, "Register", "register", "System error. Please try again later.")
		}

		record := core.NewRecord(col)
		record.Set("name", name)
		record.SetEmail(email)
		record.SetPassword(password)
		record.SetVerified(true)
		if ageRaw := strings.TrimSpace(e.Request.FormValue("age")); ageRaw != "" {
			var age int
			if _, err := fmt.Sscanf(ageRaw, "%d", &age); err == nil && age >= 13 && age <= 99 {
				record.Set("age", age)
			}
		}

		if err := app.Save(record); err != nil {
			app.Logger().Error("Registration save failed", "error", err, "email", email)
			errStr := strings.ToLower(err.Error())
			if strings.Contains(errStr, "unique") || strings.Contains(errStr, "already exists") {
				return renderAuthPage(e, "Register", "register", "An account with that email already exists. Try logging in instead.")
			}
			return renderAuthPage(e, "Register", "register", "Failed to create account. Please try again.")
		}

		token, err := record.NewAuthToken()
		if err != nil {
			app.Logger().Error("Token generation failed", "error", err)
			return renderAuthPage(e, "Register", "register", "Account created but login failed. Please try logging in.")
		}

		setAuthCookie(e, token)

		return e.Redirect(http.StatusSeeOther, "/register-success")
	}
}

func registerSuccessPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, err := RequireAuth(e, app)
		if err != nil {
			return err
		}

		return RenderPage(e, "registered.html", &SuccessPageView{
			Title:   "Account Created",
			Content: "registered",
			User:    user,
		})
	}
}

func logoutHandler(e *core.RequestEvent) error {
	clearAuthCookie(e)

	return e.Redirect(http.StatusSeeOther, "/login")
}

func welcomePageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, err := RequireAuth(e, app)
		if err != nil {
			return err
		}

		return RenderPage(e, "welcome.html", &WelcomePageView{
			Title:   "Welcome",
			Content: "welcome",
			User:    user,
		})
	}
}
