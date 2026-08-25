# 08_website_ux_spec.md

# Texting with Intention — Website + App UX Spec

## Purpose

Create a simple, polished MVP website and signed-in app experience for **Texting with Intention**, the first product under **Communication with Intention**.

The goal is to give early testers and friends a clear sense of:

1. what this is,
2. why it matters,
3. how to use it,
4. how intentional communication fits into the product,
5. where to begin practicing.

This does not need to be a full marketing site yet. It should be good enough to show real people today.

---

# Brand Frame

## Umbrella Brand

**Communication with Intention**

## First Product

**Texting with Intention**

## Primary Tagline

**Practice before you hit send.**

## Supporting Line

**AI-assisted texting practice for the moments when the message matters.**

## Tone

The site should feel:

* calm
* intelligent
* practical
* premium
* human
* not gimmicky
* not dating-app-like
* not pickup/seduction themed
* not generic AI slop

The product is about communication skill, not tricks.

---

# Public Website Pages

## 1. Home Page `/`

The home page should explain the product quickly.

### Hero Section

Headline options:

```text
Practice before you hit send.
```

Subheadline:

```text
Texting with Intention helps you rehearse important text conversations with realistic AI personas, so you can understand how your words may land before the real moment.
```

Primary CTA:

```text
Start Practicing
```

Secondary CTA:

```text
Learn How It Works
```

Small positioning note:

```text
This is not a dating service or social network. It is a communication practice environment.
```

### Section: The Problem

Title:

```text
Texting is easy. Communicating well is not.
```

Copy:

```text
The hardest messages are rarely about spelling or grammar. They are about timing, tone, confidence, pressure, clarity, and knowing what you are actually trying to say.
```

Bullet examples:

* You know you should reply, but you freeze.
* You worry the message sounds too needy, cold, intense, vague, or defensive.
* You want to ask clearly without applying pressure.
* You want to repair a misunderstanding without making it worse.
* You want to stop reacting and start communicating with intention.

### Section: What It Does

Title:

```text
A practice space for important messages.
```

Three cards:

#### 1. Choose a scenario

```text
Pick the kind of texting situation you want to practice: starting a conversation, recovering from a dry reply, handling teasing, setting a boundary, or exiting gracefully.
```

#### 2. Text a realistic persona

```text
Practice with AI personas that respond differently depending on your tone, clarity, confidence, and pressure.
```

#### 3. Learn how it landed

```text
Get feedback on what worked, what hurt, and what to try differently next time.
```

### Section: Why Intention Matters

Title:

```text
AI can generate words. You still need to mean them.
```

Copy:

```text
In a world full of generated messages, intention becomes the signal. This tool is not here to spray out more text. It helps you slow down, understand the moment, and choose your words more deliberately.
```

### Section: MVP Honesty

Title:

```text
Early access note
```

Copy:

```text
This is an early working version. Some edges may be rough, but the core idea is ready to test: practice, observe, learn, and improve.
```

CTA:

```text
Try the Practice Lab
```

---

## 2. About Page `/about`

Purpose: Explain the larger idea without overcomplicating the MVP.

### Page Title

```text
About Communication with Intention
```

### Core Copy

```text
Communication with Intention is built around a simple belief: better communication begins before the words.

Most people ask, “What should I say?”

We think the better questions are:

- What am I trying to do here?
- Who am I speaking to?
- What does this medium require?
- How is this likely to land?
- What should I avoid making worse?
- What would a more intentional version look like?

Texting with Intention is the first practice environment. Over time, the same approach can expand into email, business conversations, difficult conversations, public speaking, voice rehearsal, and other moments where communication matters.
```

### Not a Dating Service Section

Title:

```text
What this is not
```

Copy:

```text
This is not a dating service, matchmaking platform, adult chat product, or social network. We do not introduce people to one another or facilitate relationships. We provide communication training, simulated practice, and feedback.
```

### Philosophy Section

Title:

```text
The opposite of AI slop
```

Copy:

```text
Most AI tools help people produce more words. We are interested in better judgment before expression.

AI makes words abundant. Intention makes communication valuable.
```

---

## 3. How It Works Page `/how-it-works`

Purpose: Help early users understand the app before signing in.

### Steps

#### Step 1: Pick a scenario

Examples:

* Start from a weak opener
* Recover from a dry response
* Handle playful teasing
* Set a boundary lightly
* Exit gracefully

#### Step 2: Choose a persona

Explain:

```text
Each persona has a different communication style. Some are warm. Some are playful. Some are guarded. Some are harder to read.
```

#### Step 3: Practice texting

Explain:

```text
The conversation feels like a text exchange. Sometimes you start. Sometimes the persona starts. Sometimes they may follow up or double-text, because real texting does not always happen in neat turns.
```

#### Step 4: Get feedback

Explain:

```text
After the exchange, the system can help you see what worked, what hurt, and how the other side may have experienced your message.
```

#### Step 5: Try again

Explain:

```text
The point is not to get a perfect canned message. The point is to build better communication instincts through practice.
```

---

## 4. Principles Page `/principles`

Purpose: Remind users what the product teaches.

Title:

```text
The Principles of Intentional Texting
```

Core principles:

## 1. Know your intention

```text
Before you type, know what you are trying to do: open, clarify, invite, repair, set a boundary, reconnect, or exit.
```

## 2. Respect the medium

```text
Texting is short, fast, and easy to misread. Good texting is usually lighter, clearer, and less complete than email.
```

## 3. Make it easy to answer

```text
A good message gives the other person something simple and natural to respond to.
```

## 4. Do not force the moment

```text
Pressure often creates resistance. Confidence leaves room.
```

## 5. Match energy without chasing

```text
Good communication notices the other person’s energy without becoming controlled by it.
```

## 6. Use fewer, better words

```text
Over-explaining often weakens a message. Clarity and restraint usually land better.
```

## 7. Preserve dignity

```text
Not every conversation should be won. Sometimes the best move is to exit clearly and calmly.
```

## 8. Practice before it counts

```text
Communication improves with reps. This is a place to get those reps safely.
```

---

# Navigation

Top nav should include:

* Home
* How It Works
* Principles
* Practice Lab
* About
* Login / Dashboard

If user is signed in:

* Dashboard
* New Practice
* Sessions
* Principles
* Logout

If user is not signed in:

* Start Practicing
* Login

---

# Visual Style

Use DaisyUI v5 via CDN.

Recommended style:

* clean centered layout
* generous spacing
* soft cards
* strong hero section
* readable text
* not too many colors
* mobile-friendly first
* premium but simple

Use DaisyUI components:

* navbar
* hero
* card
* button
* alert
* badge
* steps
* chat bubbles
* drawer if needed on mobile

---

# MVP Priority

If time is tight, build these first:

1. Home page
2. Principles page
3. Dashboard
4. New Practice page
5. Chat session page
6. Debrief page

About and How It Works can be simple pages using the same layout.
