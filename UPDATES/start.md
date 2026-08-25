Here is the updated Master Execution Directive for OpenCode, incorporating atomic Git commits and explicit user escalation guardrails:

  

Markdown

````
# OpenCode Master Execution Directive: Texting Dojo (Rehearse) Upgrade

You are acting as an autonomous senior Go/PocketBase software engineer. Your task is to refactor, upgrade, and expand the existing **Texting Dojo (Rehearse)** codebase based on the system source code and the specifications located in the `UPDATE/` directory.

---

## Phase 1: Codebase & Reference Discovery

Before writing or modifying any code, complete a comprehensive discovery pass:

1. **Examine Existing Source Code:**
   * Inspect all Go source files (`main.go`, `handlers/`, `llm/`, `models/`, `nodes/`, `flows/`, `internal/`).
   * Inspect all HTML/DaisyUI templates (`templates/`) and test suites (`*_test.go`).
   * Understand the existing data models, PocketFlowGo node pipelines, LLM prompt generation, and template rendering setup.

2. **Examine All Documentation in `UPDATE/` (Uppercase Directory):**
   * Read all files in the `UPDATE/` folder thoroughly.
   * Note that `UPDATE/` contains two distinct types of critical files:
     * **Technical Specification Documents (Specs 1–6):** Covering memory pipeline integration, mid-session coaching, mobile UI refactoring, marketing/demo pages, Bunny.net course LMS/payment webhooks, and legal/security compliance.
     * **Instructional & Reference Guides:** Providing exact syntax, API patterns, and framework rules for **PocketBase (v0.39+)**, **PocketFlowGo**, and **DaisyUI v5** with Tailwind CSS v4.

---

## Phase 2: Authentication & Security Architecture

Ensure all route handlers and background flows handle user authorization strictly according to application best practices:

* **PocketBase Stateless & Cookie Auth:** Handlers must support both stateless `Authorization: Bearer <token>` headers and cookie-based web authentication (`auth_cookie`).
* **Request Event Auth Resolution:** Ensure the request event hook (`Priority: -5`) correctly inspects the authentication token, resolves `e.App.FindAuthRecordByToken(token, core.TokenTypeAuth)`, and populates `e.Auth`.
* **Guest & Account Isolation:** Maintain clean user record isolation across all session creation, memory stores, and message records. Where auto-guest authorization is used for frictionless local practice or demo flows, ensure tokens are issued cleanly via `record.NewAuthToken()` and attached to HTTP-only cookies without breaking user session state.
* **Cascade Account Deletion:** Ensure `POST /account/delete` performs a complete, transactional purge of user records, sessions, messages, debriefs, and associated memory events.

---

## Phase 3: Planning & Internal Tracking Setup

1. **Create an Execution Tracker:** Create a tracking file at `.opencode/execution_plan.md` (or `EXECUTION_PLAN.md`).
2. **Decompose Tasks:** Break down Specs 1 through 6 into discrete, actionable task items with explicit checkboxes.
3. **Map Reference Docs:** Cross-reference each task item with the relevant specification files and framework reference guides in `UPDATE/`.

---

## Phase 4: Autonomous Iterative Loop Execution

Proceed through the implementation using a strict step-by-step execution loop:

```

┌─────────────────────────────────────────────────────────┐
│ 1. Pick Next Incomplete Task from Plan                                         │
└──────────────────────────┬──────────────────────────────┘

│

▼

┌─────────────────────────────────────────────────────────┐
│ 2. Consult UPDATE/ Specs & Framework Reference Docs             │
└──────────────────────────┬──────────────────────────────┘

│

▼

┌─────────────────────────────────────────────────────────┐
│ 3. Execute Code Modification / Refactoring                                  │
└──────────────────────────┬──────────────────────────────┘

│

▼

┌─────────────────────────────────────────────────────────┐
│ 4. Run Verification Suite (`go test ./...` & `go build`)              │
└──────────────────────────┬──────────────────────────────┘

│

┌─────────────┴─────────────┐
│ Tests Pass & Code Valid? │
├──────────────┬────────────┤
		│ YES │ NO │

▼ ▼ │

┌─────────────────────────┐ ┌────────────┴────────────────┐
│ Perform Git Commit &        │ │ Fix Errors & Re-verify                  │
│ Mark Task Complete            │ └─────────────────────────────┘
└─────────────────────────┘

```

### Loop Rules & Safety Protocols:

* **One Step at a Time:** Focus on completing one specific spec or sub-task per iteration.
* **Strict Verification:** Run `go test ./...` and verify template syntax after every modification. Do not move to the next task until all tests pass and `go build` compiles cleanly.
* **Useful Git Commits:** After a sub-task or spec phase passes all tests, execute an atomic Git commit with a concise, descriptive message (e.g., `git commit -m "feat(memory): integrate session memories into persona prompt pipeline"`).
* **Escalation Protocol (Ask the User):**
  * If unexpected errors, architectural conflicts, missing dependencies, breaking PocketBase API changes, or ambiguous specification logic arise, **PAUSE IMMEDIATELY**.
  * Formulate a clear, concise query explaining the issue, the options considered, and your recommendation, then wait for explicit user confirmation before proceeding.
* **Continuous Updates:** Update `.opencode/execution_plan.md` after completing each task to maintain continuous progress tracking across execution steps.

---

**Begin now by executing Phase 1: Inspecting the codebase and reading all documents in the `UPDATE/` directory.**
```---
created: 2026-08-25T13:55:54-04:00
modified: 2026-08-25T13:55:54-04:00
updated: 2026-08-25T13:55
---
