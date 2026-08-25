package flows

import (
	"fmt"
	"time"

	pf "github.com/lalolv/PocketFlowGo"
	"github.com/pocketbase/pocketbase/core"

	"texting-dojo/internal/debuglog"
	"texting-dojo/llm"
	"texting-dojo/nodes"
)

type TurnResult struct {
	SessionID              string
	PersonaName            string
	UserMessage            string
	PersonaReply           string
	UserMessageKind        string
	PersonaMessageKind     string
	ScheduledDelay         int
	UserMessageRecordID    string
	PersonaMessageRecordID string
	PersonaMessageSequence int
	ScheduledMessageID     string
	PreviousPersonaState   llm.PersonaState
	PersonaState           llm.PersonaState
	WarmthDelta            float64
}

func TextingTurn(app core.App, engine *llm.PersonaEngine, sessionId, userId, content string) (*TurnResult, error) {
	started := time.Now()
	debuglog.Printf("flow: texting turn started session_id=%s message_chars=%d", sessionId, len(content))
	flow := buildTextingFlow(app, engine)
	shared := pf.Shared{
		"session_id": sessionId,
		"user_id":    userId,
		"content":    content,
	}

	if _, err := flow.Run(shared); err != nil {
		debuglog.Printf("flow: texting turn failed session_id=%s duration=%s error=%v", sessionId, time.Since(started).Round(time.Millisecond), err)
		return turnResultFromShared(shared), err
	}
	result := turnResultFromShared(shared)
	nodes.MaybeRefreshMemoriesAsync(app, engine, sessionId)
	debuglog.Printf("flow: texting turn completed session_id=%s duration=%s reply_chars=%d", sessionId, time.Since(started).Round(time.Millisecond), len(result.PersonaReply))
	return result, nil
}

func DelayedFollowUp(app core.App, engine *llm.PersonaEngine, scheduledMessageId string) (*TurnResult, error) {
	scheduledMessage, err := app.FindRecordById("scheduled_messages", scheduledMessageId)
	if err != nil {
		return nil, err
	}

	flow := buildDelayedFlow(app, engine)
	shared := pf.Shared{
		"scheduled_message": scheduledMessage,
	}

	if _, err := flow.Run(shared); err != nil {
		return nil, err
	}
	return turnResultFromShared(shared), nil
}

func buildTextingFlow(app core.App, engine *llm.PersonaEngine) *pf.Flow {
	start := nodes.NewLoadSessionContextNode(app)
	current := start.Then(nodes.NewSaveUserMessageNode(app))
	current = current.Then(nodes.NewAnalyzeUserMessageNode(engine))
	current = current.Then(nodes.NewGeneratePersonaReplyNode(engine))
	current = current.Then(nodes.NewSavePersonaReplyNode(app))
	current = current.Then(nodes.NewScheduleFollowUpNode(app))
	return pf.NewFlow(start)
}

func buildDelayedFlow(app core.App, engine *llm.PersonaEngine) *pf.Flow {
	start := nodes.NewLoadScheduledMessageContextNode(app)
	current := start.Then(nodes.NewAnalyzeUserMessageNode(engine))
	current = current.Then(nodes.NewGeneratePersonaReplyNode(engine))
	current = current.Then(nodes.NewSavePersonaReplyNode(app))
	current = current.Then(nodes.NewMarkScheduledMessageSentNode(app))
	return pf.NewFlow(start)
}

func turnResultFromShared(shared pf.Shared) *TurnResult {
	result := &TurnResult{}
	if sessionID, ok := shared["session_id"].(string); ok {
		result.SessionID = sessionID
	}
	if state, ok := shared["turn_state"].(nodes.TurnState); ok {
		result.SessionID = state.SessionID
		result.UserMessage = state.Content
		result.UserMessageKind = state.UserMessageKind
		result.PersonaMessageKind = state.PersonaMessageKind
		if state.Context.Persona != nil {
			result.PersonaName = state.Context.Persona.GetString("name")
		}
	}
	if analysis, ok := shared["analysis_result"].(nodes.AnalysisResult); ok {
		result.PersonaState = analysis.NewState
		if state, ok := shared["turn_state"].(nodes.TurnState); ok {
			result.PreviousPersonaState = state.Context.CurrentState
			result.WarmthDelta = analysis.NewState.Warmth - state.Context.CurrentState.Warmth
		}
	}
	if userRecord, ok := shared["user_message_record"].(*core.Record); ok && userRecord != nil {
		result.UserMessageRecordID = userRecord.Id
	}
	if personaRecord, ok := shared["persona_message_record"].(*core.Record); ok && personaRecord != nil {
		result.PersonaMessageRecordID = personaRecord.Id
		result.PersonaMessageSequence = int(personaRecord.GetInt("sequence"))
	}
	if scheduledRecord, ok := shared["scheduled_message"].(*core.Record); ok && scheduledRecord != nil {
		result.ScheduledMessageID = scheduledRecord.Id
	}
	if delay, ok := shared["scheduled_delay_minutes"].(int); ok {
		result.ScheduledDelay = delay
	}
	if replyResult, ok := shared["persona_reply_result"].(struct {
		Reply          string
		ScheduledDelay int
	}); ok {
		result.PersonaReply = replyResult.Reply
		result.ScheduledDelay = replyResult.ScheduledDelay
	}
	if result.PersonaReply == "" {
		if reply, ok := shared["persona_reply"].(string); ok {
			result.PersonaReply = reply
		}
	}
	if result.PersonaReply == "" {
		if msg, ok := shared["persona_message_record"].(*core.Record); ok && msg != nil {
			result.PersonaReply = msg.GetString("content")
		}
	}
	return result
}

func EndSession(app core.App, engine *llm.PersonaEngine, sessionId, userId string) error {
	session, err := nodes.LoadOwnedSession(app, sessionId, userId)
	if err != nil {
		return err
	}
	if session.GetString("status") != "active" {
		return fmt.Errorf("session ended")
	}

	flow := buildEndSessionFlow(app, engine)
	shared := pf.Shared{
		"session_id": sessionId,
		"user_id":    userId,
	}
	_, err = flow.Run(shared)
	return err
}

func buildEndSessionFlow(app core.App, engine *llm.PersonaEngine) *pf.Flow {
	start := nodes.NewMarkSessionCompletedNode(app)
	start.Then(nodes.NewQueueMemoryUpdateNode(app, engine))
	return pf.NewFlow(start)
}

func Debrief(app core.App, engine *llm.PersonaEngine, sessionId string) (*nodes.DebriefResult, error) {
	flow := buildDebriefFlow(app, engine)
	shared := pf.Shared{
		"session_id": sessionId,
	}
	if _, err := flow.Run(shared); err != nil {
		return nil, err
	}
	if result, ok := shared["debrief_result"].(nodes.DebriefResult); ok {
		return &result, nil
	}
	return nil, fmt.Errorf("debrief result missing")
}

func buildDebriefFlow(app core.App, engine *llm.PersonaEngine) *pf.Flow {
	start := nodes.NewGenerateDebriefNode(app, engine)
	return pf.NewFlow(start)
}
