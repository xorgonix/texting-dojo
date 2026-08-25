package handlers

import "github.com/pocketbase/pocketbase/core"

type AuthPageView struct {
	Title        string
	Content      string
	User         *core.Record
	ErrorMessage string
}

type SuccessPageView struct {
	Title   string
	Content string
	User    *core.Record
}

type HelpPageView struct {
	Title   string
	Content string
	User    *core.Record
}

type WelcomePageView struct {
	Title   string
	Content string
	User    *core.Record
}

type ErrorPageView struct {
	Title     string
	Content   string
	User      *core.Record
	Message   string
	BackLink  string
	BackLabel string
}

type ScenarioView struct {
	Id          string
	Name        string
	Description string
	Initiator   string
	Difficulty  float64
}

type PersonaView struct {
	Slug          string
	Id            string
	Name          string
	Set           string
	PublicProfile string
	VoiceSample   string
	BestFor       string
	TextingHabit  string
	StablePattern string
}

type PersonaGroupView struct {
	Key         string
	Title       string
	Description string
	Personas    []PersonaView
}

type SessionSummaryView struct {
	Id             string
	Status         string
	Mode           string
	ScenarioName   string
	PersonaName    string
	MessageCount   int
	LastMessage    string
	LastSpeaker    string
	HasDebrief     bool
	DebriefOutcome string
}

type MessageView struct {
	Content           string
	Speaker           string
	PrivatePerception string
}

type SessionView struct {
	Id                string
	Status            string
	Mode              string
	Objective         string
	PersonaName       string
	ScenarioName      string
	Initiator         string
	UserOpeningPrompt string
}

type DebriefView struct {
	OverallResult      string
	CoachSummary       string
	PersonaPerspective string
	Strengths          []string
	Weaknesses         []string
	RecommendedReplay  string
	Conversation       []MessageView
	MessageCount       int
	SnapshotAvailable  bool
	NeedsUpdate        bool
}

type PersonPracticeView struct {
	PersonaId     string
	PersonaName   string
	PersonaSet    string
	SessionCount  int
	LastScenario  string
	LastStatus    string
	LastStartedAt string
	LastSessionId string
}

type PeoplePageView struct {
	Title   string
	Content string
	User    *core.Record
	People  []PersonPracticeView
}

type ReviewListItem struct {
	SessionId    string
	ScenarioName string
	PersonaName  string
	Outcome      string
	CreatedAt    string
}

type ReviewsPageView struct {
	Title   string
	Content string
	User    *core.Record
	Reviews []ReviewListItem
}
type DashboardPageView struct {
	Title              string
	Content            string
	User               *core.Record
	Sessions           []SessionSummaryView
	ShowArchived       bool
	ArchivedSessions   int
	ActiveSession      *SessionSummaryView
	Scenarios          []ScenarioView
	TotalSessions      int
	CompletedSessions  int
	ActiveSessions     int
	FeedbackSessions   int
	CompletionRate     int
	FeedbackCoverage   int
	SuccessCount       int
	PartialCount       int
	NeedsWorkCount     int
	TrendLabel         string
	LatestObjective    string
	LatestOutcome      string
	LatestCoachSummary string
	LatestReplay       string
}

type NewSessionPageView struct {
	Title             string
	Content           string
	User              *core.Record
	Scenarios         []ScenarioView
	PersonaGroups     []PersonaGroupView
	PreselectScenario string
	PreselectPersona  string
}

type ChatPageView struct {
	Title        string
	Content      string
	User         *core.Record
	Session      SessionView
	Messages     []MessageView
	LastSequence int
}

type DebriefPageView struct {
	Title   string
	Content string
	User    *core.Record
	Session SessionView
	Debrief *DebriefView
}
