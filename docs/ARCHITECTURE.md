# PulseVote Architecture Overview

## 1. High-Level System Architecture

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
                                        |  - users              |                       |  - Atomic Vote Hashes |
                                        |  - polls              |                       |  - Pub/Sub Fan-Out    |
                                        |  - votes (unique idx) |                       |  - JTI Token Revoke   |
                                        +-----------------------+                       +-----------------------+
```

## 2. Backend Layering (`backend/`)

- `cmd/`: Application bootstrap (`server.go`), MongoDB index initialization, Redis connection, Pub/Sub subscriber wiring, and graceful HTTP shutdown.
- `config/`: Typed environment configuration loaded via `godotenv` with fail-fast production `JWT_SECRET` checks.
- `routes/`: Versioned Gin route definitions (`/health`, `/ws/polls/:shareId`, `/api/v1/...`).
- `middleware/`: CORS allowlist, security headers, 1 MiB body size cap, IP rate limiting, and JWT + JTI revocation auth middleware.
- `handlers/`: Request binding and error mapping for auth, health, polls, voting, public results, and WebSocket upgrades.
- `services/`: Business logic for authentication (local bcrypt + Google OIDC), poll lifecycle/analytics, and durable voting + Redis reconciliation + snapshot redaction.
- `repository/`: MongoDB v2 repositories (`users`, `polls`, `votes` with unique indexes) and Redis store (`AtomicIncrementIfSynced` Lua script, Pub/Sub, JTI revocation).
- `models/`: Domain structs and DTOs (`User`, `Poll`, `Vote`, `PollResultsSnapshot`).
- `websocket/`: Gorilla WebSocket room hub with CORS `CheckOrigin`, room/global capacity limits, 25s ping / 60s pong heartbeats, and automatic Redis Pub/Sub reconnection.
- `utils/`: JWT signing/verification, Google OIDC JWKS verification, bcrypt password helpers, poll payload validators, and HMAC-signed voter/state cookies.
- `tests/`: Automated unit and HTTP/WebSocket integration tests (`audit_security_test.go`, `auth_test.go`, `google_auth_test.go`, `health_test.go`, `poll_test.go`, `vote_realtime_test.go`).

## 3. Frontend Layering (`frontend/`)

- `src/layouts/`: Shared application shells (`AppLayout` with collapsible sidebar, mobile drawer & topbar; `AuthLayout`).
- `src/pages/`: Public and protected routes (`LandingPage`, `LoginPage`, `RegisterPage`, `DashboardPage`, `PollsPage`, `CreatePollPage`, `PollDetailsPage`, `PublicPollPage`, `PublicResultsPage`, `AnalyticsPage`, `TeamPage`, `SettingsPage`, `NotFoundPage`).
- `src/components/`: UI primitives (`ui/`), navigation (`navigation/`), auth guards & Google button (`auth/`), dashboard chart (`dashboard/`), and polling/sharing/chart modules (`polls/`).
- `src/services/`: Axios API client (`apiClient.js`), auth APIs (`authService.js`), and poll/results APIs (`pollService.js`).
- `src/hooks/`: `useApp`, `useAuth`, `useToast`, and `usePollWebSocket` (with exponential backoff reconnection and authoritative HTTP re-sync).
- `src/context/`: Shared React Context providers (`AppContext`, `AuthContext`).
- `src/styles/`: Tailwind CSS v4 Vite styling and semantic design tokens (`tokens.css`, `index.css`).
- `src/utils/`: Utility helpers (`cn.js`, `formatters.js`, `oauthErrors.js`).
