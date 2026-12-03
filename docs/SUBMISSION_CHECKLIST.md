# PulseVote — Final Internship Submission Checklist

**Project:** PulseVote — Real-Time Employee Feedback & Polling Platform  
**Stack:** React 19 + Vite 8 + Tailwind CSS v4 · Go + Gin · MongoDB · Redis · Gorilla WebSockets

---

## 1. Submission Links *(Update with live URLs after deployment/upload)*

| Deliverable | URL / Value | Status |
| :--- | :--- | :--- |
| **Public GitHub Repository URL** | `https://github.com/moulignanavel/PulseVote-Real-Time-Employee-Feedback-Polling-Platform` | Live on `main` |
| **Live Deployed Application URL** | `https://pulse-vote-real-time-employee-feedb.vercel.app` | Verified Live |
| **Backend Health Probe URL** | `https://pulsevote-api-dfyt.onrender.com/api/v1/health` | Verified Live (`mongodb: connected`, `redis: connected`, `websocket: active`) |
| **Demo Video URL (3–5 min)** | `Pending — record using docs/DEMO_SCRIPT.md and upload` | Pending |

---

## 2. Core Technical Verification

- [x] **GitHub Repository Accessible:** Repository pushed to `main` at https://github.com/moulignanavel/PulseVote-Real-Time-Employee-Feedback-Polling-Platform. *(Confirm repository visibility is set to Public in GitHub Settings.)*
- [x] **Live Public Application Works:** Verified `https://pulse-vote-real-time-employee-feedb.vercel.app` (`/` and SPA `/poll/:shareId/results` HTTP `200`), cross-site `HttpOnly; Secure; SameSite=None` auth, poll creation, anonymous voting, `wss://` real-time updates, duplicate rejection, close/expiry, and Redis JTI logout revocation.
- [x] **Redis & WebSockets Genuinely Used:** Verified on both local Redis and live Upstash TLS Redis (`rediss://`) + Render Go WebSocket Hub (`wss://pulsevote-api-dfyt.onrender.com/ws/polls/:shareId`).
- [x] **No Secrets Exposed in Repo/Templates:** Confirmed `.env`, `frontend/.env`, and `frontend/.env.local` are excluded via [.gitignore](../.gitignore), while [.env.example](../.env.example), [frontend/.env.example](../frontend/.env.example), and [render.yaml](../render.yaml) contain only safe placeholders. *(Re-verify `git status` before your first `git push`!)*

---

## 3. Production Readiness & Deployment Verification

- [x] **Frontend SPA Rewrite Config Added:** [frontend/vercel.json](../frontend/vercel.json) rewrites client routes (`/poll/:shareId`, `/poll/:shareId/results`, `/dashboard`) cleanly to `/index.html`.
- [x] **Backend Container & Blueprint Ready:** [backend/Dockerfile](../backend/Dockerfile) builds a multi-stage Go static binary and [render.yaml](../render.yaml) defines production Render service configuration.
- [x] **Cross-Origin Cookie & TLS Redis Support:** [backend/config/config.go](../backend/config/config.go) and [backend/repository/redis_store.go](../backend/repository/redis_store.go) support `COOKIE_SAME_SITE=none` (with `COOKIE_SECURE=true`) and `REDIS_URL=rediss://...` for Upstash/managed TLS Redis.
- [x] **Production Hosting Setup & Live Verification Completed:**
  1. Upstash TLS Redis (`rediss://...`), MongoDB Atlas, Render Docker API (`https://pulsevote-api-dfyt.onrender.com`), and Vercel React frontend (`https://pulse-vote-real-time-employee-feedb.vercel.app`) are live and connected.
  2. Verified SPA routes, CORS headers, `SameSite=None; Secure` cookies, anonymous voting, multi-session `wss://` updates, duplicate/close/expiry rules, and logout revocation via `verify_production_e2e.mjs`.
  3. **Remaining Manual Check:** Confirm Google Sign-In works end-to-end on `https://pulse-vote-real-time-employee-feedb.vercel.app/login` (with `https://pulse-vote-real-time-employee-feedb.vercel.app` and `https://pulsevote-api-dfyt.onrender.com/api/v1/auth/google/callback` added in Google Cloud Console).

---

## 4. Documentation & Presentation Deliverables

- [x] [README.md](../README.md) — Architecture, features, `.env.example` setup, API endpoints, WebSocket flow, tests, deployment, known limitations.
- [x] [docs/ARCHITECTURE.md](ARCHITECTURE.md) — System diagram and frontend/backend module overview.
- [x] [docs/DEMO_SCRIPT.md](DEMO_SCRIPT.md) — Timed 3–5 minute presentation walkthrough and transparent AI usage reflection.
- [ ] Capture application UI screenshots into `docs/screenshots/` and record demo video.
