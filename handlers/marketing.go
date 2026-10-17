package handlers

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

type LandingPageView struct {
	Title    string
	Content  string
	User     *core.Record
	Personas []PersonaView
}

type SalesPageView struct {
	Title   string
	Content string
	User    *core.Record
}

// landingPersonaSlugs are the personas showcased on the public landing page.
var landingPersonaSlugs = map[string]bool{
	"emma": true, "zoe": true, "tessa": true, "liam": true, "marcus": true,
}

func landingPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if isLoggedIn(e, app) {
			return e.Redirect(http.StatusSeeOther, "/dashboard")
		}

		var personas []PersonaView
		records, err := app.FindRecordsByFilter(
			"personas",
			"persona_set = 'dating' && status = 'active'",
			"name",
			20, 0,
			nil,
		)
		if err != nil {
			app.Logger().Error("Failed to load personas for landing page", "error", err)
		}
		for _, r := range records {
			slug := r.GetString("slug")
			if !landingPersonaSlugs[slug] {
				continue
			}
			personas = append(personas, PersonaView{
				Name:         r.GetString("name"),
				TextingHabit: personaTextingHabit("dating", slug),
				VoiceSample:  r.GetString("voice_sample_md"),
			})
		}

		return RenderPage(e, "landing.html", &LandingPageView{
			Title:    "Practice before you hit send",
			Content:  "landing",
			User:     GetAuthRecord(e, app),
			Personas: personas,
		})
	}
}

func datingSalesPageHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		return RenderPage(e, "sales_dating.html", &SalesPageView{
			Title:   "The Modern Dating Playbook",
			Content: "sales_dating",
			User:    GetAuthRecord(e, app),
		})
	}
}

// staticTrackPage serves a fully self-contained track page template.
func staticTrackPage(app core.App, pageFile, title, content string) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		return RenderPage(e, pageFile, &StaticPageView{
			Title:   title,
			Content: content,
			User:    GetAuthRecord(e, app),
		})
	}
}

// TrackLandingView copy lives here so every public course-track landing page
// stays data-driven from one shared template.
type landingDef struct {
	title string
	view  TrackLandingView
}

var landings = map[string]landingDef{
	"modern-dating": {
		title: "The Modern Dating Playbook — Zero Ghosting, Real Chemistry",
		view: TrackLandingView{
			Headline:         "Stop Losing Matches to Bad Texting.",
			Subhead:          "Turn dry 'wyd' threads into effortless dates. Rehearse your messages in a risk-free simulator before you hit send in real life.",
			PainSectionTitle: "The Texting Traps",
			PainPoints: []PainPoint{
				{Name: "The Silent Feedback Loop", Desc: "Matches suddenly stop replying after 3 turns, leaving you guessing what went wrong."},
				{Name: "The Interviewer Trap", Desc: "Rapid-firing generic questions (\"How was your weekend?\") kills attraction fast."},
				{Name: "The Banter Stall", Desc: "Three weeks of back-and-forth jokes without ever suggesting a real-world meetup."},
				{Name: "The Over-Analysis Spiral", Desc: "45 minutes drafting one sentence reply with your group chat as co-authors."},
			},
			ValueTitle: "A Flight Simulator for Your Dating Life",
			ValueProps: []string{
				"Dynamic AI personas like Zoe, Riley, and Liam with hidden emotional states and real boundaries.",
				"Instant debrief reports scoring warmth, momentum, and pressure after every drill.",
				"Muscle memory through reps — not theory videos you'll never finish.",
			},
			Morph: MorphContent{
				FromLabel: "Low Signal", ToLabel: "Effortless Spark",
				FromText:   "Heyyy how's your week going? Anything fun planned?",
				ToText:     "You definitely look like someone who orders espresso martinis at 2 PM on a Tuesday. Tell me I'm wrong.",
				MeterLabel: "Curiosity", FromMeter: 30, ToMeter: 80, Accent: "indigo",
			},
			Personas: [3]struct {
				Name  string
				Voice string
			}{
				{Name: "Zoe", Voice: "lol okay, that was almost clever. try again"},
				{Name: "Riley", Voice: "okay wait, you're actually ridiculously fun to talk to"},
				{Name: "Liam", Voice: "i'm free thursday if you want to grab that coffee!"},
			},
			DemoURL: "/demo/modern-dating", DemoCTA: "Try the 60-Second Dry-Reply Drill",
			CourseURL: "/course/modern-dating", PriceLabel: "$97",
			CurriculumURL: "/course/modern-dating/curriculum", StoriesURL: "/stories/modern-dating",
		},
	},
	"second-chapter": {
		title: "The Second Chapter Playbook — Modern Dating for Re-Enterers",
		view: TrackLandingView{
			Headline:         "The World Changed. Your Charm Didn't.",
			Subhead:          "Re-entering dating after years away? Learn the unwritten rules of modern texting—and practice in a safe simulator before you hit send in real life.",
			PainSectionTitle: "Then vs. Now",
			PainPoints: []PainPoint{
				{Name: "The Unannounced Phone Call", Desc: "Why calling out of the blue now feels like a fire alarm to someone under 60."},
				{Name: "The Full Stop Threat", Desc: "Why ending a short text with a period (\"Thanks.\") unintentionally sounds furious to modern eyes."},
				{Name: "The 2-Day Silence", Desc: "A delayed reply usually just means they lost their glasses or got stuck in traffic—not that they dislike you."},
				{Name: "The Emoji Mystery", Desc: "Which smileys are warm, which are flirty, and which one your nephew says is 'cringe' now."},
			},
			ValueTitle: "Your Zero-Risk Practice Sandbox",
			ValueProps: []string{
				"AI personas like Arthur, Diane, and Evelyn react like real people — at your pace, judgment-free.",
				"Short video lessons paired instantly with matching simulator drills.",
				"Friendly personas who appreciate sincerity over slick one-liners.",
			},
			Morph: MorphContent{
				FromLabel: "1998 Formal", ToLabel: "Today's Warm Casual",
				FromText:   "Dear Evelyn, it was an absolute pleasure sharing espresso with you. I would be honored to converse again.",
				ToText:     "Loved catching up today Evelyn! Let's get coffee again later this week 😊",
				MeterLabel: "Persona Comfort Level", FromMeter: 30, ToMeter: 90, Accent: "amber",
			},
			Personas: [3]struct {
				Name  string
				Voice string
			}{
				{Name: "Evelyn", Voice: "oh that sounds lovely! I'm terrible at texting but wonderful at coffee ☕"},
				{Name: "Arthur", Voice: "sorry for the slow reply — I wanted to think about how to answer that properly."},
				{Name: "Diane", Voice: "well, at least you're honest about being rusty. most of them pretend they're smooth 😄"},
			},
			DemoURL: "/demo/second-chapter", DemoCTA: "Try the Moving-Off-the-App Drill",
			CourseURL: "/course/second-chapter", PriceLabel: "$97",
			CurriculumURL: "/course/second-chapter/curriculum", StoriesURL: "/stories",
		},
	},
	"business-communication": {
		title: "The Executive & Sales Communication Playbook",
		view: TrackLandingView{
			Headline:         "Stop Losing Clients and Promotions to Weak Messaging.",
			Subhead:          "Rehearse high-stakes prospect outreach, price negotiations, and difficult workplace conversations in a risk-free AI simulator before hitting send in real life.",
			PainSectionTitle: "Professional Friction That Costs You Money",
			PainPoints: []PainPoint{
				{Name: "The Ghosted Follow-Up", Desc: "Vague \"just checking in\" emails that get buried or ignored by busy executives."},
				{Name: "The Over-Apologetic Weakness", Desc: "\"Sorry to bother you\" and \"no worries if not\" qualifiers that erode authority."},
				{Name: "Price Resistance Panic", Desc: "Folding immediately or getting defensive when a client says \"your quote is too high\"."},
				{Name: "The Slack Wall-of-Text", Desc: "Over-explaining technical details instead of delivering punchy, executive-ready summaries."},
			},
			ValueTitle: "The ROI of Saying It Right",
			ValueProps: []string{
				"Close deals faster and command higher freelance rates.",
				"Set firm work-life boundaries without sounding aggressive.",
				"Eliminate workplace messaging anxiety for good.",
			},
			Morph: MorphContent{
				FromLabel: "Anxious & Apologetic", ToLabel: "Executive Authority",
				FromText:   "Hi Sarah! Sorry to bother you, I was just wondering if you had a chance to look at the proposal? No rush at all!",
				ToText:     "Hi Sarah, following up on the Q3 proposal—let me know if you'd like to lock in Thursday's kickoff date so we can keep the timeline on track.",
				MeterLabel: "Respect & Confidence", FromMeter: 30, ToMeter: 90, Accent: "sky",
			},
			Personas: [3]struct {
				Name  string
				Voice string
			}{
				{Name: "Priya", Voice: "that sounds nice, but what do you have to prove it?"},
				{Name: "Asha", Voice: "okay, pause. what is the actual decision we need to make here?"},
				{Name: "Morgan", Voice: "walk me through your process for this, step by step."},
			},
			DemoURL: "/demo/business-communication", DemoCTA: "Try the Price-Objection Drill",
			CourseURL: "/course/business-communication", PriceLabel: "$147",
			CurriculumURL: "/course/business-communication/curriculum", StoriesURL: "/stories/business-communication",
		},
	},
	"de-escalation": {
		title: "The High-Conflict & Co-Parenting Playbook — De-Escalate in Seconds",
		view: TrackLandingView{
			Headline:         "Stop Letting Hostile Texts Ruin Your Day.",
			Subhead:          "Rehearse high-conflict co-parenting texts, aggressive family rants, and boundary breaches in a safe AI simulator before responding in real life.",
			PainSectionTitle: "The Toxic Texting Traps",
			PainPoints: []PainPoint{
				{Name: "The Paragraph Wall of Rage", Desc: "Opening your phone to a 300-word text rehashing history from 2018."},
				{Name: "The Emotional Bait", Desc: "Subtle jabs designed to make you feel guilty, defensive, or forced to explain yourself."},
				{Name: "The 11 PM Ambush", Desc: "Demanding immediate answers to non-urgent logistical questions right before bed."},
				{Name: "The Moving Goalpost", Desc: "Constantly changing weekend plans via text while blaming you for the confusion."},
			},
			ValueTitle: "Protect Your Peace",
			ValueProps: []string{
				"Train your nervous system in the BIFF method: Brief, Informative, Friendly, Firm.",
				"Keep communication strictly logistical — and court-ready if it ever needs to be.",
				"Respond to bait without feeding it. Every single time.",
			},
			Morph: MorphContent{
				FromLabel: "Raw Reaction", ToLabel: "BIFF Protocol",
				FromText:   "I can't believe you're accusing me of being late again! I was stuck in traffic for 20 minutes, and by the way, you were late last Tuesday and I didn't make a scene about it...",
				ToText:     "Pick-up is confirmed for 5:00 PM at the library as scheduled. See you then.",
				MeterLabel: "Cortisol Meter", FromMeter: 95, ToMeter: 15, Accent: "teal",
			},
			Personas: [3]struct {
				Name  string
				Voice string
			}{
				{Name: "Richard", Voice: "I guess my time just doesn't matter to you at all. Typical."},
				{Name: "Priya", Voice: "that sounds nice, but what do you have to prove it?"},
				{Name: "Asha", Voice: "okay, pause. what is the actual decision we need to make here?"},
			},
			DemoURL: "/demo/de-escalation", DemoCTA: "Try the Emotional-Bait Drill",
			CourseURL: "/course/de-escalation", PriceLabel: "$97",
			CurriculumURL: "/course/de-escalation/curriculum", StoriesURL: "/stories/de-escalation",
		},
	},
	"boundaries": {
		title: "The Boundaries & Guilt-Free \"No\" Playbook",
		view: TrackLandingView{
			Headline:         "Stop Apologizing for Having a Life.",
			Subhead:          "Rehearse firm, warm refusals in a safe AI simulator before setting boundaries with friends, family, or bossy clients in real life.",
			PainSectionTitle: "The People-Pleaser Trap",
			PainPoints: []PainPoint{
				{Name: "The Paragraph Wall of Excuses", Desc: "A 10-line essay of fake illnesses just to decline a casual Sunday dinner."},
				{Name: "The Fake \"Maybe\"", Desc: "\"Maybe! Let me check my calendar...\" — because saying no upfront feels impossible. Panic follows in 3 days."},
				{Name: "The Last-Minute Dump", Desc: "Agreeing to cover a coworker's weekend project when you're already exhausted."},
				{Name: "The Guilt-Trip Spiral", Desc: "Feeling like a terrible person the second you're not instantly available to everyone."},
			},
			ValueTitle: "Reclaim Your Time & Respect",
			ValueProps: []string{
				"Reclaim 5–10 hours of free time every single week.",
				"Eliminate the text-anxiety that follows every sent message.",
				"Earn deeper respect from the people in your life — instantly.",
			},
			Morph: MorphContent{
				FromLabel: "Anxious Over-Explainer", ToLabel: "Warm Boundary",
				FromText:   "I'm SO sorry, I really wish I could help you move on Saturday, but my dog has been feeling a bit off and I think I might have to take him to the vet or just watch him really closely, I feel terrible about this...",
				ToText:     "I won't be able to help out on Saturday, but I hope the move goes smoothly!",
				MeterLabel: "Guilt & Anxiety Index", FromMeter: 95, ToMeter: 0, Accent: "emerald",
			},
			Personas: [3]struct {
				Name  string
				Voice string
			}{
				{Name: "Riley", Voice: "no worries at all, enjoy your weekend! 😄"},
				{Name: "Diane", Voice: "well, at least you're honest about being rusty. most of them pretend they're smooth 😄"},
				{Name: "Brooke", Voice: "hmm. bold of you to assume i'm free. respect though."},
			},
			DemoURL: "/demo/boundaries", DemoCTA: "Try the Guilt-Free No Drill",
			CourseURL: "/course/boundaries", PriceLabel: "$97",
			CurriculumURL: "/course/boundaries/curriculum", StoriesURL: "/stories/boundaries",
		},
	},
	"cold-dm": {
		title: "The High-Value Cold DM & Networking Playbook",
		view: TrackLandingView{
			Headline:         "Stop Getting Left on \u201cRead\u201d by People You Want to Know.",
			Subhead:          "Rehearse high-signal outreach, podcast pitches, and mentor DMs in a safe AI simulator before hitting send on LinkedIn, X, or Instagram.",
			PainSectionTitle: "Why Most Cold DMs Get Ignored",
			PainPoints: []PainPoint{
				{Name: "The \"Pick Your Brain\" Ask", Desc: "Asking busy, high-value people for free advice with zero context or value offered."},
				{Name: "The 5-Paragraph Resume", Desc: "A novel about your life story that forces the reader to figure out what you want."},
				{Name: "The Transactional Pitch", Desc: "Only reaching out when you need a favor, job, or shoutout."},
				{Name: "The Generic Compliment", Desc: "\"Love your work!\" — without referencing a single specific detail or takeaway."},
			},
			ValueTitle: "Turn Cold Messages Into Warm Doors",
			ValueProps: []string{
				"Open doors to elite networks and secure high-value mentors.",
				"Land podcast spots, interviews, and opportunities.",
				"Build long-term relationships from one great first message.",
			},
			Morph: MorphContent{
				FromLabel: "Standard Spam", ToLabel: "High-Signal Hook",
				FromText:   "Hi Marcus! Big fan of your work. I'm a founder in tech and would love to jump on a quick 30-min call to pick your brain about scaling sales?",
				ToText:     "Loved your breakdown on Q3 sales bottlenecks—especially SDR compensation. Applied it and cut our ramp time in half. Want a 1-page case study on how it played out?",
				MeterLabel: "Reply Probability", FromMeter: 5, ToMeter: 88, Accent: "indigo",
			},
			Personas: [3]struct {
				Name  string
				Voice string
			}{
				{Name: "Marcus", Voice: "That's impressive—send over the 1-pager, I'd love to take a look."},
				{Name: "Priya", Voice: "that sounds nice, but what do you have to prove it?"},
				{Name: "Ethan", Voice: "lol cool"},
			},
			DemoURL: "/demo/cold-dm", DemoCTA: "Try the Cold DM Drill",
			CourseURL: "/course/cold-dm", PriceLabel: "$97",
			CurriculumURL: "/course/cold-dm/curriculum", StoriesURL: "/stories/cold-dm",
		},
	},
	"conversational-nuance": {
		title: "The Conversational Nuance & Casual English Playbook — Text Like a Local",
		view: TrackLandingView{
			Headline:         "Stop Sounding Like a Business Email in Casual Texts.",
			Subhead:          "Master the unwritten rules of Western texting subtext, casual tone, and playful banter in a safe AI simulator before chatting with friends, dates, or colleagues.",
			PainSectionTitle: "The \"Textbook English\" Problem",
			PainPoints: []PainPoint{
				{Name: "The Hostile Full Stop", Desc: "Why \"Sounds good.\" makes you sound angry or cold to native speakers."},
				{Name: "The Overly Formal Contract", Desc: "\"I am agreeable to this arrangement.\" in a group chat instead of \"Sounds great, see you then!\""},
				{Name: "The Banter Panic", Desc: "Taking playful teasing literally and responding with an apology or serious explanation."},
				{Name: "The Idiom Confusion", Desc: "Guessing whether \"No worries at all!\" means someone is happy or just being polite."},
			},
			ValueTitle: "Fluent in Subtext",
			ValueProps: []string{
				"Eliminate \"Did I sound rude?\" anxiety for good.",
				"Build effortless rapport with native-speaking peers.",
				"Make social group chats fun instead of terrifying.",
			},
			Morph: MorphContent{
				FromLabel: "Textbook Formal", ToLabel: "Natural Casual",
				FromText:   "I have received your invitation to coffee. I shall arrive at 2 PM as requested.",
				ToText:     "Coffee at 2 PM sounds awesome! See you there ☕",
				MeterLabel: "Tone Naturalness", FromMeter: 20, ToMeter: 98, Accent: "indigo",
			},
			Personas: [3]struct {
				Name  string
				Voice string
			}{
				{Name: "Zoe", Voice: "Wait, you've NEVER had a bagel before?! You're unhinged 😂"},
				{Name: "Emma", Voice: "wait stop, you remembered that? okay that's actually very cute lol"},
				{Name: "Riley", Voice: "okay wait, you're actually ridiculously fun to talk to"},
			},
			DemoURL: "/demo/conversational-nuance", DemoCTA: "Try the Banter Drill",
			CourseURL: "/course/conversational-nuance", PriceLabel: "$97",
			CurriculumURL: "/course/conversational-nuance/curriculum", StoriesURL: "/stories/conversational-nuance",
		},
	},
}

// landingHandler serves a data-driven track landing page.
func landingHandler(app core.App, trackID string) func(e *core.RequestEvent) error {
	def := landings[trackID]
	return func(e *core.RequestEvent) error {
		view := def.view
		view.Title = def.title
		view.Content = "track_landing"
		view.TrackID = trackID
		view.User = GetAuthRecord(e, app)
		return RenderPage(e, "track_landing.html", &view)
	}
}

// --- Curriculum pages ---
// lessonDrills maps each curriculum lesson to the scenario slug its practice
// drill deep-links into. Handlers resolve slugs to live scenario IDs so the
// pulsing drill badges land on a pre-filled New Session form.
type curriculumDef struct {
	pageFile   string
	title      string
	courseName string
	priceLabel string
	ctaURL     string
	guarantee  string
	modules    []struct {
		title       string
		description string
		lessons     []struct {
			title      string
			summary    string
			drillLabel string
			scenario   string
		}
	}
}

var curricula = map[string]curriculumDef{
	"modern-dating": {
		pageFile: "curriculum.html", title: "From First Match to First Date",
		courseName: "The Modern Dating Playbook", priceLabel: "$97", ctaURL: "/course/modern-dating",
		guarantee: "30-day money-back guarantee — run 5 drills; if your confidence doesn't skyrocket, full refund.",
		modules: []struct {
			title       string
			description string
			lessons     []struct {
				title      string
				summary    string
				drillLabel string
				scenario   string
			}
		}{
			{
				title:       "Module 1 — Ditching Generic Openers",
				description: "Craft high-response opening texts based on profile details without sounding scripted.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Anatomy of a Dead Opener", summary: "Why 'hey' dies and what replaces it.", drillLabel: "Recovering from Weak Opener", scenario: "weak-opener"},
					{title: "Statement + Hook", summary: "Open with an observation instead of a question.", drillLabel: "Asking One Good Question", scenario: "good-question"},
					{title: "Reviving a Dry Thread", summary: "Re-engage when replies flatline.", drillLabel: "Recovering from Dry Reply", scenario: "dry-response"},
				},
			},
			{
				title:       "Module 2 — Banter, Teasing & Playful Tension",
				description: "Keep threads lively, tease without offending, hold momentum.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Teasing Without Stinging", summary: "Calibrate playfulness so it invites.", drillLabel: "Handling Playful Teasing", scenario: "playful-teasing"},
					{title: "Warmth That Lands", summary: "Match energy without over-pursuing.", drillLabel: "Responding to a Warm Reply", scenario: "warm-reply"},
					{title: "The Banter Stall", summary: "Know when jokes have replaced progress.", drillLabel: "Banter to Invitation", scenario: "banter-to-invitation"},
				},
			},
			{
				title:       "Module 3 — The Seamless Transition",
				description: "Move from app chat to texts, and from texts to a real date.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Off the App, On the Record", summary: "Bridge platforms like a natural next step.", drillLabel: "Moving Off the App", scenario: "app-to-text"},
					{title: "Specific Invitations Win", summary: "'Coffee Thursday' beats 'hang out sometime'.", drillLabel: "Banter to Invitation", scenario: "banter-to-invitation"},
					{title: "Respecting the Pause", summary: "Handle slow replies without double-texting.", drillLabel: "Responding After a Delay", scenario: "delayed-response"},
				},
			},
			{
				title:       "Module 4 — Reading Mixed Signals & Pacing",
				description: "Stay grounded when replies slow down; set boundaries lightly.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Reading Inconsistency", summary: "Stay steady through hot-and-cold pacing.", drillLabel: "Handling Mixed Signals", scenario: "mixed-signals"},
					{title: "Boundaries That Attract", summary: "Light limits that raise respect.", drillLabel: "Setting a Boundary Lightly", scenario: "boundary-light"},
					{title: "Exiting Gracefully", summary: "End things kindly without ghosting.", drillLabel: "Exiting Gracefully", scenario: "exit-gracefully"},
				},
			},
		},
	},
	"second-chapter": {
		pageFile: "curriculum.html", title: "What You'll Learn: From First Text to Real-World Date",
		courseName: "The Second Chapter Playbook", priceLabel: "$97", ctaURL: "/course/second-chapter",
		guarantee: "Take it at your pace — every module includes unhurried, judgment-free simulator drills.",
		modules: []struct {
			title       string
			description string
			lessons     []struct {
				title      string
				summary    string
				drillLabel string
				scenario   string
			}
		}{
			{
				title:       "Module 1 — Decoding the New Language",
				description: "Emojis, punctuation, and why exclamation points equal warmth (not shouting).",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The Full Stop Threat", summary: "Why 'Thanks.' reads as furious — and friendlier endings.", drillLabel: "Responding to a Warm Reply", scenario: "warm-reply"},
					{title: "Emoji Are Tone of Voice", summary: "A tiny smiley changes everything.", drillLabel: "Warm Reply Drill", scenario: "warm-reply"},
					{title: "Exclamation Points = Smiling", summary: "Modern warmth markers decoded.", drillLabel: "Warm Reply Drill", scenario: "warm-reply"},
				},
			},
			{
				title:       "Module 2 — The App-to-Text Bridge",
				description: "Transition off Bumble or Hinge into SMS without sounding like a stranger.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "When to Suggest the Switch", summary: "Timing the move off the app naturally.", drillLabel: "Moving Off the App", scenario: "app-to-text"},
					{title: "Asking Without Pressure", summary: "Propose coffee so it feels easy to say yes.", drillLabel: "Moving Off the App", scenario: "app-to-text"},
					{title: "Handling a Maybe", summary: "Graceful responses to hesitation.", drillLabel: "Dealing With Skepticism", scenario: "skepticism"},
				},
			},
			{
				title:       "Module 3 — Making Low-Pressure Plans",
				description: "Suggest coffee or drinks cleanly without becoming a 4-week text pen-pal.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Coffee Is the New Dinner", summary: "Small, specific, easy-to-accept plans.", drillLabel: "Moving Off the App", scenario: "app-to-text"},
					{title: "Two Dates Max Before Meeting", summary: "Avoid the endless pen-pal trap.", drillLabel: "Banter to Invitation", scenario: "banter-to-invitation"},
					{title: "Rescheduling Gracefully", summary: "Life happens — stay warm through changes.", drillLabel: "Repairing an Awkward Message", scenario: "repair-awkward"},
				},
			},
			{
				title:       "Module 4 — Boundaries & Past Chapters",
				description: "Mention divorces, adult kids, or past loss lightly without heavy emotional dumping.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Your Story in One Sentence", summary: "Share history lightly, when asked.", drillLabel: "Dealing With Skepticism", scenario: "skepticism"},
					{title: "Kind Honesty About Dealbreakers", summary: "Set boundaries warmly.", drillLabel: "Setting a Boundary Lightly", scenario: "boundary-light"},
					{title: "Ending Kindly", summary: "Close threads without ghosting.", drillLabel: "Exiting Gracefully", scenario: "exit-gracefully"},
				},
			},
		},
	},
	"business-communication": {
		pageFile: "curriculum.html", title: "From Weak Outreach to High-Impact Influence",
		courseName: "The Executive & Sales Communication Playbook", priceLabel: "$147", ctaURL: "/course/business-communication",
		guarantee: "ROI-backed: hold your rates, reclaim your evenings, or get a full refund within 30 days.",
		modules: []struct {
			title       string
			description string
			lessons     []struct {
				title      string
				summary    string
				drillLabel string
				scenario   string
			}
		}{
			{
				title:       "Module 1 — High-Signal Cold Outreach & Follow-Ups",
				description: "Write emails and DMs that get opened and answered by executives.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Kill the Apology Opener", summary: "'Following up on X' beats 'sorry to bother you'.", drillLabel: "Price Objection Roleplay", scenario: "price-objection"},
					{title: "Follow-Ups That Get Answers", summary: "Give a reason and a deadline.", drillLabel: "Price Objection Roleplay", scenario: "price-objection"},
					{title: "The BLUF Method", summary: "Bottom line up front, then three bullets.", drillLabel: "Review Board Drill", scenario: "skepticism"},
				},
			},
			{
				title:       "Module 2 — Objection Handling & Rate Defense",
				description: "Negotiate prices and hold your ground confidently.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "'You're Too Expensive'", summary: "Re-anchor on ROI and trade-offs.", drillLabel: "Handling Price Objections", scenario: "price-objection"},
					{title: "Discounts Teach Clients to Push", summary: "What folding really costs you.", drillLabel: "Handling Price Objections", scenario: "price-objection"},
					{title: "Evidence Beats Adjectives", summary: "Prove value with specifics.", drillLabel: "Evidence & Hard Questions", scenario: "skepticism"},
				},
			},
			{
				title:       "Module 3 — Boundary Setting with Bosses & Clients",
				description: "Manage scope creep, late-night pings, and unreasonable deadlines without burning bridges.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Warm Firmness Scripts", summary: "'Off the clock until Monday' — said well.", drillLabel: "Setting Boundaries", scenario: "boundary-light"},
					{title: "Scope Creep, Meet Scope Answer", summary: "Redirect extra work into new scope.", drillLabel: "Boundary Practice", scenario: "boundary-light"},
					{title: "Saying No Up the Chain", summary: "Push back without career damage.", drillLabel: "Boundary Practice", scenario: "boundary-light"},
				},
			},
			{
				title:       "Module 4 — Concise Executive Summaries & Review Boards",
				description: "Master pitch structures for formal reviewers — chairs, skeptics, and process reviewers.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Executive-Ready Summaries", summary: "One paragraph a CEO will actually read.", drillLabel: "Formal Review Drill", scenario: "skepticism"},
					{title: "Surviving the Skeptic", summary: "Answer hard questions with evidence.", drillLabel: "Skeptic Board Drill", scenario: "skepticism"},
					{title: "Process Questions, Clean Answers", summary: "Give reviewers what they need to approve.", drillLabel: "Process Review Drill", scenario: "skepticism"},
				},
			},
		},
	},
	"de-escalation": {
		pageFile: "curriculum.html", title: "From Reaction to Resolution",
		courseName: "The High-Conflict & Co-Parenting Playbook", priceLabel: "$97", ctaURL: "/course/de-escalation",
		guarantee: "Grounded, step-by-step, and judgment-free — practice on personas so you never have to rehearse on your family.",
		modules: []struct {
			title       string
			description string
			lessons     []struct {
				title      string
				summary    string
				drillLabel string
				scenario   string
			}
		}{
			{
				title:       "Module 1 — Spotting the Bait & Nervous System Reset",
				description: "How to pause, breathe, and identify emotional triggers before your fingers hit the keyboard.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Name the Bait", summary: "The four bait patterns and how to spot them instantly.", drillLabel: "Defusing Accusations", scenario: "emotional-bait"},
					{title: "The 10-Minute Rule", summary: "Never reply to hostility within 10 minutes.", drillLabel: "Emotional Bait Drill", scenario: "emotional-bait"},
					{title: "Facts vs. Feelings", summary: "Separate logistics from provocation.", drillLabel: "Logistics Only Drill", scenario: "emotional-bait"},
				},
			},
			{
				title:       "Module 2 — Mastering the BIFF Protocol",
				description: "Write Brief, Informative, Friendly, Firm messages that leave zero room for arguments.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "BIFF Anatomy", summary: "Four words that change everything.", drillLabel: "BIFF Practice", scenario: "emotional-bait"},
					{title: "The 3-Sentence Ceiling", summary: "If it's longer, it's bait-feeding.", drillLabel: "BIFF Practice", scenario: "emotional-bait"},
					{title: "Friendly Without Warmth", summary: "Courteous close without opening doors to argument.", drillLabel: "Defusing Accusations", scenario: "emotional-bait"},
				},
			},
			{
				title:       "Module 3 — Ironclad Logistical Boundaries",
				description: "Manage schedule changes, financial requests, and late-night ambushes cleanly.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The 11 PM Ambush", summary: "Non-urgent demands at night get morning answers.", drillLabel: "Boundary Under Fire", scenario: "emotional-bait"},
					{title: "Schedule Changes on Your Terms", summary: "Confirm, don't negotiate endlessly.", drillLabel: "Logistics Only Drill", scenario: "emotional-bait"},
					{title: "Money Requests by Text", summary: "Route financial asks into structured channels.", drillLabel: "Boundary Under Fire", scenario: "emotional-bait"},
				},
			},
			{
				title:       "Module 4 — Parallel Communication & Record-Keeping",
				description: "Maintain professional, court-ready text histories while protecting your mental health.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Write Like It's Readable in Court", summary: "Every message is a record — make it clean.", drillLabel: "BIFF Practice", scenario: "emotional-bait"},
					{title: "Parallel Parenting Text Habits", summary: "Communicate without emotional entanglement.", drillLabel: "Emotional Bait Drill", scenario: "emotional-bait"},
					{title: "Protecting Your Peace Long-Term", summary: "Habits that keep cortisol low for good.", drillLabel: "Defusing Accusations", scenario: "emotional-bait"},
				},
			},
		},
	},
	"boundaries": {
		pageFile: "curriculum.html", title: "Reclaim Your Time: Say No Without Explaining Yourself",
		courseName: "The Boundaries & Guilt-Free \"No\" Playbook", priceLabel: "$97", ctaURL: "/course/boundaries",
		guarantee: "Liberating and practical — every framework is rehearsed against a real persona until it feels natural.",
		modules: []struct {
			title       string
			description string
			lessons     []struct {
				title      string
				summary    string
				drillLabel string
				scenario   string
			}
		}{
			{
				title:       "Module 1 — Ditching the Apology Reflex",
				description: "Why you automatically feel guilty saying no, and how to rewrite your default script.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Where Guilt Comes From", summary: "The people-pleasing loop, explained.", drillLabel: "Refusing Without Excuses", scenario: "decline-favor"},
					{title: "Sorry Is Not Punctuation", summary: "Cutting reflex apologies from refusals.", drillLabel: "Decline Favor Drill", scenario: "decline-favor"},
					{title: "Your Default No Scripts", summary: "Three refusals you can send half-asleep.", drillLabel: "Guilt-Free No Drill", scenario: "decline-favor"},
				},
			},
			{
				title:       "Module 2 — The Art of the Clean, Warm Refusal",
				description: "Master 5 core \"No\" frameworks that feel warm but leave zero room for negotiation.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The Clean No", summary: "\"I won't be able to make it this time.\" Done.", drillLabel: "Refusing Without Excuses", scenario: "decline-favor"},
					{title: "No Excuse Needed", summary: "\"I have a prior commitment\" is a complete sentence.", drillLabel: "Decline Favor Drill", scenario: "decline-favor"},
					{title: "Warmth Without Waffle", summary: "Kind closes that don't reopen the ask.", drillLabel: "Guilt-Free No Drill", scenario: "decline-favor"},
				},
			},
			{
				title:       "Module 3 — Handling Pushback & Guilt-Trips",
				description: "What to do when people push back, ask \"Why not?\", or try to make you feel bad.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The Broken Record", summary: "Repeat warmly; never re-litigate.", drillLabel: "Handling Pushback", scenario: "boundary-light"},
					{title: "\"Why Not?\" Answers That End It", summary: "Deflect curiosity without justifying.", drillLabel: "Boundary Lightly Drill", scenario: "boundary-light"},
					{title: "When They Sulk", summary: "Their disappointment is not your emergency.", drillLabel: "Boundary Practice", scenario: "boundary-light"},
				},
			},
			{
				title:       "Module 4 — Protecting Energy in Work & Family Life",
				description: "Firm boundaries with demanding bosses, clients, adult family members, and persistent friends.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Off the Clock Until Monday", summary: "Weekend work requests handled cleanly.", drillLabel: "Client Boundary Drill", scenario: "boundary-light"},
					{title: "Family Guilt-Trips", summary: "Loving limits with people you can't fire.", drillLabel: "Boundary Practice", scenario: "boundary-light"},
					{title: "The Standing Boundary", summary: "Set once, reference forever.", drillLabel: "Setting Boundaries", scenario: "boundary-light"},
				},
			},
		},
	},
	"cold-dm": {
		pageFile: "curriculum.html", title: "From Ignored DM to Unlocked Network",
		courseName: "The High-Value Cold DM & Networking Playbook", priceLabel: "$97", ctaURL: "/course/cold-dm",
		guarantee: "Career-accelerating and tactical — every lesson pairs with a live outreach rehearsal.",
		modules: []struct {
			title       string
			description string
			lessons     []struct {
				title      string
				summary    string
				drillLabel string
				scenario   string
			}
		}{
			{
				title:       "Module 1 — The Anatomy of a High-Signal Opener",
				description: "Research busy targets and craft 2-sentence openers that command attention.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The Specific Hook", summary: "Reference their work with real specificity.", drillLabel: "Reaching Out to Busy Executives", scenario: "cold-outreach"},
					{title: "Lead With the Result", summary: "Applied-it-and-here's-what-happened beats praise.", drillLabel: "Cold DM Drill", scenario: "cold-outreach"},
					{title: "Two Sentences Max", summary: "Brevity is the respect signal.", drillLabel: "Executive DM Drill", scenario: "cold-outreach"},
				},
			},
			{
				title:       "Module 2 — Giving Value Before Asking for Value",
				description: "Offer insights, introductions, or case studies that make replying a no-brainer.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The Case-Study Offer", summary: "Give them something worth a reply.", drillLabel: "Soft Offer Drill", scenario: "cold-outreach"},
					{title: "Introductions as Currency", summary: "Connect two people, earn one ally.", drillLabel: "Networking Drill", scenario: "cold-outreach"},
					{title: "No-Strings Framing", summary: "Remove obligation; invite curiosity.", drillLabel: "Cold DM Drill", scenario: "cold-outreach"},
				},
			},
			{
				title:       "Module 3 — The Frictionless Ask & Call Transition",
				description: "Move from warm thread to call, interview, or deal meeting naturally.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Reading Green Lights", summary: "When they reply twice, they're interested.", drillLabel: "Busy Executive Drill", scenario: "cold-outreach"},
					{title: "The Calendar Micro-Ask", summary: "15 minutes, specific slots, zero pressure.", drillLabel: "Call Transition Drill", scenario: "price-objection"},
					{title: "Podcast & Interview Pitches", summary: "Pitch value, not your need for exposure.", drillLabel: "Pitch Drill", scenario: "cold-outreach"},
				},
			},
			{
				title:       "Module 4 — The Art of the Polite Follow-Up",
				description: "Follow up on unread messages without sounding desperate or annoying.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The 5-Day Value Drop", summary: "New value beats 'just bumping this'.", drillLabel: "Follow-Up Drill", scenario: "cold-outreach"},
					{title: "The Two-Follow-Up Ceiling", summary: "Persistence has a professional limit.", drillLabel: "Cold DM Drill", scenario: "cold-outreach"},
					{title: "Graceful Exits Open Doors Later", summary: "Leave warm; doors reopen.", drillLabel: "Exit Gracefully Drill", scenario: "exit-gracefully"},
				},
			},
		},
	},
	"conversational-nuance": {
		pageFile: "curriculum.html", title: "Master Casual English: Text Like a Local",
		courseName: "The Conversational Nuance & Casual English Playbook", priceLabel: "$97", ctaURL: "/course/conversational-nuance",
		guarantee: "Culturally empowering and step-by-step — rehearse subtext until it feels like your first language.",
		modules: []struct {
			title       string
			description string
			lessons     []struct {
				title      string
				summary    string
				drillLabel string
				scenario   string
			}
		}{
			{
				title:       "Module 1 — Punctuation, Emojis & Tone Calibration",
				description: "Why ok. sounds angry, why ok! sounds friendly, and how to use emojis naturally.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "The Hostile Period", summary: "Punctuation as emotional tone.", drillLabel: "Matching Casual Energy", scenario: "playful-teasing"},
					{title: "Emoji Fluency", summary: "Which smileys warm, which cringe.", drillLabel: "Casual Reply Drill", scenario: "warm-reply"},
					{title: "Exclamation = Smiling", summary: "Modern warmth markers decoded.", drillLabel: "Casual Energy Drill", scenario: "playful-teasing"},
				},
			},
			{
				title:       "Module 2 — Decoding Western Banter & Sarcasm",
				description: "Spot friendly teasing, avoid taking jokes literally, send witty comebacks.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Teasing Is Affection", summary: "Why natives tease people they like.", drillLabel: "Banter Panic Drill", scenario: "playful-teasing"},
					{title: "Play Along, Don't Explain", summary: "Self-deprecating comebacks that land.", drillLabel: "Witty Comeback Drill", scenario: "playful-teasing"},
					{title: "Sarcasm Radar", summary: "Tone cues hidden in casual phrasing.", drillLabel: "Subtext Drill", scenario: "dry-response"},
				},
			},
			{
				title:       "Module 3 — Idioms, Slang & Casual Abbreviations",
				description: "Decode lol, no worries, all good, bet, and down for whatever in context.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Polite vs. Actually Happy", summary: "What 'no worries!' really signals.", drillLabel: "Idiom Drill", scenario: "good-question"},
					{title: "lol Is Not Laughing", summary: "Softeners and their real meanings.", drillLabel: "Slang Drill", scenario: "banter-to-invitation"},
					{title: "'Bet' and 'Down'", summary: "Agreement slang decoded.", drillLabel: "Plans Drill", scenario: "banter-to-invitation"},
				},
			},
			{
				title:       "Module 4 — Group Chats & Casual Workplace Slack",
				description: "Navigate banter with coworkers, friends, and dates without sounding formal.",
				lessons: []struct {
					title      string
					summary    string
					drillLabel string
					scenario   string
				}{
					{title: "Slack Casual, Not Sloppy", summary: "Friendly-but-professional tone calibration.", drillLabel: "Workplace Banter Drill", scenario: "good-question"},
					{title: "Group Chat Entry & Exit", summary: "Jumping in without awkwardness.", drillLabel: "Social Drill", scenario: "playful-teasing"},
					{title: "Formal → Natural Rewrites", summary: "Transform stiff texts in one pass.", drillLabel: "Rewrite Drill", scenario: "repair-awkward"},
				},
			},
		},
	},
}

// curriculumHandler renders a track's curriculum page, resolving drill
// scenario slugs into live deep-link URLs.
func curriculumHandler(app core.App, trackID string) func(e *core.RequestEvent) error {
	def := curricula[trackID]
	return func(e *core.RequestEvent) error {
		view := CurriculumView{
			Title: def.title, Content: "curriculum", User: GetAuthRecord(e, app),
			TrackID:    trackID,
			CourseName: def.courseName, PriceLabel: def.priceLabel, CTAURL: def.ctaURL, Guarantee: def.guarantee,
		}
		for _, m := range def.modules {
			module := CurriculumModule{Title: m.title, Description: m.description}
			for _, l := range m.lessons {
				lesson := CurriculumLesson{Title: l.title, Summary: l.summary, DrillLabel: l.drillLabel}
				if l.scenario != "" {
					if scenario, err := app.FindFirstRecordByFilter("scenarios", "slug = {:slug} && status = 'active'", map[string]any{"slug": l.scenario}); err == nil {
						lesson.DrillURL = "/session/new?scenario=" + scenario.Id
					}
				}
				if lesson.DrillURL == "" {
					lesson.DrillURL = "/register"
				}
				module.Lessons = append(module.Lessons, lesson)
			}
			view.Modules = append(view.Modules, module)
		}
		return RenderPage(e, def.pageFile, &view)
	}
}

// --- Guides (shared data-driven template) ---

var guideDefs = map[string]struct {
	title      string
	toggleFrom string
	toggleTo   string
	rows       []GuideRow
}{
	"etiquette": {
		title: "The Modern Texting Decoder Ring", toggleFrom: "Traditional Courting", toggleTo: "Modern Standard",
		rows: []GuideRow{
			{AntiPattern: "Call after 7 PM to speak directly", BetterMove: "Send a quick \"Free to chat?\" text first", Psychology: "Phone calls interrupt active schedules; texting checks availability gently."},
			{AntiPattern: "Write detailed, letter-style messages", BetterMove: "Keep messages to 1–3 short sentences", Psychology: "Mobile screens favor bite-sized, conversational exchanges."},
			{AntiPattern: "Wait 3 days to show you aren't eager", BetterMove: "Reply when you see it (within reason)", Psychology: "Artificial delays feel like games; warmth and momentum build trust faster."},
			{AntiPattern: "Use formal sign-offs (\"Sincerely\")", BetterMove: "End with a warm emoji or natural sign-off", Psychology: "Formal sign-offs sound like a business contract in SMS."},
		},
	},
	"vibe-check": {
		title: "The Texting Anti-Pattern Field Guide", toggleFrom: "Cringe Mode", toggleTo: "High-Signal Mode",
		rows: []GuideRow{
			{AntiPattern: "The Interviewer: rapid-fire generic questions", BetterMove: "Statement + Hook: share an observation or hot take", Psychology: "Questions feel like work; statements give them an easy entry point to banter."},
			{AntiPattern: "The Vague Invite: \"We should hang out sometime!\"", BetterMove: "Specific Invitation: \"Coffee at [Place] on Thursday?\"", Psychology: "Vague invites force them to plan; specific invites show low-pressure confidence."},
			{AntiPattern: "The Apology Wall: long excuses for a 4-hour reply gap", BetterMove: "Brief Pivot: address the delay in 5 words and redirect", Psychology: "Over-explaining projects anxiety; brief pivots keep the vibe light."},
			{AntiPattern: "Folding Under Banter: getting serious when teased", BetterMove: "Playing Along: agree and escalate the joke playfully", Psychology: "Teasing is a confidence test; folding shuts down the playful tension."},
		},
	},
	"business-etiquette": {
		title: "The Workplace Communication Anti-Pattern Guide", toggleFrom: "Amateur Mode", toggleTo: "Executive Mode",
		rows: []GuideRow{
			{AntiPattern: "The Apology Opener: \"Sorry to bother you, but...\"", BetterMove: "Direct Context: \"Following up on [Project]...\"", Psychology: "Apologies project guilt; direct openers show you respect their time."},
			{AntiPattern: "Instant Discounting at the first hesitation", BetterMove: "Value Framing: re-anchor on ROI and trade-offs", Psychology: "Discounting proves your price was inflated; ROI framing builds trust."},
			{AntiPattern: "The Slack Novel: 5 dense paragraphs on a minor issue", BetterMove: "BLUF Method: Bottom Line Up Front + 3 bullets", Psychology: "Busy decision-makers scan; structured brevity speeds up sign-offs."},
			{AntiPattern: "Passive Boundary: \"I guess I can look at this over the weekend...\"", BetterMove: "Warm Firmness: \"I'm off the clock until Monday, but I'll prioritize this first thing.\"", Psychology: "Soft boundaries get exploited; warm firmness earns long-term respect."},
		},
	},
	"de-escalation-guide": {
		title: "The High-Conflict Texting Decoder & BIFF Guide", toggleFrom: "Defensive Reaction", toggleTo: "BIFF Master",
		rows: []GuideRow{
			{AntiPattern: "Accusation of Neglect: \"You never care about what I need.\"", BetterMove: "Informative Fact: \"The requested document was emailed at 2:00 PM.\"", Psychology: "Refuses the emotional argument; anchors purely on verifiable facts."},
			{AntiPattern: "The Novel: 4 paragraphs of past grievances", BetterMove: "Brief Statement: \"Received. I will review and reply by Friday.\"", Psychology: "Denies them an audience for their rant without being rude."},
			{AntiPattern: "Demand for Explanation: \"Why did you do that?!\"", BetterMove: "Firm Boundary: \"That decision is complete. The schedule stands.\"", Psychology: "Closes the loop; stops you from over-explaining or seeking approval."},
			{AntiPattern: "Sarcastic Jab: \"Must be nice to have so much free time.\"", BetterMove: "Friendly Close: \"Hope you have a good weekend. Thanks.\"", Psychology: "Warm brevity neutralizes snark and leaves no room for retaliation."},
		},
	},
	"boundaries-guide": {
		title: "The Guilt-Free Boundary Decoder & Pattern Guide", toggleFrom: "Anxious Reaction", toggleTo: "Boundary Master",
		rows: []GuideRow{
			{AntiPattern: "The Over-Apology: \"I'm SO sorry, I feel so awful about this!\"", BetterMove: "Clean Refusal: \"I won't be able to make it this time.\"", Psychology: "Over-apologizing invites pushback; clean statements project calm authority."},
			{AntiPattern: "The Elaborate Lie: fabricating complex excuses", BetterMove: "Simple Boundary: \"I have a prior commitment.\" (or no excuse)", Psychology: "Excuses invite people to solve your problem; simple boundaries close the loop."},
			{AntiPattern: "The Soft \"Maybe\": \"Maybe! Let me see if I can free up time...\"", BetterMove: "Direct Decline: \"I'm a no for this, but thanks for asking!\"", Psychology: "Maybes create false hope; immediate clarity is actually the kindest choice."},
			{AntiPattern: "The Novel: 5 lines justifying why you need rest", BetterMove: "Brief Warmth: \"My schedule is full this week. Hope it goes great!\"", Psychology: "Over-explaining looks like a defense; brief warmth shows you value your own time."},
		},
	},
	"cold-dm-guide": {
		title: "The Cold Outreach Anti-Pattern & High-Signal Guide", toggleFrom: "Spammy Pitch", toggleTo: "High-Signal Hook",
		rows: []GuideRow{
			{AntiPattern: "The Vague Ask: \"Can I pick your brain for 15 mins?\"", BetterMove: "The Specific Hook: \"Loved your point on X—applied it to Y with Z result.\"", Psychology: "Vague asks feel like unpaid work; specific results prove you take action."},
			{AntiPattern: "The Life Story: writing a 5-paragraph bio", BetterMove: "The 2-Sentence Punch: short context + frictionless offer", Psychology: "Busy people scan; brevity respects their attention span."},
			{AntiPattern: "The Immediate Ask: requesting a call on message 1", BetterMove: "The Soft Offer: share a helpful resource, no obligation", Psychology: "Lowers the commitment bar and lets them opt in comfortably."},
			{AntiPattern: "The Ghosting Surrender: giving up when ignored", BetterMove: "The Value Follow-Up: drop a relevant article 5 days later", Psychology: "Persistent professionalism without sounding needy or pushy."},
		},
	},
	"conversational-nuance-guide": {
		title: "The Western Texting Subtext & Tone Guide", toggleFrom: "Textbook Mode", toggleTo: "Natural Native Mode",
		rows: []GuideRow{
			{AntiPattern: "Full-Stop Endings: \"I will be there.\"", BetterMove: "Warm Exclamation: \"I'll be there!\"", Psychology: "Exclamation points in text equal warmth and friendliness, not shouting."},
			{AntiPattern: "Formal Agreement: \"That is acceptable.\"", BetterMove: "Casual Confirmation: \"Sounds good!\" or \"Works for me!\"", Psychology: "Short formal phrases feel like legal contracts in SMS exchanges."},
			{AntiPattern: "Serious Defense: explaining why a joke isn't true", BetterMove: "Self-Deprecating Banter: playing along with the joke", Psychology: "Friendly teasing is affection; playing along shows social confidence."},
			{AntiPattern: "Over-Polite Refusal: \"I must decline due to...\"", BetterMove: "Light Raincheck: \"Can't make it today, but next time for sure!\"", Psychology: "Brief casual refusals feel natural; long explanations project awkwardness."},
		},
	},
}

// guideHandler serves a data-driven anti-pattern decoder guide.
func guideHandler(app core.App, trackID string) func(e *core.RequestEvent) error {
	def := guideDefs[trackID]
	return func(e *core.RequestEvent) error {
		view := GuideView{
			Title:      def.title,
			Content:    "guide",
			User:       GetAuthRecord(e, app),
			ToggleFrom: def.toggleFrom,
			ToggleTo:   def.toggleTo,
			Rows:       def.rows,
		}
		return RenderPage(e, "guide.html", &view)
	}
}

// --- Stories ---

var storyTracks = map[string]StoriesView{
	"second-chapter": {
		Heading: "Real People, Real Dates, Zero Text Anxiety",
		Testimonials: []StoryCard{
			{Name: "Robert (62, Divorced)", Quote: "I was terrified of texting after 30 years of marriage. The Dojo let me make my awkward mistakes with AI personas first. Now I'm 4 dates in with someone wonderful.", Before: "Thanks.", After: "Loved catching up today Evelyn! Let's get coffee again later this week 😊", StatLabel: "Dates booked in first month", StatValue: "4"},
			{Name: "Eileen (55, Widowed)", Quote: "I didn't realize ending my texts with periods made me sound angry! Once I practiced matching energy in the simulator, my conversations completely opened up.", Before: "That would be fine. I am free Thursday.", After: "Thursday sounds lovely! 😊 What time works for you?", StatLabel: "Replies per conversation", StatValue: "3× more"},
		},
	},
	"modern-dating": {
		Heading: "From Ghosted Threads to Booked Dates",
		Testimonials: []StoryCard{
			{Name: "Alex (24, Software Engineer)", Quote: "I used to overthink every text for 20 minutes and end up sending boring questions. Running 10 drills in the Dojo gave me the muscle memory to just text naturally.", Before: "Heyyy how's your week going? Anything fun planned?", After: "You definitely look like someone who orders espresso martinis at 2 PM on a Tuesday. Tell me I'm wrong.", StatLabel: "Reply rate after 10 drills", StatValue: "+64%"},
			{Name: "Maya (28, Designer)", Quote: "I always got stuck in 3-week text pen-pal situations. The 'Banter-to-Invitation' module showed me exactly how to transition to meeting up.", Before: "We should hang out sometime!", After: "Coffee at Riverside Roasters on Thursday? They have the oat flat white you'd judge me for ordering.", StatLabel: "Weeks from match to date", StatValue: "3 → 0.5"},
		},
	},
	"business-communication": {
		Heading: "Real Professionals, Closed Deals, Faster Promotions",
		Testimonials: []StoryCard{
			{Name: "David (32, Freelance Design Director)", Quote: "I used to panic whenever a client pushed back on price and immediately offer a 20% discount. Practicing with the Skeptic persona gave me the framework to hold my rates. I closed my last two proposals at full price.", Before: "Sorry to bother you! I could maybe do 20% off if that helps...", After: "The quote reflects the dedicated senior team on your account. If budget is the constraint, we can trim phase 2 scope — but the rate is the rate.", StatLabel: "Rate retained on last proposals", StatValue: "+$12,000"},
			{Name: "Samantha (29, Senior Project Manager)", Quote: "My Slack messages used to be novels and people constantly talked over me in threads. The Dojo taught me how to write short, high-authority updates. My Director literally complimented my clarity last week.", Before: "Hey! Sorry, quick question — no worries if not, but I guess I could look at the deployment this weekend if you need? Only if it's helpful though!!", After: "Deployment is blocked on sign-off. I can action it Monday AM if I have approval by 5 PM today.", StatLabel: "Hours saved per week", StatValue: "4"},
		},
	},
	"de-escalation": {
		Heading: "Reclaimed Peace & Conflict-Free Communication",
		Testimonials: []StoryCard{
			{Name: "Karen (42, Co-parent of 2)", Quote: "I used to spend my entire Sunday night arguing via text over pick-up times. Learning the BIFF method in the Dojo cut our texting volume by 80%. I finally have my weekends back.", Before: "I can't believe you're accusing me of being late again! You were late last Tuesday and I didn't make a scene about it...", After: "Pick-up is confirmed for 5:00 PM at the library as scheduled. See you then.", StatLabel: "Texting volume with ex", StatValue: "-80%"},
			{Name: "Mark (38, Managing Family Boundaries)", Quote: "My family used to guilt-trip me constantly over text. Practicing firm, friendly refusals in the simulator gave me the confidence to set real boundaries without feeling like a bad person.", Before: "I feel so bad, maybe I can come after all, I'll just rearrange everything...", After: "I won't make it Sunday, but I hope it's a great day. Thanks for thinking of me!", StatLabel: "Fights in last 6 months", StatValue: "0"},
		},
	},
	"boundaries": {
		Heading: "Reclaimed Time, Zero Guilt & Deeper Respect",
		Testimonials: []StoryCard{
			{Name: "Elena (34, Freelance Designer)", Quote: "I used to panic every time a client asked for 'quick weekend tweaks' and write long apologies. Practicing in the simulator gave me the muscle memory to just text 'I'm off the clock until Monday.' Nobody got mad—they actually respected me more.", Before: "So sorry!! I might be able to squeeze in a few tweaks Saturday between things, I feel terrible leaving it...", After: "I'm off the clock until Monday — I'll take care of it first thing then. Enjoy your weekend!", StatLabel: "Free hours reclaimed weekly", StatValue: "+8"},
			{Name: "Marcus (29, Self-Proclaimed People-Pleaser)", Quote: "I used to say yes to every social event out of fear, then dread going all week. Learning the clean refusal cut my social burnout in half. I have my weekends back.", Before: "Maybe! Let me check my calendar... (proceeds to panic for 3 days)", After: "I'm a no for this one, but thanks so much for asking! Have fun 🎉", StatLabel: "Social burnout", StatValue: "-50%"},
		},
	},
	"cold-dm": {
		Heading: "Real Doors Opened, Real Mentors Unlocked",
		Testimonials: []StoryCard{
			{Name: "Jason (26, Founder)", Quote: "I used to send 50 long LinkedIn messages a week and get zero replies. The 'High-Signal Hook' lesson completely changed my approach. I landed 3 podcast interviews with industry leaders in my first month using the Dojo.", Before: "Hi! Big fan. Would love to jump on a quick 30-min call to pick your brain sometime?", After: "Your point on SDR compensation changed how we hire. Cut ramp time 50% — want the 1-page breakdown?", StatLabel: "Reply rate", StatValue: "4% ➔ 42%"},
			{Name: "Samantha (29, Freelance Strategist)", Quote: "I was terrified of reaching out to top creative directors. Practicing in the simulator showed me how to pitch my work in 2 sentences. I turned a cold Instagram DM into a $15,000 project contract.", Before: "Hi!! I'm a huge admirer of your studio's work. A bit about me and my 6 years of experience...", After: "Your rebrand for Harbor & Co was brilliant. I helped their competitor lift signups 3× — happy to send the case study.", StatLabel: "Contract closed from one DM", StatValue: "$15k"},
		},
	},
	"conversational-nuance": {
		Heading: "From Formal Emails to Effortless Social Connections",
		Testimonials: []StoryCard{
			{Name: "Marco (31, Software Engineer & Expat)", Quote: "My English was fluent, but my Slack messages sounded like legal notices. Learning texting subtext in the Dojo helped me connect with my team on a real, friendly level. Work feels so much more relaxed now.", Before: "I have received your invitation. I shall attend the team lunch as requested. Thank you.", After: "Ooh team lunch, count me in! 🎉 See you there", StatLabel: "Texting confidence", StatValue: "30% ➔ 95%"},
			{Name: "Yuki (27, Marketing Specialist)", Quote: "I used to panic whenever someone teased me over text because I didn't know if they were mad. Practicing banter in the simulator showed me it was just friendly play. Now I love texting!", Before: "I am sorry if my answer disappointed you. That was not my intention at all.", After: "Hahaha okay okay, I walked right into that one 😂 fair!", StatLabel: "Tone anxiety", StatValue: "0"},
		},
	},
}

func storiesHandler(app core.App, trackID string) func(e *core.RequestEvent) error {
	base := storyTracks[trackID]
	titles := map[string]string{
		"second-chapter":         "Real People, Real Dates, Zero Text Anxiety",
		"modern-dating":          "From Ghosted Threads to Booked Dates",
		"business-communication": "Real Professionals, Closed Deals, Faster Promotions",
	}
	return func(e *core.RequestEvent) error {
		view := base
		view.Title = titles[trackID]
		view.Content = "stories"
		view.TrackID = trackID
		view.User = GetAuthRecord(e, app)
		return RenderPage(e, "stories.html", &view)
	}
}
