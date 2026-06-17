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
		"user":    GetAuthRecord(e),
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
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-error'>Invalid email or password</div>")
		}

		record := records[0]
		if !record.ValidatePassword(password) {
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-error'>Invalid email or password</div>")
		}

		token, err := record.NewAuthToken()
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Token error</div>")
		}

		cookie := &http.Cookie{
			Name:     "auth_cookie",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Expires:  time.Now().Add(7 * 24 * time.Hour),
		}
		e.SetCookie(cookie)

		e.Response.Header().Set("HX-Redirect", "/")
		return e.String(http.StatusOK, "")
	}
}

func registerPageHandler(e *core.RequestEvent) error {
	data := map[string]any{
		"title":   "Register",
		"content": "register",
		"user":    GetAuthRecord(e),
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
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-error'>Passwords do not match</div>")
		}

		col, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>System error</div>")
		}

		record := core.NewRecord(col)
		record.Set("name", name)
		record.Set("email", email)
		record.Set("password", password)
		record.Set("passwordConfirm", passwordConfirm)
		record.Set("verified", true)

		if err := app.Save(record); err != nil {
			return e.HTML(http.StatusBadRequest, "<div class='alert alert-error'>"+err.Error()+"</div>")
		}

		token, err := record.NewAuthToken()
		if err != nil {
			return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Token error</div>")
		}

		cookie := &http.Cookie{
			Name:     "auth_cookie",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Expires:  time.Now().Add(7 * 24 * time.Hour),
		}
		e.SetCookie(cookie)

		e.Response.Header().Set("HX-Redirect", "/")
		return e.String(http.StatusOK, "")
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
