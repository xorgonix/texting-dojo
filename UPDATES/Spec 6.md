---
created: 2026-08-25T13:40:45-04:00
modified: 2026-08-25T13:47:09-04:00
updated: 2026-08-25T13:47
---
This specification details the architecture for legal compliance, GDPR self-service data deletion, API rate limiting, input moderation guardrails, and background database maintenance.
 
  
````

# Spec 6: Legal Compliance, Security Guardrails & Account Deletion

### 1. Mandatory Legal & Compliance Pages

**Current Deficit:** The platform lacks dedicated privacy disclaimers regarding LLM conversation logs, terms of service, and cookie notification banners required by payment gateways and international privacy laws.

  

**Technical Specification:**

  

- **Public Legal Routes (`handlers/routes.go` & `handlers/compliance.go`):**
    
      
    - Register GET routes: `/privacy`, `/terms`, and `/delete-data`.
        
          
        
- **AI Privacy Guarantee (`templates/privacy.html`):**
    
      
    - Explicitly state that user conversation logs, debriefs, and memory stores are isolated strictly to the user's account and are never sold or used to train global public LLM models.
        
          
        
- **Terms of Service (`templates/terms.html`):**
    
      
    - Include educational disclaimers stating that all AI personas and scenarios are educational practice simulations and do not constitute professional dating, psychological, or therapy advice.
        
          
        
- **Essential Cookie Banner (`templates/navbar.html`):**
    
      
    - Implement a lightweight, non-intrusive DaisyUI toast banner notifying users that essential session cookies (`auth_cookie`) are used strictly for authentication.
        
          
        

### 2. Self-Service Account & Data Deletion (`POST /account/delete`)

**Current Deficit:** Users cannot self-delete their accounts, leaving user records, session histories, and memory logs lingering in PocketBase.

  

**Technical Specification:**

  

- **Account Settings & Deletion UI (`templates/navbar.html` & `templates/delete_data.html`):**
    
      
    - Add an "Account Settings" item to the user dropdown menu containing a "Delete My Account & Conversations" button.
        
          
        
- **Cascade Deletion Handler (`handlers/account.go` - `deleteAccountHandler`):**
    
      
    - Register POST route `/account/delete` requiring authentication.
        
          
        
    - Execute a PocketBase transactional cascade delete targeting the logged-in `user` record:
        
          
        1. Delete all `user_enrollments` linked to `user.Id`.
            
              
            
        2. Query and delete all `sessions`, `messages`, and `debriefs` owned by `user.Id`.
            
              
            
        3. Query and delete all `session_memories`, `persona_user_memories`, and `memory_events` associated with `user.Id`.
            
              
            
        4. Delete the primary `users` record.
            
              
            
    - Clear the `auth_cookie` and issue an `HX-Redirect` to `/`.
        
          
        

### 3. Rate Limiting & Input Moderation Guardrails

**Current Deficit:** Uncapped API requests leave the server vulnerable to token exhaustion, and unmonitored text inputs could expose the system to hostile prompt injection or API provider account suspensions.

  

**Technical Specification:**

  

- **Turn Rate Limiter Middleware (`internal/security/ratelimit.go`):**
    
      
    - Implement an in-memory sliding window rate limiter checking user IDs.
        
          
        
    - Restrict messaging endpoints (`POST /session/{id}/message`) to a maximum of **30 turns per hour** per user.
        
          
        
    - Return a `429 Too Many Requests` HTMX alert when the quota is exceeded:
        
          
        
        HTML
        
        ```
        <div class="alert alert-warning text-xs mt-2">
          <span>⚠️ You've reached your practice turn limit for this hour (30/30). Take a short break and resume soon!</span>
        </div>
        ```
        
- **Input Safety Filter (`internal/security/moderation.go`):**
    
      
    - Add a pre-execution check in `sendMessageHandler` to inspect user text before sending it to the LLM engine.
        
          
        
    - Reject explicit harassment or severe conduct violations, returning a soft warning.
        
          
        
- **Persona Boundary Fallback (`llm/prompts.go`):**
    
      
    - Update `BuildPersonaSystemPrompt` with a conduct rule instructing personas to disengage gracefully if user inputs violate conduct boundaries.
        
          
        

### 4. Background Session Maintenance & Database Backups

**Current Deficit:** Inactive sessions remain in an `active` status indefinitely, cluttering the database over time.

  

**Technical Specification:**

  

- **Abandoned Session Cleaner Cron (`cmd/server/main.go`):**
    
      
    - Implement a background ticker running every 6 hours in PocketBase.
        
          
        
    - Query `sessions` where `status == 'active'` and `updated` is older than **48 hours**.
        
          
        
    - Batch-update their status to `abandoned` to maintain clean dashboard logs.
        
          
        
- **Automated SQLite Backup Configuration:**
    
      
    - Configure Litestream or PocketBase S3 database backup snapshots to run daily, protecting user progress and course enrollment records against hardware failures.
        
          
        

### 5. Agentic Execution Checklist for OpenCode

1. **`handlers/routes.go`**: Register `/privacy`, `/terms`, `/delete-data`, and `POST /account/delete`.
    
      
    
2. **`templates/privacy.html` & `templates/terms.html`**: Create public compliance templates containing AI privacy guarantees and educational simulation disclaimers.
    
      
    
3. **`templates/delete_data.html`**: Create data deletion info page with the self-service account purge button.
    
      
    
4. **`handlers/account.go`**: Implement `deleteAccountHandler` performing transactional cascade deletion of user records, sessions, messages, debriefs, and memory events.
    
      
    
5. **`internal/security/ratelimit.go`**: Implement the sliding window rate limiter enforced at 30 turns/hour per user ID.
    
      
    
6. **`cmd/server/main.go`**: Register the 48-hour abandoned session cleanup background cron.
    
      
    
7. **Tests**: Add unit tests in `handlers_test.go` verifying rate limiter threshold enforcement, account cascade deletion completeness, and legal route availability.