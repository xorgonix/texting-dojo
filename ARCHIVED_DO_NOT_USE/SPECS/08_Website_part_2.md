# 10_wireframes_and_copy.md

# Texting with Intention — MVP Wireframes and Starter Copy

These are rough wireframes and copy blocks for the coding agent. Use Go templates, HTMX, DaisyUI v5, and simple server-rendered layouts.

---

# 1. Base Layout

## Desktop

```text
-----------------------------------------------------
| Logo: Texting with Intention | Nav Links | Account |
-----------------------------------------------------
|                                                   |
|                 Page Content                      |
|                                                   |
-----------------------------------------------------
| Footer: Communication with Intention              |
-----------------------------------------------------
```

## Mobile

```text
---------------------------------
| Logo                  [Menu]  |
---------------------------------
| Page Content                  |
---------------------------------
| Footer                        |
---------------------------------
```

## Header nav

Public:

```text
Home | How It Works | Principles | About | Start Practicing
```

Signed in:

```text
Dashboard | New Practice | Sessions | Principles | Logout
```

---

# 2. Home Page Wireframe

```text
[Hero]
Practice before you hit send.
AI-assisted texting practice for the moments when the message matters.

[Start Practicing] [How It Works]

Small note:
Not a dating service. Not a social network. A communication practice environment.

[Problem Section]
Texting is easy. Communicating well is not.

[Three Cards]
Choose a scenario | Text a realistic persona | Learn how it landed

[Why Now]
AI can generate words. You still need to mean them.

[CTA]
Ready to practice before it counts?
[Start Practicing]
```

## Home Page Copy

### Hero headline

```text
Practice before you hit send.
```

### Hero subheadline

```text
Rehearse important text conversations with realistic AI personas, then learn how your words may have landed.
```

### Problem section

```text
The hardest messages are not hard because you lack words. They are hard because tone, timing, confidence, pressure, and ambiguity all matter.
```

### Why now section

```text
AI can help generate messages, but communication is more than output. In a world full of generated words, intention becomes the signal.
```

### CTA

```text
Start a practice session and see how your message lands.
```

---

# 3. Principles Page Wireframe

```text
[Page Title]
The Principles of Intentional Texting

[Intro]
Before asking "what should I say?", ask "what am I trying to do?"

[Principle Cards]
1. Know your intention
2. Respect the medium
3. Make it easy to answer
4. Do not force the moment
5. Match energy without chasing
6. Use fewer, better words
7. Preserve dignity
8. Practice before it counts
```

## Principle Card Copy

### Know your intention

```text
Are you opening, clarifying, inviting, repairing, setting a boundary, reconnecting, or exiting? The message should serve the intention.
```

### Respect the medium

```text
Texting is short, fast, and easy to misread. Good texting is usually lighter and more concise than email.
```

### Make it easy to answer

```text
A strong message gives the other person a natural next move.
```

### Do not force the moment

```text
Pressure often creates resistance. Confidence leaves room.
```

### Match energy without chasing

```text
Notice the other person’s energy, but do not become controlled by it.
```

### Use fewer, better words

```text
Over-explaining often weakens a message. Clarity and restraint usually land better.
```

### Preserve dignity

```text
Not every conversation should be won. Sometimes the best move is to exit clearly and calmly.
```

### Practice before it counts

```text
Communication improves with reps. This is a place to get those reps safely.
```

---

# 4. Dashboard Wireframe

```text
[Welcome Card]
Welcome back.
Practice important text conversations before they count.

[Start New Practice Button]

[Suggested Practice Cards]
- Recover from a dry response
- Handle playful teasing
- Set a boundary lightly

[Recent Sessions]
Persona | Scenario | Status | Actions

[Principle Reminder]
Know your intention. Respect the medium. Make it easy to answer.
```

## Dashboard Copy

```text
This is your practice lab. Choose a scenario, text with a simulated persona, and learn how your words land.
```

---

# 5. New Practice Wireframe

```text
[Title]
Start a Practice Session

[Step 1: Choose a Scenario]
Cards grid:
- Start from a weak opener
- Recover from a dry response
- Handle playful teasing
- Move from banter to invitation
- Set a boundary lightly
- Exit gracefully

[Step 2: Choose a Persona]
Cards grid:
- Emma
- Lena
- Zoe
- Riley
- Maya
- Nora
- Tessa
- Brooke

[Step 3: Choose Mode]
( ) Simulation
( ) Training

[Start Practice]
```

## Scenario Card Fields

Show:

```text
name
short description
difficulty badge
initiator badge
skill focus
```

## Persona Card Fields

Show:

```text
name
archetype
short profile
style badges
```

---

# 6. Chat Session Wireframe

## Desktop

```text
-----------------------------------------------------
| Texting with Maya | Scenario: Recover Dry Reply    |
-----------------------------------------------------
| Chat Stream                         | Side Panel   |
|                                     | Objective    |
| Persona: Maya                       | Persona      |
|  "Coffee snob or normal person?"    | Principles   |
|                                     | Actions      |
| You                                 |              |
|  "Depends who is buying."           |              |
|                                     |              |
| Maya                                |              |
|  "Smart answer. Noncommittal..."    |              |
|                                     |              |
| [Type your reply...] [Send]         |              |
-----------------------------------------------------
```

## Mobile

```text
[Header]
Texting with Maya

[Scenario Card collapsible]
Objective + persona summary

[Chat Stream]

[Input bar fixed bottom]
Type your reply... [Send]
```

## Chat Side Panel

Show:

```text
Scenario
User objective
Persona summary
Mode
Quick reminder:
- Know your intention
- Keep it easy to answer
- Do not force the moment

[Generate Debrief]
[End Session]
```

## Chat Bubble Styling

Use DaisyUI chat bubbles:

* user: `chat-end`
* persona: `chat-start`
* coach/system: card/alert style

## Typing Indicator

When waiting for persona:

```text
Maya is thinking...
```

or

```text
Maya is typing...
```

Keep this subtle.

---

# 7. Training Coach Note

In Training Mode, show after persona reply:

```text
Coach Note
Good: You kept it light and specific.
Watch: The second sentence added a little pressure.
Try next: Ask one easy question and leave room.
```

Use a small DaisyUI alert/card.

---

# 8. Debrief Wireframe

```text
[Title]
Session Debrief

[Overall Result Card]
Momentum improved / stalled / declined.

[What Worked]
- ...
- ...

[What Hurt]
- ...
- ...

[Persona Perspective]
From Maya's side, this felt...

[Try Again]
Rewrite your third message with less pressure and more curiosity.

[Actions]
[Start Another Practice] [View Principles] [Back to Dashboard]
```

## Debrief Copy Style

Debrief should be:

* practical
* respectful
* direct
* not therapeutic
* not cruel
* not overlong

Example:

```text
You had a good opening because it was specific and easy to answer. The conversation lost a little momentum when your later message tried to create certainty before the persona had shown enough comfort.
```

---

# 9. About Page Wireframe

```text
[Title]
About Communication with Intention

[Section]
Better communication begins before the words.

[Section]
What this is

[Section]
What this is not

[Section]
The opposite of AI slop

[CTA]
Practice before you hit send.
```

## About Copy

```text
Communication with Intention is built around a simple idea: better communication begins before the words.

Texting with Intention is the first practice environment. It helps people rehearse important text conversations, understand how their messages may land, and build better communication instincts through practice.
```

## What This Is Not

```text
This is not a dating service, matchmaking platform, adult chat product, or social network. We do not introduce people to one another. We provide communication training, simulated practice, and feedback.
```

---

# 10. Footer

Footer text:

```text
Communication with Intention — Practice before it counts.
```

Links:

```text
Home
How It Works
Principles
About
Dashboard
```

Small note:

```text
Early MVP. Built for practice, reflection, and better communication.
```
