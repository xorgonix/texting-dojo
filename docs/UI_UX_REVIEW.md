# Rehearse — UI/UX Review & Design Direction

*A whole-app critique with concrete recommendations. Written after the seven-track
expansion; grounded in what this product actually is.*

---

## 1. What this product is (and why it should drive every visual choice)

Rehearse is a **practice space for emotionally risky conversations**. People arrive
slightly anxious ("will I sound stupid?"), do reps against AI personas, and leave
with coaching feedback. The closest siblings are **Headspace** (calm, low-stimulation,
inviting), **Duolingo** (reps, streaks, friendly momentum), and **Linear** (quiet
modern polish).

That implies a design personality of:

> **Calm confidence. Warm intelligence. Zero clutter.**

Every screen should feel like a *well-lit dojo*: quiet surfaces, one clear thing to
focus on, feedback that encourages rather than judges. The current UI is functional
DaisyUI-default — clean, but generic. The gap between "generic admin panel" and
"premium learning product" is mostly typography, color restraint, spacing rhythm,
and micro-detail. All fixable without an architecture change.

---

## 2. Typography (Google Fonts)

**Current:** Inter (body) + Plus Jakarta Sans (headings). Fine, but interchangeable
with a thousand SaaS apps.

**Recommendation — an editorial pairing that signals "you will learn here":**

| Role | Font | Weights | Why |
|---|---|---|---|
| Display / headings | **Fraunces** | 600, 700 (opsz auto) | A warm, slightly literary serif. Instantly reads "course/book", not "admin tool". Expensive-feeling at large sizes with tight tracking. |
| Body / UI | **Inter** | 400, 500, 600 | Keep it. Best-in-class UI legibility; chat bubbles stay crisp. |
| Numeric emphasis | Inter tabular-nums (`font-feature-settings`) | — | Stat cards stop jittering as numbers update. |

```css
/* layout.html */
h1, h2, h3, .brand-font {
    font-family: "Fraunces", Georgia, serif;
    letter-spacing: -0.02em;
}
body { font-family: Inter, ui-sans-serif, system-ui; }
```

Load: `https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,600;9..144,700&family=Inter:wght@400;500;600&display=swap`

Rules of thumb: headings never smaller than `text-xl`; body line-height 1.6;
max paragraph measure `65ch`.

---

## 3. Color

**Current:** blue primary, warm secondary, amber accent on near-white base. The issue
isn't the hues — it's that **everything is blue**, so nothing guides the eye and the
seven tracks feel identical.

### 3.1 Core palette (replace the theme block in layout.html)

```css
:root, [data-theme="rehearse"] {
    /* Deep ink navy — calmer and richer than pure black text */
    --color-base-content: oklch(28% 0.04 262);
    /* Warm paper white instead of clinical white */
    --color-base-100: oklch(98.5% 0.004 85);
    --color-base-200: oklch(96% 0.006 85);
    --color-base-300: oklch(92% 0.008 85);

    /* One confident accent: electric indigo (trust + focus) */
    --color-primary: oklch(52% 0.21 273);
    --color-primary-content: oklch(98% 0.01 273);

    --color-secondary: oklch(70% 0.16 40);   /* terracotta — human warmth */
    --color-accent:   oklch(78% 0.15 170);   /* sage-teal — "coach" moments */

    --color-neutral: oklch(24% 0.03 262);
    --color-success: oklch(63% 0.17 155);
    --color-warning: oklch(75% 0.15 75);
    --color-error:   oklch(58% 0.2 25);
}
```

The warm-paper base (`base-100` shifted toward yellow at ~98.5%) is the single
cheapest "expensive" upgrade — it's what Notion, Headspace, and every premium
reading app do versus default-white SaaS.

### 3.2 Track accents (identity per course)

Give each track a hue used on its landing hero, demo gauge, curriculum badges:

| Track | Accent | oklch |
|---|---|---|
| Modern Dating | Indigo (default primary) | `52% .21 273` |
| Second Chapter | Terracotta | `62% .15 40` |
| Executive Comms | Steel sky | `58% .12 240` |
| De-Escalation | Sage teal | `60% .11 175` |
| Boundaries | Emerald | `60% .15 155` |
| Cold DM | Violet | `55% .2 295` |
| Casual English | Amber | `75% .14 80` |

Implementation: pass the track id into the template and set
`style="--track: oklch(...)"`, then components use `bg-[--track]` utilities. One
CSS variable, zero component duplication.

### 3.3 Restraint rules

- **One accent per screen.** Primary CTA = only filled button visible.
- Error/warning/success reserved for their semantics — never decorative.
- Grays come from the navy-tinted scale above, never pure gray.

---

## 4. Layout & spacing

### 4.1 A consistent page-header pattern (biggest structural win)

Today every page invents its own header. Standardize one partial:

```
[breadcrumb · small]
H1 (Fraunces)
one-line description (base-content/60)
[action button(s), right-aligned on desktop]
──────────────────────────────────────
```

Apply to dashboard, people, reviews, new-session, course pages. This alone makes
the app feel designed.

### 4.2 Width discipline

| Context | Max width |
|---|---|
| Chat room | `max-w-xl` (640px) — messaging is intimate |
| Forms, settings, debrief | `max-w-2xl` |
| Dashboards, lists | `max-w-4xl` |
| Marketing landings | `max-w-6xl` |

Current chat is `max-w-2xl` — tighten to `xl`. Wide chats read like email.

### 4.3 Spacing rhythm

Commit to a 4px scale used consistently: card padding `p-5` (not mixed p-3/p-4/p-6),
section gaps `gap-6` within, `space-y-10` between sections, page top padding
`pt-8 pb-20`. Vertical breathing room is the cheapest luxury signal — most pages
are currently too dense by ~30%.

### 4.4 Cards: fewer, flatter

The app over-cards: cards inside cards inside sections. Recommendation:
- One elevation level only (`bg-base-200 rounded-2xl shadow-sm`, no borders unless interactive).
- Group related stats into a single card with dividers rather than four separate boxes.
- On mobile, drop shadows entirely; separation via the warm base-scale does the work.

---

## 5. Controls

| Current | Recommendation | Why |
|---|---|---|
| Radio inputs for scenario/persona/mode | **Selectable cards** (`peer-checked:ring-2 ring-primary`) with icon + title + one-liner | Radios force reading every label; cards communicate at a glance and feel premium |
| Mode select (Simulation/Training) | **Segmented toggle** (DaisyUI `join`) | It's a binary; don't render it as two big radio rows |
| LLM waiting states | **Skeletons + always-visible typing dots** in chat; disable send with spinner-in-button | "Is it frozen?" is the #1 anxiety in an LLM app |
| Coach hints appear mid-list | Distinct **coach chip style** (accent-tinted bubble, small caps label) so coach vs persona vs user is unmistakable | Currently coach bubbles read too close to persona bubbles |
| Debrief scores (text lists) | **Horizontal meter bars** (label + bar + number) for warmth/clarity/pressure | Numbers alone don't teach; bars show *how far* from target |
| Errors as red alerts | Keep, but add **recoverable actions in the alert** ("Retry" button inside) | Every error should offer the next step |
| Empty states | Illustrated empty states with one CTA ("No drills yet — start your first") | Empty screens are onboarding moments |

Touch targets: enforce `min-h-11` (44px) on all interactive elements — several
current buttons are 32px, below iOS minimum.

Focus visibility: add a global `:focus-visible { outline: 2px solid var(--color-primary); outline-offset: 2px }`.

---

## 6. Screen-specific notes

**Landing page** — strongest page already. Add: real persona avatars (even abstract
gradient-initial circles), social-proof strip under hero, and sticky nav CTA
("Try free drill") once scrolled past hero.

**Chat room** — sacred ground. Recommendations:
1. Persona name + tiny avatar pinned in header with live state hint (subtle dot: green/amber/red = mood) — teaches the hidden-state concept viscerally.
2. Day/time separators after long gaps.
3. Composer: keep autosize; add send-on-Enter hint text under input on desktop only.
4. When session ends: gentle full-panel transition to "session complete" state rather than swapping footer text.

**Debrief** — this is the *payoff* screen; make it ceremonial:
- Big Fraunces verdict headline ("A strong recovery.") instead of a badge.
- Meter bars per skill (§5).
- Transcript audit accordion: persona thoughts styled as marginalia (italic, left rule, accent tint) — feels like a teacher's margin notes.

**Dashboard** — lead with ONE next action ("Continue your drill →"), then stats.
Stat cards → single strip with dividers. Add streak/consistency indicator later.

**Marketing track pages** — already data-driven and consistent. Add the track
accent variable and real screenshots of the demo widget (static mock) above the fold.

---

## 7. Motion

- Durations: 150ms (hover/focus), 250ms (panels/accordions), 400ms (page-level reveals).
- One entrance pattern: fade-up 8px on section load. Nothing bouncy.
- Respect `prefers-reduced-motion: reduce` globally (kill transforms, keep opacity).
- The demo gauges and morph sliders are the signature animations — keep them smooth
  (`transition-all duration-700 ease-out`) and they'll carry the "premium" perception.

---

## 8. Implementation plan (sequenced by impact ÷ effort)

| Phase | Change | Effort | Impact |
|---|---|---|---|
| 1 | Fonts (Fraunces + Inter) & warm-paper palette swap in `layout.html` | ~1 hr | ★★★★★ |
| 2 | Shared page-header partial applied across app pages | 2–3 hrs | ★★★★ |
| 3 | New Session page → selectable cards + segmented mode toggle | half day | ★★★★ |
| 4 | Debrief meters + transcript marginalia styling | half day | ★★★★ |
| 5 | Chat: avatar/mood dot, separators, coach chip restyle | 1 day | ★★★ |
| 6 | Track accent variables across marketing pages | half day | ★★★ |
| 7 | Spacing/card-flattening sweep, empty states, focus rings | 1–2 days | ★★★ |

Phases 1–2 are a Friday-afternoon job and would transform perceived quality more
than anything else in this document.

---

## 9. Explicit non-goals

- No dark mode until the light theme is excellent (two mediocre themes < one great one).
- No illustrations/brand mascot yet — photography-free gradient initials are enough.
- No custom icon set — Lucide (already loaded) is right.
