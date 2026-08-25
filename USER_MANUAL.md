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
11. [Troubleshooting](#11-troubleshooting)

---

## 1. Quick Start

### Run the app

```bash
go run . serve
```

Open your browser to **`http://127.0.0.1:8090`**.

> On startup the server logs your LLM configuration and runs a health check. If you see **"LLM health check FAILED"**, the AI backend isn't reachable — see [Troubleshooting](#11-troubleshooting).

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

---

## 3. Starting a Session

From the dashboard, click **Start next drill** or **New Session** at the top. You'll see the **New Practice Session** page:

1. **Choose a Scenario** — the situation you'll practice. Pick the one that matches the skill you want to strengthen.
2. **Choose a Persona** — the fictional person you'll be texting. Each has a unique personality and texting style.
3. **Select a Mode** — Simulation or Training (see [Section 8](#8-modes-simulation-vs-training)).
4. Click **Start Session**.

> Each persona and scenario has a tooltip — hover over the section headers for a quick explanation.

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
The persona behaves the same, but the flow adds coaching notes as you go (system messages that flag patterns). After the session, the debrief digs deeper into specific moments.
- **Use this when** you want ongoing feedback, or you're new and want to learn as you practice.

> Both modes store the same message stream and produce the same debrief. The difference is whether you get inline coaching notes during the chat.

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
- **Dashboard** — return to your progress overview.
- **New Session** — skip straight to starting a new practice.
- **Help** — the full help guide.
- **Logout** — sign out and back to the login page.

### Application configuration

All application settings are read only from the required local `config.json` file in the directory where you start the app. Copy `config.example.json` to `config.json`, then edit it before launching.

```json
{
  "server": { "http_address": "0.0.0.0:8090" },
  "llm": {
    "base_url": "http://10.101.87.238:1234",
    "api_key": "lm-studio",
    "model": "gemma-4-12b-it-aeon-abliterated-k4",
    "timeout_seconds": 60
  },
  "debug": false,
  "scheduler": { "poll_interval_seconds": 30 }
}
```

Run the application with no configuration flags:

```bash
./texting-dojo.exe serve
```

Set `debug` to `true` in `config.json` to print startup, request, flow, LLM timing, scheduler, and error traces to the console. Debug output never includes API keys or message/prompt bodies. The application will not use environment variables, `--debug`, or `--http` as settings.

---
## 11. Troubleshooting

### "LLM health check FAILED" on startup
The AI backend isn't reachable. Check:
- The LLM server (e.g. LM Studio) is running.
- The `llm.base_url` value in `config.json` is correct and reachable from the server machine.
- No firewall is blocking the port.

### Persona reply never appears / chat "goes dead"
- If the LLM server went down mid-session, the reply will fail. Look for an **error alert** under the input box — re-check your LLM server.
- If the persona was sending a **delayed follow-up**, it should arrive within a few minutes. The app polls every 10 seconds.

### Login / registration issues
- **"An account with that email already exists"** — use **Login** instead.
- **Passwords don't match** — re-type carefully; password must be 8+ characters.
- If you log in but the dashboard doesn't load your data, make sure third-party cookies aren't blocked (the app uses a session cookie).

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
