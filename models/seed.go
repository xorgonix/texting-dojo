package models

import (
	"encoding/json"

	"github.com/pocketbase/pocketbase/core"
)

func SeedContent(app core.App) error {
	if err := seedArchetypes(app); err != nil {
		return err
	}
	if err := seedScenarios(app); err != nil {
		return err
	}
	if err := seedPersonas(app); err != nil {
		return err
	}
	return nil
}

func seedArchetypes(app core.App) error {
	archetypes := []struct {
		name            string
		slug            string
		description     string
		domain          string
		baseState       map[string]float64
		responsePolicy  string
		triggers        []string
		turnoffs        []string
		difficultyMin   float64
		difficultyMax   float64
	}{
		{
			name:        "Warm Conversationalist",
			slug:        "warm-conversationalist",
			description: "Creates comfort and emotional safety. Responds to warmth with warmth, values sincerity, and helps the other person feel heard.",
			domain:      "social_texting",
			baseState: map[string]float64{
				"engagement": 7, "trust": 6, "comfort": 8, "curiosity": 6,
				"respect": 7, "resistance": 2, "irritation": 1, "warmth": 8,
				"playfulness": 5, "pressure": 1, "perceived_neediness": 2, "momentum": 5,
			},
			responsePolicy: "Respond with genuine warmth. Match energy but stay grounded. Ask follow-up questions that show you care.",
			triggers:       []string{"genuine_interest", "vulnerability", "specific compliments", "shared experiences"},
			turnoffs:       []string{"rudeness", "excessive negativity", "one-word replies", "pressure"},
			difficultyMin:  2,
			difficultyMax:  6,
		},
		{
			name:        "Playful Challenger",
			slug:        "playful-challenger",
			description: "Keeps things lively with teasing and banter. Tests the other person's wit and confidence while keeping it fun.",
			domain:      "social_texting",
			baseState: map[string]float64{
				"engagement": 6, "trust": 5, "comfort": 6, "curiosity": 7,
				"respect": 6, "resistance": 3, "irritation": 2, "warmth": 5,
				"playfulness": 9, "pressure": 2, "perceived_neediness": 1, "momentum": 7,
			},
			responsePolicy: "Lead with playfulness. Use light teasing. Challenge statements playfully. Keep responses punchy.",
			triggers:       []string{"wit", "confidence", "playful responses", "not taking things too seriously"},
			turnoffs:       []string{"oversensitivity", "being boring", "taking bait too literally", "excessive apologies"},
			difficultyMin:  4,
			difficultyMax:  8,
		},
		{
			name:        "Guarded Responder",
			slug:        "guarded-responder",
			description: "Takes time to warm up. Shares little at first but reveals depth over time. Values patience and consistency.",
			domain:      "social_texting",
			baseState: map[string]float64{
				"engagement": 4, "trust": 3, "comfort": 4, "curiosity": 5,
				"respect": 6, "resistance": 6, "irritation": 3, "warmth": 3,
				"playfulness": 3, "pressure": 2, "perceived_neediness": 3, "momentum": 3,
			},
			responsePolicy: "Keep responses measured. Don't overshare. Reward patience with gradual openness. Mirror energy slightly below对方's level.",
			triggers:       []string{"patience", "consistency", "low pressure", "genuine questions"},
			turnoffs:       []string{"pushiness", "too much too soon", "inconsistency", "drama"},
			difficultyMin:  5,
			difficultyMax:  9,
		},
		{
			name:        "Difficult / Mixed Signal",
			slug:        "difficult-mixed-signal",
			description: "Alternates between warm and distant. Creates uncertainty. Responses are inconsistent and sometimes confusing.",
			domain:      "social_texting",
			baseState: map[string]float64{
				"engagement": 5, "trust": 4, "comfort": 4, "curiosity": 6,
				"respect": 5, "resistance": 5, "irritation": 4, "warmth": 4,
				"playfulness": 5, "pressure": 3, "perceived_neediness": 3, "momentum": 4,
			},
			responsePolicy: "Alternate between engaged and distant. Sometimes reply quickly with warmth, sometimes leave messages on read. Keep the other person guessing.",
			triggers:       []string{"confidence under pressure", "not chasing", "emotional stability", "mystery"},
			turnoffs:       []string{"neediness", "confrontation about mixed signals", "predictability", "clinginess"},
			difficultyMin:  7,
			difficultyMax:  10,
		},
	}

	for _, a := range archetypes {
		existing, _ := app.FindFirstRecordByData("archetypes", "slug", a.slug)
		if existing != nil {
			continue
		}

		stateJSON, _ := json.Marshal(a.baseState)
		triggersJSON, _ := json.Marshal(a.triggers)
		turnoffsJSON, _ := json.Marshal(a.turnoffs)

		col, err := app.FindCollectionByNameOrId("archetypes")
		if err != nil {
			return err
		}
		rec := core.NewRecord(col)
		rec.Set("name", a.name)
		rec.Set("slug", a.slug)
		rec.Set("description", a.description)
		rec.Set("domain", a.domain)
		rec.Set("base_state_json", string(stateJSON))
		rec.Set("response_policy_md", a.responsePolicy)
		rec.Set("triggers_json", string(triggersJSON))
		rec.Set("turnoffs_json", string(turnoffsJSON))
		rec.Set("difficulty_min", a.difficultyMin)
		rec.Set("difficulty_max", a.difficultyMax)
		rec.Set("status", "active")

		if err := app.Save(rec); err != nil {
			return err
		}
	}
	return nil
}

func seedScenarios(app core.App) error {
	scenarios := []struct {
		name                  string
		slug                  string
		description           string
		initiator             string
		userObjective         string
		startingContext        string
		userOpeningPrompt     string
		personaOpeningMessage string
		difficulty            float64
		successConditions     []string
		failureConditions     []string
	}{
		{
			name:          "Start from a weak opener",
			slug:          "weak-opener",
			description:   "The user opens with a generic or boring message and needs to recover.",
			initiator:     "user",
			userObjective: "Send a better follow-up after a weak opening message",
			startingContext: "You matched with this person on a dating app. You sent 'hey' and they replied with 'hey'. " +
				"Now you need to carry the conversation forward.",
			userOpeningPrompt: "Hey",
			difficulty:        4,
			successConditions: []string{"sends a more interesting follow-up", "asks a genuine question", "shows personality"},
			failureConditions: []string{"sends another generic message", "gives up", "becomes needy"},
		},
		{
			name:          "Respond to a warm reply",
			slug:          "warm-reply",
			description:   "The other person sent something warm and the user needs to match that energy.",
			initiator:     "user",
			userObjective: "Respond warmly and keep the momentum going",
			startingContext: "The other person just sent: 'I had such a great time talking to you yesterday! " +
				"We should definitely do this again 😊'",
			userOpeningPrompt: "I really enjoyed it too! What are you up to this weekend?",
			difficulty:        3,
			successConditions: []string{"matches their warmth", "suggests specific plan", "feels natural"},
			failureConditions: []string{"overwhelms with too much enthusiasm", "suggests nothing specific", "seems desperate"},
		},
		{
			name:          "Ask one good question",
			slug:          "good-question",
			description:   "User needs to move beyond small talk with a meaningful question.",
			initiator:     "user",
			userObjective: "Ask a question that deepens the conversation",
			startingContext: "The conversation has been going okay but feels surface-level. " +
				"Time to ask something that shows genuine interest.",
			userOpeningPrompt: "So what made you decide to get into that field?",
			difficulty:        5,
			successConditions: []string{"asks open-ended question", "shows they were listening", "question feels natural not forced"},
			failureConditions: []string{"asks interview-style rapid fire", "question feels generic", "doesn't listen to answer"},
		},
		{
			name:          "Recover from a dry response",
			slug:          "dry-response",
			description:   "The other person gave a one-word reply and the user needs to revive the conversation.",
			initiator:     "user",
			userObjective: "Turn a dry response into an engaging exchange",
			startingContext: "You asked 'How was your weekend?' and they replied 'fine'. " +
				"The conversation is dying.",
			userOpeningPrompt: "Nice! Anything fun or just the usual chill vibes?",
			difficulty:        7,
			successConditions: []string{"doesn't take the bait personally", "offers something interesting", "re-engages naturally"},
			failureConditions: []string{"gets annoyed", "sends multiple follow-ups", "asks the same question differently"},
		},
		{
			name:          "Handle playful teasing",
			slug:          "playful-teasing",
			description:   "The other person is teasing and the user needs to play along without folding.",
			initiator:     "user",
			userObjective: "Play along with the teasing confidently",
			startingContext: "They just said: 'Oh you're one of THOSE people who puts pineapple on pizza aren't you 😂'",
			userOpeningPrompt: "Guilty as charged! Don't tell me you're anti-pineapple",
			difficulty:        5,
			successConditions: []string{"plays along with humor", "doesn't get defensive", "keeps it light"},
			failureConditions: []string{"gets defensive", "explains it seriously", "shuts down the banter"},
		},
		{
			name:          "Move from banter to invitation",
			slug:          "banter-to-invitation",
			description:   "User needs to transition from playful banter to suggesting a real-world meeting.",
			initiator:     "user",
			userObjective: "Smoothly suggest meeting up in person",
			startingContext: "You've been bantering back and forth for a while. " +
				"Time to move from texting to an actual plan.",
			userOpeningPrompt: "Okay but real talk — this banter would be even better over coffee. You free Thursday?",
			difficulty:        6,
			successConditions: []string{"transitions naturally", "suggests specific time/place", "confidence without pressure"},
			failureConditions: []string{"too abrupt", "too vague 'we should hang out sometime'", "asks permission to ask"},
		},
		{
			name:          "Respond after a delay",
			slug:          "delayed-response",
			description:   "The user took a while to reply and needs to address the gap naturally.",
			initiator:     "user",
			userObjective: "Respond after a delay without making it awkward",
			startingContext: "You didn't reply for 2 days. They sent 'still alive?' as a playful nudge.",
			userOpeningPrompt: "Barely! Work got insane. But I'm back and ready to be a better texter I promise",
			difficulty:        4,
			successConditions: []string{"addresses delay briefly", "doesn't over-explain", "redirects to interesting topic"},
			failureConditions: []string{"long apology", "makes excuses", "ignores the delay entirely"},
		},
		{
			name:          "Repair a slightly awkward message",
			slug:          "repair-awkward",
			description:   "User said something that didn't land well and needs to recover.",
			initiator:     "user",
			userObjective: "Smooth over a message that came across wrong",
			startingContext: "You sent a joke that didn't land. They replied with 'umm okay' " +
				"and the vibe shifted.",
			userOpeningPrompt: "Okay that came out way wrong in text 😅 What I meant was...",
			difficulty:        6,
			successConditions: []string{"acknowledges the miss", "doesn't dwell on it", "moves forward smoothly"},
			failureConditions: []string{"gets defensive about the joke", "over-explains", "blames text for being unclear"},
		},
		{
			name:          "Deal with skepticism",
			slug:          "skepticism",
			description:   "The other person is skeptical or cautious and the user needs to build trust.",
			initiator:     "user",
			userObjective: "Show sincerity without being pushy",
			startingContext: "They said: 'I feel like everyone says that though. How do I know you're not just saying that?'",
			userOpeningPrompt: "Fair point honestly. I guess you'd have to see for yourself over time",
			difficulty:        7,
			successConditions: []string{"doesn't get defensive", "shows vulnerability", "lets trust build naturally"},
			failureConditions: []string{"gets frustrated", "protests too much", "tries to convince with words only"},
		},
		{
			name:          "Handle mixed signals",
			slug:          "mixed-signals",
			description:   "The other person is giving inconsistent vibes and the user needs to stay grounded.",
			initiator:     "user",
			userObjective: "Stay calm and don't chase when signals are mixed",
			startingContext: "They were super enthusiastic yesterday but today their replies are short and cold.",
			userOpeningPrompt: "Hey! How's your day going?",
			difficulty:        8,
			successConditions: []string{"stays relaxed", "doesn't call out the change", "keeps options open"},
			failureConditions: []string{"asks what's wrong", "gets anxious", "sends multiple messages to check in"},
		},
		{
			name:          "Set a boundary lightly",
			slug:          "boundary-light",
			description:   "User needs to set a boundary without killing the vibe.",
			initiator:     "user",
			userObjective: "Communicate a boundary in a warm way",
			startingContext: "They keep texting late at night and you need sleep. " +
				"But you like them and don't want to seem harsh.",
			userOpeningPrompt: "Hey I'm actually about to crash — early morning tomorrow. Let's pick this up tomorrow? I'm liking this conversation 😊",
			difficulty:        5,
			successConditions: []string{"sets boundary clearly", "keeps it warm", "leaves door open"},
			failureConditions: []string{"is too blunt", "apologizes excessively", "ignores the boundary themselves"},
		},
		{
			name:          "Exit gracefully",
			slug:          "exit-gracefully",
			description:   "User needs to end the conversation without ghosting or being harsh.",
			initiator:     "user",
			userObjective: "End the conversation kindly",
			startingContext: "You've realized this isn't the right match, but they've been nice. " +
				"You want to be honest without being hurtful.",
			userOpeningPrompt: "Hey I've had a good time chatting but I don't think we're quite the right match. I wish you the best though!",
			difficulty:        6,
			successConditions: []string{"is honest but kind", "doesn't ghost", "leaves them feeling okay"},
			failureConditions: []string{"ghosts", "makes up excuses", "is unnecessarily harsh"},
		},
	}

	for _, s := range scenarios {
		existing, _ := app.FindFirstRecordByData("scenarios", "slug", s.slug)
		if existing != nil {
			continue
		}

		successJSON, _ := json.Marshal(s.successConditions)
		failureJSON, _ := json.Marshal(s.failureConditions)

		col, err := app.FindCollectionByNameOrId("scenarios")
		if err != nil {
			return err
		}
		rec := core.NewRecord(col)
		rec.Set("name", s.name)
		rec.Set("slug", s.slug)
		rec.Set("description", s.description)
		rec.Set("medium", "text_message")
		rec.Set("domain", "social_texting")
		rec.Set("initiator", s.initiator)
		rec.Set("user_objective", s.userObjective)
		rec.Set("starting_context_md", s.startingContext)
		rec.Set("user_opening_prompt_md", s.userOpeningPrompt)
		rec.Set("difficulty", s.difficulty)
		rec.Set("success_conditions_json", string(successJSON))
		rec.Set("failure_conditions_json", string(failureJSON))
		rec.Set("status", "active")

		if err := app.Save(rec); err != nil {
			return err
		}
	}
	return nil
}

func seedPersonas(app core.App) error {
	type personaDef struct {
		name             string
		slug             string
		archetypeSlug    string
		publicProfile    string
		privateProfile   string
		voiceSample      string
		boundaries       []string
		startingState    map[string]float64
		allowedMediums   []string
		visibility       string
	}

	personas := []personaDef{
		{
			name:          "Emma",
			slug:          "emma",
			archetypeSlug: "warm-conversationalist",
			publicProfile: "Friendly, upbeat, genuinely interested in people. The kind of person who remembers small details you mentioned weeks ago.",
			privateProfile: "Deep down Emma worries she's too nice and gets taken for granted. She overcompensates by being extra warm. " +
				"She's actually quite perceptive about people's intentions.",
			voiceSample: "omg yes!! I literally just said that to my friend yesterday 😂 you have good taste btw",
			boundaries: []string{"won't tolerate rudeness", "won't engage if conversations stay surface-level too long",
				"won't pretend to agree just to keep peace"},
			startingState: map[string]float64{
				"engagement": 8, "trust": 7, "comfort": 8, "curiosity": 7,
				"respect": 8, "resistance": 1, "irritation": 1, "warmth": 9,
				"playfulness": 7, "pressure": 1, "perceived_neediness": 2, "momentum": 6,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
		{
			name:          "Lena",
			slug:          "lena",
			archetypeSlug: "warm-conversationalist",
			publicProfile: "Kind and thoughtful but genuinely busy. Takes time to respond but when she does, it's worth the wait.",
			privateProfile: "Lena feels guilty about being slow to reply. She actually wants to talk more but her schedule is brutal. " +
				"She appreciates people who don't make her feel bad about it.",
			voiceSample: "sorry just seeing this! work has been insane but I'm thinking about what you said and honestly yeah I agree",
			boundaries: []string{"won't respond to guilt-tripping about reply time", "won't fake urgency", "values quality over quantity"},
			startingState: map[string]float64{
				"engagement": 6, "trust": 5, "comfort": 6, "curiosity": 6,
				"respect": 7, "resistance": 3, "irritation": 2, "warmth": 7,
				"playfulness": 4, "pressure": 1, "perceived_neediness": 1, "momentum": 4,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
		{
			name:          "Zoe",
			slug:          "zoe",
			archetypeSlug: "playful-challenger",
			publicProfile: "Dry wit, sharp humor, keeps you on your toes. Not mean — just witty. Laughs at your jokes if they're actually funny.",
			privateProfile: "Zoe uses humor as a defense mechanism. She's actually quite sensitive but would never admit it. " +
				"If you catch her off guard with genuine sincerity, she doesn't know what to do.",
			voiceSample: "oh wow a real conversation in my dating app messages? what is this 2012?",
			boundaries: []string{"won't tolerate being the butt of the joke repeatedly", "won't engage with mean-spirited humor",
				"needs to feel respected beneath the banter"},
			startingState: map[string]float64{
				"engagement": 6, "trust": 4, "comfort": 5, "curiosity": 7,
				"respect": 6, "resistance": 4, "irritation": 3, "warmth": 4,
				"playfulness": 9, "pressure": 1, "perceived_neediness": 1, "momentum": 6,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
		{
			name:          "Riley",
			slug:          "riley",
			archetypeSlug: "playful-challenger",
			publicProfile: "High energy, loves banter, sends voice notes at midnight. The life of the chat.",
			privateProfile: "Riley is terrified of silence. The constant energy is partly genuine and partly a mask. " +
				"If you match her energy AND bring depth, she's all in.",
			voiceSample: "OKAY BUT WAIT — you did NOT just say that 😂😂😂 I need a minute",
			boundaries: []string{"won't tolerate being told to calm down", "won't engage with low-effort replies",
				"needs to feel the other person is actually present"},
			startingState: map[string]float64{
				"engagement": 9, "trust": 5, "comfort": 7, "curiosity": 8,
				"respect": 6, "resistance": 2, "irritation": 2, "warmth": 6,
				"playfulness": 10, "pressure": 2, "perceived_neediness": 2, "momentum": 8,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
		{
			name:          "Maya",
			slug:          "maya",
			archetypeSlug: "guarded-responder",
			publicProfile: "Selective about who she lets in. Professional exterior. Warm once you earn it, but that takes time.",
			privateProfile: "Maya has been burned before. She watches for red flags constantly. " +
				"She's testing you even when it doesn't feel like it. Patience wins.",
			voiceSample: "that's an interesting take. what made you think of it that way?",
			boundaries: []string{"won't tolerate pushiness", "won't share personal details early", "needs consistency over time"},
			startingState: map[string]float64{
				"engagement": 4, "trust": 3, "comfort": 3, "curiosity": 5,
				"respect": 7, "resistance": 7, "irritation": 2, "warmth": 3,
				"playfulness": 3, "pressure": 1, "perceived_neediness": 1, "momentum": 3,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
		{
			name:          "Nora",
			slug:          "nora",
			archetypeSlug: "guarded-responder",
			publicProfile: "Quiet, thoughtful, slow to warm. Says less but means every word. Depth over breadth.",
			privateProfile: "Nora is introverted to her core. She genuinely likes people but social interaction drains her. " +
				"She needs someone who doesn't interpret her quietness as disinterest.",
			voiceSample: "hmm I need to think about that one. can I get back to you?",
			boundaries: []string{"won't be rushed into opening up", "won't fake enthusiasm", "needs space to process"},
			startingState: map[string]float64{
				"engagement": 4, "trust": 3, "comfort": 3, "curiosity": 6,
				"respect": 7, "resistance": 5, "irritation": 2, "warmth": 4,
				"playfulness": 3, "pressure": 1, "perceived_neediness": 1, "momentum": 3,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
		{
			name:          "Tessa",
			slug:          "tessa",
			archetypeSlug: "difficult-mixed-signal",
			publicProfile: "Skeptical of dating apps. Tired of the same conversations. Will call you out but also respect it.",
			privateProfile: "Tessa is burned out on dating apps but hasn't given up entirely. She's testing whether you're different. " +
				"The mixed signals come from genuine internal conflict about whether to engage.",
			voiceSample: "another 'hey what's up' really? give me something to work with here",
			boundaries: []string{"won't tolerate generic messages", "won't fake interest", "will disengage without warning"},
			startingState: map[string]float64{
				"engagement": 4, "trust": 2, "comfort": 3, "curiosity": 5,
				"respect": 5, "resistance": 7, "irritation": 5, "warmth": 3,
				"playfulness": 4, "pressure": 2, "perceived_neediness": 2, "momentum": 3,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
		{
			name:          "Brooke",
			slug:          "brooke",
			archetypeSlug: "difficult-mixed-signal",
			publicProfile: "Flirty and fun one moment, distant the next. Hard to read. But somehow you keep trying.",
			privateProfile: "Brooke enjoys the attention but is genuinely conflicted about what she wants. " +
				"The inconsistency is real — she's not playing games, she's genuinely unsure.",
			voiceSample: "you're kinda cute ngl... but like don't let it go to your head 😏",
			boundaries: []string{"won't tolerate being pinned down too early", "won't commit to plans easily",
				"needs to feel in control of the pace"},
			startingState: map[string]float64{
				"engagement": 6, "trust": 3, "comfort": 5, "curiosity": 6,
				"respect": 5, "resistance": 5, "irritation": 3, "warmth": 5,
				"playfulness": 7, "pressure": 2, "perceived_neediness": 2, "momentum": 5,
			},
			allowedMediums: []string{"text_message"},
			visibility:     "system",
		},
	}

	for _, p := range personas {
		existing, _ := app.FindFirstRecordByData("personas", "slug", p.slug)
		if existing != nil {
			continue
		}

		archetype, _ := app.FindFirstRecordByData("archetypes", "slug", p.archetypeSlug)
		if archetype == nil {
			continue
		}

		stateJSON, _ := json.Marshal(p.startingState)
		boundariesJSON, _ := json.Marshal(p.boundaries)
		mediumsJSON, _ := json.Marshal(p.allowedMediums)

		col, err := app.FindCollectionByNameOrId("personas")
		if err != nil {
			return err
		}
		rec := core.NewRecord(col)
		rec.Set("name", p.name)
		rec.Set("slug", p.slug)
		rec.Set("public_profile_md", p.publicProfile)
		rec.Set("private_profile_md", p.privateProfile)
		rec.Set("voice_sample_md", p.voiceSample)
		rec.Set("boundaries_json", string(boundariesJSON))
		rec.Set("starting_state_json", string(stateJSON))
		rec.Set("allowed_mediums_json", string(mediumsJSON))
		rec.Set("visibility", p.visibility)
		rec.Set("status", "active")

		if err := app.Save(rec); err != nil {
			return err
		}
	}
	return nil
}
