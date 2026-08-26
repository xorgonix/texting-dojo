package handlers

import (
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"texting-dojo/llm"
	"texting-dojo/models"
	"texting-dojo/nodes"
)

func personaWithDemographics(t *testing.T, age int, generation string) *core.Record {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Cleanup() })
	if err := models.RegisterCollections(app); err != nil {
		t.Fatalf("RegisterCollections: %v", err)
	}

	col, err := app.FindCollectionByNameOrId("personas")
	if err != nil {
		t.Fatalf("find personas collection: %v", err)
	}
	persona := core.NewRecord(col)
	persona.Set("name", "Demo Persona")
	persona.Set("slug", time.Now().Format("150405.000000000"))
	persona.Set("age", age)
	if generation != "" {
		persona.Set("generation", generation)
	}
	persona.Set("status", "active")
	if err := app.Save(persona); err != nil {
		t.Fatalf("save persona: %v", err)
	}
	return persona
}

// TestDemographicPromptInjection verifies the age/generation sections land in
// the system prompt for known personas and stay out when unknown, and that
// BuildPersonaConfig hydrates demographics from the record.
func TestDemographicPromptInjection(t *testing.T) {
	persona := personaWithDemographics(t, 28, "millennial")
	config := nodes.BuildPersonaConfig(persona, llm.PersonaState{})
	if config.Age != 28 || config.Generation != "millennial" {
		t.Fatalf("BuildPersonaConfig age/generation = %d/%q, want 28/millennial", config.Age, config.Generation)
	}

	prompt := llm.BuildPersonaSystemPrompt(config, "S", "D", "", "", "text_message")
	for _, want := range []string{
		"## Demographic Profile",
		"You are 28 years old (millennial)",
		"## Age & Generational Texting Rules",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q", want)
		}
	}

	unknown := personaWithDemographics(t, 0, "")
	bare := llm.BuildPersonaSystemPrompt(nodes.BuildPersonaConfig(unknown, llm.PersonaState{}), "S", "D", "", "", "text_message")
	if strings.Contains(bare, "Demographic Profile") {
		t.Error("prompt rendered demographic section without age data")
	}
}

func TestCohortKeysFor(t *testing.T) {
	cases := []struct {
		age      int
		gen      string
		contains string
	}{
		{22, "gen_z", "gen_z"},
		{28, "millennial", "millennial"},
		{48, "gen_x", "gen_x_boomer"},
		{0, "", "gen_z"}, // unknown age stays visible under every filter
	}
	for _, tc := range cases {
		keys := cohortKeysFor(tc.age, tc.gen)
		found := false
		for _, k := range keys {
			if k == tc.contains {
				found = true
			}
		}
		if !found {
			t.Errorf("cohortKeysFor(%d,%q) = %v, missing %q", tc.age, tc.gen, keys, tc.contains)
		}
	}
}

// TestAgeSchemaFieldsExist boots an isolated app and proves the migrations
// added personas.age/generation, scenarios.age_range_min/max, users.age.
func TestAgeSchemaFieldsExist(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	if err := models.RegisterCollections(app); err != nil {
		t.Fatalf("RegisterCollections: %v", err)
	}
	for _, pair := range [][2]string{
		{"personas", "age"}, {"personas", "generation"},
		{"scenarios", "age_range_min"}, {"scenarios", "age_range_max"},
		{"users", "age"},
	} {
		col, err := app.FindCollectionByNameOrId(pair[0])
		if err != nil {
			t.Fatalf("collection %s: %v", pair[0], err)
		}
		if col.Fields.GetByName(pair[1]) == nil {
			t.Errorf("%s.%s field missing after migration", pair[0], pair[1])
		}
	}
}
