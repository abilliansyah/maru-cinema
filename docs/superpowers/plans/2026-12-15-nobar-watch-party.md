# Nobar (Watch Party) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a real-time **Nobar (Nonton Bareng)** watch party feature for Film & Series with host-only playback control, automatic drift-corrected sync via SSE + HTTP POST, and built-in Live Chat.

**Architecture:** Ephemeral thread-safe `NobarService` in Go (`sync.RWMutex` room hub + 50-message chat ring buffer + SSE fan-out), wired behind `RequireAuth` with gzip bypass for SSE in `internal/router/router.go`. Frontend consumes `EventSource` + `nobar.*` APIs in `/nobar/[code]` with `hls.js`, `hlsQuality.js`, `nobarSync.js`, and **Nobar** launch buttons on `/film/[slug]` and `/series/[slug]`.

**Tech Stack:** Go (`chi/v5`, `net/http` `ResponseController`, `sync`), Next.js 14 App Router, React, Tailwind CSS, `@phosphor-icons/react`, `hls.js`, Node test runner (`node --test`).

**Spec:** `docs/superpowers/specs/2026-12-15-nobar-watch-party-design.md`

## Global Constraints

- **Clean Go layering:** `internal/domain` and `internal/service` MUST NOT import `net/http` or `database/sql`.
- **Auth & privacy:** All `/nobar/*` endpoints require `middleware.RequireAuth` (`maru_session` cookie), set `Cache-Control: private, no-store`, and NEVER expose `email` or `password_hash` in responses or SSE events.
- **SSE streaming:** `GET /nobar/rooms/{code}/events` MUST bypass `chimiddleware.Compress(5)` and flush immediately via `http.NewResponseController(w).Flush()` with 20s `: ping\n\n` heartbeats.
- **100% Indonesian UI copy & MARU design system:** Ground `#0b0c0f`, surface `#14181c`, border `rgba(255,255,255,0.08)`, primary CTA `#e11d48`, Phosphor icons only (no emojis, no rainbow gradients, no neon shadows).
- **Windows PowerShell 5.1:** Chain commands with `;` (never `&&`).

## Review Focus

1. **Host-only enforcement:** Non-host calling `POST /nobar/rooms/{code}/control` MUST receive `403 Forbidden` without mutating room state or broadcasting `"sync"`. Pinned in Task 2 & Task 3.
2. **Multi-tab same-user presence:** Closing one SSE connection for a user who still has another active tab in the same room MUST keep that user in `Participants`. Pinned in Task 2.
3. **Chat ring buffer & validation:** Sending `>50` messages retains only the latest `50`; empty/whitespace or `>500` chars returns `400`. Pinned in Task 2 & Task 3.
4. **SSE through full router:** `GET /nobar/rooms/{code}/events` routed via `router.New(...)` MUST return `Content-Type: text/event-stream` without `Content-Encoding: gzip`. Pinned in Task 3.
5. **Sync drift tolerance:** `shouldSeekForSync(current, target, 1.5)` returns `false` at `<= 1.5s` and `true` at `> 1.5s`; `computeTargetPlaybackTime` adds elapsed time only when `playing === true`. Pinned in Task 4.

---

### Task 1: Domain Entities, Validation & Sentinel Errors (`internal/domain/nobar.go`)

**Files:**
- Create: `internal/domain/nobar.go`
- Create: `internal/domain/nobar_test.go`

**Interfaces:**
- Produces in `internal/domain`:
  - `ErrNobarRoomNotFound`, `ErrNobarForbidden`, `ErrNobarInvalidInput`
  - `NobarControlPlay = "play"`, `NobarControlPause = "pause"`, `NobarControlSeek = "seek"`, `NobarControlEpisode = "episode"`
  - `NobarRoomState`, `NobarParticipant`, `NobarChatMessage`, `NobarEvent`, `NobarRoomSnapshot`
  - `ValidateNobarControlAction(action string, positionSec float64, seasonNum, episodeNum int) error`
  - `ValidateNobarChatText(text string) (string, error)`

- [ ] **Step 1: Write failing unit tests in `internal/domain/nobar_test.go`**

Test `ValidateNobarControlAction` (accepts `play`/`pause`/`seek`/`episode`, rejects unknown action, rejects negative `positionSec`, rejects `episode` with `seasonNum <= 0 || episodeNum <= 0`) and `ValidateNobarChatText` (trims valid text, rejects empty/whitespace and `> 500` runes).

- [ ] **Step 2: Run test to verify RED**

Run: `go test -race -v ./internal/domain -run TestNobar`
Expected: FAIL (undefined symbols).

- [ ] **Step 3: Implement `internal/domain/nobar.go`**

Pure Go structs, constants, sentinel errors, and validation helpers (zero `net/http` / `database/sql`).

- [ ] **Step 4: Run test to verify GREEN**

Run: `go test -race -v ./internal/domain`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/domain/nobar.go internal/domain/nobar_test.go
git commit -m "feat(domain): add Nobar watch party entities and validation rules"
```

---

### Task 2: In-Memory `NobarService` Room Hub (`internal/service/nobar.go`)

**Files:**
- Create: `internal/service/nobar.go`
- Create: `internal/service/nobar_test.go`

**Interfaces:**
- Consumes: `FilmRepository`, `SeriesRepository`, `UserRepository`, `Clock` from `internal/service/ports.go`, plus `domain.Nobar*` types
- Produces in `internal/service`:
  - `type CreateNobarRoomInput struct { MediaType, MediaSlug string; SeasonNumber, EpisodeNumber int }`
  - `type NobarControlInput struct { Action string; PositionSec float64; SeasonNumber, EpisodeNumber int }`
  - `func NewNobarService(films FilmRepository, series SeriesRepository, users UserRepository, clock Clock) *NobarService`
  - `func (s *NobarService) CreateRoom(ctx context.Context, hostUserID int64, in CreateNobarRoomInput) (domain.NobarRoomSnapshot, error)`
  - `func (s *NobarService) GetRoom(ctx context.Context, code string) (domain.NobarRoomSnapshot, error)`
  - `func (s *NobarService) ControlRoom(ctx context.Context, userID int64, code string, in NobarControlInput) (domain.NobarRoomState, error)`
  - `func (s *NobarService) SendChat(ctx context.Context, userID int64, code, rawText string) (domain.NobarChatMessage, error)`
  - `func (s *NobarService) Subscribe(ctx context.Context, userID int64, code string) (snapshot domain.NobarRoomSnapshot, events <-chan domain.NobarEvent, unsubscribe func(), err error)`
  - `func (s *NobarService) PruneExpired(now time.Time, maxIdle time.Duration) int`

- [ ] **Step 1: Write failing unit tests in `internal/service/nobar_test.go`**

Test cases:
1. `CreateRoom` for film and series (validates film/series exists, sets host user, generates non-empty uppercase room code, defaults `SeasonNumber=1, EpisodeNumber=1` for series when omitted).
2. `ControlRoom` allows Host (`play`, `pause`, `seek`, `episode`), updates `State` + broadcasts `"sync"` event to subscribers, and returns `domain.ErrNobarForbidden` when called by a non-host without mutating state.
3. `SendChat` validates text, populates `Username`/`DisplayName` (never email), enforces 50-message ring buffer when 60 messages are sent, and broadcasts `"chat"`.
4. `Subscribe` multi-tab same-user: two subscriptions for the same `userID` list the participant once; closing the first subscription keeps the user in `Participants`, closing the second removes them and broadcasts `"presence"`.
5. `PruneExpired` removes rooms idle longer than `maxIdle` with 0 active subscribers.

- [ ] **Step 2: Run test to verify RED**

Run: `go test -race -v ./internal/service -run TestNobarService`
Expected: FAIL.

- [ ] **Step 3: Implement `internal/service/nobar.go`**

Use `crypto/rand` for 6-char unambiguous room codes (`ABCDEFGHJKLMNPQRSTUVWXYZ23456789`), `sync.RWMutex`, per-subscriber buffered channels (`cap = 32`, non-blocking send so slow clients never stall the room), and clean `unsubscribe` idempotent via `sync.Once`.

- [ ] **Step 4: Run test to verify GREEN**

Run: `go test -race -v ./internal/service`
Expected: PASS (0 race warnings).

- [ ] **Step 5: Commit**

```powershell
git add internal/service/nobar.go internal/service/nobar_test.go
git commit -m "feat(service): implement thread-safe Nobar room hub and SSE event fan-out"
```

---

### Task 3: `NobarHandler`, Router SSE Wiring & `cmd/api/main.go`

**Files:**
- Create: `internal/handler/nobar.go`
- Create: `internal/handler/nobar_test.go`
- Modify: `internal/router/router.go`
- Modify: `internal/router/router_test.go` (if needed, or test SSE bypass in `router_test.go`)
- Modify: `cmd/api/main.go`

**Interfaces:**
- Consumes: `*service.NobarService`
- Produces HTTP endpoints (all under `RequireAuth`, `Cache-Control: private, no-store`):
  - `POST /nobar/rooms`
  - `GET /nobar/rooms/{code}`
  - `GET /nobar/rooms/{code}/events`
  - `POST /nobar/rooms/{code}/control`
  - `POST /nobar/rooms/{code}/chat`

- [ ] **Step 1: Write failing tests in `internal/handler/nobar_test.go` and SSE bypass test in `internal/router/router_test.go`**

Test cases:
- `POST /nobar/rooms` returns `201 Created` with `Cache-Control: private, no-store` and room snapshot; invalid payload returns `400`; missing film returns `404`.
- `POST /nobar/rooms/{code}/control` returns `403` for non-host, `200` for host.
- `POST /nobar/rooms/{code}/chat` returns `400` on empty/oversized message, `201`/`200` on valid message.
- `GET /nobar/rooms/{code}/events` through `router.New(...)` with valid `maru_session` streams `Content-Type: text/event-stream` without `Content-Encoding: gzip`, emits initial `event: snapshot` / `data: ...`, and emits live `event: chat` when a message is posted, and returns `401` when unauthenticated.

- [ ] **Step 2: Run tests to verify RED**

Run: `go test -race -v ./internal/handler ./internal/router -run "TestNobar|TestRouter_Nobar"`
Expected: FAIL.

- [ ] **Step 3: Implement `internal/handler/nobar.go`, update `internal/router/router.go` & `cmd/api/main.go`**

- In `internal/handler/nobar.go`:
  - Read `userID, ok := middleware.UserIDFromContext(r.Context())`.
  - On `events` handler: set `Content-Type: text/event-stream`, `Cache-Control: private, no-store`, `Connection: keep-alive`, `X-Accel-Buffering: no`. Subscribe, write initial `event: sync\ndata: <snapshot JSON>\n\n`, flush via `http.NewResponseController(w).Flush()`, then select on `r.Context().Done()`, `events`, and `time.NewTicker(20 * time.Second)` (`: ping\n\n` + flush).
- In `internal/router/router.go`:
  - Add `Nobar *handler.NobarHandler` to `Deps`.
  - Wrap `chimiddleware.Compress(5)` in a tiny middleware that skips compression when `strings.HasSuffix(r.URL.Path, "/events")` or `strings.Contains(r.Header.Get("Accept"), "text/event-stream")` so SSE streams flush immediately.
  - Register `deps.Nobar.Routes(protected)` inside the `RequireAuth` group.
- In `cmd/api/main.go`:
  - Construct `nobarSvc := service.NewNobarService(films, seriesRepo, users, clock)` and `nobarHandler := handler.NewNobarHandler(nobarSvc)`, wire into `router.Deps`, and start a background cleanup ticker (every 30m pruning rooms idle > 6h).

- [ ] **Step 4: Run full Go test suite**

Run: `go test -race -count=1 ./...; go build -o api.exe ./cmd/api`
Expected: All Go packages PASS with `-race`, `api.exe` builds cleanly.

- [ ] **Step 5: Commit**

```powershell
git add internal/handler/nobar.go internal/handler/nobar_test.go internal/router/router.go internal/router/router_test.go cmd/api/main.go
git commit -m "feat(api): add Nobar watch party HTTP and SSE endpoints"
```

---

### Task 4: Frontend `nobar` API Client & `nobarSync.js` Helper

**Files:**
- Modify: `frontend/lib/api.js`
- Create: `frontend/lib/nobarSync.js`
- Create: `frontend/lib/__tests__/nobarSync.test.mjs`
- Modify: `frontend/lib/__tests__/api.test.mjs`

**Interfaces:**
- Produces in `frontend/lib/api.js`:
  - `export const nobar = { createRoom, getRoom, control, sendChat, eventsUrl }`
- Produces in `frontend/lib/nobarSync.js`:
  - `export function computeTargetPlaybackTime(state, nowMs = Date.now())` → `number`
  - `export function shouldSeekForSync(currentTime, targetTime, thresholdSec = 1.5)` → `boolean`
  - `export function formatNobarRoomShareUrl(origin, code)` → `string`

- [ ] **Step 1: Write failing unit tests in `frontend/lib/__tests__/nobarSync.test.mjs` and `api.test.mjs`**

Test `computeTargetPlaybackTime` (paused returns `position_sec`; playing adds `(nowMs - updatedAtMs)/1000` clamped `>= 0`), `shouldSeekForSync` (`<= 1.5s` false, `> 1.5s` true, non-finite false), `formatNobarRoomShareUrl`, and `nobar.*` API calls in `api.test.mjs`.

- [ ] **Step 2: Run tests to verify RED**

Run: `cd frontend; node --test lib/__tests__/nobarSync.test.mjs lib/__tests__/api.test.mjs`
Expected: FAIL.

- [ ] **Step 3: Implement `frontend/lib/nobarSync.js` and `nobar` in `frontend/lib/api.js`**

- [ ] **Step 4: Run `cd frontend; npm test`**

Expected: PASS across all suites.

- [ ] **Step 5: Commit**

```powershell
git add frontend/lib/api.js frontend/lib/nobarSync.js frontend/lib/__tests__/nobarSync.test.mjs frontend/lib/__tests__/api.test.mjs
git commit -m "feat(frontend): add nobar API client and drift-tolerant sync helpers"
```

---

### Task 5: Nobar Room Page (`/nobar/[code]`), `NobarChatPanel.jsx` & Detail Entry Buttons

**Files:**
- Create: `frontend/components/nobar/NobarChatPanel.jsx`
- Create: `frontend/app/nobar/[code]/page.js`
- Modify: `frontend/app/film/[slug]/page.js`
- Modify: `frontend/app/series/[slug]/page.js`

**Interfaces:**
- Consumes: `nobar` from `@/lib/api`, `computeTargetPlaybackTime`/`shouldSeekForSync`/`formatNobarRoomShareUrl` from `@/lib/nobarSync`, `classifyResolution`/`pickHighestQualityLevelIndex`/`getSortedQualityLevels`/`formatLevelMenuLabel` from `@/lib/hlsQuality`, `formatPlaybackError` from `@/lib/playbackErrors`, `shareOrCopyLink` from `@/lib/shareLink`, `useAuth`, `useToast`

- [ ] **Step 1: Create `frontend/components/nobar/NobarChatPanel.jsx`**

- Renders tabbed sidebar (`Chat` | `Peserta (N)`) in MARU surface (`bg-[#14181c] border border-white/[0.08] rounded-lg`).
- `Chat` tab: message list auto-scrolled to bottom, host badge (`Host`), relative time, form input + send button (`Kirim`, max 500 chars), empty state in Indonesian.
- `Peserta` tab: online participant list with initials avatar & `Host` pill.

- [ ] **Step 2: Create `frontend/app/nobar/[code]/page.js`**

- Auth guard: if `!authLoading && !isAuthenticated`, redirect to `/login?redirect=/nobar/${code}`.
- Fetch initial snapshot via `nobar.getRoom(code)` (handle `404` room not found gracefully in Indonesian).
- Resolve playable stream URL via `playback.getStreamURL(media_slug)` (for `film`) or `series.getEpisodeStream(media_slug, season_number, episode_number)` (for `series`, plus fetch seasons/episodes metadata when `media_type === 'series'` so Host can switch episodes).
- Initialize `hls.js` (`PentosHlsLoader` token forwarding, `pickHighestQualityLevelIndex`, `hlsQuality.js` settings menu, WebVTT subtitle overlay, Volume/Mute, Fullscreen).
- Subscribe to `EventSource(nobar.eventsUrl(code), { withCredentials: true })`:
  - `sync` event: update room state; for non-Host viewers (and initial load), sync `video.paused` (`play()`/`pause()`) and seek only when `shouldSeekForSync(video.currentTime, computeTargetPlaybackTime(state), 1.5)` is true; if `season_number`/`episode_number` changed on series, load the new episode stream.
  - `chat` event: append message (deduplicating by `id`).
  - `presence` event: update participants list.
- Host controls: clicking Play/Pause, seeking progress bar, skip `-10s`/`+10s`, or selecting an episode sends `nobar.control(code, ...)` (plus optimistic local update); non-Host viewers see `"Dikontrol oleh Host"` indicator instead of Play/Pause/Seek controls while keeping local Volume, Quality, Subtitles, and Fullscreen.
- Header bar: Room code badge, **Salin Link** (`shareOrCopyLink` + toast), **Host**/**Peserta** badge, **Chat** drawer toggle, and **Keluar** link back to film/series detail.

- [ ] **Step 3: Add "Nobar" button to `frontend/app/film/[slug]/page.js` and `frontend/app/series/[slug]/page.js`**

- Add `UsersThree` icon from `@phosphor-icons/react`.
- Clicking **Nobar**: if unauthenticated redirect to `/login`; else call `nobar.createRoom(...)` (with current `activeEpisode` or `S1E1` for series) and navigate to `/nobar/${snap.state.code}` (showing `toast.error` on failure).

- [ ] **Step 4: Full Verification (Backend + Frontend + Production Build)**

Run:
```powershell
go test -race -count=1 ./...
go build -o api.exe ./cmd/api
cd frontend; npm test
cd frontend; npx next lint
cd frontend; npm run build
```
Expected: All Go & frontend tests PASS, `next lint` 0 warnings/errors, `next build` builds `/nobar/[code]` cleanly.

- [ ] **Step 5: Commit**

```powershell
git add frontend/components/nobar/NobarChatPanel.jsx "frontend/app/nobar/[code]/page.js" "frontend/app/film/[slug]/page.js" "frontend/app/series/[slug]/page.js"
git commit -m "feat(nobar): add watch party room UI, host-only sync, live chat, and detail entry buttons"
```
