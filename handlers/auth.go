package handlers

import (
	"net/http"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

func loginPageHandler(e *core.RequestEvent) error {
	data := map[string]any{
		"title":   "Login",
		"content": "login",
		"user":    GetAuthRecord(e, nil),
	}
	html, err := renderTemplate("layout.html", data)
	if err != nil {
		return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
	}
	return e.HTML(http.StatusOK, html)
}

func loginHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		email := e.Request.FormValue("email")
		password := e.Request.FormValue("password")

		records, err := app.FindRecordsByFilter("users", "email = {:email}", "", 1, 0, map[string]any{"email": email})
		if err != nil || len(records) == 0 {
			return loginPageWithError(e, "Invalid email or password")
		}

		record := records[0]
		if !record.ValidatePassword(password) {
			return loginPageWithError(e, "Invalid email or password")
		}

		token, err := record.NewAuthToken()
		if err != nil {
			return loginPageWithError(e, "Token error")
		}

		cookie := &http.Cookie{
			Name:     "auth_cookie",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Expires:  time.Now().Add(7 * 24 * time.Hour),
		}
		e.SetCookie(cookie)

		e.Response.Header().Set("HX-Redirect", "/logged-in")
		return e.String(http.StatusOK, "")
	}
}

func loginPageWithError(e *core.RequestEvent, errMsg string) error {
	return e.HTML(http.StatusBadRequest, `<div class="alert alert-error mb-4">`+errMsg+`</div>`)
}

func registerPageHandler(e *core.RequestEvent) error {
	data := map[string]any{
		"title":   "Register",
		"content": "register",
		"user":    GetAuthRecord(e, nil),
	}
	html, err := renderTemplate("layout.html", data)
	if err != nil {
		return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
	}
	return e.HTML(http.StatusOK, html)
}

func registerHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		name := e.Request.FormValue("name")
		email := e.Request.FormValue("email")
		password := e.Request.FormValue("password")
		passwordConfirm := e.Request.FormValue("passwordConfirm")

		if password != passwordConfirm {
			return registerPageWithError(e, "Passwords do not match")
		}

		col, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return registerPageWithError(e, "System error")
		}

		record := core.NewRecord(col)
		record.Set("name", name)
		record.Set("email", email)
		record.Set("password", password)
		record.Set("passwordConfirm", passwordConfirm)
		record.Set("verified", true)

		if err := app.Save(record); err != nil {
			return registerPageWithError(e, err.Error())
		}

		token, err := record.NewAuthToken()
		if err != nil {
			return registerPageWithError(e, "Token error")
		}

		cookie := &http.Cookie{
			Name:     "auth_cookie",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Expires:  time.Now().Add(7 * 24 * time.Hour),
		}
		e.SetCookie(cookie)

		e.Response.Header().Set("HX-Redirect", "/registered")
		return e.String(http.StatusOK, "")
	}
}

func registerPageWithError(e *core.RequestEvent, errMsg string) error {
	return e.HTML(http.StatusBadRequest, `<div class="alert alert-error mb-4">`+errMsg+`</div>`)
}

func registeredPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		data := map[string]any{
			"title":        "Account Created",
			"content":      "registered",
			"user":         GetAuthRecord(e, app),
			"redirect_url": "/",
		}
		html, err := renderTemplate("layout.html", data)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
		}
		return e.HTML(http.StatusOK, html)
	}
}

func loggedInPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		data := map[string]any{
			"title":        "Welcome Back",
			"content":      "logged_in",
			"user":         GetAuthRecord(e, app),
			"redirect_url": "/",
		}
		html, err := renderTemplate("layout.html", data)
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
		}
		return e.HTML(http.StatusOK, html)
	}
}

func logoutHandler(e *core.RequestEvent) error {
	cookie := &http.Cookie{
		Name:     "auth_cookie",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	}
	e.SetCookie(cookie)

	e.Response.Header().Set("HX-Redirect", "/login")
	return e.String(http.StatusOK, "")
}
