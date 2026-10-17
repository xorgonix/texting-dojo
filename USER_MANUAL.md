# Texting with Intention — User Manual

**Practice before you hit send.**

Texting with Intention is an AI-powered rehearsal space. It lets you rehearse real-world text-message conversations with AI personas before you send anything for real. Each persona has a distinct voice, rhythm, and set of reactions — and after each session the app gives you a coaching debrief so you can see what worked and what didn't.

---

## Table of Contents

1. [Quick Start](#1-quick-start)
2. [The Dashboard](#2-the-dashboard)
3. [Starting a Session](#3-starting-a-session)
4. [The Chat Room](#4-the-chat-room)
5. [Ending a Session & Generating a Debrief](#5-ending-a-session--generating-a-debrief)
6. [Personas](#6-personas)
7. [Scenarios](#7-scenarios)
8. [Modes: Simulation vs Training](#8-modes-simulation-vs-training)
9. [The Help System](#9-the-help-system)
10. [Accounts & Settings](#10-accounts--settings)
11. [Public Site, Demo & Courses](#11-public-site-demo--courses)
12. [Privacy, Terms & Deleting Your Data](#12-privacy-terms--deleting-your-data)
13. [Troubleshooting](#13-troubleshooting)

---

## 1. Quick Start

### Run the app

```bash
go run . serve
```

Open your browser to **`http://127.0.0.1:8090`**.

> On startup the server logs your LLM configuration and runs a health check. If you see **"LLM health check FAILED"**, the AI backend isn't reachable — see [Troubleshooting](#13-troubleshooting).

### Just visiting?

You don't need an account to try the simulator. The home page is a public landing page with a **free 60-second demo drill** — no signup required. You get three free messages against a real persona before being invited to enroll.

### Create an account

1. Click **Register** on the home page (or `/register`).
2. Fill in your name, email, password (min 8 chars), and confirm.
3. You'll land on an **Account Created** confirmation, then auto-redirect to your dashboard.

### Log in

1. Go to `/login`.
2. Enter your email and password.
3. You'll see a **Welcome Back** confirmation, then auto-redirect to your dashboard.

---

## 2. The Dashboard

The dashboard is your home base. Think of it as your coaching center. It has three main areas:

### Header (top)
Shows your current progress, trend, and the last debrief summary if you have one.
- **"Trending up"** — more successful sessions than needs-work ones.
- **"Current focus"** — the objective of your most recent active session.
- **"Latest coach note"** — a summary from your last debrief, if you've generated one.
- **"Next drill"** — the recommended replay practice.

### Stat cards
Four quick numbers that summarize your practice:
- **Sessions logged** — how many sessions are in your recent log.
- **Completed** — how many you finished (vs still in progress).
- **Completion rate** — finished / total, as a percentage.
- **Feedback coverage** — percentage of sessions with a debrief.

### Recent practice log
Your last ~10 sessions. Each shows the scenario name, persona, status, and mode. Click **Open chat** to resume or **Read feedback** to view the debrief.

### Next drills
A list of all available scenarios. Click any card to see it, or click **New Session** at the top of this section to start fresh.

> Sessions left untouched for more than 48 hours are automatically marked **abandoned** by the system so your log stays clean.

---

## 3. Starting a Session

From the dashboard, click **Start next drill** or **New Session** at the top. You'll see the **New Practice Session** page:

1. **Choose a Scenario** — the situation you'll practice. Pick the one that matches the skill you want to strengthen.
2. **Choose a Persona** — the fictional person you'll be texting. Each has a unique personality and texting style.
3. **Select a Mode** — Simulation or Training (see [Section 8](#8-modes-simulation-vs-training)).
4. Click **Start Session**.

> Each persona and scenario has a tooltip — hover over the section headers for a quick explanation.

> **Deep links:** lessons in a course can link straight into a pre-filled session form (e.g. `/session/new?scenario=…&persona=…`) with the right scenario already selected.

You can click **Cancel** to return to the dashboard without starting.

---

## 4. The Chat Room

Once you start a session, you're in the chat. Here's how it works:

### Message stream
- **You** are on the right side (blue bubbles).
- **The persona** is on the left side (neutral bubbles).

### Your objective
Each scenario comes with a hidden **user objective** shown in a box at the top of the session header. This tells you what to accomplish in this conversation:
- *"Send a better follow-up after a weak opening message"*
- *"Respond warmly and keep the momentum going"*
- *"Address delay briefly without making it awkward"*

Read it. Keep it in mind. Then text like you would in real life.

### Sending messages
- Type into the input box at the bottom.
- Press Enter or click **Send**.
- The persona takes a few seconds to reply (and some personas send delayed follow-ups — you'll get them automatically).
- The app polls every 10 seconds for any delayed persona messages.

### 💡 Ask Coach (hint button)
Above the input form there's a **💡 Ask Coach** button available in every active session. Click it and the coach gives you a 1–2 sentence tactical nudge about your next move — direction only, never a full script. Hints are saved into the conversation so they show up in your history.

If the coach can't generate a hint right now, you'll see a friendly yellow notice — just try again in a moment.

### Ask the coach a question
Expand **Ask the coach** under the hint button to type a free-form question (e.g. *"Am I coming on too strong?"*). The coach answers in context of your live conversation.

### Persona memory
Personas pay attention. As you talk:
- They pick up **facts** you share (your job, your interests, plans you mentioned).
- They track **open loops** (topics that were never resolved).
- Every few exchanges the persona quietly updates its private impression of you.

In later sessions with the same persona, that memory carries over — the persona greets you like someone it already knows.

### Practice pace limits
To keep things fair for everyone, messaging is capped at **30 persona replies per hour**. Hit the cap and you'll see a ⚠️ notice asking you to take a short break — the counter resets on a rolling hour.

### Conduct
Abusive or threatening language is blocked before it reaches a persona, with a clear warning. Personas themselves are trained to disengage gracefully if a conversation turns hostile — they go quiet or exit rather than escalate.

### Navigation (top-right buttons)
Hover over each button for a tooltip:
| Button | What it does |
|---|---|
| **Dashboard** | Leave the session (keeps it in progress) and return to your dashboard. |
| **Debrief** | Generate (or view) coaching feedback for this session. |
| **End Session** | Mark the session complete. Prompts for confirmation. |

You can also click **End Session** or **Debrief** at any time — you don't have to send 10 messages.

### Ended sessions
Once you end a session, the chat input disappears and you get buttons to view the debrief or return to the dashboard.

---

## 5. Ending a Session & Generating a Debrief

### Ending a session
Click **End Session** in the chat header. It asks "End this session?" for confirmation. After confirming:
- The session is marked **completed**.
- A debrief is generated in the background.
- You're redirected to the debrief page.

### Generating a debrief
- From the **chat header**, click **Debrief**.
- From the **dashboard**, click **Read feedback** on a completed session.
- From the **debrief page**, if no debrief exists yet, click **Generate Debrief**.

### What's in a debrief
A debrief is an AI coaching report with:
- **Overall Result** — Success, Partial Success, or Needs Work.
- **Coach Summary** — specific feedback on your conversation.
- **Persona's Perspective** — what the persona thought of you.
- **Strengths** — what you did well.
- **Areas for Improvement** — what to work on.
- **What to Practice Next** — a recommended drill.

### Full Transcript Audit
Under **Conversation Reviewed** there's a collapsible **Full Transcript Audit** accordion. Open it to replay the entire conversation turn by turn — including the persona's **💭 secretly thinking** notes beside their messages, showing what was really going on in their head at each point.

### Replay This Drill
At the bottom of the debrief page, **Replay this practice** starts a brand-new session with the exact same scenario, persona, and mode in one click — perfect for applying what you just learned.

The debrief page also has **Back to Chat** and **Dashboard** buttons at the bottom.

---

## 6. Personas

Each persona is a distinct texting style with a stable pattern and specific quirks. There are three groups:

### Dating Practice Personas

| Name | Style | Best for |
|---|---|---|
| **Emma** | Fast replies, lots of emoji | Warm follow-up |
| **Lena** | Slow replies, thoughtful | Slow burn |
| **Zoe** | Dry one-liners, sharp edge | Banter and energy |
| **Riley** | Voice notes, bursty energy | Banter and energy |
| **Maya** | Measured, cautious, consistent | Slow build |
| **Nora** | Short replies, needs space to warm up | Slow burn |
| **Tessa** | Calls out generic texting | Mixed signals |
| **Brooke** | Hot-and-cold pacing | Mixed signals |

### Review Board Personas
Formal reviewers who push on evidence, process, and clarity.
- **Asha (Chair)** — keeps conversation focused, asks for direct answers.
- **Priya (Skeptic)** — asks for evidence, softens with specifics.
- **Becca (Supportive Reviewer)** — names what works, then sharpens it.
- **Dana (Risk Reviewer)** — flags edge cases and tradeoffs.
- **Morgan (Process Reviewer)** — checklist-minded, procedure-focused.

### Editor Personas
Developmental, line, and copy-edit feedback delivered as margin-style notes.
- **Developmental Editor** — big-picture structure.
- **Line Editor** — voice, rhythm, sentence flow.
- **Copy Editor** — clarity, consistency, polish.

> **Tip:** On the New Session page, hover over any persona card to see their "Usually" pattern and voice sample.

> **Memory:** dating personas build a private memory of you across sessions — facts you share, topics you leave open, and habits they notice. The same persona will treat a repeat student differently from a first-timer.

---

## 7. Scenarios

Each scenario is a specific texting situation to practice. Scenarios are ranked by difficulty (1–10). Hover over scenario cards on the New Session page to see the description and difficulty.

| Scenario | What you practice |
|---|---|
| Start from a weak opener | Recover after sending a boring "hey" |
| Respond to a warm reply | Match energy and suggest a plan |
| Ask one good question | Move past small talk |
| Recover from a dry response | Revive a dying conversation |
| Handle playful teasing | Play along without folding |
| Move from banter to invitation | Transition to a real-world meetup |
| Respond after a delay | Handle being slow without excuse |
| Repair a slightly awkward message | Smooth over something that didn't land |
| Deal with skepticism | Show sincerity without being pushy |
| Handle mixed signals | Stay calm when vibes are inconsistent |
| Set a boundary lightly | Be firm but warm |
| Exit gracefully | End things kindly without ghosting |

Each scenario has a **success condition** (what good looks like) and **failure condition** (what to avoid). The debrief will surface whether you hit the success condition.

---

## 8. Modes: Simulation vs Training

When starting a session, you choose:

### Simulation
A natural, uninterrupted conversation. The persona just texts you like a real person would. There's no in-conversation coaching — you get feedback only from the debrief at the end.
- **Use this when** you want to practice freely, like a rehearsal.

### Training
The persona behaves the same, but the flow adds coaching notes as you go. An inline **Coach Note** bubble appears when your message clearly hurt the interaction:
- Warmth dropped noticeably.
- The persona became irritated.
- You came across as **pushy or needy**.

After the session, the debrief digs deeper into specific moments.
- **Use this when** you want ongoing feedback, or you're new and want to learn as you practice.

> Both modes store the same message stream and produce the same debrief. The difference is whether you get inline coaching notes during the chat. The **Ask Coach** hint button works in both modes.

---

## 9. The Help System

The app has built-in help built right in:

### In-app tooltips
Hover over any button, badge, or stat card throughout the app to see a tooltip explaining what it does. Examples:
- On the dashboard: hover stat cards to see what each metric means.
- On the New Session page: hover scenario/persona/mode headers.
- On the chat page: hover the Dashboard, Debrief, and End Session buttons.

### Help page
Click **Help** in the navbar (top-right of every page) to open the full Help & Guide page. It includes:
- A **Getting Started** step-by-step guide.
- A **Frequently Asked Questions** accordion covering Simulation vs Training, scenarios, personas, ending sessions, slow replies, and resuming sessions.
- A **Navigation Cheat Sheet** table.

> The Help page is available even when you're logged out.

---

## 10. Accounts & Settings

### Your account
Click your email in the navbar (top-right) to open a dropdown:
- **Account settings** — change your email or password (see below).
- **Delete account & data** — opens the data-deletion page (see [Section 12](#12-privacy-terms--deleting-your-data)).
- **Log out** — sign out and back to the login page.

### Account settings (`/account`)
This page lets you change your email and your password:
- **Change email** — enter the new email and your current password. Other sessions are signed out and you stay logged in on this device.
- **Change password** — enter the new password (8+ characters, confirmed) plus your current password. All other devices are signed out immediately.
- If someone tries this page from a stolen session, they're blocked: wrong-password attempts are limited to 8 per 15 minutes.

> **Forgot your password?** There's no email recovery: change it on Account settings if you're still logged in, or ask the operator to reset it from the admin dashboard.

### Application configuration

All application settings are read only from the required local `config.json` file in the directory where you start the app. Copy `config.example.json` to `config.json`, then edit it before launching.

```json
{
  "server": { "http_address": "0.0.0.0:8090" },
  "llm": {
    "base_url": "http://10.101.87.238:1234",
    "api_key": "lm-studio",
    "model": "gemma-4-12b-it-aeon-abliterated-k4",
    "timeout_seconds": 60,
    "use_server_host": true
  },
  "debug": false,
  "scheduler": { "poll_interval_seconds": 30 },
  "payment": { "webhook_secret": "" },
  "bunny": { "library_id": "", "token_key": "", "embed_base_url": "" }
}
```

Run the application with no configuration flags:

```bash
./texting-dojo.exe serve
```

Set `debug` to `true` in `config.json` to print startup, request, flow, LLM timing, scheduler, and error traces to the console. Debug output never includes API keys or message/prompt bodies. The application will not use environment variables, `--debug`, or `--http` as settings.

Optional settings:
- **`payment.webhook_secret`** — shared secret required by the course-purchase webhook (`POST /api/webhooks/payment`). Until it is set, purchase webhooks are rejected.
- **`bunny.*`** — Bunny Stream credentials used to generate signed, expiring video embed URLs for paid lessons. With these empty, lessons still work but show a "video not provisioned" notice instead of a player.

---

## 11. Public Site, Demo & Courses

### Landing page (`/`)
Visitors who aren't logged in get a public marketing page: the product pitch, persona lineup, pricing, and the interactive demo. Logged-in users are sent straight to their dashboard.

### Free 60-second demo drill
The demo is built right into the landing page hero, inside a live phone mockup: you text Tessa through a realistic recovery scenario — three free messages, no account needed. A counter in the phone header shows your remaining turns. Progress lives in a signed browser cookie; nothing is stored on the server.

After your third message, the composer disappears and you reach the end of the free trial: a blurred preview of Tessa's state analysis with a link to the course. Reload the page (or clear the `demo_session` cookie) to retake it.

### Course sales page (`/course/dating`)
The public sales page for **The Modern Dating Playbook** ($97): the problem it solves, a curriculum breakdown (Modules 1–4 mapped to the 12 dojo drills), the offer stack, and the 30-day money-back guarantee.

### My Courses (`/course`)
Purchasers get automatic access: after checkout, our payment provider calls the enrollment webhook, which creates your account (if needed) and activates your enrollment using the email you paid with. **My Courses** appears in the navbar once you're enrolled.

### Lessons
Each lesson contains a protected video player (links expire after 2 hours and can't be hotlinked or shared), plus a **🚀 Launch Lesson Drill** button that drops you straight into the matching simulator scenario with the form pre-filled.

---

## 12. Privacy, Terms & Deleting Your Data

### Cookie notice
On first visit you'll see a small banner explaining that the app uses one essential session cookie strictly for login. No advertising or tracking cookies exist. Dismiss it once and it stays dismissed.

### Privacy policy (`/privacy`)
Your conversations, debriefs, and persona memories are stored in your account only — never sold, shared, or used to train public AI models.

### Terms of service (`/terms`)
All personas are educational simulations. Nothing the app says constitutes professional dating, psychological, or therapy advice.

### Deleting your account (`/delete-data`)
Open **Account settings** in the user menu (or visit `/delete-data`). After confirming:
- Every session, message, debrief, scheduled reply, and persona memory about you is permanently erased.
- Your course enrollments and account record are deleted too.
- You're logged out immediately.

This happens in a single transaction and cannot be undone — there is no grace period.

---

## 13. Troubleshooting

### "LLM health check FAILED" on startup
The AI backend isn't reachable. Check:
- The LLM server (e.g. LM Studio) is running.
- The `llm.base_url` value in `config.json` is correct and reachable from the server machine.
- No firewall is blocking the port.

### Persona reply never appears / chat "goes dead"
- If the LLM server went down mid-session, the reply will fail. Look for an **error alert** under the input box — re-check your LLM server.
- If the persona was sending a **delayed follow-up**, it should arrive within a few minutes. The app polls every 10 seconds.

### "⚠️ You've reached your practice turn limit"
You sent 30 messages within a rolling hour. Take a short break — the window rolls forward continuously, so you can resume soon without waiting for the top of the hour.

### "This message violates the platform conduct rules"
The message was blocked before reaching the persona because it contained explicit abuse or threats. Rephrase respectfully — the drills are hard enough without fighting your practice partner.

### Login / registration issues
- **"An account with that email already exists"** — use **Login** instead.
- **Passwords don't match** — re-type carefully; password must be 8+ characters.
- **Too many login attempts** — login is limited to 10 attempts per 15 minutes; wait a few minutes and try again.
- If you log in but the dashboard doesn't load your data, make sure third-party cookies aren't blocked (the app uses a session cookie).

### Forgot password
The app does not send email: there is no email-based password recovery. If you're still logged in, change your password on [Account settings (`/account`)](#10-accounts--settings). If you can't log in at all, ask the operator to reset your password from the admin dashboard — the `/forgot-password` page explains this.

### Bought the course but My Courses is empty
Enrollment is created by the payment webhook. Check that:
- `payment.webhook_secret` is set in `config.json` and matches the secret configured at the payment provider.
- The webhook was called with the same email as your account (or the one you want provisioned).
- The server logs contain a `Payment webhook processed` line.

### Lesson shows "video not provisioned yet"
Bunny Stream isn't configured for that lesson. An operator needs to set the `bunny.*` values in `config.json` and attach a real video ID to the lesson. The lesson's simulator drill still works meanwhile.

### Error messages aren't showing
The app renders errors inline (red alert boxes) on the same page — you shouldn't see a bare error fragment. If something looks broken:
- Open browser DevTools → check the **Console** tab for JavaScript errors.
- Reload the page and check again.
- The server logs (stdout/stderr) contain detailed error messages — look for `ERROR` lines.

### Session seems stuck on "typing"
The persona is an AI model and may take up to 60 seconds to reply. If it's been longer with no reply and no error, restart the session:
1. End the session (End Session button).
2. Start a new one from the dashboard.

### Still stuck?
Check your server terminal — all errors are logged there. Every user-facing error is also shown in an inline alert inside the app so you always know what happened.
