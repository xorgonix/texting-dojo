package handlers

import (
	"html/template"

	"github.com/pocketbase/pocketbase/core"
)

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
	// Demographics power the cohort quick-filter and card badges.
	Age        int
	Generation string
	CohortKeys []string // Alpine filter buckets this persona belongs to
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
	// ShowHeader hides redundant avatar/speaker headers when consecutive
	// messages come from the same speaker (message clustering).
	ShowHeader bool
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
	// InspectorHTML carries the pre-rendered Vibe Inspector body (perception +
	// 12 registers); safe to output unescaped because handlers build it.
	InspectorHTML template.HTML
}

type DebriefPageView struct {
	Title   string
	Content string
	User    *core.Record
	Session SessionView
	Debrief *DebriefView
}

// --- Track pages ---

type StaticPageView struct {
	Title   string
	Content string
	User    *core.Record
}

type MorphContent struct {
	FromLabel  string
	ToLabel    string
	FromText   string
	ToText     string
	MeterLabel string
	FromMeter  int // percent
	ToMeter    int
	Accent     string // tailwind accent hue, e.g. "indigo"
}

type PainPoint struct {
	Name string
	Desc string
}

// TrackLandingView powers every public course-track landing page. All copy is
// supplied by the landings map in marketing.go so pages stay data-driven.
type TrackLandingView struct {
	Title            string
	Content          string
	User             *core.Record
	TrackID          string
	Headline         string
	Subhead          string
	PainSectionTitle string
	PainPoints       []PainPoint
	ValueTitle       string
	ValueProps       []string
	Morph            MorphContent
	Personas         [3]struct {
		Name  string
		Voice string
	}
	DemoURL       string
	DemoCTA       string
	CourseURL     string
	PriceLabel    string
	CurriculumURL string
	StoriesURL    string
}

type GuideRow struct {
	AntiPattern string
	BetterMove  string
	Psychology  string
}

type GuideView struct {
	Title      string
	Content    string
	User       *core.Record
	ToggleFrom string
	ToggleTo   string
	Rows       []GuideRow
}

type CurriculumLesson struct {
	Title      string
	Summary    string
	DrillLabel string
	DrillURL   string
}

type CurriculumModule struct {
	Title       string
	Description string
	Lessons     []CurriculumLesson
}

type CurriculumView struct {
	Title      string
	Content    string
	User       *core.Record
	TrackID    string
	CourseName string
	PriceLabel string
	CTAURL     string
	Guarantee  string
	Modules    []CurriculumModule
}

type StoryCard struct {
	Name      string
	Quote     string
	Before    string
	After     string
	StatLabel string
	StatValue string
}

type StoriesView struct {
	Title        string
	Content      string
	User         *core.Record
	TrackID      string
	Heading      string
	Testimonials []StoryCard
}
