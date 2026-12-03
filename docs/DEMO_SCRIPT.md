# PulseVote — Internship Demo Script (3–5 Minutes)

**Target Duration:** ~4 minutes  
**Setup Checklist Before Recording:**
1. Confirm MongoDB (local or Atlas) and Redis/Memurai (`localhost:6379`) are running.
2. Start the Go backend in terminal 1 (`cd backend; go run .`) and confirm `GET /api/v1/health` shows MongoDB & Redis connected.
3. Start the React frontend in terminal 2 (`cd frontend; npm run dev`) on `http://localhost:5173`.
4. Open **Browser Window A** (normal session) at `http://localhost:5173` and keep **Browser Window B** (Incognito/Private) ready side by side.

---

## 0:00 – 0:30 | Introduction, Problem & Solution
**On Screen:** PulseVote public landing page (`http://localhost:5173/`).

**Script:**
> "Hi, I'm demonstrating **PulseVote**, a real-time employee feedback and live polling platform I built for my internship project using **React**, **Go with Gin**, **MongoDB**, **Redis**, and **WebSockets**.
>
> During team all-hands meetings, training workshops, or retrospectives, two things usually ruin live engagement: forcing every attendee to create an account just to answer one question, and needing manual refreshes or flaky polling scripts to see live numbers move.
>
> PulseVote solves that cleanly: organizers sign in securely to author and control polls, while participants vote anonymously in seconds from a shared link or QR code and watch results update live across every connected browser."

---

## 0:30 – 1:10 | Landing Page & Authentication
**On Screen:** Scroll landing page briefly → click **Get Started / Sign In** (`/login`) → sign in (or click **Continue with Google**). Land on `/dashboard`.

**Script:**
> "Notice the landing page at `/` is completely public. Clicking Sign In brings us to the workspace login, which supports both email/password authentication hashed with bcrypt and Google OAuth 2.0 / OpenID Connect.
>
> On login, our Go backend issues an `HttpOnly`, `SameSite=Lax` HS256 JWT cookie (`pulsevote_session`) rather than storing tokens in `localStorage`, and supports instant token JTI revocation on logout. Now we're on the protected Dashboard showing real workspace counts, recent vote activity, and department metrics queried live from MongoDB."

---

## 1:10 – 1:55 | Creating & Sharing a Poll
**On Screen:** Click **Create Poll** (`/polls/create`). Fill in Title, Question, 3 Options, keep **Results Visibility** set to `Show results live`, toggle **Publish Immediately**, click **Publish Poll** → opens Poll Details (`/polls/:id`) with the share link & QR code. Copy the share link (`/poll/:shareId`).

**Script:**
> "Let's create a live poll. As I type the question and answer choices here on the left, the live preview panel on the right mirrors the exact public ballot participants will see. We can also configure single vs. multiple choice, expiration windows, and whether results are visible live or hidden until the poll closes.
>
> Clicking **Publish Poll** validates everything in Go, generates a 128-bit random `shareId`, stores the poll in MongoDB, and gives us a shareable ballot link, a dedicated live results link, and a downloadable QR code."

---

## 1:55 – 2:45 | Multi-Browser Voting & Instant WebSocket Updates
**On Screen:** Arrange **Window A** on `/poll/:shareId/results` (Live Results page) and **Window B (Incognito)** on `/poll/:shareId` (Public Voting page), plus optionally a third window/tab also watching `/poll/:shareId/results`.
1. Show both `/poll/:shareId/results` tabs displaying the **Live** badge and `0 votes`.
2. In **Window B (Incognito)**, select Option 1 and click **Submit Vote** without logging in.
3. Point immediately to **Window A** updating without refresh (`1 vote`, `100%`, `Leading` badge, updated Share Distribution bar).
4. Submit a vote for Option 2 from a third session / incognito window to demonstrate a `50% / 50%` **Tied** state, then click **Vote** again in Window B to show duplicate-vote rejection (`409 Conflict — already voted`).
5. Click **Close Poll** from the organizer screen and show connected `/poll/:shareId/results` viewers flip to **Closed** immediately.

**Script:**
> "Now let's test the real-time pipeline across independent sessions. On the left, two viewers are watching `/poll/:shareId/results` with the green **Live** WebSocket indicator. On the right, an incognito participant opens the public link—no login required—selects an option, and votes.
>
> Immediately, with zero page refreshes or HTTP polling intervals, every connected results view animates to `100%` and shows the live vote activity. When a second participant votes for another option, both screens recalculate a `50% / 50%` tie instantly. And if the first browser tries voting twice, MongoDB's compound unique index `{ pollId, participantHash }` paired with an HMAC-signed `HttpOnly` voter cookie rejects the duplicate cleanly with `409 Conflict`."

---

## 2:45 – 3:35 | Architecture & Key Technical Challenge
**On Screen:** Optional brief glance at `docs/ARCHITECTURE.md` or terminal logs / live dashboard.

**Script:**
> "Under the hood, every vote follows one strict path:
> React sends the ballot to **Go + Gin** → Go validates the active poll window and inserts the durable vote document into **MongoDB** first → **Redis** runs an atomic Lua counter increment (`AtomicIncrementIfSynced`) and publishes the updated snapshot over **Redis Pub/Sub** → Go's **Gorilla WebSocket Hub** fans out that snapshot to every client in the poll's room.
>
> One concrete technical challenge we solved was cache consistency if Redis restarts or keys expire while a poll is still active. Naive `HINCRBY` on an empty Redis key would reset a poll's vote count back to 1 and lose earlier votes. Instead, our Redis Lua script checks a `pulsevote:poll:{pollId}:synced` sentinel key first: if Redis is warm, it increments atomically in O(1); if the sentinel is missing, Go acquires a per-poll mutex lock, aggregates the true vote counts directly from MongoDB (`reconcileFromMongo`), repopulates Redis, and broadcasts the accurate total—plus WebSocket clients re-fetch `/api/v1/public/polls/:shareId/results` whenever they reconnect."

---

## 3:35 – 4:05 | Honest Reflection on AI Tool Usage & Closing
**On Screen:** Project root or live app `/dashboard`.

**Script:**
> "Finally, I want to be transparent about how AI coding assistants helped during this build: I used AI tools as an engineering copilot to scaffold repetitive React UI components, draft initial Go integration test cases, and audit edge cases like WebSocket reconnection ordering and `after_close` redaction. Every architectural decision—like keeping MongoDB as the durable write source of truth, choosing `HttpOnly` cookies, and verifying live Redis Pub/Sub behavior against real services—was reviewed, tested end-to-end, and verified directly with `go test`, `oxlint`, and live multi-session tests.
>
> Thank you for watching—that's **PulseVote**."
