package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"texting-dojo/internal/security"
	"texting-dojo/models"
)

// newAccountTestApp boots an isolated app with two verified users.
func newAccountTestApp(t *testing.T) (core.App, *core.Record, *core.Record) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Cleanup() })
	if err := models.RegisterCollections(app); err != nil {
		t.Fatalf("RegisterCollections: %v", err)
	}

	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}

	newUser := func(email, password string) *core.Record {
		user := core.NewRecord(users)
		user.Set("email", email)
		user.Set("password", password)
		user.Set("verified", true)
		user.SetEmailVisibility(true)
		if err := app.Save(user); err != nil {
			t.Fatalf("save user %s: %v", email, err)
		}
		return user
	}

	return app, newUser("changepw@example.com", "old-password-123"), newUser("taken@example.com", "other-password-123")
}

func newAccountEvent(app core.App, user *core.Record, target, formBody string) (*core.RequestEvent, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(formBody))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	event := &core.RequestEvent{App: app, Auth: user}
	event.Request = req
	event.Response = rec
	return event, rec
}

// uncappedAccountLimiter swaps in a generous limiter so scenario-driven tests
// never trip the real throttle; it restores the original on cleanup.
func uncappedAccountLimiter(t *testing.T) {
	t.Helper()
	prev := accountSettingLimiter
	accountSettingLimiter = security.NewRateLimiter(1000, time.Minute)
	t.Cleanup(func() { accountSettingLimiter = prev })
}

func TestChangePasswordHandler(t *testing.T) {
	app, user, _ := newAccountTestApp(t)
	uncappedAccountLimiter(t)
	handler := changePasswordHandler(app)

	scenarios := []struct {
		name        string
		form        string
		wantFail    bool
		wantContain string
	}{
		{"wrong current password", "password=wrong-password&new_password=new-password-9&new_password_confirm=new-password-9", true, "Current password is incorrect"},
		{"too short", "password=old-password-123&new_password=short&new_password_confirm=short", true, "at least 8 characters"},
		{"mismatch", "password=old-password-123&new_password=new-password-9&new_password_confirm=other", true, "do not match"},
		{"valid", "password=old-password-123&new_password=new-password-9&new_password_confirm=new-password-9", false, "Password updated"},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			fresh, err := app.FindRecordById("users", user.Id)
			if err != nil {
				t.Fatal(err)
			}
			event, rec := newAccountEvent(app, fresh, "/account/password", s.form)
			if err := handler(event); err != nil {
				t.Fatalf("handler returned unexpected error: %v", err)
			}
			if !strings.Contains(rec.Body.String(), s.wantContain) {
				t.Fatalf("response body %q missing %q", rec.Body.String(), s.wantContain)
			}
			after, err := app.FindRecordById("users", user.Id)
			if err != nil {
				t.Fatal(err)
			}
			if s.wantFail {
				if !after.ValidatePassword("old-password-123") {
					t.Fatal("password changed despite failure path")
				}
			} else {
				if after.ValidatePassword("old-password-123") {
					t.Fatal("old password still validates after change")
				}
				if !after.ValidatePassword("new-password-9") {
					t.Fatal("new password does not validate")
				}
				if rec.Header().Get("Set-Cookie") == "" {
					t.Fatal("expected fresh auth cookie after password change")
				}
			}
		})
	}
}

func TestChangeEmailHandler(t *testing.T) {
	app, user, other := newAccountTestApp(t)
	uncappedAccountLimiter(t)
	handler := changeEmailHandler(app)

	scenarios := []struct {
		name        string
		form        string
		wantContain string
		wantEmail   string // expected DB email afterwards ("" = unchanged)
	}{
		{"wrong current password", "email=new@example.com&password=wrong-password", "Current password is incorrect", "changepw@example.com"},
		{"invalid email", "email=not-an-email&password=old-password-123", "valid email", "changepw@example.com"},
		{"same email", "email=changepw@example.com&password=old-password-123", "already your email", "changepw@example.com"},
		{"taken email", "email=taken@example.com&password=old-password-123", "already in use", "changepw@example.com"},
		{"valid", "email=fresh@example.com&password=old-password-123", "Email updated", "fresh@example.com"},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			fresh, err := app.FindRecordById("users", user.Id)
			if err != nil {
				t.Fatal(err)
			}
			event, rec := newAccountEvent(app, fresh, "/account/email", s.form)
			if err := handler(event); err != nil {
				t.Fatalf("handler returned unexpected error: %v", err)
			}
			if !strings.Contains(rec.Body.String(), s.wantContain) {
				t.Fatalf("response body %q missing %q", rec.Body.String(), s.wantContain)
			}
			after, err := app.FindRecordById("users", user.Id)
			if err != nil {
				t.Fatal(err)
			}
			if after.Email() != s.wantEmail {
				t.Fatalf("email = %q, want %q", after.Email(), s.wantEmail)
			}
			if s.wantEmail != "changepw@example.com" && rec.Header().Get("Set-Cookie") == "" {
				t.Fatal("expected fresh auth cookie after email change")
			}
			if strings.Contains(s.wantContain, "already in use") {
				stillThere, err := app.FindAuthRecordByEmail("users", other.Email())
				if err != nil || stillThere.Id != other.Id {
					t.Fatal("other user was affected by taken-email change attempt")
				}
			}
		})
	}
}

func TestChangePasswordRateLimit(t *testing.T) {
	app, user, _ := newAccountTestApp(t)
	prev := accountSettingLimiter
	accountSettingLimiter = security.NewRateLimiter(1, 15*time.Minute)
	t.Cleanup(func() { accountSettingLimiter = prev })

	form := "password=wrong-password&new_password=new-password-9&new_password_confirm=new-password-9"

	event, rec := newAccountEvent(app, user, "/account/password", form)
	if err := changePasswordHandler(app)(event); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rec.Body.String(), "Current password is incorrect") {
		t.Fatalf("first attempt should hit handler, got %q", rec.Body.String())
	}

	event, rec = newAccountEvent(app, user, "/account/password", form)
	if err := changePasswordHandler(app)(event); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "Too many attempts") {
		t.Fatalf("second attempt should be throttled, got code=%d body=%q", rec.Code, rec.Body.String())
	}
}
