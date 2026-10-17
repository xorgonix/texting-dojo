package handlers

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

var layoutHTML string
var templateCache sync.Map

const authCookieName = "auth_cookie"

// templateFuncs are available to every rendered template.
var templateFuncs = template.FuncMap{
	"list": func(items ...any) []any { return items },
	"year": func() int { return time.Now().Year() },
	"slice": func(s string, from, to int) string {
		if from < 0 || to > len(s) || from > to {
			if from >= len(s) {
				return ""
			}
			return s[min(from, len(s)):]
		}
		return s[from:to]
	},
	"add": func(a, b any) any {
		switch x := a.(type) {
		case int:
			if y, ok := b.(int); ok {
				return x + y
			}
		case float64:
			if y, ok := b.(float64); ok {
				return x + y
			}
		case int64:
			if y, ok := b.(int64); ok {
				return x + y
			}
		}
		return nil
	},
}

func InitTemplates() error {
	b, err := os.ReadFile(filepath.Join("templates", "layout.html"))
	if err != nil {
		return err
	}
	layoutHTML = string(b)
	return nil
}

func renderTemplate(name string, data any) (string, error) {
	if cached, ok := templateCache.Load(name); ok {
		tmpl := cached.(*template.Template)
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return "", err
		}
		return buf.String(), nil
	}

	pageContent, err := os.ReadFile(filepath.Join("templates", name))
	if err != nil {
		return "", err
	}

	navbarHTML, err := os.ReadFile(filepath.Join("templates", "navbar.html"))
	if err != nil {
		return "", err
	}

	footerHTML, err := os.ReadFile(filepath.Join("templates", "footer.html"))
	if err != nil {
		return "", err
	}

	combined := layoutHTML + "\n" + string(navbarHTML) + "\n" + string(footerHTML) + "\n" + string(pageContent)
	tmpl, err := template.New(name).Funcs(templateFuncs).Parse(combined)
	if err != nil {
		return "", err
	}
	templateCache.Store(name, tmpl)

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func RenderPage(e *core.RequestEvent, pageName string, data any) error {
	html, err := renderTemplate(pageName, data)
	if err != nil {
		e.App.Logger().Error("Failed to render page", "page", pageName, "error", err)
		return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Something went wrong loading this page. Please try again.</div>")
	}
	return e.HTML(http.StatusOK, html)
}

// renderFragment renders a standalone template file without the layout and
// navbar wrappers, for HTMX partial responses.
func renderFragment(name string, data any) (string, error) {
	cacheKey := "fragment:" + name
	if cached, ok := templateCache.Load(cacheKey); ok {
		tmpl := cached.(*template.Template)
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return "", err
		}
		return buf.String(), nil
	}

	pageContent, err := os.ReadFile(filepath.Join("templates", name))
	if err != nil {
		return "", err
	}

	tmpl, err := template.New(name).Funcs(templateFuncs).Parse(string(pageContent))
	if err != nil {
		return "", err
	}
	templateCache.Store(cacheKey, tmpl)

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func RenderFragment(e *core.RequestEvent, pageName string, data any) error {
	html, err := renderFragment(pageName, data)
	if err != nil {
		e.App.Logger().Error("Failed to render fragment", "page", pageName, "error", err)
		return e.HTML(http.StatusInternalServerError, "<div class='alert alert-error'>Something went wrong. Please try again.</div>")
	}
	return e.HTML(http.StatusOK, html)
}

func renderErrorPage(e *core.RequestEvent, app core.App, title, message, backLink, backLabel string) error {
	return RenderPage(e, "error.html", &ErrorPageView{
		Title:     title,
		Content:   "error",
		User:      GetAuthRecord(e, app),
		Message:   message,
		BackLink:  backLink,
		BackLabel: backLabel,
	})
}

func GetAuthRecord(e *core.RequestEvent, app core.App) *core.Record {
	if e.Auth != nil {
		return e.Auth
	}
	if app == nil {
		return nil
	}
	cookie, err := e.Request.Cookie(authCookieName)
	if err != nil || cookie.Value == "" {
		return nil
	}
	record, err := app.FindAuthRecordByToken(cookie.Value, core.TokenTypeAuth)
	if err != nil {
		return nil
	}
	return record
}

func RequireAuth(e *core.RequestEvent, app core.App) (*core.Record, error) {
	user := GetAuthRecord(e, app)
	if user == nil {
		return nil, e.Redirect(http.StatusSeeOther, "/login")
	}
	return user, nil
}

func isLoggedIn(e *core.RequestEvent, app core.App) bool {
	return GetAuthRecord(e, app) != nil
}

func isHTMX(e *core.RequestEvent) bool {
	return e.Request.Header.Get("HX-Request") == "true"
}

func redirectOrHXRedirect(e *core.RequestEvent, url string) error {
	if isHTMX(e) {
		e.Response.Header().Set("HX-Redirect", url)
		return e.String(http.StatusOK, "")
	}
	return e.Redirect(http.StatusSeeOther, url)
}

// requestIsHTTPS reports whether the incoming request arrived over TLS,
// either directly or behind an HTTPS-terminating reverse proxy.
func requestIsHTTPS(e *core.RequestEvent) bool {
	if e.Request.TLS != nil {
		return true
	}
	if proto := e.Request.Header.Get("X-Forwarded-Proto"); strings.EqualFold(proto, "https") {
		return true
	}
	return strings.Contains(strings.ToLower(e.Request.Header.Get("Forwarded")), "proto=https")
}

func setAuthCookie(e *core.RequestEvent, token string) {
	cookie := &http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   requestIsHTTPS(e),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 60 * 60,
	}
	e.SetCookie(cookie)
}

func clearAuthCookie(e *core.RequestEvent) {
	cookie := &http.Cookie{
		Name:     authCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   requestIsHTTPS(e),
		MaxAge:   -1,
	}
	e.SetCookie(cookie)
}

func resultString(m map[string]any, key, defaultVal string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultVal
}

func resultStringSlice(m map[string]any, key string) []string {
	raw, ok := m[key].([]any)
	if !ok {
		return nil
	}

	result := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

func anySliceToStringSlice(values []any) []string {
	result := make([]string, 0, len(values))
	for _, v := range values {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

func jsonStringSlice(values []string) string {
	b, _ := json.Marshal(values)
	return string(b)
}
