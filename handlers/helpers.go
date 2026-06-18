package handlers

import (
	"bytes"
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/pocketbase/pocketbase/core"
)

var tmpl *template.Template

func InitTemplates() error {
	var err error
	tmpl, err = template.ParseGlob(filepath.Join("templates", "*.html"))
	return err
}

func renderTemplate(name string, data map[string]any) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func RenderPage(e *core.RequestEvent, pageName string, data map[string]any) error {
	if data == nil {
		data = make(map[string]any)
	}
	html, err := renderTemplate(pageName, data)
	if err != nil {
		return e.HTML(http.StatusInternalServerError, "Template error: "+err.Error())
	}
	return e.HTML(http.StatusOK, html)
}

func GetAuthRecord(e *core.RequestEvent, app core.App) *core.Record {
	if e.Auth != nil {
		return e.Auth
	}
	if app == nil {
		return nil
	}
	cookie, err := e.Request.Cookie("auth_cookie")
	if err != nil || cookie.Value == "" {
		return nil
	}
	record, err := app.FindAuthRecordByToken(cookie.Value, core.TokenTypeAuth)
	if err != nil {
		return nil
	}
	return record
}
