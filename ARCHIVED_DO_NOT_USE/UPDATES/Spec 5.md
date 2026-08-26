---
created: 2026-08-25T13:40:25-04:00
modified: 2026-08-25T13:45:53-04:00
updated: 2026-08-25T13:45
---
This specification details the self-hosted course LMS, SHA-256 signed video token delivery with Bunny.net, Merchant of Record (MoR) payment webhook ingestion, and one-tap scenario deep-linking.

  
````

## Spec 5: Course LMS, Bunny.net Video Tokens & MoR Webhook Engine

### 1. Database Schema Expansion (`models/schema.go` & `models/seed.go`)

**Current Deficit:** PocketBase lacks collections to represent course structures, lesson video references, user enrollments, or deep-linked scenario relationships.

  

**Technical Specification:**

  

- **`courses` Collection (`models/schema.go`):**
    
      
    - Fields: `title` (text, required), `slug` (text, required), `description` (editor), `price_cents` (number), `status` (select: `draft`, `active`, `archived`).
        
          
        
- **`modules` Collection (`models/schema.go`):**
    
      
    - Fields: `title` (text, required), `order` (number), `description` (editor).
        
          
        
    - Relation: `course` $\rightarrow$ relation to `courses` (max 1).
        
          
        
- **`lessons` Collection (`models/schema.go`):**
    
      
    - Fields: `title` (text, required), `slug` (text, required), `order` (number), `bunny_video_id` (text, required), `summary_md` (editor).
        
          
        
    - Relations: `module` $\rightarrow$ relation to `modules` (max 1), `scenario` $\rightarrow$ relation to `scenarios` (max 1).
        
          
        
- **`user_enrollments` Collection (`models/schema.go`):**
    
      
    - Fields: `status` (select: `active`, `canceled`, `refunded`), `enrolled_at` (date).
        
          
        
    - Relations: `user` $\rightarrow$ relation to `users` (max 1), `course` $\rightarrow$ relation to `courses` (max 1).
        
          
        
- **Collection Registration:** Add all four collections to `RegisterCollections()` pass 1 and relation pass.
    
      
    

### 2. MoR Webhook & User Auto-Provisioning (`POST /api/webhooks/payment`)

**Current Deficit:** There is no webhook endpoint to handle asynchronous payment success events from Dodo Payments, Polar.sh, or Stripe to automatically provision user accounts and grant course access.

  

**Technical Specification:**

  

- **Route Registration (`handlers/routes.go`):**
    
      
    - Register public POST route `/api/webhooks/payment`.
        
          
        
- **Config Key Additions (`internal/config/config.go`):**
    
      
    - Add `PaymentConfig` to `Config` struct: `WebhookSecret` (string).
        
          
        
- **Webhook Handler (`handlers/payments.go` - `paymentWebhookHandler`):**
    
      
    1. **Signature Verification:** Verify incoming webhook signature header against `config.json`'s `payment.webhook_secret`.
        
          
        
    2. **Payload Parsing:** Extract `customer_email`, `customer_name`, and `course_slug`.
        
          
        
    3. **User Account Provisioning:**
        
          
        - Check if email exists in `users`.
            
              
            
        - If missing, create a new record in `users` with a random 16-character password, set `verified = true`, and send a welcoming email.
            
              
            
    4. **Enrollment Activation:**
        
          
        - Find target course in `courses` by `course_slug`.
            
              
            
        - Create or update record in `user_enrollments` setting `status = "active"` and `enrolled_at = now()`.
            
              
            
    5. Return 200 OK (`{"status":"success"}`).
        
          
        

### 3. Protected Video Delivery & Signed Token Generator (`internal/security/bunny.go`)

**Current Deficit:** Video embeds directly referencing video IDs can be extracted, hotlinked, or shared outside paid accounts.

  

**Technical Specification:**

  

- **Bunny Configuration (`internal/config/config.go`):**
    
      
    - Add `BunnyConfig` to `Config`: `LibraryID` (string), `TokenKey` (string), `EmbedBaseURL` (string).
        
          
        
- **SHA-256 Token Generator (`internal/security/bunny.go`):**
    
      
    - Implement `GenerateBunnyToken(tokenKey, videoID string, expiresUnix int64) string`.
        
          
        
    - Hash Formula: `SHA256(tokenKey + videoID + fmt.Sprint(expiresUnix))`.
        
          
        
    - Embed URL Format: `[https://iframe.mediadelivery.net/embed/](https://iframe.mediadelivery.net/embed/){library_id}/{video_id}?token={hash}&expires={expiresUnix}`.
        
          
        
- **Protected Lesson Route Handlers (`handlers/course.go`):**
    
      
    - Register routes:
        
          
        - `GET /course` (User's enrolled courses overview)
            
              
            
        - `GET /course/{course_slug}/{lesson_slug}` (Protected lesson viewer)
            
              
            
    - **Authorization Enforcement:** Ensure user is authenticated and possesses an active `user_enrollments` record for the requested course. If missing, redirect to `/course/dating`.
        
          
        
    - Generate a short-lived 2-hour signed embed URL (`expires = time.Now().Add(2 * time.Hour).Unix()`).
        
          
        
    - Render `templates/lesson.html` passing the signed iframe URL and deep-linked scenario ID.
        
          
        

### 4. Deep-Linking Scenario Funnel (`templates/lesson.html` & `handlers/sessions.go`)

**Current Deficit:** Lessons and simulator sessions are disconnected, forcing students to manually search for scenarios in the new session form.

  

**Technical Specification:**

  

- **Pre-Populated Session Parameters (`handlers/sessions.go`):**
    
      
    - Update `newSessionPageHandler` to read URL query parameters: `scenario` and `persona`.
        
          
        
    - When present (e.g., `/session/new?scenario=weak-opener&persona=tessa`), automatically select the corresponding radio options in `templates/new_session.html`.
        
          
        
- **Lesson Template Callout Box (`templates/lesson.html`):**
    
      
    - Position a prominent action box beneath the protected Bunny Stream video player:
        
          
        
        HTML
        
        ```
        <div class="card bg-base-200 border border-base-300 p-6 flex flex-col sm:flex-row items-center justify-between gap-4 mt-6">
            <div>
                <h3 class="font-bold text-lg">Test This Lesson in the Simulator</h3>
                <p class="text-sm text-base-content/70">Rehearse this exact situation against AI personas before moving on.</p>
            </div>
            <a href="/session/new?scenario={{.Lesson.ScenarioID}}" class="btn btn-primary whitespace-nowrap">
                🚀 Launch Lesson Drill
            </a>
        </div>
        ```
        

### 5. Agentic Execution Checklist for OpenCode

1. **`models/schema.go`**: Add `courses`, `modules`, `lessons`, and `user_enrollments` collections and their relations.
    
      
    
2. **`internal/config/config.go`**: Add `PaymentConfig` and `BunnyConfig` structs.
    
      
    
3. **`internal/security/bunny.go`**: Implement `GenerateBunnyToken` using crypto/sha256.
    
      
    
4. **`handlers/payments.go`**: Implement `paymentWebhookHandler` with signature verification, user auto-creation, and enrollment creation.
    
      
    
5. **`handlers/course.go`**: Implement `courseOverviewHandler` and `lessonPageHandler` enforcing active enrollment checks and passing 2-hour signed video embed URLs.
    
      
    
6. **`handlers/sessions.go`**: Update `newSessionPageHandler` to parse `scenario` and `persona` query parameters and mark corresponding choices as checked.
    
      
    
7. **`templates/lesson.html`**: Create lesson page template with protected iframe video player and "🚀 Launch Lesson Drill" deep-link button.
    
      
    
8. **`templates/navbar.html`**: Update header menu to render "My Courses" for enrolled users.
    
      
    
9. **Tests**: Add unit tests verifying token hash calculation, webhook provisioning logic, and enrollment authorization checks.
    
      
    

