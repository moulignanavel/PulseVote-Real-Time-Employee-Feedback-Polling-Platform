# PulseVote — Final Internship Submission Checklist

**Project:** PulseVote — Real-Time Employee Feedback & Polling Platform  
**Stack:** React 19 + Vite 8 + Tailwind CSS v4 · Go + Gin · MongoDB · Redis · Gorilla WebSockets

---

## 1. Submission Links *(Update with live URLs after deployment/upload)*

| Deliverable | URL / Value | Status |
| :--- | :--- | :--- |
| **Public GitHub Repository URL** | `https://github.com/moulignanavel/PulseVote-Real-Time-Employee-Feedback-Polling-Platform` | Pushed to `main` |
| **Live Deployed Application URL** | `Pending — frontend/backend not yet deployed to Vercel/Render` | Pending |
| **Backend Health Probe URL** | `Pending — <backend-url>/api/v1/health` | Pending |
| **Demo Video URL (3–5 min)** | `Pending — record using docs/DEMO_SCRIPT.md and upload` | Pending |

---

## 2. Core Technical Verification

- [ ] **GitHub Repository Accessible:** Confirm the repository is **Public**, contains clean commit history, and renders [README.md](../README.md) accurately. *(Pending manual `git init`, commit, and push)*
- [ ] **Live Public Application Works:** Confirm `/`, `/login`, `/polls/create`, `/poll/:shareId`, and `/poll/:shareId/results` work end-to-end on the deployed HTTPS domain (with `wss://` WebSocket updates). *(Pending cloud deployment)*
- [x] **Redis & WebSockets Genuinely Used:** Verified locally with Go + Memurai Redis (`AtomicIncrementIfSynced` Lua counters, Redis Pub/Sub `pulsevote:events`, JTI revocation, Gorilla WebSocket Hub `results_snapshot` + `poll_update`, and automatic MongoDB reconciliation on cache miss/eviction).
- [x] **No Secrets Exposed in Repo/Templates:** Confirmed `.env`, `frontend/.env`, and `frontend/.env.local` are excluded via [.gitignore](../.gitignore), while [.env.example](../.env.example), [frontend/.env.example](../frontend/.env.example), and [render.yaml](../render.yaml) contain only safe placeholders. *(Re-verify `git status` before your first `git push`!)*

---

## 3. Production Readiness & Deployment Verification

- [x] **Frontend SPA Rewrite Config Added:** [frontend/vercel.json](../frontend/vercel.json) rewrites client routes (`/poll/:shareId`, `/poll/:shareId/results`, `/dashboard`) cleanly to `/index.html`.
- [x] **Backend Container & Blueprint Ready:** [backend/Dockerfile](../backend/Dockerfile) builds a multi-stage Go static binary and [render.yaml](../render.yaml) defines production Render service configuration.
- [x] **Cross-Origin Cookie & TLS Redis Support:** [backend/config/config.go](../backend/config/config.go) and [backend/repository/redis_store.go](../backend/repository/redis_store.go) support `COOKIE_SAME_SITE=none` (with `COOKIE_SECURE=true`) and `REDIS_URL=rediss://...` for Upstash/managed TLS Redis.
- [ ] **Production Hosting Setup & Smoke Test:** Complete manual steps below before submitting:
  1. Provision production Redis (e.g., Upstash `rediss://...` or Render Key Value) and confirm MongoDB Atlas Network Access allows the backend provider's outbound IPs (`0.0.0.0/0` or static NAT).
  2. Deploy `backend/` using [backend/Dockerfile](../backend/Dockerfile) / [render.yaml](../render.yaml) with `APP_ENV=production`, strong `JWT_SECRET` (32+ chars), `MONGO_URI`, `REDIS_URL`, `CORS_ALLOWED_ORIGINS`, `FRONTEND_URL`, `COOKIE_SECURE=true`, `COOKIE_SAME_SITE=none`, and production Google OAuth values.
  3. Deploy `frontend/` to Vercel (Root Directory: `frontend`) with `VITE_API_BASE_URL=https://<backend-domain>/api/v1` and `VITE_WS_BASE_URL=wss://<backend-domain>/ws`.
  4. Add `https://<frontend-domain>` (Authorized JS origin) and `https://<backend-domain>/api/v1/auth/google/callback` (Authorized redirect URI) in Google Cloud Console.
  5. Test all 10 live workflows (landing, auth, poll create, copy link, QR scan from phone on mobile data, multi-browser `wss://` live updates, refresh persistence, close/expiration, mobile viewport, and browser DevTools console with zero errors) on the public URLs and update Section 1 above.

---

## 4. Documentation & Presentation Deliverables

- [x] [README.md](../README.md) — Architecture, features, `.env.example` setup, API endpoints, WebSocket flow, tests, deployment, known limitations.
- [x] [docs/ARCHITECTURE.md](ARCHITECTURE.md) — System diagram and frontend/backend module overview.
- [x] [docs/DEMO_SCRIPT.md](DEMO_SCRIPT.md) — Timed 3–5 minute presentation walkthrough and transparent AI usage reflection.
- [ ] Capture application UI screenshots into `docs/screenshots/` and record demo video.
