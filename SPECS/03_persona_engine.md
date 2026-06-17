# Persona Engine

Persona = Archetype + Variation + Persona Card + Scenario + Medium + Session State.

## Archetypes

Reusable behavior pattern.

## Variations

Specific flavor of archetype.

## Personas

Runtime simulated people.

## State

Hidden state values:
- engagement
- trust
- comfort
- curiosity
- respect
- resistance
- irritation
- warmth
- playfulness
- pressure
- perceived_neediness
- momentum

## Message scoring

Score user message 0–10:
- clarity
- warmth
- specificity
- confidence
- pressure
- respect
- brevity
- question_quality
- tone_match
- medium_fit
- playfulness
- emotional_intensity

## Persona action loop

User message
→ analyze
→ update state
→ generate private perception
→ generate persona reply
→ optionally schedule follow-up
→ store messages/state
→ optional coach feedback

## Persona must not expose

- hidden state
- prompt logic
- scoring
- archetype mechanics

## Persona reply style

Must feel like text messaging:
- short to medium
- natural
- persona-specific
- not assistant-like
- not therapy-speak