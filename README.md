# PulseVote — Real-Time Employee Feedback & Polling Platform

PulseVote is a full-stack SaaS polling and employee engagement platform designed for organizations that need instant, reliable live audience polling without forcing respondents to create accounts.

Built with a **React + Vite + Tailwind CSS** frontend and a **Go + Gin + MongoDB + Redis + Gorilla WebSocket** backend, PulseVote handles everything from private poll authoring and Google OAuth authentication to sub-second multi-viewer WebSocket result broadcasting.

### Live Deployment
- **Live Website (Vercel Frontend):** https://pulse-vote-real-time-employee-feedb.vercel.app
- **Backend API & Health Probe (Render):** https://pulsevote-api-dfyt.onrender.com/api/v1/health
- **GitHub Repository:** https://github.com/moulignanavel/PulseVote-Real-Time-Employee-Feedback-Polling-Platform

---

## Table of Contents

- [Real-World Problem & Solution](#real-world-problem--solution)
- [Features & User Workflow](#features--user-workflow)
- [System Architecture](#system-architecture)
- [Technology Stack](#technology-stack)
- [Project Folder Structure](#project-folder-structure)
- [Application Screenshots](#application-screenshots)
- [Environment Configuration](#environment-configuration)
- [MongoDB & Redis Setup](#mongodb--redis-setup)
- [Google OAuth 2.0 Configuration](#google-oauth-20-configuration)
- [Local Installation & Running the App](#local-installation--running-the-app)
- [API Endpoint Documentation](#api-endpoint-documentation)
- [WebSocket Real-Time Workflow](#websocket-real-time-workflow)
- [Testing Instructions](#testing-instructions)
- [Deployment Considerations](#deployment-considerations)
- [Known Limitations](#known-limitations)

---

## Real-World Problem & Solution

**The Problem:** Teams running all-hands meetings, retrospectives, workshops, or internal feedback sessions face three common hurdles: attendees drop off when asked to log in to vote, manual page reloads break momentum, and naive WebSocket implementations lose count accuracy under concurrent submissions or cache restarts.

**The PulseVote Solution:**
- Organizers authenticate securely (email/password or Google OAuth) to create, schedule, publish, manage, and close polls in a private SaaS dashboard.
- Participants open a cryptographically random share link (`/poll/:shareId` or `/p/:shareId`) or scan a QR code and vote immediately with **zero login friction**.
- Durable votes write to **MongoDB** with database-level duplicate rejection, while **Redis** atomic Lua increments and **Redis Pub/Sub** push live snapshots through a **Go WebSocket Hub** to every connected voting screen and dedicated `/poll/:shareId/results` viewer without page refreshes.

---

## Features & User Workflow

### Key Features
- **Public SaaS Landing & Authentication:** Clean SaaS landing page (`/`), local email/password auth with bcrypt (`BCRYPT_COST=12`), unified Google & Gmail OpenID Connect sign-in (`oauth2` authorization code + RS256 JWKS verification + CSRF state cookie), `HttpOnly` JWT session cookies, and server-side JTI revocation on logout.
- **Full Poll Builder & Lifecycle Management:** Create, preview, edit, save as `draft`, publish (`active`), close (`closed`), delete, search, filter, and sort polls (`single_choice`, `multiple_choice`, and `feedback`), with scheduling (`startAt` / `expiresAt`) and configurable **Results Visibility** (`live` vs `after_close`).
- **Anonymous Public Voting & QR Sharing:** Public `/poll/:shareId` voting ballot, signed `HttpOnly` voter cookie (`pulsevote_voter_id`) scoped per poll with SHA-256 (`{pollId, participantHash}`), and copyable links + downloadable QR codes (`qrcode`).
- **Dedicated Live Results View (`/poll/:shareId/results`):** Real-time vote totals, exact option percentages, `Leading` / `Tied` badges, animated horizontal result bars, proportional Share Distribution chart, WebSocket status badge (`Live`, `Connecting`, `Reconnecting`, `Disconnected`), stale-frame protection, authoritative REST re-sync on reconnect, and `after_close` privacy enforcement.
- **Workspace Analytics:** Real-time dashboard KPIs (`GET /api/v1/polls/stats`), department breakdown, and recent anonymous activity feed sourced directly from MongoDB/Redis.

### End-to-End User Workflow
1. Visitor explores `/` and signs in via `/login` or `/register` (Email/Password or Google).
2. Organizer opens `/polls/create`, builds a poll (with live voting preview), and publishes it.
3. Organizer copies the sharing link (`/poll/:shareId`) or results link (`/poll/:shareId/results`).
4. Any participant opens the share link in another browser or incognito session without logging in and casts a vote.
5. All connected `/poll/:shareId`, `/poll/:shareId/results`, and organizer `/polls/:id` sessions update live via WebSockets.
6. Repeat votes from the same browser session receive `409 Conflict` (`already_voted`); once closed or expired, voting locks and any hidden `after_close` results unlock automatically.

---

## System Architecture

```text
+-----------------------+        HTTP / REST (/api/v1)        +------------------------+
|                       | <-----------------------------------> |                        |
|  React 19 + Vite 8    |                                       |   Go + Gin API Server  |
|  (frontend/)          | <===================================> |   (backend/)           |
|                       |     WebSocket (/ws/polls/:shareId)    |                        |
+-----------------------+                                       +-----------+------------+
                                                                            |
                                                    +-----------------------+-----------------------+
                                                    |                                               |
                                                    v                                               v
                                        +-----------------------+                       +-----------------------+
                                        |       MongoDB         |                       |         Redis         |
                                        |  - users (email/oidc) |                       |  - Lua Atomic Hashes  |
                                        |  - polls (shareId)    |                       |  - Pub/Sub Fan-Out    |
                                        |  - votes (unique idx) |                       |  - JTI Token Revoke   |
                                        +-----------------------+                       +-----------------------+
```

- **Database Durability (`MongoDB`):** Authoritative source of truth for `users`, `polls`, and `votes`. Compound unique index `uniq_votes_poll_participant` on `{ pollId: 1, participantHash: 1 }` guarantees zero duplicate ballot persistence even under concurrent requests.
- **Cache Self-Healing (`Redis`):** Vote increments run through an atomic Lua script (`AtomicIncrementIfSynced`) only when `pulsevote:poll:{pollId}:synced` is present. If Redis is cold or restarted, `reconcileFromMongo` acquires a per-poll lock, aggregates MongoDB `votes`, rebuilds the Redis hash, sets the `synced` marker, and continues serving atomic updates.
- **Real-Time Fan-Out (`WebSockets`):** Incoming HTTP upgrades on `GET /ws/polls/:shareId` validate origin against `CORS_ALLOWED_ORIGINS`, push an initial `results_snapshot` (redacted if `resultsVisibility === "after_close"` while open), subscribe to Redis Pub/Sub events (`pulsevote:events`), and enforce per-poll (`500`) and global (`5000`) viewer limits with 25s ping / 60s pong heartbeats.

---

## Technology Stack

| Layer | Technologies |
| :--- | :--- |
| **Frontend** | React 19, Vite 8, Tailwind CSS v4 (`@tailwindcss/vite`), React Router v7, Axios, Lucide React, `qrcode` |
| **Backend** | Go 1.27, Gin (`github.com/gin-gonic/gin`), `gin-contrib/cors`, Gorilla WebSocket (`github.com/gorilla/websocket`) |
| **Database & Cache** | MongoDB (`go.mongodb.org/mongo-driver/v2`), Redis (`github.com/redis/go-redis/v9`) |
| **Auth & Security** | `golang-jwt/jwt/v5` (HS256 + RS256 Google OIDC JWKS), `golang.org/x/crypto/bcrypt`, HMAC-signed CSRF state & voter cookies |
| **Quality & Tooling** | `go test`, `go vet`, `gofmt`, `oxlint`, `node --test` |

---

## Project Folder Structure

```text
PulseVote/
├── frontend/
│   ├── public/
│   │   └── favicon.svg
│   ├── src/
│   │   ├── components/
│   │   │   ├── auth/            # GoogleSignInButton, RouteGuards
│   │   │   ├── dashboard/       # PollActivityChart
│   │   │   ├── navigation/      # BrandLogo, Breadcrumbs, PageHeader, Sidebar, Topbar
│   │   │   ├── polls/           # LiveResultsChart, PollQRCodeCard, SharePollModal
│   │   │   └── ui/              # Button, Card, Badge, Modal, Input, Select, Toast, etc.
│   │   ├── context/             # AppContext (theme/sidebar), AuthContext
│   │   ├── hooks/               # useApp, useAuth, usePollWebSocket, useToast
│   │   ├── layouts/             # AppLayout, AuthLayout
│   │   ├── pages/               # Landing, Login, Register, Dashboard, Polls, CreatePoll,
│   │   │                        # PollDetails, PublicPoll, PublicResults, Analytics, Team, Settings
│   │   ├── services/            # apiClient (Axios), authService, pollService
│   │   ├── styles/              # index.css, tokens.css
│   │   ├── utils/               # cn, formatters, oauthErrors
│   │   ├── App.jsx
│   │   └── main.jsx
│   ├── tests/                   # Frontend unit tests (utils.test.js)
│   ├── .env.example
│   ├── package.json
│   ├── vercel.json                # SPA client-side route fallback rewrite
│   └── vite.config.js           # Proxies /api and /ws to localhost:8080 in development
├── backend/
│   ├── cmd/server.go            # Application bootstrap, Mongo/Redis wiring, graceful shutdown
│   ├── config/config.go         # Typed config loader via godotenv
│   ├── handlers/                # auth_handler, health_handler, poll_handler, vote_handler
│   ├── middleware/              # auth, cors, ratelimit, security headers & max body size
│   ├── models/                  # poll, user, vote domain models & DTOs
│   ├── repository/              # MongoDB repositories + Redis store & Lua scripts
│   ├── routes/routes.go         # Gin router and versioned /api/v1 + /ws routes
│   ├── services/                # auth_service, poll_service, vote_service
│   ├── utils/                   # jwt, google_oauth, password, poll_validation, voter_token, response
│   ├── websocket/hub.go         # WebSocket room hub, origin check, ping/pong & Redis subscriber
│   ├── tests/                   # Unit & integration tests (audit_security, auth, google, health, poll, vote_realtime)
│   ├── Dockerfile               # Multi-stage production Go container
│   ├── go.mod
│   └── main.go
├── docs/
│   ├── ARCHITECTURE.md
│   ├── DEMO_SCRIPT.md
│   └── SUBMISSION_CHECKLIST.md
├── .env.example
├── .gitignore
├── render.yaml                  # Render Web Service deployment blueprint
└── README.md
```

---

## Application Screenshots

> Captured UI screenshots can be placed under `docs/screenshots/` and linked below once generated in a browser session:

| Screen | Recommended Path | Purpose |
| :--- | :--- | :--- |
| Public Landing Page (`/`) | `docs/screenshots/landing.png` | Product overview and entry CTA |
| Organizer Dashboard (`/dashboard`) | `docs/screenshots/dashboard.png` | Workspace poll stats, activity chart, recent votes |
| Poll Builder (`/polls/create`) | `docs/screenshots/create-poll.png` | Question builder, `resultsVisibility`, live preview |
| Public Voting (`/poll/:shareId`) | `docs/screenshots/public-vote.png` | Login-free anonymous ballot & instant feedback |
| Live Results (`/poll/:shareId/results`) | `docs/screenshots/live-results.png` | Multi-viewer WebSocket bars & proportional distribution chart |

---

## Environment Configuration

Copy `.env.example` at the repository root to `.env` (already ignored via `.gitignore`):

```powershell
Copy-Item .env.example .env
```

Optionally copy `frontend/.env.example` to `frontend/.env` if deploying frontend and backend separately:

```powershell
Copy-Item frontend\.env.example frontend\.env
```

### Root `.env` Variables

| Variable | Example / Default | Description |
| :--- | :--- | :--- |
| `APP_NAME` | `PulseVote` | Service identifier in logs and `/health` |
| `APP_ENV` | `development` | Set to `production` to enforce strong secrets & release mode |
| `PORT` | `8080` | Go HTTP server listen port |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173` | Comma-separated allowed browser origins (REST & WebSocket) |
| `FRONTEND_URL` | `http://localhost:5173` | Redirect target after Google OAuth callback |
| `MONGO_URI` | `mongodb://localhost:27017` | Local MongoDB or MongoDB Atlas SRV URI |
| `MONGO_DB_NAME` | `pulsevote` | Target database name |
| `REDIS_URL` | *(optional)* | Full `redis://` or TLS `rediss://` URL (takes precedence over `REDIS_ADDR`) |
| `REDIS_ADDR` | `localhost:6379` | Redis / Memurai host and port |
| `REDIS_PASSWORD` | *(empty locally)* | Redis authentication password when enabled |
| `REDIS_DB` | `0` | Redis logical DB index |
| `REDIS_PUBSUB_CHANNEL` | `pulsevote:events` | Pub/Sub channel carrying live vote snapshots |
| `JWT_SECRET` | *(32+ random chars)* | HMAC key for JWTs, OAuth state, and voter cookies (fatal in production if weak) |
| `JWT_EXPIRES_IN` | `24h` | Session lifetime duration |
| `AUTH_COOKIE_NAME` | `pulsevote_session` | Name of the `HttpOnly` auth cookie |
| `COOKIE_SECURE` | `false` | Set `true` behind HTTPS in production |
| `COOKIE_SAME_SITE` | `lax` | `lax`, `strict`, or `none` (`none` requires `COOKIE_SECURE=true` for cross-origin Vercel + Render) |
| `BCRYPT_COST` | `12` | Password hashing cost factor |
| `LOGIN_RATE_LIMIT_MAX` | `10` | Max auth attempts per IP within window |
| `LOGIN_RATE_LIMIT_WINDOW` | `1m` | Sliding rate-limit window for `/auth/login` & `/auth/register` |
| `GOOGLE_CLIENT_ID` | *(optional locally)* | Google OAuth Web Client ID |
| `GOOGLE_CLIENT_SECRET` | *(optional locally)* | Google OAuth Web Client Secret |
| `GOOGLE_REDIRECT_URL` | `http://localhost:8080/api/v1/auth/google/callback` | Registered OAuth callback URI |
| `VITE_API_BASE_URL` | `http://localhost:8080/api/v1` | Direct API URL when Vite proxy is not used |
| `VITE_WS_BASE_URL` | `ws://localhost:8080/ws` | Direct WebSocket URL when Vite proxy is not used |

---

## MongoDB & Redis Setup

### MongoDB (Local or Atlas)
- **Local:** Install MongoDB Community Server and ensure `mongod` is listening on `mongodb://localhost:27017`.
- **Atlas:** Create a cluster, create a DB user, allowlist your IP (or dev subnet), and paste the SRV string into `MONGO_URI` in `.env` (never commit `.env`).
- On startup, the backend automatically ensures all required indexes:
  - `users`: `uniq_users_email`, `uniq_users_google_id` (sparse)
  - `polls`: `uniq_polls_share_id`, `idx_polls_creator_created`, `idx_polls_creator_status`
  - `votes`: `uniq_votes_poll_participant` (`{ pollId: 1, participantHash: 1 }`), `idx_votes_poll_submitted`

### Redis (Local / Memurai / Docker)
- **Windows:** Run [Memurai](https://www.memurai.com/) or Docker: `docker run -d --name pulsevote-redis -p 6379:6379 redis:7-alpine`
- **macOS / Linux:** `redis-server` listening on `127.0.0.1:6379`
- Verify Redis responds with `PONG` using `redis-cli ping` (or `memurai-cli ping`).

---

## Google OAuth 2.0 Configuration

Personal `@gmail.com` and Google Workspace accounts both work through Google's OAuth 2.0 / OIDC flow:

1. Open the [Google Cloud Console](https://console.cloud.google.com/) and select or create a project.
2. Navigate to **APIs & Services → OAuth consent screen**:
   - Choose **External**, enter app details, and add `openid`, `email`, and `profile` scopes.
   - Add your test email addresses under **Test users** while in Testing mode.
3. Navigate to **APIs & Services → Credentials → Create Credentials → OAuth client ID**:
   - Application type: **Web application**
   - Authorized JavaScript origins: `http://localhost:5173`
   - Authorized redirect URIs: `http://localhost:8080/api/v1/auth/google/callback`
4. Put the generated credentials in your local `.env`:
   ```env
   GOOGLE_CLIENT_ID=your-client-id.apps.googleusercontent.com
   GOOGLE_CLIENT_SECRET=your-client-secret
   GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/auth/google/callback
   FRONTEND_URL=http://localhost:5173
   ```

If Google credentials are omitted, email/password registration and login still work cleanly and `GET /api/v1/auth/providers` reports `"google": false`.

---

## Local Installation & Running the App

### 1. Prerequisites
- **Go** 1.22+ (tested with Go 1.27.4)
- **Node.js** 20+ & **npm** (tested with Node 24.12.0)
- **MongoDB** (local or Atlas) and **Redis** (local or Memurai)

### 2. Start Backend (`http://localhost:8080`)
```powershell
cd backend
go mod download
go run .
```

To compile and run a standalone binary:
```powershell
cd backend
go build -buildvcs=false -o bin/pulsevote.exe .
.\bin\pulsevote.exe
```

Verify API + DB + Redis connectivity:
```powershell
Invoke-RestMethod http://localhost:8080/api/v1/health
```

### 3. Start Frontend (`http://localhost:5173`)
In a second terminal:
```powershell
cd frontend
npm install
npm run dev
```

Vite serves the React UI on `http://localhost:5173` and proxies `/api/*` and `/ws/*` to `http://localhost:8080`.

---

## API Endpoint Documentation

### Health
| Method | Endpoint | Auth | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/health`, `/api/v1/health` | Public | Live probe reporting MongoDB, Redis, and WebSocket hub status |

### Authentication (`/api/v1/auth`)
| Method | Endpoint | Auth | Rate Limited | Purpose |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/auth/providers` | Public | No | Check if email and Google OAuth are enabled |
| `POST` | `/api/v1/auth/register` | Public | Yes | Create user account (bcrypt), issue `HttpOnly` JWT session cookie |
| `POST` | `/api/v1/auth/login` | Public | Yes | Authenticate credentials and issue `HttpOnly` JWT cookie |
| `GET` | `/api/v1/auth/google` | Public | No | Redirect to Google OAuth with signed CSRF state cookie |
| `GET` | `/api/v1/auth/google/callback` | Public | No | Validate state, exchange code, verify RS256 ID token, set session cookie |
| `GET` | `/api/v1/auth/me` | Required | No | Return current authenticated user profile |
| `POST` | `/api/v1/auth/logout` | Optional | No | Revoke token JTI in Redis/memory store and clear cookie |

### Polls & Management (`/api/v1/polls`)
| Method | Endpoint | Auth | Purpose |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/polls` | Required | Create a poll (`publish: true` activates immediately; supports `resultsVisibility`) |
| `GET` | `/api/v1/polls` | Required | List owner's polls (`?status=`, `?q=`, `?sort=newest\|oldest`, `?page=`, `?limit=`) |
| `GET` | `/api/v1/polls/stats` | Required | Aggregate workspace counts, department totals, and recent vote activity |
| `GET` | `/api/v1/polls/:id` | Required | Fetch single poll with full vote breakdown (enforces owner authorization) |
| `PUT` | `/api/v1/polls/:id` | Required | Update unclosed poll (`409` on closed polls) |
| `DELETE` | `/api/v1/polls/:id` | Required | Delete owned poll, associated votes, and Redis keys |
| `POST` | `/api/v1/polls/:id/activate` | Required | Publish a `draft` poll to `active` |
| `POST` | `/api/v1/polls/:id/close` | Required | Close a poll and broadcast final/unlocked snapshot over WebSocket |

### Public Voting, Results & WebSocket
| Method | Endpoint | Auth | Rate Limited | Purpose |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/public/polls/:shareId` | Public | No | Load public poll ballot, `hasVoted`, initial results, and set `pulsevote_voter_id` cookie |
| `GET` | `/api/v1/public/polls/:shareId/results` | Public | No | Fetch aggregated live results (honors `resultsVisibility` rules) |
| `POST` | `/api/v1/public/polls/:shareId/vote` | Public | Yes | Record anonymous vote (`409` if duplicate or closed/expired) |
| `GET` | `/ws/polls/:shareId` (and `/api/v1/ws/polls/:shareId`) | Public | Room Limit | Upgrade to WebSocket and stream `results_snapshot` + `poll_update` |

---

## WebSocket Real-Time Workflow

1. **Subscribe:** A viewer on `/poll/:shareId` or `/poll/:shareId/results` opens a WebSocket connection (`usePollWebSocket`) to `ws://localhost:5173/ws/polls/:shareId` (proxied to Go `:8080`).
2. **Initial Sync:** `VoteHandler.ServePollWS` verifies the poll exists and is not `draft`, computes live counts (reconciling Redis from MongoDB if needed), applies `RedactSnapshotForPublic`, and pushes `{ type: "results_snapshot", data }`.
3. **Vote Broadcast:** On `POST /api/v1/public/polls/:shareId/vote`, Go stores the `Vote` in MongoDB (`uniq_votes_poll_participant` prevents duplicates), executes `AtomicIncrementIfSynced` Lua in Redis, redacts if `after_close` while open, and publishes `PollResultsSnapshot` to Redis Pub/Sub (`pulsevote:events`).
4. **Live UI Update:** `Hub.StartRedisSubscriber` receives the Pub/Sub message and broadcasts `{ type: "poll_update", data }` to every socket registered in that poll's room. React validates `shareId` and timestamp ordering to ignore stale/out-of-order frames.
5. **Reconnection:** If the socket drops cleanly or abnormally, `usePollWebSocket` reconnects with exponential backoff (`1s → 15s max`) and runs `onReconnectSync` against `GET /api/v1/public/polls/:shareId/results` so the viewer never misses votes cast while offline.

---

## Testing Instructions

### Backend Unit & Integration Tests (`backend/`)
```powershell
cd backend
go vet ./...
go test -count=1 -v ./...
```
- Runs security header, payload limit, auth/JWT/JTI revocation, Google OIDC state/JWKS, poll lifecycle, concurrent duplicate-vote prevention, Redis-down fallback recovery, `resultsVisibility: "after_close"`, and workspace stats tests.
- When Redis is reachable on `REDIS_ADDR`, `TestLiveRedisAndMultiBrowserWebSocket` runs live multi-WebSocket + Redis counter + Pub/Sub assertions end-to-end (automatically skips if Redis is unreachable).

### Frontend Lint, Unit Tests & Production Build (`frontend/`)
```powershell
cd frontend
npm run lint
npm test
npm run build
```

---

## Deployment Considerations

Ready-to-deploy templates are included in the repository:
- **Backend Container & Blueprint:** [backend/Dockerfile](backend/Dockerfile) and [render.yaml](render.yaml) (deploy Go backend on Render / Fly.io / Railway).
- **Frontend SPA Routing:** [frontend/vercel.json](frontend/vercel.json) rewrites client routes (`/poll/:shareId`, `/poll/:shareId/results`, `/dashboard`) to `/index.html`.

Before publishing live:
- Set `APP_ENV=production` and generate a cryptographic `JWT_SECRET` (at least 32 characters; startup fails fast otherwise).
- Set `COOKIE_SECURE=true` and serve both frontend and backend over HTTPS (`wss://` for WebSockets).
- If frontend and backend use different domains (e.g., Vercel + Render), set `COOKIE_SAME_SITE=none`, `CORS_ALLOWED_ORIGINS=https://<frontend-domain>`, `FRONTEND_URL=https://<frontend-domain>`, `VITE_API_BASE_URL=https://<backend-domain>/api/v1`, and `VITE_WS_BASE_URL=wss://<backend-domain>/ws`.
- Point `MONGO_URI` to MongoDB Atlas (with TLS and IP allowlist) and `REDIS_URL` to managed TLS Redis (`rediss://...`, e.g., Upstash or Render Key Value).
- Add the production frontend origin and backend `/api/v1/auth/google/callback` redirect URI to Google Cloud Console.
- Complete [docs/SUBMISSION_CHECKLIST.md](docs/SUBMISSION_CHECKLIST.md) once public URLs are live.

---

## Known Limitations

- **Anonymous Duplicate-Vote Scope:** Because participants vote without logging in, duplicate prevention relies on an HMAC-signed `HttpOnly` browser cookie (`pulsevote_voter_id`) paired with a MongoDB unique index (`{ pollId, participantHash }`). Clearing cookies or switching to a separate browser profile/incognito session intentionally represents a distinct anonymous session.
- **Per-Node IP Rate Limiter:** `middleware.RateLimiter` tracks request windows in memory per Go backend instance. Horizontal scaling across multiple backend replicas would require moving rate-limit buckets into Redis.
- **Manual Browser Visual Checks:** All API, Redis, MongoDB, WebSocket, and React route checks were automated; no automated headless Chrome browser DOM suite (e.g., Playwright) is shipped inside this repository yet.
