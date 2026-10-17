package nodes

import (
	"encoding/json"
	"fmt"
	"time"

	pf "github.com/lalolv/PocketFlowGo"
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"texting-dojo/internal/debuglog"
	"texting-dojo/llm"
)

func getTurnState(shared pf.Shared) (TurnState, error) {
	raw, ok := shared["turn_state"]
	if !ok {
		return TurnState{}, ErrSessionContextMissing
	}
	state, ok := raw.(TurnState)
	if !ok {
		return TurnState{}, ErrSessionContextMissing
	}
	return state, nil
}

func setTurnState(shared pf.Shared, state TurnState) {
	shared["turn_state"] = state
}

func NewLoadSessionContextNode(app core.App) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			sessionID, _ := shared["session_id"].(string)
			userID, _ := shared["user_id"].(string)
			content, _ := shared["content"].(string)
			if sessionID == "" {
				return nil, fmt.Errorf("missing session_id")
			}
			return struct {
				SessionID string
				UserID    string
				Content   string
			}{SessionID: sessionID, UserID: userID, Content: content}, nil
		},
		func(prepRes any) (any, error) {
			input := prepRes.(struct {
				SessionID string
				UserID    string
				Content   string
			})

			session, err := LoadOwnedSession(app, input.SessionID, input.UserID)
			if err != nil {
				return nil, err
			}
			if session.GetString("status") != "active" {
				return nil, fmt.Errorf("session ended")
			}

			persona, scenario, err := LoadPracticeRecords(app, session)
			if err != nil {
				return nil, err
			}

			ctx, err := BuildPracticeContext(app, session, persona, scenario)
			if err != nil {
				return nil, err
			}

			return TurnState{
				SessionID:          input.SessionID,
				UserID:             input.UserID,
				Content:            input.Content,
				PersistUserMessage: true,
				AllowFollowUp:      true,
				UserMessageKind:    "user_message",
				PersonaMessageKind: "persona_reply",
				Context:            ctx,
			}, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			setTurnState(shared, execRes.(TurnState))
			return pf.DefaultAction, nil
		},
	)
}

func NewLoadScheduledMessageContextNode(app core.App) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			record, _ := shared["scheduled_message"].(*core.Record)
			if record == nil {
				return nil, fmt.Errorf("missing scheduled_message")
			}
			return record, nil
		},
		func(prepRes any) (any, error) {
			scheduledMessage := prepRes.(*core.Record)
			state, err := BuildScheduledTurnState(app, scheduledMessage)
			if err != nil {
				return nil, err
			}
			return state, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			setTurnState(shared, execRes.(TurnState))
			return pf.DefaultAction, nil
		},
	)
}

func NewSaveUserMessageNode(app core.App) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			state, err := getTurnState(shared)
			if err != nil {
				return nil, err
			}
			if !state.PersistUserMessage {
				return nil, nil
			}
			return struct {
				SessionID string
				Content   string
				Kind      string
			}{
				SessionID: state.SessionID,
				Content:   state.Content,
				Kind:      state.UserMessageKind,
			}, nil
		},
		func(prepRes any) (any, error) {
			if prepRes == nil {
				return nil, nil
			}
			input := prepRes.(struct {
				SessionID string
				Content   string
				Kind      string
			})
			record, err := SaveMessage(app, input.SessionID, "user", input.Kind, input.Content)
			if err != nil {
				return nil, err
			}
			return record, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			if record, ok := execRes.(*core.Record); ok {
				shared["user_message_record"] = record
			}
			return pf.DefaultAction, nil
		},
	)
}

// NewProcessTurnNode performs the entire turn in ONE LLM call: state delta,
// private perception, persona reply, and realistic delay_seconds (see
// llm.BuildProcessTurnPrompt). It delegates prompt building, execution, and
// parsing to llm.PersonaEngine.ProcessTurnWithUsage — this node only supplies
// the turn context, timing, and telemetry. Every call records a telemetry row
// into flow_runs.
func NewProcessTurnNode(app core.App, engine *llm.PersonaEngine) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			state, err := getTurnState(shared)
			if err != nil {
				return nil, err
			}
			flowName, _ := shared["flow_name"].(string)
			return struct {
				State    TurnState
				FlowName string
			}{State: state, FlowName: flowName}, nil
		},
		func(prepRes any) (any, error) {
			input := prepRes.(struct {
				State    TurnState
				FlowName string
			})
			state := input.State

			ctx := llm.TurnContext{
				Persona:      state.Context.PersonaConfig,
				ScenarioName: state.Context.ScenarioName,
				ScenarioDesc: state.Context.ScenarioDesc,
				Objective:    state.Context.Objective,
				StartingCtx:  state.Context.StartingCtx,
				Medium:       state.Context.Medium,
				State:        state.Context.CurrentState,
				History:      state.Context.History,
				UserMessage:  state.Content,
			}

			started := time.Now()
			result, usage, err := engine.ProcessTurnWithUsage(ctx)
			durationMs := time.Since(started).Milliseconds()
			recordFlowRun(app, recordFlowRunInput{
				SessionID:  state.SessionID,
				FlowName:   input.FlowName,
				Model:      usage.Model,
				TokensIn:   usage.PromptTokens,
				TokensOut:  usage.CompletionTokens,
				DurationMs: durationMs,
				Error:      err,
			})
			if err != nil {
				return nil, err
			}

			return result, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			shared["process_turn_result"] = execRes.(*llm.PersonaResponse)
			return pf.DefaultAction, nil
		},
	)
}

type recordFlowRunInput struct {
	SessionID  string
	FlowName   string
	Model      string
	TokensIn   int
	TokensOut  int
	DurationMs int64
	Error      error
}

// recordFlowRun writes one flow_runs telemetry row per completed/failed turn
// LLM call: tokens, latency, model. Telemetry failures must never break a
// user's practice turn, so errors are only logged.
func recordFlowRun(app core.App, input recordFlowRunInput) {
	col, err := app.FindCollectionByNameOrId("flow_runs")
	if err != nil {
		debuglog.Printf("telemetry: flow_runs collection unavailable: %v", err)
		return
	}
	rec := core.NewRecord(col)
	rec.Set("flow_name", input.FlowName)
	rec.Set("status", "completed")
	if input.Error != nil {
		rec.Set("status", "failed")
		rec.Set("error_message", input.Error.Error())
	}
	rec.Set("model", input.Model)
	rec.Set("tokens_in", input.TokensIn)
	rec.Set("tokens_out", input.TokensOut)
	rec.Set("duration_ms", input.DurationMs)
	if input.SessionID != "" {
		rec.Set("session", input.SessionID)
	}
	if err := app.Save(rec); err != nil {
		debuglog.Printf("telemetry: failed to save flow_run session_id=%s error=%v", input.SessionID, err)
	}
}

// SaveMessage inserts a conversation message with an atomically allocated
// sequence number. The MAX(sequence) lookup and the insert run inside one
// transaction so concurrent writers can never observe or store duplicate
// sequences for the same session.
func SaveMessage(app core.App, sessionID, speaker, kind, content string) (*core.Record, error) {
	var record *core.Record
	err := app.RunInTransaction(func(txApp core.App) error {
		var lastSeq int64
		if err := txApp.DB().
			Select("COALESCE(MAX(sequence), 0)").
			From("messages").
			Where(dbx.HashExp{"session": sessionID}).
			Row(&lastSeq); err != nil {
			return fmt.Errorf("allocate sequence: %w", err)
		}

		col, err := txApp.FindCollectionByNameOrId("messages")
		if err != nil {
			return err
		}

		record = core.NewRecord(col)
		record.Set("session", sessionID)
		record.Set("speaker", speaker)
		record.Set("content", content)
		record.Set("sequence", int(lastSeq)+1)
		if kind != "" {
			record.Set("message_kind", kind)
		}
		return txApp.Save(record)
	})
	if err != nil {
		return nil, err
	}
	return record, nil
}

// NewSavePersonaReplyNode persists the persona reply from the unified turn
// result, records the persona's private perception on the message row, and
// advances the session's emotional state.
func NewSavePersonaReplyNode(app core.App) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			state, err := getTurnState(shared)
			if err != nil {
				return nil, err
			}
			result, ok := shared["process_turn_result"].(*llm.PersonaResponse)
			if !ok || result == nil {
				return nil, fmt.Errorf("missing process_turn_result")
			}
			return struct {
				State  TurnState
				Result *llm.PersonaResponse
			}{State: state, Result: result}, nil
		},
		func(prepRes any) (any, error) {
			input := prepRes.(struct {
				State  TurnState
				Result *llm.PersonaResponse
			})

			record, err := SaveMessage(app, input.State.SessionID, "persona", input.State.PersonaMessageKind, input.Result.Reply)
			if err != nil {
				return nil, err
			}

			if input.Result.Perception != "" {
				record.Set("persona_private_perception_md", input.Result.Perception)
				if err := app.Save(record); err != nil {
					debuglog.Printf("turn: failed to persist persona perception session_id=%s error=%v", input.State.SessionID, err)
				}
			}

			session, err := app.FindRecordById("sessions", input.State.SessionID)
			if err != nil {
				return nil, err
			}
			session.Set("current_state_json", StateToJSON(input.Result.NewState))
			if err := app.Save(session); err != nil {
				return nil, err
			}

			return record, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			if record, ok := execRes.(*core.Record); ok {
				shared["persona_message_record"] = record
			}
			return pf.DefaultAction, nil
		},
	)
}

// NewSchedulePersonaReplyNode finishes a turn by queuing the pre-generated
// reply for delayed delivery instead of saving it as a message. The session's
// emotional state advances immediately (the delta was computed this turn);
// only the visible message waits for its scheduled_for time.
func NewSchedulePersonaReplyNode(app core.App) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			state, err := getTurnState(shared)
			if err != nil {
				return nil, err
			}
			result, ok := shared["process_turn_result"].(*llm.PersonaResponse)
			if !ok || result == nil {
				return nil, fmt.Errorf("missing process_turn_result")
			}
			return struct {
				State  TurnState
				Result *llm.PersonaResponse
			}{State: state, Result: result}, nil
		},
		func(prepRes any) (any, error) {
			input := prepRes.(struct {
				State  TurnState
				Result *llm.PersonaResponse
			})

			session, err := app.FindRecordById("sessions", input.State.SessionID)
			if err != nil {
				return nil, err
			}
			session.Set("current_state_json", StateToJSON(input.Result.NewState))
			if err := app.Save(session); err != nil {
				return nil, err
			}

			personaID := ""
			if input.State.Context.Persona != nil {
				personaID = input.State.Context.Persona.Id
			}
			record, err := ScheduleDelayedReply(app, input.State.SessionID, personaID, input.Result.Reply, input.Result.Perception, input.Result.DelaySeconds)
			if err != nil {
				return nil, err
			}
			return record, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			if record, ok := execRes.(*core.Record); ok {
				shared["scheduled_message_record"] = record
			}
			return pf.DefaultAction, nil
		},
	)
}

func NewMarkScheduledMessageSentNode(app core.App) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			state, err := getTurnState(shared)
			if err != nil {
				return nil, err
			}
			return state, nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(TurnState)
			if state.ScheduledMessage == nil {
				return nil, nil
			}
			return state.ScheduledMessage, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			record, ok := execRes.(*core.Record)
			if !ok || record == nil {
				return pf.DefaultAction, nil
			}
			messageRecord, ok := shared["persona_message_record"].(*core.Record)
			if !ok || messageRecord == nil {
				return pf.DefaultAction, nil
			}
			record.Set("status", "sent")
			record.Set("created_message", messageRecord.Id)
			_ = app.Save(record)
			return pf.DefaultAction, nil
		},
	)
}

func NewMarkSessionCompletedNode(app core.App) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			state, err := getTurnState(shared)
			if err != nil {
				return nil, err
			}
			return state, nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(TurnState)
			session, err := app.FindRecordById("sessions", state.SessionID)
			if err != nil {
				return nil, err
			}
			session.Set("status", "completed")
			if err := app.Save(session); err != nil {
				return nil, err
			}
			return session, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			if session, ok := execRes.(*core.Record); ok {
				shared["session"] = session
			}
			return pf.DefaultAction, nil
		},
	)
}

func NewQueueMemoryUpdateNode(app core.App, engine *llm.PersonaEngine) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			state, err := getTurnState(shared)
			if err != nil {
				return nil, err
			}
			return state, nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(TurnState)
			go func() {
				if err := RefreshMemories(app, engine, state.SessionID); err != nil {
					app.Logger().Error("End-of-session memory refresh failed", "sessionId", state.SessionID, "error", err)
				}
			}()
			return nil, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return pf.DefaultAction, nil
		},
	)
}

func NewGenerateDebriefNode(app core.App, engine *llm.PersonaEngine) pf.Node {
	return pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			sessionID, _ := shared["session_id"].(string)
			if sessionID == "" {
				return nil, fmt.Errorf("missing session_id")
			}
			return sessionID, nil
		},
		func(prepRes any) (any, error) {
			sessionID := prepRes.(string)
			session, err := app.FindRecordById("sessions", sessionID)
			if err != nil {
				return nil, fmt.Errorf("session not found: %w", err)
			}
			_, err = app.FindRecordById("personas", session.GetString("persona"))
			if err != nil {
				return nil, fmt.Errorf("persona not found: %w", err)
			}
			scenario, err := app.FindRecordById("scenarios", session.GetString("scenario"))
			if err != nil {
				return nil, fmt.Errorf("scenario not found: %w", err)
			}

			history, err := BuildConversationHistory(app, sessionID)
			if err != nil {
				return nil, fmt.Errorf("failed to load history: %w", err)
			}
			debuglog.Printf("debrief: analyzing persisted conversation session_id=%s messages=%d transcript=%q", sessionID, len(history), conversationTranscript(history))

			finalState := ParsePersonaState(session.GetString("current_state_json"))
			prompt := llm.BuildDebriefPrompt(
				scenario.GetString("name"),
				session.GetString("objective"),
				history,
				finalState,
			)
			debuglog.Printf("debrief: prompt prepared session_id=%s prompt_chars=%d prompt=%q", sessionID, len(prompt), prompt)

			messages := []llm.ChatMessage{
				{Role: "system", Content: "You are a dating coach analyzing a texting practice session. Be constructive, specific, and encouraging."},
				{Role: "user", Content: prompt},
			}

			generationStarted := time.Now()
			debuglog.Printf("debrief: LLM generation started session_id=%s", sessionID)
			result, err := engine.Client.ChatCompletionJSON(messages, 0.3)
			if err != nil {
				debuglog.Printf("debrief: LLM generation failed session_id=%s duration=%s error=%v", sessionID, time.Since(generationStarted).Round(time.Millisecond), err)
				return nil, fmt.Errorf("LLM call failed: %w", err)
			}
			debuglog.Printf("debrief: LLM generation completed session_id=%s duration=%s", sessionID, time.Since(generationStarted).Round(time.Millisecond))

			debrief := DebriefResult{
				OverallResult:      ResultString(result, "overall_result", "partial"),
				CoachSummary:       ResultString(result, "coach_summary", ""),
				PersonaPerspective: ResultString(result, "persona_perspective", ""),
				Strengths:          ResultStringSlice(result, "strengths"),
				Weaknesses:         ResultStringSlice(result, "weaknesses"),
				RecommendedReplay:  ResultString(result, "recommended_replay", ""),
				Conversation:       history,
			}
			snapshot, err := json.Marshal(history)
			if err != nil {
				return nil, fmt.Errorf("encode debrief conversation snapshot: %w", err)
			}

			col, _ := app.FindCollectionByNameOrId("debriefs")
			record := core.NewRecord(col)
			record.Set("session", sessionID)
			record.Set("overall_result", debrief.OverallResult)
			record.Set("coach_summary_md", debrief.CoachSummary)
			record.Set("persona_perspective_md", debrief.PersonaPerspective)
			record.Set("strengths_json", JSONStringSlice(debrief.Strengths))
			record.Set("weaknesses_json", JSONStringSlice(debrief.Weaknesses))
			record.Set("recommended_replay_md", debrief.RecommendedReplay)
			record.Set("conversation_snapshot_json", string(snapshot))
			record.Set("conversation_message_count", len(history))

			debuglog.Printf("debrief: saving report session_id=%s messages=%d", sessionID, len(history))
			if err := app.Save(record); err != nil {
				debuglog.Printf("debrief: save failed session_id=%s error=%v", sessionID, err)
				return nil, fmt.Errorf("failed to save debrief: %w", err)
			}
			debuglog.Printf("debrief: report saved session_id=%s debrief_id=%s", sessionID, record.Id)
			debrief.RecordID = record.Id

			return debrief, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			shared["debrief_result"] = execRes.(DebriefResult)
			return pf.DefaultAction, nil
		},
	)
}

type DebriefResult struct {
	RecordID           string                    `json:"-"`
	OverallResult      string                    `json:"overall_result"`
	CoachSummary       string                    `json:"coach_summary"`
	PersonaPerspective string                    `json:"persona_perspective"`
	Strengths          []string                  `json:"strengths"`
	Weaknesses         []string                  `json:"weaknesses"`
	RecommendedReplay  string                    `json:"recommended_replay"`
	Conversation       []llm.ConversationMessage `json:"conversation"`
}
