# Rehearse — Production Launch Checklist

Everything to verify before pointing real users at this. Items marked ⛔ block launch.

---

## 1. Email (transactional) ⛔

Most PaaS hosts (Fly, Render, Heroku…) **block outbound SMTP ports**, so don't rely on the server itself to send mail. Use an email API provider with SMTP bridging:

| Provider | Free tier | Setup |
|---|---|---|
| **Resend** (recommended) | 3,000/mo | Create API key → use `smtp.resend.com:587`, user `resend`, key as password |
| Postmark | 100/mo | Server API token as password |
| Amazon SES | 62k/mo (EC2) | SMTP credentials in console |

Configure in PocketBase dashboard (`/_/` → **Settings → Mail settings**): enable, set sender name/address (must be a verified domain at the provider), SMTP host/port/credentials. Send yourself the built-in test email.

Powers after config:
- Password-reset emails (login → "Forgot password?" → `/forgot-password`)
- Password resets for webhook-provisioned course buyers (**they receive a random password they never see — reset flow is their way in**) ← tell buyers "check your email → set password" on the post-checkout page when you build it.

## 2. HTTPS & reverse proxy ⛔

Terminate TLS with Caddy (automatic certs) or nginx+certbot:

```
yourdomain.com {
    reverse_proxy 127.0.0.1:8090
}
```

Set PocketBase **Settings → Application URL** to the public URL (required for correct links in emails). Cookies are already `Secure`-safe under SameSite=Lax; everything must be served over HTTPS.

## 3. PocketBase superuser ⛔

- Create with a long unique password: `./texting-dojo.exe superuser upsert admin@yourdomain.com <password>`
- Never expose `/_/` without that protection; consider IP-allowlisting via reverse proxy.
- Change the default mail template branding under Settings → Mail templates if desired.

## 4. Secrets & config ⛔

In production `config.json`:
- `debug`: **false**
- `payment.webhook_secret`: set; configure the same secret at your Merchant of Record and point its webhook to `https://…/api/webhooks/payment`
- `bunny.library_id` / `token_key`: real Bunny Stream values
- Replace placeholder lesson video IDs (`pending-*`) with real Bunny IDs via the superuser dashboard → collections → lessons

## 5. Backups ⛔

Pick one and verify a restore:
- PocketBase built-in S3 backups (Settings → Backups), or
- Litestream streaming `pb_data/pb_data.db` to S3

Test restore into a scratch directory before go-live.

## 6. Rate limits & abuse

- App-level: messaging capped at 30 turns/hour/user; demo capped at 3 turns/cookie.
- Optional: enable PocketBase Settings → Rate limits for `/api/*` bursts.
- Moderation filter is conservative; review `internal/security/moderation.go` terms occasionally.

## 7. Privacy & legal ✅ shipped, review once

- Footer on every page: Privacy · Terms · Delete Your Data · Reset Password
- Cookie banner (essential-only claim is true — no analytics scripts ship by default)
- Self-service account purge (`/delete-data`) wipes enrollments, sessions, messages, debriefs, memories, user record in one transaction
- Self-service account settings (`/account`): email + password change, both verified against the current password; rotates the auth token key so other sessions are signed out; attempts throttled (8 per 15 min). No email recovery — `/forgot-password` points users here or to the admin dashboard.
- Before launch: have a human re-read `/privacy` and `/terms`; add your company entity + contact email.

## 8. Mobile ✅ audited

Viewport meta, theme-color, ≥16px inputs on small screens (no iOS zoom), responsive grids everywhere, chat tuned for `dvh`, footer stacks. Do a real pass on an actual phone after deploy.

## 9. Content sanity

- All 7 track landings render (nav Courses dropdown)
- Demo drills work per track (requires LLM backend reachable)
- Seed personas/scenarios present (auto-seed on boot)
- Debrief transcript audit shows persona 💭 thoughts

## 10. Nice-to-have (post-launch)

- Analytics: privacy-first options if ever wanted — Plausible or Fathom (cookieless, so the banner promise stays true)
- Welcome-email automation on purchase (currently: buyer self-serves via forgot-password)
- Uptime monitor (UptimeRobot) hitting `/robots.txt`
