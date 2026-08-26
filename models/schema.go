package models

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
)

func archetypesCollection() *core.Collection {
	col := core.NewBaseCollection("archetypes")
	col.Fields.Add(
		&core.TextField{Name: "name", Required: true},
		&core.TextField{Name: "slug", Required: true},
		&core.EditorField{Name: "description"},
		&core.TextField{Name: "domain"},
		&core.JSONField{Name: "base_state_json"},
		&core.EditorField{Name: "response_policy_md"},
		&core.JSONField{Name: "triggers_json"},
		&core.JSONField{Name: "turnoffs_json"},
		&core.JSONField{Name: "scoring_sensitivities_json"},
		&core.NumberField{Name: "difficulty_min"},
		&core.NumberField{Name: "difficulty_max"},
		&core.SelectField{Name: "status", Values: []string{"draft", "active", "archived"}},
	)
	return col
}

func variationsCollection() *core.Collection {
	col := core.NewBaseCollection("variations")
	col.Fields.Add(
		&core.TextField{Name: "name", Required: true},
		&core.TextField{Name: "slug", Required: true},
		&core.EditorField{Name: "description"},
		&core.JSONField{Name: "context_json"},
		&core.JSONField{Name: "voice_modifiers_json"},
		&core.JSONField{Name: "state_modifiers_json"},
		&core.JSONField{Name: "trigger_modifiers_json"},
		&core.NumberField{Name: "difficulty_adjustment"},
		&core.SelectField{Name: "status", Values: []string{"draft", "active", "archived"}},
	)
	return col
}

func scenariosCollection() *core.Collection {
	col := core.NewBaseCollection("scenarios")
	col.Fields.Add(
		&core.TextField{Name: "name", Required: true},
		&core.TextField{Name: "slug", Required: true},
		&core.EditorField{Name: "description"},
		&core.TextField{Name: "medium"},
		&core.TextField{Name: "domain"},
		&core.SelectField{Name: "initiator", Values: []string{"user", "persona"}},
		&core.EditorField{Name: "user_objective"},
		&core.EditorField{Name: "starting_context_md"},
		&core.EditorField{Name: "user_opening_prompt_md"},
		&core.EditorField{Name: "persona_opening_message"},
		&core.NumberField{Name: "difficulty"},
		&core.NumberField{Name: "age_range_min"},
		&core.NumberField{Name: "age_range_max"},
		&core.JSONField{Name: "success_conditions_json"},
		&core.JSONField{Name: "failure_conditions_json"},
		&core.SelectField{Name: "status", Values: []string{"draft", "active", "archived"}},
	)
	return col
}

func personasCollection() *core.Collection {
	col := core.NewBaseCollection("personas")
	col.Fields.Add(
		&core.TextField{Name: "name", Required: true},
		&core.TextField{Name: "slug", Required: true},
		&core.SelectField{Name: "persona_set", Values: []string{"dating", "review_board", "book_review", "editor"}},
		&core.NumberField{Name: "age"},
		&core.SelectField{Name: "generation", Values: []string{"gen_z", "millennial", "gen_x", "boomer"}},
		&core.EditorField{Name: "public_profile_md"},
		&core.EditorField{Name: "private_profile_md"},
		&core.EditorField{Name: "voice_sample_md"},
		&core.EditorField{Name: "stable_pattern_md"},
		&core.JSONField{Name: "boundaries_json"},
		&core.JSONField{Name: "starting_state_json"},
		&core.JSONField{Name: "allowed_mediums_json"},
		&core.SelectField{Name: "visibility", Values: []string{"system", "private", "shared"}},
		&core.SelectField{Name: "status", Values: []string{"draft", "active", "archived"}},
	)
	return col
}

func sessionsCollection() *core.Collection {
	col := core.NewBaseCollection("sessions")
	col.Fields.Add(
		&core.SelectField{Name: "mode", Values: []string{"simulation", "training"}},
		&core.SelectField{Name: "initiator", Values: []string{"user", "persona"}},
		&core.EditorField{Name: "objective"},
		&core.JSONField{Name: "current_state_json"},
		&core.EditorField{Name: "session_summary_md"},
		&core.SelectField{Name: "status", Values: []string{"active", "completed", "abandoned", "archived"}},
		&core.DateField{Name: "started_at"},
		&core.DateField{Name: "ended_at"},
	)
	return col
}

func messagesCollection() *core.Collection {
	col := core.NewBaseCollection("messages")
	col.Fields.Add(
		&core.NumberField{Name: "sequence", Required: true},
		&core.SelectField{Name: "speaker", Values: []string{"user", "persona", "coach", "system"}},
		&core.SelectField{Name: "message_kind", Values: []string{
			"user_message", "persona_opener", "persona_reply", "persona_follow_up",
			"persona_double_text", "persona_re_engagement", "coach_note", "system_note",
		}},
		&core.EditorField{Name: "content"},
		&core.JSONField{Name: "analysis_json"},
		&core.JSONField{Name: "state_before_json"},
		&core.JSONField{Name: "state_delta_json"},
		&core.JSONField{Name: "state_after_json"},
		&core.EditorField{Name: "persona_private_perception_md"},
		&core.EditorField{Name: "coach_feedback_md"},
		&core.TextField{Name: "llm_model"},
		&core.NumberField{Name: "tokens_in"},
		&core.NumberField{Name: "tokens_out"},
		&core.NumberField{Name: "estimated_cost"},
	)
	return col
}

func scheduledMessagesCollection() *core.Collection {
	col := core.NewBaseCollection("scheduled_messages")
	col.Fields.Add(
		&core.SelectField{Name: "message_type", Values: []string{
			"opener", "follow_up", "double_text", "re_engagement", "delayed_reply", "scenario_event",
		}},
		&core.SelectField{Name: "status", Values: []string{"pending", "sent", "cancelled", "expired"}},
		&core.DateField{Name: "scheduled_for"},
		&core.JSONField{Name: "trigger_condition_json"},
		&core.EditorField{Name: "content"},
		&core.EditorField{Name: "generation_prompt_md"},
	)
	return col
}

func debriefsCollection() *core.Collection {
	col := core.NewBaseCollection("debriefs")
	col.Fields.Add(
		&core.TextField{Name: "overall_result"},
		&core.EditorField{Name: "coach_summary_md"},
		&core.EditorField{Name: "persona_perspective_md"},
		&core.JSONField{Name: "strengths_json"},
		&core.JSONField{Name: "weaknesses_json"},
		&core.EditorField{Name: "recommended_replay_md"},
		&core.JSONField{Name: "conversation_snapshot_json"},
		&core.NumberField{Name: "conversation_message_count"},
	)
	return col
}

func sessionMemoriesCollection() *core.Collection {
	col := core.NewBaseCollection("session_memories")
	col.Fields.Add(
		&core.EditorField{Name: "summary_md"},
		&core.JSONField{Name: "known_facts_json"},
		&core.JSONField{Name: "open_loops_json"},
		&core.JSONField{Name: "user_patterns_json"},
		&core.EditorField{Name: "persona_perception_md"},
		&core.NumberField{Name: "last_updated_sequence"},
	)
	return col
}

func personaUserMemoriesCollection() *core.Collection {
	col := core.NewBaseCollection("persona_user_memories")
	col.Fields.Add(
		&core.SelectField{Name: "memory_scope", Values: []string{"persona", "archetype", "global_texting"}},
		&core.EditorField{Name: "summary_md"},
		&core.JSONField{Name: "observed_patterns_json"},
		&core.JSONField{Name: "strengths_json"},
		&core.JSONField{Name: "recurring_issues_json"},
		&core.EditorField{Name: "coach_notes_md"},
		&core.NumberField{Name: "confidence"},
	)
	return col
}

func memoryEventsCollection() *core.Collection {
	col := core.NewBaseCollection("memory_events")
	col.Fields.Add(
		&core.SelectField{Name: "event_type", Values: []string{
			"pattern", "preference", "mistake", "strength", "boundary", "scenario_result",
		}},
		&core.EditorField{Name: "content_md"},
		&core.NumberField{Name: "importance"},
		&core.NumberField{Name: "confidence"},
		&core.SelectField{Name: "status", Values: []string{"active", "superseded", "archived"}},
	)
	return col
}

func flowRunsCollection() *core.Collection {
	col := core.NewBaseCollection("flow_runs")
	col.Fields.Add(
		&core.TextField{Name: "flow_name"},
		&core.TextField{Name: "flow_version"},
		&core.SelectField{Name: "status", Values: []string{"started", "completed", "failed"}},
		&core.DateField{Name: "started_at"},
		&core.DateField{Name: "ended_at"},
		&core.NumberField{Name: "duration_ms"},
		&core.TextField{Name: "provider"},
		&core.TextField{Name: "model"},
		&core.NumberField{Name: "tokens_in"},
		&core.NumberField{Name: "tokens_out"},
		&core.NumberField{Name: "estimated_cost"},
		&core.TextField{Name: "error_message"},
		&core.JSONField{Name: "metadata_json"},
	)
	return col
}

func flowStepsCollection() *core.Collection {
	col := core.NewBaseCollection("flow_steps")
	col.Fields.Add(
		&core.TextField{Name: "step_name"},
		&core.NumberField{Name: "step_order"},
		&core.TextField{Name: "step_type"},
		&core.SelectField{Name: "status", Values: []string{"started", "completed", "failed"}},
		&core.NumberField{Name: "duration_ms"},
		&core.NumberField{Name: "tokens_in"},
		&core.NumberField{Name: "tokens_out"},
		&core.NumberField{Name: "estimated_cost"},
		&core.JSONField{Name: "metadata_json"},
	)
	return col
}

func coursesCollection() *core.Collection {
	col := core.NewBaseCollection("courses")
	col.Fields.Add(
		&core.TextField{Name: "title", Required: true},
		&core.TextField{Name: "slug", Required: true},
		&core.EditorField{Name: "description"},
		&core.NumberField{Name: "price_cents"},
		&core.SelectField{Name: "status", Values: []string{"draft", "active", "archived"}},
	)
	return col
}

func modulesCollection() *core.Collection {
	col := core.NewBaseCollection("modules")
	col.Fields.Add(
		&core.TextField{Name: "title", Required: true},
		&core.NumberField{Name: "order"},
		&core.EditorField{Name: "description"},
	)
	return col
}

func lessonsCollection() *core.Collection {
	col := core.NewBaseCollection("lessons")
	col.Fields.Add(
		&core.TextField{Name: "title", Required: true},
		&core.TextField{Name: "slug", Required: true},
		&core.NumberField{Name: "order"},
		&core.TextField{Name: "bunny_video_id", Required: true},
		&core.EditorField{Name: "summary_md"},
	)
	return col
}

func userEnrollmentsCollection() *core.Collection {
	col := core.NewBaseCollection("user_enrollments")
	col.Fields.Add(
		&core.SelectField{Name: "status", Values: []string{"active", "canceled", "refunded"}},
		&core.DateField{Name: "enrolled_at"},
	)
	return col
}

func addRelationField(app core.App, collectionName string, fieldName string, relatedCollectionName string, multiple bool) error {
	col, err := app.FindCollectionByNameOrId(collectionName)
	if err != nil {
		return err
	}

	relatedCol, err := app.FindCollectionByNameOrId(relatedCollectionName)
	if err != nil {
		return err
	}

	if existing := col.Fields.GetByName(fieldName); existing != nil {
		return nil
	}

	maxSelect := 1
	if multiple {
		maxSelect = 0
	}

	col.Fields.Add(&core.RelationField{
		Name:         fieldName,
		CollectionId: relatedCol.Id,
		MaxSelect:    maxSelect,
	})

	return app.Save(col)
}

func RegisterCollections(app core.App) error {
	pass1 := []*core.Collection{
		archetypesCollection(),
		variationsCollection(),
		scenariosCollection(),
		personasCollection(),
		sessionsCollection(),
		messagesCollection(),
		scheduledMessagesCollection(),
		debriefsCollection(),
		sessionMemoriesCollection(),
		personaUserMemoriesCollection(),
		memoryEventsCollection(),
		flowRunsCollection(),
		flowStepsCollection(),
		coursesCollection(),
		modulesCollection(),
		lessonsCollection(),
		userEnrollmentsCollection(),
	}

	for _, col := range pass1 {
		existing, _ := app.FindCollectionByNameOrId(col.Name)
		if existing != nil {
			continue
		}
		if err := app.Save(col); err != nil {
			return err
		}
	}

	relations := [][4]string{
		{"variations", "archetype", "archetypes", "false"},
		{"personas", "variation", "variations", "false"},
		{"personas", "allowed_scenarios", "scenarios", "true"},
		{"sessions", "user", "users", "false"},
		{"sessions", "scenario", "scenarios", "false"},
		{"sessions", "persona", "personas", "false"},
		{"messages", "session", "sessions", "false"},
		{"messages", "in_response_to", "messages", "false"},
		{"messages", "scheduled_message", "scheduled_messages", "false"},
		{"scheduled_messages", "session", "sessions", "false"},
		{"scheduled_messages", "persona", "personas", "false"},
		{"scheduled_messages", "created_message", "messages", "false"},
		{"debriefs", "session", "sessions", "false"},
		{"session_memories", "session", "sessions", "false"},
		{"persona_user_memories", "user", "users", "false"},
		{"persona_user_memories", "persona", "personas", "false"},
		{"persona_user_memories", "archetype", "archetypes", "false"},
		{"memory_events", "user", "users", "false"},
		{"memory_events", "session", "sessions", "false"},
		{"memory_events", "persona", "personas", "false"},
		{"memory_events", "archetype", "archetypes", "false"},
		{"flow_runs", "user", "users", "false"},
		{"flow_runs", "session", "sessions", "false"},
		{"flow_steps", "flow_run", "flow_runs", "false"},
		{"modules", "course", "courses", "false"},
		{"lessons", "module", "modules", "false"},
		{"lessons", "scenario", "scenarios", "false"},
		{"user_enrollments", "user", "users", "false"},
		{"user_enrollments", "course", "courses", "false"},
	}

	for _, r := range relations {
		if err := addRelationField(app, r[0], r[1], r[2], r[3] == "true"); err != nil {
			return err
		}
	}
	if err := addDebriefSnapshotFields(app); err != nil {
		return err
	}
	if err := addArchivedSessionStatus(app); err != nil {
		return err
	}
	if err := addConflictPersonaSet(app); err != nil {
		return err
	}
	if err := addShareTokenField(app); err != nil {
		return err
	}
	if err := addScheduledPerceptionField(app); err != nil {
		return err
	}
	if err := addScheduledProcessingStatus(app); err != nil {
		return err
	}
	if err := addAgeFields(app); err != nil {
		return err
	}

	return nil
}

// addAgeFields backfills age/generation onto personas, demographic ranges
// onto scenarios, and user age onto the auth collection for existing installs.
func addAgeFields(app core.App) error {
	type fieldPatch struct {
		collection string
		field      core.Field
	}
	patches := []fieldPatch{
		{collection: "personas", field: &core.NumberField{Name: "age"}},
		{collection: "personas", field: &core.SelectField{Name: "generation", Values: []string{"gen_z", "millennial", "gen_x", "boomer"}}},
		{collection: "scenarios", field: &core.NumberField{Name: "age_range_min"}},
		{collection: "scenarios", field: &core.NumberField{Name: "age_range_max"}},
		{collection: "users", field: &core.NumberField{Name: "age", OnlyInt: true}},
	}
	for _, patch := range patches {
		col, err := app.FindCollectionByNameOrId(patch.collection)
		if err != nil {
			return err
		}
		if col.Fields.GetByName(patch.field.GetName()) == nil {
			col.Fields.Add(patch.field)
			if err := app.Save(col); err != nil {
				return err
			}
		}
	}
	return nil
}

// addScheduledProcessingStatus extends scheduled_messages.status with a
// "processing" value used to atomically claim due messages before work starts,
// so overlapping scheduler ticks can never double-send a reply.
func addScheduledProcessingStatus(app core.App) error {
	col, err := app.FindCollectionByNameOrId("scheduled_messages")
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("status").(*core.SelectField)
	if !ok {
		return fmt.Errorf("scheduled_messages.status must be a select field")
	}
	for _, value := range field.Values {
		if value == "processing" {
			return nil
		}
	}
	field.Values = append(field.Values, "processing")
	return app.Save(col)
}

// addScheduledPerceptionField gives scheduled_messages a slot to carry the
// persona's private perception while a pre-generated reply waits for its
// delivery time; DeliverScheduledReply copies it onto the message row.
func addScheduledPerceptionField(app core.App) error {
	col, err := app.FindCollectionByNameOrId("scheduled_messages")
	if err != nil {
		return err
	}
	if col.Fields.GetByName("persona_private_perception_md") != nil {
		return nil
	}
	col.Fields.Add(&core.EditorField{Name: "persona_private_perception_md"})
	return app.Save(col)
}

// addShareTokenField gives sessions an optional public share token so users
// can send read-only dialog links to friends without exposing private data.
func addShareTokenField(app core.App) error {
	col, err := app.FindCollectionByNameOrId("sessions")
	if err != nil {
		return err
	}
	if col.Fields.GetByName("share_token") != nil {
		return nil
	}
	col.Fields.Add(&core.TextField{Name: "share_token"})
	return app.Save(col)
}

// addConflictPersonaSet extends personas.persona_set with the "conflict" set
// used by the high-conflict / co-parenting practice track.
func addConflictPersonaSet(app core.App) error {
	col, err := app.FindCollectionByNameOrId("personas")
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("persona_set").(*core.SelectField)
	if !ok {
		return fmt.Errorf("personas.persona_set must be a select field")
	}
	for _, value := range field.Values {
		if value == "conflict" {
			return nil
		}
	}
	field.Values = append(field.Values, "conflict")
	return app.Save(col)
}

func addArchivedSessionStatus(app core.App) error {
	col, err := app.FindCollectionByNameOrId("sessions")
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("status").(*core.SelectField)
	if !ok {
		return fmt.Errorf("sessions.status must be a select field")
	}
	for _, value := range field.Values {
		if value == "archived" {
			return nil
		}
	}
	field.Values = append(field.Values, "archived")
	return app.Save(col)
}
func addDebriefSnapshotFields(app core.App) error {
	col, err := app.FindCollectionByNameOrId("debriefs")
	if err != nil {
		return err
	}
	changed := false
	if col.Fields.GetByName("conversation_snapshot_json") == nil {
		col.Fields.Add(&core.JSONField{Name: "conversation_snapshot_json"})
		changed = true
	}
	if col.Fields.GetByName("conversation_message_count") == nil {
		col.Fields.Add(&core.NumberField{Name: "conversation_message_count"})
		changed = true
	}
	if !changed {
		return nil
	}
	return app.Save(col)
}
