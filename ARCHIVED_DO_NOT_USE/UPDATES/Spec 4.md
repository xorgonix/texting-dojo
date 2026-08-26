---
created: 2026-08-25T13:40:16-04:00
modified: 2026-08-25T13:45:36-04:00
updated: 2026-08-25T13:45
---
This specification details the architecture for the public acquisition funnel, including the main platform landing page, the targeted dating course sales page, and the ungated 3-turn interactive demo widget.

  
````

## Spec 4: Public Marketing Site, Sales Page & 3-Turn Demo Widget

### 1. Main Platform Landing Page (`GET /`)

**Current Deficit:** The root path (`/`) currently redirects authenticated users to the dashboard and unauthenticated visitors to `/login`, offering no public-facing marketing interface or product overview.

  

**Technical Specification:**

  

- **Route Handler (`handlers/routes.go` & `handlers/marketing.go`):**
    
      
    - Update `GET /` to render `templates/landing.html` for unauthenticated visitors.
        
          
        
    - If the request contains a valid `auth_cookie`, redirect directly to `/dashboard`.
        
          
        
- **Page Architecture & Content Sections (`templates/landing.html`):**
    
      
    - **Hero Section:** Headline: _"Stop Losing Matches to Bad Texting."_ Subhead: _"Rehearse your messages in a risk-free simulator before you hit send in real life."_ Primary CTA: _"Try a Free 60-Second Drill"_ (smooth-scrolls to the demo widget).
        
          
        
    - **"Flight Simulator" Value Proposition:** Three core pillars highlighting Real Reactions (AI personas with dynamic boundaries), Zero Risk (making mistakes in practice), and Instant Coaching (debrief reports on warmth, pressure, and brevity).
        
          
        
    - **Interactive Persona Lineup Showcase:** Preview cards displaying Emma, Zoe, Tessa, Liam, and Marcus with texting habit tags and voice sample quotes.
        
          
        
    - **Curriculum Catalog & Pricing Grid:** Cards for _The Modern Dating Playbook_ ($97 bundle box) and upcoming communication tracks.
        
          
        

### 2. Modern Dating Course Sales Page (`GET /course/dating`)

**Current Deficit:** There is no dedicated sales page to convert organic or social media traffic interested in the $97 course bundle.

  

**Technical Specification:**

  

- **Route Registration (`handlers/routes.go`):**
    
      
    - Register public GET route `/course/dating` rendering `templates/sales_dating.html`.
        
          
        
- **Page Architecture & Conversion Layout (`templates/sales_dating.html`):**
    
      
    - **Hero Section:** Headline: _"Never Wonder 'What Should I Text Back?' Again."_ Subhead: _"The video playbook and interactive simulator that turns dry messaging into effortless dates."_
        
          
        
          
        
    - **The Problem ("The Silent Feedback Loop"):** Addresses the frustration of cold threads and text anxiety.
        
          
        
    - **Curriculum Breakdown Accordion:** DaisyUI accordion rendering Modules 1–4 (Weak Openers, Banter, Asking Out, Mixed Signals) mapped directly to the 12 Dojo scenarios.
        
          
        
    - **Offer Value Stack ($97 Bundle Box):** Full Video Course + 6 Months Unlimited Simulator Access + PDF Texting Cheat Sheet + Merchant of Record checkout trigger button.
        
          
        
    - **Risk Reversal Guarantee:** 30-day money-back guarantee banner (_"Run 5 drills. If your real-world texting confidence doesn't skyrocket, get a full refund."_).
        
          
        

### 3. Ungated 3-Turn Interactive Demo Widget (`POST /demo/turn`)

**Current Deficit:** Visitors must register or log in before experiencing persona state changes or testing the simulator.

  

**Technical Specification:**

  

- **Route & Endpoint (`handlers/routes.go` & `handlers/demo.go`):**
    
      
    - Register public route `POST /demo/turn`.
        
          
        
- **Session Cookie State Tracking:**
    
      
    - Track demo progress using an encrypted HTTP cookie (`demo_session` holding `turn_count`).
        
          
        
    - Pre-select a fixed scenario (`weak-opener`) and persona (`tessa`) for all public demo turns.
        
          
        
- **Turn Execution Mechanics (`handlers/demo.go`):**
    
      
    - **Turns 1 & 2:** Process user input against the persona engine, update transient state, and return `templates/partials/demo_turn.tmpl` displaying the chat bubbles.
        
          
        
    - **Turn 3 (Conversion Gate):** When `turn_count == 3`, pause execution and return an HTMX partial containing a blurred preview overlay of the persona state analysis alongside an enrollment modal:
        
          
        
        HTML
        
        ```
        <div class="relative rounded-2xl overflow-hidden border border-base-300 bg-base-200 p-6 text-center">
            <!-- Blurred Analysis Backdrop -->
            <div class="filter blur-md select-none opacity-40">
                <p>Tessa's Warmth: -2 | Irritation: +3</p>
                <p>Private Perception: "This opener felt generic and forced."</p>
            </div>
            <!-- CTA Overlay Modal -->
            <div class="absolute inset-0 flex flex-col items-center justify-center bg-base-300/90 p-6">
                <h3 class="text-xl font-bold">You've Reached the End of Your Free Trial</h3>
                <p class="text-sm text-base-content/70 mt-2 max-w-md">
                    Tessa's warmth dropped by -2. Want to see why and unlock full debriefs for all 18 personas?
                </p>
                <a href="/course/dating" class="btn btn-primary mt-4">Enroll in The Modern Dating Playbook ($97)</a>
            </div>
        </div>
        ```
        

### 4. Agentic Execution Checklist for OpenCode

1. **`handlers/routes.go`**:
    
      
    - Add public routes: `GET /`, `GET /course/dating`, and `POST /demo/turn`.
        
          
        
    - Update home handler to render `landing.html` for non-logged-in visitors while redirecting authenticated users to `/dashboard`.
        
          
        
2. **`handlers/demo.go`**:
    
      
    - Implement `demoTurnHandler` managing `demo_session` cookies, fixed scenario context (`weak-opener` / `tessa`), and the Turn 3 conversion gate overlay.
        
          
        
3. **`templates/landing.html`**:
    
      
    - Build the main landing page with the hero section, persona lineup showcase, pricing grid, and embedded interactive demo widget container.
        
          
        
4. **`templates/sales_dating.html`**:
    
      
    - Build the dating course sales page with curriculum accordions, value stack breakdown, and $97 checkout triggers.
        
          
        
5. **`templates/partials/demo_turn.tmpl`**:
    
      
    - Create the HTMX partial for public demo message turns and Turn 3 gated overlay.
        
          
        
6. **Tests**:
    
      
    - Add unit tests in `handlers_test.go` verifying that `POST /demo/turn` increments cookie turn counts, respects the 3-turn limit, and returns the gated CTA modal on Turn 3.
        
          
        

