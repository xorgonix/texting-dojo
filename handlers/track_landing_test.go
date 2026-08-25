package handlers

import (
	"html"
	"strings"
	"testing"
)

// TestTrackLandingTemplatesRender renders every track landing page through the
// real renderTemplate path so parse/execute errors surface with full context.
func TestTrackLandingTemplatesRender(t *testing.T) {
	changeToRepoRoot(t)

	if err := InitTemplates(); err != nil {
		t.Fatalf("InitTemplates() error = %v", err)
	}

	for id, def := range landings {
		t.Run(id, func(t *testing.T) {
			view := def.view
			view.Title = def.title
			view.Content = "track_landing"
			out, err := renderTemplate("track_landing.html", &view)
			if err != nil {
				t.Fatalf("renderTemplate(track_landing.html, %s) error = %v", id, err)
			}
			if !strings.Contains(out, html.EscapeString(view.Headline)) {
				t.Errorf("%s: rendered page missing headline %q", id, view.Headline)
			}
		})
	}
}
