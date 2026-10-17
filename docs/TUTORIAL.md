# Texting with Intention — Hands-On Tutorial

A step-by-step guide that walks you through every feature by actually using it.
Each lesson takes 2–10 minutes and builds on the previous one.

**What you need:** a running instance of the app (see Lesson 0), a browser, and
about an hour for the full course of lessons. You don't need any prior experience.

> New to the product entirely? Open `docs/presentation.html` in a browser first —
> it's a 5-minute slide overview. This tutorial is the deep dive.

---

## Table of Contents

- [Lesson 0: Get the App Running](#lesson-0-get-the-app-running)
- [Lesson 1: The Free Demo (No Account)](#lesson-1-the-free-demo-no-account)
- [Lesson 2: Create Your Account](#lesson-2-create-your-account)
- [Lesson 3: Your First Real Drill](#lesson-3-your-first-real-drill)
- [Lesson 4: Reading Your Debrief](#lesson-4-reading-your-debrief)
- [Lesson 5: When You're Stuck — Ask the Coach](#lesson-5-when-youre-stuck--ask-the-coach)
- [Lesson 6: Training Mode — Coaching While You Text](#lesson-6-training-mode--coaching-while-you-text)
- [Lesson 7: Personas Remember You](#lesson-7-personas-remember-you)
- [Lesson 8: Patience Is a Skill — Delayed Replies](#lesson-8-patience-is-a-skill--delayed-replies)
- [Lesson 9: The Full Curriculum Path](#lesson-9-the-full-curriculum-path)
- [Lesson 10: Courses & Lessons](#lesson-10-courses--lessons)
- [Lesson 11: Managing Your Practice Log](#lesson-11-managing-your-practice-log)
- [Lesson 12: Your Data, Your Rules](#lesson-12-your-data-your-rules)
- [Appendix A: Quick Reference](#appendix-a-quick-reference)

---

## Lesson 0: Get the App Running

*For whoever operates the server. If someone else hosts it for you, skip to Lesson 1.*

1. Copy the example configuration and edit it:

   ```bash
   cp config.example.json config.json
   ```

2. Point `llm.base_url` at your OpenAI-compatible LLM server (LM Studio works
   great). Set `debug` to `true` while you're learning — you'll see exactly what
   the server is doing.

3. Start the app:

   ```bash
   go run . serve
   ```

   That's it — no other flags. The address, debug switch, and scheduler all come
   from `config.json`. Unknown JSON fields cause a startup error on purpose.

4. On startup you should see `LLM health check OK`. If it says FAILED, the LLM
   server isn't reachable — fix that before continuing (see USER_MANUAL.md §13).

5. Open **http://127.0.0.1:8090** in your browser.

---

## Lesson 1: The Free Demo (No Account)

**Goal:** feel what a persona reaction looks like before committing to anything.

1. The demo is right in the hero of the landing page, inside a live phone
   mockup: Tessa shows as "Active now", a counter tracks your remaining free
   turns, and her seeded message ("hey") is already waiting for your reply.
2. The premise: Tessa received a boring opener from you. Recover the conversation.
3. Type something better than "hey". For example:

   > *"Okay, I'll admit 'hey' was a weak opening. In my defense: your profile
   > mentioned rock climbing, and I couldn't think of a clever mountain pun in time."*

4. Watch Tessa's reply. She tests whether you're generic — specificity is how you
   pass. Keep going for up to three messages.
5. After your third message the composer goes away and you hit the free-trial
   gate: a blurred preview of her state analysis ("Warmth: -2 | Irritation: +3")
   behind an enrollment invitation. Reload the page to retake the demo.

**What just happened:** every message you sent was analyzed against hidden persona
state (warmth, irritation, trust…), and Tessa's replies reflected those numbers.
That's the core mechanic of the whole app — the demo just shows it to you without
needing an account.

**Try also:** reload the page and run the demo again with different messages. Note
how differently she reacts to a specific message vs a generic one.

---

## Lesson 2: Create Your Account

1. Click **Register** (or go to `/register`).
2. Fill in name, email, password (8+ characters), confirm, submit.
3. You'll see the **Account Created** confirmation, then land on your dashboard.

The dashboard is empty now. By the end of this tutorial it will show session
history, completion stats, and feedback coverage. Log out and back in once
(`/logout`, then `/login`) just to prove to yourself it remembers you.

> Also notice the small banner about essential cookies on your first visit.
> One cookie, used only for login. Dismiss it and move on.

---

## Lesson 3: Your First Real Drill

**Goal:** complete one full session, start to finish.

1. From the dashboard, click **Start next drill** (or **New Session**).
2. Choose:
   - **Scenario:** *Respond to a warm reply* (difficulty is low — good for a first run)
   - **Persona:** *Emma* — fast, warm, forgiving. The best first partner.
   - **Mode:** *Simulation*
3. Click **Start Session**. Read your objective at the top of the chat — for this
   scenario it's something like *"Match energy and suggest a plan."*

Now text Emma. Here's a worked example of a good opening exchange:

| You type | Why it works |
|---|---|
| *"So book clubs, hiking, AND you make pierogi? I need to know which one of these is the lie."* | Specific — references her details, playful |
| *"Alright, verdict: nobody makes pierogi casually. What's the family recipe secret?"* | Builds on her reply, asks a real question |
| *"This is dangerously close to me showing up with flour and low expectations. Coffee this week and you can judge my technique?"* | Light escalation toward a plan — hits the objective |

4. Send 4–8 messages total. Don't overthink — this is practice; there are no
   permanent consequences.
5. Notice the **objective box** at the top? Keep steering toward it.

**Done?** Leave the session for now via **Dashboard** (top-right) — we'll come
back to end it properly in the next lesson. Your session stays *in progress*.

---

## Lesson 4: Reading Your Debrief

**Goal:** turn a finished conversation into actual lessons.

1. Reopen your session from the dashboard (**Open chat**) and click **End Session**
   → confirm. The app marks the session completed and generates a debrief, then
   redirects you to it.

2. Read the report top to bottom:
   - **Overall Result** — Success / Partial Success / Needs Work.
   - **Coach Summary** — the coach's read on your conversation.
   - **Persona's Perspective** — how the persona experienced you.
   - **Strengths / Areas for Improvement** — specifics, not platitudes.
   - **What to Practice Next** — your homework.

3. Now the important part: open the **Full Transcript Audit** accordion under
   *Conversation Reviewed*. Replay your conversation turn by turn and read the
   💭 lines — the persona's private thoughts at each moment:

   > 💭 *Secretly thinking: "They actually read my profile. Points for that."*

   Find the exact message where her warmth turned. That's your strongest message.
   Find where she cooled. That's what to fix next time.

4. At the bottom, click **Replay this practice**. Same scenario, same persona,
   fresh start — try to beat your transcript audit.

**Exercise:** run the replay. This time deliberately send ONE bad message
(one-word reply, or double-texting after she goes quiet), then recover. Compare
the two debriefs afterwards — seeing the contrast teaches faster than reading tips.

---

## Lesson 5: When You're Stuck — Ask the Coach

**Goal:** learn to use the two coaching tools inside a live chat.

Start another session (any scenario; suggest *Recover from a dry response* with
Zoe if you want a challenge). Then:

### The hint button
1. Hit **💡 Ask Coach** above the input form.
2. You get 1–2 sentences of tactical direction, e.g.:
   > *"She's testing whether you fold. Don't apologize for the tease — double down
   > lightly with a specific callback instead."*
3. Notice it never writes the message *for* you. That's deliberate.

### Free-form questions
1. Expand **Ask the coach** and type a real question:
   > *"Is asking about her weekend too interview-y?"*
2. The coach answers with your live conversation in context.

Both tools work in Simulation and Training mode, and everything they say is saved
into the conversation history so it appears in your debrief later.

**Rule of thumb:** use a hint when you're stuck, ask a question when you're
curious, and try answering yourself first when you're learning.

---

## Lesson 6: Training Mode — Coaching While You Text

**Goal:** experience inline coaching notes and calibrate against them.

1. Start a new session: scenario *Handle mixed signals*, persona *Tessa*,
   mode **Training**.
2. Text normally for a couple of exchanges.
3. Now deliberately push: send three messages in a row without giving her room —
   asking things, pushing for plans, following up fast. Something like:

   > *"Hey"* → *"You there?"* → *"Did I say something wrong? We should still hang out sometime, right?"*

4. Watch for the purple **Coach Note** bubble. Training mode flags moments where:
   - warmth drops noticeably,
   - irritation spikes,
   - or you come across as **pushy or needy**.

   Expect something like: *"That read as pushy. Pull back, give them room to
   respond, and let the conversation breathe before asking for anything."*

5. Now practice the recovery it suggests: send nothing needy. Give a light,
   no-pressure exit ramp:

   > *"No stress if tonight's not the night — ping me when you feel like talking."*

6. End the session and compare the debrief's transcript audit with the notes you
   got live. Training mode is best when you treat its notes as reps, not criticism.

---

## Lesson 7: Personas Remember You

**Goal:** see cross-session memory in action.

1. Have a session with any dating persona and mention something concrete about
   yourself, e.g.:
   > *"Btw I'm training for a 10k in October, so I'm basically running all the time now."*
2. End the session (so memory indexing runs).
3. Start a NEW session with the **same persona**, different scenario if you like.
4. After a few messages, reference-check them:
   > *"So how's my favorite spectator sport — watching me run — going?"*
   
   …or simply wait: personas often bring up known facts and unresolved topics
   themselves.
5. Check the debrief's persona perspective — it will reflect continuity from the
   earlier session.

**How it works under the hood (for the curious):** every few turns the system
quietly extracts facts, open loops, and patterns into a per-persona memory store,
and injects them into every future prompt with that persona. It's why a second
session with Emma feels like texting someone who already knows you.

**Exercise:** deliberately tell one persona a small lie about yourself ("I play
bass in a band"), end the session, start another, and see if you can keep the
story consistent. Consistency is a real texting skill — practice it safely here.

---

## Lesson 8: Patience Is a Skill — Delayed Replies

Real people don't reply instantly, and neither do personas. Some personas
(Brooke, Lena, Marcus) schedule follow-ups minutes later.

1. Start a session with **Brooke** (*hot-and-cold pacing*) in Simulation mode.
2. Send a message and get a reply. Then just… wait. Do something else for a few
   minutes. The chat polls every 10 seconds.
3. Brooke may fire a delayed follow-up out of nowhere. Resist the urge to respond
   instantly every time — matching her rhythm is the drill.

**The lesson:** reaction speed is a signal. This app lets you practice *not*
double-texting far more safely than your real matches allow.

---

## Lesson 9: The Full Curriculum Path

Ready to get serious? Work through the scenarios roughly in this order — each
builds on the last. Aim for at least one debrief per scenario before moving on.

| Stage | Scenarios | Skill |
|---|---|---|
| **Foundations** | Respond to a warm reply · Ask one good question | Keeping momentum |
| **Repair** | Start from a weak opener · Recover from a dry response · Repair a slightly awkward message | Recovery |
| **Escalation** | Move from banter to invitation · Respond after a delay | Converting momentum into plans |
| **Advanced** | Handle playful teasing · Deal with skepticism | Holding your frame |
| **Mastery** | Handle mixed signals · Set a boundary lightly · Exit gracefully | Staying grounded |

Tips as you climb:
- Rotate personas — easy (Emma) through hard (Tessa, Brooke).
- Use **Simulation** for reps, **Training** when learning a new scenario type.
- After every debrief, do the **Replay This Drill** once. Immediate re-attempt
  with fresh knowledge is the fastest improvement loop in the app.
- Watch your dashboard stats — completion rate and feedback coverage are your
  consistency scorecard. Sessions untouched for 48h auto-archive as *abandoned*.

---

## Lesson 10: Courses & Lessons

If your instance has courses enabled (and you're enrolled):

1. Visit `/course/dating` to see **The Modern Dating Playbook** sales page — the
   curriculum maps Modules 1–4 directly onto the drills above.
2. After purchase (or manual enrollment by the operator), **My Courses** appears
   in the navbar. Open it and enter your course.
3. Each lesson has a protected video player (links expire after ~2 hours — that's
   the anti-piracy design, not a bug) plus a summary.
4. Under the video: **🚀 Launch Lesson Drill**. This deep-links into a pre-filled
   New Session form — correct scenario pre-selected. One click from theory to reps.

**Recommended loop:** watch a lesson → immediately run its drill → read the
debrief → only then move to the next lesson.

---

## Lesson 11: Managing Your Practice Log

Your dashboard log grows over time. Keep it useful:

- **Archive** finished sessions you don't need visible (from the dashboard).
- **Restore** archived sessions if you archive by mistake.
- **Delete** — only archived sessions can be permanently deleted, together with
  all their messages and debriefs. There's confirmation; deleted means deleted.
- Sessions left active but untouched for 48 hours are automatically marked
  *abandoned* so your dashboard doesn't fill with zombies.

---

## Lesson 12: Your Data, Your Rules

Good hygiene to know about:

- **Privacy** (`/privacy`): your conversations and memories stay in your account —
  never sold, never used to train public models.
- **Terms** (`/terms`): personas are educational simulations, not therapy.
- **Cookies:** one essential login cookie, plus a signed demo cookie if you used
  the public demo. No trackers.
- **Deleting everything:** user menu → **Account settings** (or `/delete-data`) →
  confirm. Every session, message, debrief, persona memory, enrollment, and your
  account itself are purged in one transaction. No grace period — be sure.

---

## Appendix A: Quick Reference

| Where | URL | Notes |
|---|---|---|
| Landing page (guests) | `/` | Includes the free demo |
| Dashboard | `/dashboard` | Requires login |
| New session (deep-linkable) | `/session/new?scenario=<id>&persona=<id>` | Radios pre-selected |
| Course sales page | `/course/dating` | Public |
| My Courses | `/course` | Enrolled users |
| Privacy / Terms | `/privacy` · `/terms` | Public |
| Delete account | `/delete-data` | Confirmation required |
| Account settings | `/account` | Change email/password (needs current password) |
| Help | `/help` | Always available |

**Limits worth knowing**

| Limit | Value |
|---|---|
| Practice messages | 30 per rolling hour |
| Demo turns (no account) | 3 per demo cookie |
| Lesson video links expire after | 2 hours |
| Idle active sessions marked abandoned after | 48 hours |

**Golden rules**

1. Be specific — generic messages die everywhere, including here.
2. Read the 💭 thoughts in the transcript audit; that's where the learning is.
3. One bad message isn't failure — unrecovered bad messages are.
4. Replay every drill once before moving on.
