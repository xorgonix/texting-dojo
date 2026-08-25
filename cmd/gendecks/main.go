// Command gendecks generates the Reveal.js presentations in docs/ from the
// slide data below. Run: go run ./cmd/gendecks
package main

import (
	"fmt"
	"os"
	"strings"
)

type slide struct {
	title string
	body  string // raw HTML fragments (p, ul, div)
}

func h2(s string) string { return "<h3 style='color:#60a5fa'>" + s + "</h3>" }
func card(inner string) string {
	return `<div class="scenario-card">` + inner + `</div>`
}
func grid(items []string) string {
	var b strings.Builder
	b.WriteString(`<div style="display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;margin-top:1em;">`)
	for _, i := range items {
		b.WriteString(card(i))
	}
	b.WriteString(`</div>`)
	return b.String()
}
func bullets(items []string) string {
	var b strings.Builder
	b.WriteString("<ul>")
	for _, i := range items {
		b.WriteString(`<li class="fragment">` + i + "</li>")
	}
	b.WriteString("</ul>")
	return b.String()
}

type deck struct {
	file    string
	course  string
	tagline string
	slides  []slide
}

var decks = []deck{
	{
		file: "presentation-second-chapter.html", course: "The Second Chapter Playbook",
		tagline: "Modern Dating for Re-Enterers",
		slides: []slide{
			{title: "The World Changed. Your Charm Didn't.", body: `<p class="fragment">Re-entering dating after years away? Modern texting feels like a secret code.</p>
<p class="fragment">This playbook teaches the unwritten rules — and lets you practice them in a zero-risk sandbox.</p>
<p class="small fragment fade-in">$97 · video lessons + AI simulator drills · 30-day guarantee</p>`},
			{title: "Then vs. Now", body: grid([]string{
				"<strong>The Unannounced Phone Call</strong><br/>Calling out of the blue now feels like a fire alarm.",
				"<strong>The Full Stop Threat</strong><br/>\"Thanks.\" reads as furious to modern eyes.",
				"<strong>The 2-Day Silence</strong><br/>Usually means traffic or lost glasses — not dislike.",
				"<strong>The Emoji Mystery</strong><br/>Warm, flirty, or cringe? We decode them all.",
			})},
			{title: "Meet Your Practice Partners", body: grid([]string{
				"<strong>Evelyn</strong> — vibrant, active, wonderful at coffee ☕",
				"<strong>Arthur</strong> — thoughtful, cautious, opens up with patience",
				"<strong>Diane</strong> — direct, witty, allergic to games",
			}) + `<p class="small fragment" style="margin-top:1em;">Personas who appreciate sincerity over slick one-liners.</p>`},
			{title: "The Vibe Translator", body: `<div class="fragment">` + card("<strong>1998 Formal:</strong><br/><em>\"Dear Evelyn, it was an absolute pleasure sharing espresso with you. I would be honored to converse again.\"</em>") + `</div>
<div class="fragment" style="margin-top:12px;">` + card("<strong>Today's Warm Casual:</strong><br/><em>\"Loved catching up today Evelyn! Let's get coffee again later this week 😊\"</em>") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Interactive slider on the landing page morphs between the two — watch Persona Comfort rise from 30% to 90%.</p>`},
			{title: "60-Second Drill: Moving Off the App", body: bullets([]string{
				"You matched with <strong>Evelyn</strong> and exchanged three friendly messages.",
				"Goal: move to direct text and suggest casual coffee — no pressure.",
				"A live warmth gauge rises as your messages improve.",
				"After three turns: a blurred preview of her analysis, then an invitation inside.",
			})},
			{title: "Curriculum: Four Gentle Modules", body: bullets([]string{
				"Module 1 — Decoding the New Language (emoji, punctuation, tone)",
				"Module 2 — The App-to-Text Bridge (transition without sounding strange)",
				"Module 3 — Making Low-Pressure Plans (coffee is the new dinner)",
				"Module 4 — Boundaries & Past Chapters (light touch on heavy history)",
			})},
			{title: "Real People, Real Dates", body: grid([]string{
				"<strong>Robert (62)</strong>: \"Now I'm 4 dates in with someone wonderful.\"",
				"<strong>Eileen (55)</strong>: \"I didn't realize periods made me sound angry!\"",
			})},
			{title: "Your Second Chapter Starts Here", body: `<p class="fragment"><a href="/course/second-chapter">/course/second-chapter</a></p>
<p class="small fragment" style="margin-top:1em;">Free demo drill — no account needed. Take it at your pace.</p>`},
		},
	},
	{
		file: "presentation-modern-dating.html", course: "The Modern Dating Playbook",
		tagline: "Zero Ghosting, Real Chemistry",
		slides: []slide{
			{title: "Stop Losing Matches to Bad Texting.", body: `<p class="fragment">Turn dry \"wyd\" threads into effortless dates.</p>
<p class="fragment">Texting isn't a guessing game — it's an acquired skill built through muscle memory.</p>
<p class="small fragment fade-in">$97 · 4 modules · 12 paired simulator drills</p>`},
			{title: "The Texting Traps", body: grid([]string{
				"<strong>Silent Feedback Loop</strong> — matches vanish after 3 turns; you never learn why.",
				"<strong>Interviewer Trap</strong> — rapid-fire generic questions kill attraction.",
				"<strong>Banter Stall</strong> — 3 weeks of jokes, zero plans.",
				"<strong>Over-Analysis Spiral</strong> — 45 minutes drafting one sentence.",
			})},
			{title: "The Vibe Upgrade", body: `<div class="fragment">` + card("<strong>Low Signal:</strong><br/><em>\"Heyyy how's your week going? Anything fun planned?\"</em>") + `</div>
<div class="fragment" style="margin-top:12px;">` + card("<strong>Effortless Spark:</strong><br/><em>\"You definitely look like someone who orders espresso martinis at 2 PM on a Tuesday. Tell me I'm wrong.\"</em>") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Drag the landing-page slider — Curiosity jumps 3/10 → 8/10 in real time.</p>`},
			{title: "Dynamic Personas With Hidden States", body: bullets([]string{
				"<strong>Zoe</strong> — dry wit, tests whether you fold under banter",
				"<strong>Riley</strong> — high energy, chaos-friendly, melts for realness",
				"<strong>Liam</strong> — warm but vague; you'll learn specificity by necessity",
				"Instant debriefs score warmth, momentum, pressure, brevity",
			})},
			{title: "60-Second Drill: Recovering a Dry Reply", body: bullets([]string{
				"You asked Zoe about her weekend. She replied: <em>\"fine\"</em>",
				"Revive the thread without defensiveness or needy double-texts.",
				"Neon momentum gauge shifts amber → emerald as you improve.",
				"Turn 3 gate: her momentum hits 8/10 — she's hooked.",
			})},
			{title: "From First Match to First Date", body: grid([]string{
				"<strong>M1</strong> — Ditching Generic Openers",
				"<strong>M2</strong> — Banter & Playful Tension",
				"<strong>M3</strong> — The Seamless Transition",
				"<strong>M4</strong> — Reading Mixed Signals & Pacing",
			})},
			{title: "Ghosted No More", body: grid([]string{
				"<strong>Alex (24)</strong>: reply rate +64% after 10 drills.",
				"<strong>Maya (28)</strong>: match-to-date went from 3 weeks to half a week.",
			})},
			{title: "Start Drilling", body: `<p class="fragment"><a href="/course/modern-dating">/course/modern-dating</a> · demo at <a href="/demo/modern-dating">/demo/modern-dating</a></p>`},
		},
	},
	{
		file: "presentation-executive-communication.html", course: "The Executive & Sales Communication Playbook",
		tagline: "High-Leverage Messaging for Deals, Rates & Respect",
		slides: []slide{
			{title: "Stop Losing Clients and Promotions to Weak Messaging.", body: `<p class="fragment">Small tweaks in tone translate directly to revenue, promotions, and respect.</p>
<p class="fragment">Rehearse outreach, negotiations, and hard conversations before they cost you.</p>
<p class="small fragment fade-in">$147 · evidence-driven reviewer personas · ROI-backed</p>`},
			{title: "Professional Friction", body: grid([]string{
				"<strong>The Ghosted Follow-Up</strong> — \"just checking in\" gets buried.",
				"<strong>Over-Apologetic Weakness</strong> — qualifiers erode authority.",
				"<strong>Price Resistance Panic</strong> — folding the moment a client pushes back.",
				"<strong>The Slack Wall-of-Text</strong> — novels where summaries belong.",
			})},
			{title: "The Executive Polish", body: `<div class="fragment">` + card("<strong>Anxious:</strong><br/><em>\"Hi Sarah! Sorry to bother you… no rush at all!\"</em>") + `</div>
<div class="fragment" style="margin-top:12px;">` + card("<strong>Executive Authority:</strong><br/><em>\"Hi Sarah, following up on the Q3 proposal—let me know if you'd like to lock in Thursday's kickoff so we keep the timeline on track.\"</em>") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Respect & Confidence climb 3/10 → 9/10 as the slider moves.</p>`},
			{title: "Drill: Overcoming Price Resistance", body: bullets([]string{
				"Priya (Skeptic Reviewer): <em>\"Your quote came in 30% higher. Why shouldn't we go with them?\"</em>",
				"Reframe value without discounting your rate.",
				"Metallic respect gauge shifts red → emerald with each better answer.",
			})},
			{title: "The 4-Module Roadmap", body: grid([]string{
				"<strong>M1</strong> — High-Signal Cold Outreach & Follow-Ups",
				"<strong>M2</strong> — Objection Handling & Rate Defense",
				"<strong>M3</strong> — Boundary Setting with Bosses & Clients",
				"<strong>M4</strong> — Concise Executive Summaries & Review Boards",
			})},
			{title: "Closed Deals, Faster Promotions", body: grid([]string{
				"<strong>David (32)</strong>: closed last two proposals at full rate (+$12k retained).",
				"<strong>Samantha (29)</strong>: 4 hours/week saved; Director praised her clarity.",
			})},
			{title: "Command the Room (and the Thread)", body: `<p class="fragment"><a href="/course/business-communication">/course/business-communication</a> · demo at <a href="/demo/business-communication">/demo/business-communication</a></p>`},
		},
	},
	{
		file: "presentation-de-escalation.html", course: "The High-Conflict & Co-Parenting Playbook",
		tagline: "De-Escalate in Seconds",
		slides: []slide{
			{title: "Stop Letting Hostile Texts Ruin Your Day.", body: `<p class="fragment">Emotional bait isn't a crisis — it's a predictable puzzle.</p>
<p class="fragment">Solve it with zero emotional engagement, in a safe AI simulator first.</p>
<p class="small fragment fade-in">$97 · BIFF method training · judgment-free drills</p>`},
			{title: "The Toxic Texting Traps", body: grid([]string{
				"<strong>Paragraph Wall of Rage</strong> — a 300-word rehash of 2018.",
				"<strong>Emotional Bait</strong> — jabs engineered to make you defend yourself.",
				"<strong>11 PM Ambush</strong> — non-urgent demands right before bed.",
				"<strong>Moving Goalpost</strong> — plans change via text; blame lands on you.",
			})},
			{title: "The Stress Reducer", body: `<div class="fragment">` + card("<strong>Raw Reaction:</strong><br/><em>\"I can't believe you're accusing me of being late again! …you were late last Tuesday and I didn't make a scene…\"</em>") + `</div>
<div class="fragment" style="margin-top:12px;">` + card("<strong>BIFF Protocol:</strong><br/><em>\"Pick-up is confirmed for 5:00 PM at the library as scheduled. See you then.\"</em>") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Watch the Cortisol Meter drop 95% → 15%.</p>`},
			{title: "Drill: Defusing Emotional Bait", body: bullets([]string{
				"Richard texts: <em>\"You're completely ignoring my input… my time doesn't matter to you at all.\"</em>",
				"Provide logistics only. No bait. No defense. No attack.",
				"The peace gauge shifts crimson → teal as you stay clean.",
			})},
			{title: "From Reaction to Resolution", body: grid([]string{
				"<strong>M1</strong> — Spotting the Bait & Nervous System Reset",
				"<strong>M2</strong> — Mastering the BIFF Protocol",
				"<strong>M3</strong> — Ironclad Logistical Boundaries",
				"<strong>M4</strong> — Parallel Communication & Record-Keeping",
			})},
			{title: "Peace of Mind, Measured", body: grid([]string{
				"<strong>Karen (42)</strong>: texting volume with ex down 80%. Weekends reclaimed.",
				"<strong>Mark (38)</strong>: zero fights in six months after boundary practice.",
			})},
			{title: "Respond. Don't React.", body: `<p class="fragment"><a href="/course/de-escalation">/course/de-escalation</a> · demo at <a href="/demo/de-escalation">/demo/de-escalation</a></p>`},
		},
	},
	{
		file: "presentation-boundaries.html", course: "The Boundaries & Guilt-Free \"No\" Playbook",
		tagline: "Say No Without Explaining Yourself",
		slides: []slide{
			{title: "Stop Apologizing for Having a Life.", body: `<p class="fragment">Boundary-setting isn't mean or selfish — it's a healthy skill that reclaims your time.</p>
<p class="fragment">Practice firm, warm refusals on AI personas before using them for real.</p>
<p class="small fragment fade-in">$97 · reclaim 5–10 hours weekly</p>`},
			{title: "The People-Pleaser Trap", body: grid([]string{
				"<strong>Paragraph Wall of Excuses</strong> — a fake illness essay to skip dinner.",
				"<strong>Fake \"Maybe\"</strong> — panic now, dread later.",
				"<strong>Last-Minute Dump</strong> — yes when you're already exhausted.",
				"<strong>Guilt-Trip Spiral</strong> — feeling terrible for not being available.",
			})},
			{title: "The Boundary Shield", body: `<div class="fragment">` + card("<strong>Anxious Over-Explainer:</strong><br/><em>\"I'm SO sorry… my dog has been feeling a bit off… I feel terrible about this…\"</em>") + `</div>
<div class="fragment" style="margin-top:12px;">` + card("<strong>Warm Boundary:</strong><br/><em>\"I won't be able to help out on Saturday, but I hope the move goes smoothly!\"</em>") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Guilt & Anxiety Index drops 95% → 0%.</p>`},
			{title: "Drill: Declining a Last-Minute Favor", body: bullets([]string{
				"Riley asks for five hours of your Saturday to paint.",
				"Refuse cleanly — no excuses, no apology spiral.",
				"Boundary Integrity ring climbs amber → emerald.",
				"Turn 3: <em>\"No worries at all, enjoy your weekend!\"</em> — nobody died.",
			})},
			{title: "Reclaim Your Time", body: grid([]string{
				"<strong>M1</strong> — Ditching the Apology Reflex",
				"<strong>M2</strong> — The Clean, Warm Refusal",
				"<strong>M3</strong> — Handling Pushback & Guilt-Trips",
				"<strong>M4</strong> — Protecting Energy in Work & Family",
			})},
			{title: "Freedom, Quantified", body: grid([]string{
				"<strong>Elena (34)</strong>: +8 free hours weekly; clients respect her more.",
				"<strong>Marcus (29)</strong>: social burnout cut in half.",
			})},
			{title: "No Is a Complete Sentence", body: `<p class="fragment"><a href="/course/boundaries">/course/boundaries</a> · demo at <a href="/demo/boundaries">/demo/boundaries</a></p>`},
		},
	},
	{
		file: "presentation-cold-dm.html", course: "The High-Value Cold DM & Networking Playbook",
		tagline: "Turn Ignored DMs into High-Value Connections",
		slides: []slide{
			{title: "Stop Getting Left on \u201cRead\u201d.", body: `<p class="fragment">Cold messaging done well is the ultimate modern unlock: access, mentorship, opportunity.</p>
<p class="fragment">Rehearse high-signal outreach before it goes to LinkedIn, X, or Instagram.</p>
<p class="small fragment fade-in">$97 · practice against busy-executive personas</p>`},
			{title: "Why Cold DMs Die", body: grid([]string{
				"<strong>\"Pick Your Brain\"</strong> — asking for free advice with zero context.",
				"<strong>5-Paragraph Resume</strong> — making them do the work.",
				"<strong>Transactional Pitch</strong> — only showing up when you need something.",
				"<strong>Generic Compliment</strong> — \"Love your work!\" says nothing.",
			})},
			{title: "The Open-Rate Spark", body: `<div class="fragment">` + card("<strong>Standard Spam:</strong><br/><em>\"Hi Marcus! Big fan… quick 30-min call to pick your brain?\"</em>") + `</div>
<div class="fragment" style="margin-top:12px;">` + card("<strong>High-Signal Hook:</strong><br/><em>\"Loved your Q3 sales-bottleneck breakdown—applied it, cut ramp time in half. Want a 1-page case study?\"</em>") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Reply Probability jumps 5% → 88%.</p>`},
			{title: "Drill: Reaching a High-Value Creator", body: bullets([]string{
				"Marcus: busy exec, low patience for fluff.",
				"Earn a reply without asking for a call.",
				"Signal & Respect ring climbs amber → electric indigo.",
				"Turn 3: <em>\"That's impressive—send over the 1-pager.\"</em>",
			})},
			{title: "Ignored DM → Unlocked Network", body: grid([]string{
				"<strong>M1</strong> — Anatomy of a High-Signal Opener",
				"<strong>M2</strong> — Value Before Asking",
				"<strong>M3</strong> — The Frictionless Ask",
				"<strong>M4</strong> — The Polite Follow-Up",
			})},
			{title: "Doors Opened", body: grid([]string{
				"<strong>Jason (26)</strong>: reply rate 4% → 42%; 3 podcast interviews.",
				"<strong>Samantha (29)</strong>: one cold DM → $15k contract.",
			})},
			{title: "Send the Message That Gets Answered", body: `<p class="fragment"><a href="/course/cold-dm">/course/cold-dm</a> · demo at <a href="/demo/cold-dm">/demo/cold-dm</a></p>`},
		},
	},
	{
		file: "presentation-conversational-nuance.html", course: "The Conversational Nuance & Casual English Playbook",
		tagline: "Text Like a Local",
		slides: []slide{
			{title: "Stop Sounding Like a Business Email in Casual Texts.", body: `<p class="fragment">Fluent English isn't the same as fluent texting subtext.</p>
<p class="fragment">Master tone, banter, and idioms in a safe simulator — before the group chat.</p>
<p class="small fragment fade-in">$97 · culturally savvy, judgment-free drills</p>`},
			{title: "The \"Textbook English\" Problem", body: grid([]string{
				"<strong>Hostile Full Stop</strong> — \"Sounds good.\" reads cold.",
				"<strong>Formal Contract</strong> — \"I am agreeable to this arrangement.\" 😬",
				"<strong>Banter Panic</strong> — apologizing for a joke that was affection.",
				"<strong>Idiom Confusion</strong> — is \"no worries!\" happy or polite?",
			})},
			{title: "The Subtext Translator", body: `<div class="fragment">` + card("<strong>Textbook Formal:</strong><br/><em>\"I have received your invitation to coffee. I shall arrive at 2 PM as requested.\"</em>") + `</div>
<div class="fragment" style="margin-top:12px;">` + card("<strong>Natural Casual:</strong><br/><em>\"Coffee at 2 PM sounds awesome! See you there ☕\"</em>") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Tone Naturalness meter jumps 20% → 98%, with floating subtext cards decoding the warmth.</p>`},
			{title: "Drill: Decoding Playful Teasing", body: bullets([]string{
				"Zoe texts: <em>\"Wait, you've NEVER had a bagel before?! You're unhinged 😂\"</em>",
				"That's affection, not attack. Respond with light humor.",
				"Rapport gauge climbs amber → indigo.",
				"Turn 3: <em>\"Hahaha okay fair point, we are fixing that tomorrow!\"</em>",
			})},
			{title: "Master Casual English", body: grid([]string{
				"<strong>M1</strong> — Punctuation, Emojis & Tone Calibration",
				"<strong>M2</strong> — Decoding Western Banter & Sarcasm",
				"<strong>M3</strong> — Idioms, Slang & Abbreviations",
				"<strong>M4</strong> — Group Chats & Casual Workplace Slack",
			})},
			{title: "Integrated at Last", body: grid([]string{
				"<strong>Marco (31)</strong>: confidence 30% → 95% at work.",
				"<strong>Yuki (27)</strong>: zero tone anxiety — \"Now I love texting!\"",
			})},
			{title: "Sound Like You, Not a Textbook", body: `<p class="fragment"><a href="/course/conversational-nuance">/course/conversational-nuance</a> · demo at <a href="/demo/conversational-nuance">/demo/conversational-nuance</a></p>`},
		},
	},
	{
		file: "presentation-conversational-physics.html", course: "The Physics of Digital Communication",
		tagline: "A Universal Model for Reading & Repairing Any Conversation",
		slides: []slide{
			{title: "The Asynchronous Vacuum", body: bullets([]string{
				"Texting strips vocal inflection, faces, and real-time feedback.",
				"Into that vacuum flows <strong>subtext — and personal anxiety</strong>.",
				"Every message carries <strong>signal</strong> (content) and <strong>noise</strong> (emotional weight).",
				"Over-explaining raises noise. Crisp clarity raises signal.",
			})},
			{title: "The Energy Equilibrium Model", body: `<p class="fragment">Conversational balance runs on three levers:</p>` + grid([]string{
				"<strong>Density</strong> — length & paragraph structure",
				"<strong>Effort</strong> — questions, new topics, co-driving",
				"<strong>Cadence</strong> — pacing & timing consistency",
			}) + `<p class="fragment fade-in" style="margin-top:1.5em;"><strong>Asymmetry Rule:</strong> over-investing creates pressure; under-investing signals disinterest.</p>`},
			{title: "The Baseline Fallacy", body: bullets([]string{
				"There is no universal \"bad text\".",
				"Clues are measured against an <strong>individual baseline</strong>: lowercase-only, formal punctuation, short bursts…",
				"A clue = a sudden departure from that established baseline.",
			})},
			{title: "The Clue Matrix", body: `<div class="table-wrap"><table style="width:100%">
<tr><th>Metric</th><th>High Engagement</th><th>Low Engagement</th></tr>
<tr class="fragment"><td><strong>Effort</strong></td><td>Reciprocal questions; new topics</td><td>Answers then dead-ends</td></tr>
<tr class="fragment"><td><strong>Syntax</strong></td><td>Warm punctuation, emojis, casual phrasing</td><td>Clinical, single-word, overly formal</td></tr>
<tr class="fragment"><td><strong>Momentum</strong></td><td>Picks up dropped topics smoothly</td><td>Lets topics die; administrative replies</td></tr>
<tr class="fragment"><td><strong>Availability</strong></td><td>Specific alternatives when busy</td><td>Vague rainchecks, no counter-offer</td></tr>
</table></div>`},
			{title: "Spotting the Shift", body: grid([]string{
				"<strong>Tone Freeze</strong> — warmth vanishes after one specific message",
				"<strong>One-Way Mirror</strong> — you drive; they passively answer",
				"<strong>Structural Delay</strong> — longer gaps, shorter replies",
			})},
			{title: "Audit Yourself First", body: bullets([]string{
				"<strong>Demanding?</strong> Did it require heavy effort to answer?",
				"<strong>Intrusive?</strong> Did it cross an unstated boundary?",
				"<strong>Anxious?</strong> Did it fish for reassurance or validation?",
			})},
			{title: "What NEVER to Do", body: grid([]string{
				"<strong>The Interrogation</strong><br/>\"Is everything okay?? Are you mad at me?\"<br/><span class='small'>Forces them to manage your anxiety.</span>",
				"<strong>The Apology Wall</strong><br/>Paragraphs justifying a minor awkward text.<br/><span class='small'>Amplifies the noise it tries to fix.</span>",
			})},
			{title: "The 3-Step Repair Framework", body: `<div style="display:flex;flex-direction:column;gap:14px;">
<div class="fragment scenario-card"><strong>1. Immediate Pause</strong> — stop texting; let tension dissipate.</div>
<div class="fragment scenario-card"><strong>2. Energy Reset</strong> — match or sit slightly below their baseline.</div>
<div class="fragment scenario-card"><strong>3. Low-Pressure Pivot</strong> — days later, a brand-new light observation. Bypass the awkward moment entirely.</div>
</div>`},
			{title: "Knowing When to Walk Away", body: bullets([]string{
				"<strong>Reciprocity Floor</strong> — answers without questions = administration, not conversation.",
				"<strong>Perpetual Raincheck</strong> — two vague declines with no alternative = disinterest.",
				"Chasing accelerates collapse. <strong>The Clean Exit:</strong> simply stop initiating — no drama, dignity intact, door left open.",
			})},
			{title: "Practice the Model", body: `<p class="fragment">Every Texting with Intention drill trains these levers against personas who push back.</p>
<p class="fragment">Debriefs show exactly which lever broke — density, effort, or cadence.</p>
<p class="small fragment fade-in" style="margin-top:2em;"><a href="/">Start a free drill →</a></p>`},
		},
	},
	{
		file: "presentation-invisible-medium.html", course: "The Invisible Medium",
		tagline: "The Art & Psychology of Intentional Digital Communication",
		slides: []slide{
			{title: "The Invisible Medium", body: `<p style="font-size:1.2em;" class="fragment">You write dozens of messages a day.</p>
<p class="fragment">Frequency is not competence.</p>
<p class="fragment fade-in" style="margin-top:2em;">Texting is a core interpersonal skill masquerading as a chore.</p>`},
			{title: "Three Dimensions of the Sensory Vacuum", body: grid([]string{
				"<strong>Vocal Pitch Loss</strong><br/>Short texts default to sounding cold, clinical, or passive-aggressive.",
				"<strong>Body Language Absence</strong><br/>Facial expressions vanish; warmth is stripped out.",
				"<strong>The Asynchronous Gap</strong><br/>Delays carry psychological weight — often misread as rejection.",
			}) + `<p class="small fragment fade-in" style="margin-top:1em;">Into this vacuum, readers project their own anxiety.</p>`},
			{title: "Hidden Costs Across Life Domains", body: `<div class="table-wrap"><table style="width:100%">
<tr><th>Domain</th><th>Anti-Pattern</th><th>Hidden Cost</th></tr>
<tr class="fragment"><td><strong>Dating</strong></td><td>Interview questions; \"Ok.\"; endless banter</td><td>Chemistry dies pre-date; pen-pal limbo</td></tr>
<tr class="fragment"><td><strong>Career</strong></td><td>Over-apologizing; Slack walls-of-text</td><td>Eroded authority; lost deals</td></tr>
<tr class="fragment"><td><strong>Friends & Family</strong></td><td>Defensive over-explaining; read-without-reply</td><td>Drama, drained energy, logistics become fights</td></tr>
</table></div>`},
			{title: "Framework 1: Density & Signal-to-Noise", body: bullets([]string{
				"High-signal communication strips fluff and anxiety while keeping clarity and warmth.",
				"Say what you mean in <strong>1–3 crafted sentences</strong>.",
				"Emotional rants raise noise; robotic essays raise friction.",
			})},
			{title: "Framework 2: Energy & Cadence Matching", body: bullets([]string{
				"<strong>The Mirror Principle:</strong> match investment and pacing to the relationship's current state.",
				"Over-investing projects neediness.",
				"Under-investing signals arrogance or disinterest.",
			})},
			{title: "Framework 3: Low-Friction Specifics", body: `<div class="fragment">` + card("<strong>Vague:</strong> \"We should catch up sometime\"") + `</div>
<div class="fragment" style="margin-top:10px;">` + card("<strong>Low-friction:</strong> \"Coffee at 2 PM on Thursday?\"") + `</div>
<p class="fragment fade-in" style="margin-top:1.5em;">Concrete choices lower the mental effort of saying yes.</p>`},
			{title: "Core Takeaways", body: bullets([]string{
				"<strong>Pause 5 seconds</strong> before sending — audit tone, anxiety, apologies.",
				"Treat messaging as the <strong>remote interface</strong> to every relationship you have.",
				"Refining digital communication is the fastest lever for less anxiety, more respect, easier rapport.",
			})},
			{title: "Train It Like a Skill", body: `<p class="fragment">Reading about subtext doesn't build reflexes. Reps do.</p>
<p class="fragment">Every Texting with Intention persona gives you those reps — with instant feedback.</p>
<p class="small fragment fade-in" style="margin-top:2em;"><a href="/">Try a free drill →</a></p>`},
		},
	},
}

const skeleton = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{TITLE}} — Presentation</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/reveal.js@5.0.3/dist/reveal.css">
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/reveal.js@5.0.3/dist/theme/black.css" id="theme">
<style>
section { color:#f9fafb !important; }
section h1,h2,h3 { color:#fff !important; font-weight:700; }
h1{font-size:2.6rem !important;} h2{font-size:2rem !important;}
p,li,td,th{color:#e5e7eb !important;font-size:1.15rem !important;line-height:1.5;}
.small{font-size:.95rem !important;color:#9ca3af !important;}
.scenario-card{border-radius:.75rem;padding:16px;border:1px solid #4b5563;background:#1f2937;box-shadow:0 4px 12px rgba(0,0,0,.4);}
.scenario-card div{color:#f3f4f6 !important;}
table{font-size:1rem !important;width:100%} th,td{padding:8px;border-bottom:1px solid #374151;text-align:left;}
code{color:#93c5fd;background:#1f2937;padding:.15rem .4rem;border-radius:.3rem;}
a{color:#93c5fd !important;}
</style>
</head>
<body>
<div class="reveal"><div class="slides">

<section>
<h1>{{COURSE}}</h1>
<p style="font-size:1.3em;color:#9ca3af">{{TAGLINE}}</p>
<p class="small" style="margin-top:2em;color:#6b7280">Texting with Intention — practice before you hit send.</p>
</section>

{{SLIDES}}

<section>
<h2>Thank You</h2>
<p class="small" style="margin-top:1em;">Manual: <code>USER_MANUAL.md</code> · Tutorial: <code>docs/TUTORIAL.md</code></p>
</section>

</div></div>
<script src="https://cdn.jsdelivr.net/npm/reveal.js@5.0.3/dist/reveal.js"></script>
<script>Reveal.initialize({hash:true,transition:'slide',transitionSpeed:'fast',navigationMode:'linear',width:1400,height:900,margin:0.05});</script>
</body>
</html>`

func slideHTML(s slide) string {
	return "<section>\n<h2>" + s.title + "</h2>\n" + s.body + "\n</section>"
}

func main() {
	if err := os.MkdirAll("docs", 0o755); err != nil {
		panic(err)
	}
	for _, d := range decks {
		var b strings.Builder
		for _, s := range d.slides {
			b.WriteString(slideHTML(s))
			b.WriteString("\n\n")
		}
		out := skeleton
		out = strings.ReplaceAll(out, "{{TITLE}}", d.course)
		out = strings.ReplaceAll(out, "{{COURSE}}", d.course)
		out = strings.ReplaceAll(out, "{{TAGLINE}}", d.tagline)
		out = strings.ReplaceAll(out, "{{SLIDES}}", b.String())
		path := "docs/" + d.file
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			panic(err)
		}
		fmt.Println("wrote", path)
	}
	fmt.Println("done:", len(decks), "decks")
}
