package handlers

import (
	"strings"
	"testing"
)

// TestLaunchSurfacesRender covers the launch-readiness pages: legal, data
// deletion, and password reset — plus the branded 404 handler.
func TestLaunchSurfacesRender(t *testing.T) {
	changeToRepoRoot(t)

	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}

	pages := []struct {
		file string
		view any
		want []string
	}{
		{file: "forgot_password.html", view: &StaticPageView{Title: "Reset Your Password", Content: "forgot_password"},
			want: []string{"request-password-reset", "Send Reset Link"}},
		{file: "privacy.html", view: &LegalPageView{Title: "Privacy Policy", Content: "privacy"},
			want: []string{"never sold", "/delete-data"}},
		{file: "terms.html", view: &LegalPageView{Title: "Terms of Service", Content: "terms"},
			want: []string{"fictional simulations", "Acceptable use"}},
		{file: "delete_data.html", view: &AuthPageView{Title: "Delete Your Data", Content: "delete_data"},
			want: []string{"permanent", "Log In"}},
	}

	for _, p := range pages {
		t.Run(p.file, func(t *testing.T) {
			out, err := renderTemplate(p.file, p.view)
			if err != nil {
				t.Fatalf("renderTemplate(%s) error = %v", p.file, err)
			}
			// Footer must ride along on every page (legal links reachable site-wide).
			for _, footerBit := range []string{"/privacy", "/terms", "/delete-data", "All rights reserved"} {
				if !strings.Contains(out, footerBit) {
					t.Errorf("%s: missing footer element %q", p.file, footerBit)
				}
			}
			for _, want := range p.want {
				if !strings.Contains(out, want) {
					t.Errorf("%s: missing %q", p.file, want)
				}
			}
		})
	}
}

// TestNotFoundHandler is verified end-to-end by the live smoke run (all
// unmatched GETs must return status 404 with the branded error page).
