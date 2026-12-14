# IDLIX Playback Error Handling & Cookie Diagnostics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Distinguish expired IDLIX upstream sessions (`401`/`403`/`VERIFICATION_REQUIRED`) from transient server failures with structured error codes, fail-fast Indonesian player error UI, and a live cookie health badge + **Uji Cookie** probe in `/admin`.

**Architecture:** Introduce `domain.ErrUpstreamSessionExpired` and thread-safe cookie health tracking + read-only `TestCookies` probe in `internal/idlix.Resolver`. Map playback failures to structured `{"error", "code"}` responses (`idlix_session_expired` vs `upstream_unavailable`) with `slog.Warn` and `Cache-Control: private, no-store` in Go handlers, then consume them via a pure `frontend/lib/playbackErrors.js` helper in `/watch/[slug]`, `/series/[slug]`, and `/admin`.

**Tech Stack:** Go (`chi/v5`, `slog`, `httptest`), Next.js 14 App Router, React, Tailwind CSS, `@phosphor-icons/react`, Node test runner (`node --test`).

**Spec:** `docs/superpowers/specs/2026-12-14-idlix-playback-error-diagnostics-design.md`

## Global Constraints

- **No anti-bot bypass:** `TestCookies` is strictly a read-only probe against the active mirror's catalog & `play-info` endpoints using admin-configured cookies (never solves or bypasses CAPTCHA/verification gates).
- **Clean layering:** `internal/domain` must not import `net/http` or `database/sql`; `internal/service` must not import `net/http`.
- **Cache-Control invariant:** Playback error responses and all `/admin/idlix-cookies*` responses MUST set `Cache-Control: private, no-store`.
- **100% Indonesian UI copy & MARU design system:** Ground `#0b0c0f`, surface `#14181c`, border `rgba(255,255,255,0.08)`, primary CTA `#e11d48`, Phosphor icons only (no emojis, no rainbow gradients, no neon shadows).
- **Windows PowerShell 5.1:** Chain commands with `;` (never `&&`). Preserve any pre-existing staged files in the main repo index.

## Review Focus

1. **Stale in-flight failure vs fresh cookie save (`cookieGen`):** If a request started with an old cookie fails with `401` after the admin saves a new cookie, it must NOT mark the newly saved cookie as `"expired"`. Pinned in Task 1.
2. **Oversized/HTML upstream error bodies:** A 50 KB HTML error page from `play-info`/`claim`/`redeem` must be capped (`<= 512` bytes read, `<= 200` chars stored, single-line whitespace normalized) so memory and logs stay bounded. Pinned in Task 1.
3. **Unconfigured/guest cookie test (`configured: false`):** Calling `POST /admin/idlix-cookies/test` when no cookies are stored must safely probe the mirror without flipping `configured` to `true`, and return clear `health_status` & `ok`. Pinned in Task 1 & Task 2.
4. **Preserving episode title on series retry:** Clicking **Coba Muat Ulang** in `/series/[slug]` must pass `{ name: activeEpisode.name, still_path: activeEpisode.stillPath }` into `handlePlayEpisode` instead of overwriting the title with `"Episode N"`. Pinned in Task 4.
5. **Clean retry state reset in `/watch/[slug]`:** Clicking **Coba Lagi** must reset `elapsedSeconds` to `0` and `error` to `null` before retrying, without reloading the full browser page. Pinned in Task 4.

---

### Task 1: Domain Sentinel Error & IDLIX Resolver Auth Classification + Cookie Health + `TestCookies`

**Files:**
- Modify: `internal/domain/film.go:10-15`
- Modify: `internal/idlix/resolver.go:43-160,369-475,665-765`
- Test: `internal/idlix/resolver_test.go`

**Interfaces:**
- Produces in `internal/domain`:
  - `var ErrUpstreamSessionExpired = errors.New("upstream session expired or verification required")`
- Produces in `internal/idlix`:
  - `const CookieHealthUnconfigured = "unconfigured"`, `CookieHealthUntested = "untested"`, `CookieHealthValid = "valid"`, `CookieHealthExpired = "expired"`
  - `type CookieStatus struct { Configured bool; Length int; HealthStatus string; LastCheckedAt *time.Time; LastError string }` (JSON tags: `configured`, `length`, `health_status`, `last_checked_at,omitempty`, `last_error,omitempty`)
  - `type CookieTestResult struct { OK bool; HealthStatus string; HTTPStatus int; ActiveMirror string; Message string; CheckedAt time.Time }` (JSON tags: `ok`, `health_status`, `http_status`, `active_mirror`, `message`, `checked_at`)
  - `func (r *Resolver) GetCookieDetails() CookieStatus`
  - `func (r *Resolver) TestCookies(ctx context.Context) CookieTestResult`

- [ ] **Step 1: Write failing unit tests in `internal/idlix/resolver_test.go`**

Add tests covering:
1. `TestResolver_PlayInfo401_WrapsSessionExpiredAndMarksExpired`: mock `httptest.Server` returning `/api/movies/test-film` (`200` with `{"id":"m1","hasVideo":true}`) and `/api/watch/play-info/movie/m1` (`401` with `{"error":"VERIFICATION_REQUIRED"}`). Assert `errors.Is(err, domain.ErrUpstreamSessionExpired)` is true, `r.GetCookieDetails().HealthStatus == CookieHealthExpired`, `LastCheckedAt != nil`, and `LastError` is non-empty and single-line.
2. `TestResolver_EpisodePlayInfo403_WrapsSessionExpired`: mock `/api/watch/play-info/episode/ep1` returning `403` with a 4 KB multi-line HTML body. Assert `errors.Is(err, domain.ErrUpstreamSessionExpired)` is true and `len(r.GetCookieDetails().LastError) <= 220` with no `\n` or `\r`.
3. `TestResolver_SetAndClearCookies_ResetsHealthAndGuardsStaleGen`: verify `SetPremiumCookies` sets `HealthStatus == CookieHealthUntested` and bumps generation so `r.recordCookieHealth(oldGen, CookieHealthExpired, "stale")` does NOT overwrite `HealthStatus`; verify `ClearPremiumCookies` sets `HealthStatus == CookieHealthUnconfigured` and clears `LastError`.
4. `TestResolver_TestCookies_Scenarios`: table-driven tests with `httptest.Server` serving `/api/movies?page=1` and `/api/watch/play-info/movie/m1`:
   - `200 OK` with `{"gateToken":"tok-123"}` → `res.OK == true`, `res.HealthStatus == CookieHealthValid`, `res.HTTPStatus == 200`, `r.GetCookieDetails().HealthStatus == CookieHealthValid`.
   - `401 Unauthorized` → `res.OK == false`, `res.HealthStatus == CookieHealthExpired`, `res.HTTPStatus == 401`, `r.GetCookieDetails().HealthStatus == CookieHealthExpired`.
   - `500 Internal Server Error` → `res.OK == false`, `res.HTTPStatus == 500`, does NOT flip `HealthStatus` to `CookieHealthValid`.
   - Unconfigured cookies (`configured == false`) + `401` → `res.OK == false`, `r.GetCookieDetails().Configured == false`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -race -v ./internal/idlix -run "TestResolver_PlayInfo401|TestResolver_EpisodePlayInfo403|TestResolver_SetAndClearCookies|TestResolver_TestCookies"`
Expected: FAIL (compile error: `domain.ErrUpstreamSessionExpired`, `GetCookieDetails`, `TestCookies` undefined).

- [ ] **Step 3: Add `ErrUpstreamSessionExpired` in `internal/domain/film.go`**

Define `var ErrUpstreamSessionExpired = errors.New("upstream session expired or verification required")` next to `ErrFilmNotFound`.

- [ ] **Step 4: Implement auth error classification, runtime health tracking, `GetCookieDetails`, and `TestCookies` in `internal/idlix/resolver.go`**

Implementation notes:
- Add fields to `Resolver`: `cookieGen uint64`, `cookieHealth string`, `lastCheckedAt *time.Time`, `lastCookieErr string`.
- Initialize `cookieHealth` in `NewResolverWithStore`: `CookieHealthUntested` if persisted cookies were loaded, else `CookieHealthUnconfigured`.
- Add helper `readErrorSnippet(r io.Reader) string` reading at most `512` bytes via `io.LimitReader`, collapsing whitespace/newlines via `strings.Fields`, and truncating to 180 chars.
- Add helper `classifyUpstreamError(stage string, statusCode int, body io.Reader) (error, bool)`:
  - Reads `snippet := readErrorSnippet(body)`.
  - Treats `statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden` or case-insensitive match of `verification_required` in `snippet` as auth/session failure → returns `fmt.Errorf("%w: %s HTTP %d (%s)", domain.ErrUpstreamSessionExpired, stage, statusCode, snippet), true` (omit empty parens if snippet is empty).
  - Otherwise returns `fmt.Errorf("%s HTTP %d: %s", stage, statusCode, snippet), false`.
- Add `recordCookieHealth(gen uint64, status, errMsg string)` under `r.mu.Lock()`: if `gen != r.cookieGen`, return immediately; otherwise update `cookieHealth`, `lastCheckedAt`, and `lastCookieErr` (truncated to <= 200 chars, single-line).
- In `ResolveIDLIXStream` and `ResolveIDLIXEpisodeStream`:
  - Snapshot `gen := r.cookieGen` when reading `r.premiumCookies`.
  - Use `classifyUpstreamError` on non-200 responses from `play-info`, `claim`, and `redeem`; when `isAuthErr` is true, call `r.recordCookieHealth(gen, CookieHealthExpired, snippetOrStatus)`.
  - On `play-info` `200 OK` with non-empty `info.GateToken`, call `r.recordCookieHealth(gen, CookieHealthValid, "")`.
- In `SetPremiumCookies` / `ClearPremiumCookies`: increment `r.cookieGen`, reset `r.lastCheckedAt = nil`, `r.lastCookieErr = ""`, and set `r.cookieHealth` (`CookieHealthUntested` if non-empty, `CookieHealthUnconfigured` if empty).
- Implement `GetCookieDetails() CookieStatus` (returning a copy of `*time.Time` so callers cannot race on the pointer).
- Implement `TestCookies(ctx context.Context) CookieTestResult`:
  - Validate `r.mirrors != nil` and `baseMirror := r.mirrors.GetActiveMirror() != ""`.
  - Snapshot `premCookies` and `gen := r.cookieGen` under `r.mu.RLock()`.
  - Fetch `{baseMirror}/api/movies?page=1` to extract a sample movie ID (supports `{"movies":[...]}` or `{"data":[...]}` or `{"items":[...]}` or top-level `[...]`, preferring `hasVideo: true` else first non-empty `id`).
  - Call `{baseMirror}/api/watch/play-info/movie/{sampleID}` with the cookie jar populated via `ParseCookieString` (if non-empty).
  - Evaluate status (`200` + `gateToken != ""` → `CookieHealthValid`; `401`/`403` or `VERIFICATION_REQUIRED` → `CookieHealthExpired`; other error → keep previous health or `"error"` in result without marking valid).
  - Update runtime state via `r.recordCookieHealth(gen, ...)` only when `status` is `CookieHealthValid` or `CookieHealthExpired`, and return `CookieTestResult`.

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test -race -v ./internal/domain ./internal/idlix`
Expected: PASS (0 race warnings).

- [ ] **Step 6: Commit**

```powershell
git add internal/domain/film.go internal/idlix/resolver.go internal/idlix/resolver_test.go
git commit -m "feat(idlix): classify upstream session expiry and add cookie health probe"
```

---

### Task 2: Structured Error Codes, Logging & Cookie Test Endpoint in Go Handlers

**Files:**
- Modify: `internal/handler/catalog.go:140-148`
- Modify: `internal/handler/playback.go:1-52`
- Modify: `internal/handler/series.go:135-168`
- Modify: `internal/handler/admin.go:47-115`
- Create: `internal/handler/playback_test.go`
- Modify: `internal/handler/series_test.go`
- Modify: `internal/handler/admin_test.go`

**Interfaces:**
- Consumes: `domain.ErrUpstreamSessionExpired`, `idlix.Resolver.GetCookieDetails()`, `idlix.Resolver.TestCookies(ctx)`
- Produces HTTP contracts:
  - `GET /films/{slug}/playback` & `GET /series/{slug}/seasons/{season}/episodes/{episode}/playback`:
    - Session expired → `502` `{"error":"Sesi sumber video IDLIX telah kedaluwarsa atau memerlukan verifikasi.","code":"idlix_session_expired"}` + `Cache-Control: private, no-store`
    - Other upstream error → `502` `{"error":"Server sumber video sedang sibuk atau tidak dapat dijangkau.","code":"upstream_unavailable"}` + `Cache-Control: private, no-store`
  - `GET /admin/idlix-cookies`: `200` `idlix.CookieStatus` + `Cache-Control: private, no-store`
  - `POST /admin/idlix-cookies/test`: `200` `idlix.CookieTestResult` + `Cache-Control: private, no-store` (returns `503` if resolver is nil)
  - `POST /admin/idlix-cookies` & `DELETE /admin/idlix-cookies`: include `health_status` and `Cache-Control: private, no-store`

- [ ] **Step 1: Write failing handler tests**

1. Create `internal/handler/playback_test.go` testing `PlaybackHandler`:
   - `ErrUpstreamSessionExpired` (wrapped) → `502`, `code == "idlix_session_expired"`, `Cache-Control == "private, no-store"`.
   - Generic upstream error → `502`, `code == "upstream_unavailable"`, `Cache-Control == "private, no-store"`, raw upstream detail NOT leaked in `error`.
   - `domain.ErrFilmNotFound` → `404`.
   - Unlicensed film (`not available for playback`) → `403`.
2. Add tests in `internal/handler/series_test.go` for `SeriesHandler.playback`:
   - Wrapped `domain.ErrUpstreamSessionExpired` → `502`, `code == "idlix_session_expired"`, `Cache-Control == "private, no-store"`.
   - Generic upstream error → `502`, `code == "upstream_unavailable"`, `Cache-Control == "private, no-store"`.
   - Not found error → `404`.
3. Add tests in `internal/handler/admin_test.go`:
   - `GET /idlix-cookies` returns `configured`, `length`, `health_status`, and `Cache-Control: private, no-store`.
   - `POST /idlix-cookies/test` against a mock `httptest.Server` mirror returns `200` with `ok: true, health_status: "valid"` (and `ok: false, health_status: "expired"` on `401`) plus `Cache-Control: private, no-store`.
   - `POST /idlix-cookies` and `DELETE /idlix-cookies` return updated `health_status` (`"untested"` and `"unconfigured"`).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -race -v ./internal/handler -run "TestPlaybackHandler|TestSeriesHandler_Playback|TestAdminHandler_Cookies"`
Expected: FAIL.

- [ ] **Step 3: Implement handler updates**

1. In `internal/handler/catalog.go`: add `writeErrorCode(w http.ResponseWriter, status int, code, msg string)` writing `{"error": msg, "code": code}`.
2. In `internal/handler/playback.go`:
   - Always set `w.Header().Set("Cache-Control", "private, no-store")` on playback responses.
   - When `errors.Is(err, domain.ErrUpstreamSessionExpired)`: `slog.Warn("film playback upstream session expired", "slug", slug, "error", err)` and `writeErrorCode(w, http.StatusBadGateway, "idlix_session_expired", "Sesi sumber video IDLIX telah kedaluwarsa atau memerlukan verifikasi.")`.
   - For other upstream errors: `slog.Warn("film playback upstream failure", "slug", slug, "error", err)` and `writeErrorCode(w, http.StatusBadGateway, "upstream_unavailable", "Server sumber video sedang sibuk atau tidak dapat dijangkau.")`.
3. In `internal/handler/series.go` (`playback`):
   - Always set `w.Header().Set("Cache-Control", "private, no-store")`.
   - Same `errors.Is(err, domain.ErrUpstreamSessionExpired)` and generic `upstream_unavailable` mapping with `slog.Warn("series playback upstream ...", "slug", slug, "season", seasonNum, "episode", episodeNum, "error", err)`.
4. In `internal/handler/admin.go`:
   - Register `r.Post("/idlix-cookies/test", h.HandleTestCookies)`.
   - Guard `h.resolver == nil` with `503` on cookie endpoints.
   - Set `Cache-Control: private, no-store` on all 4 `/idlix-cookies*` handlers.
   - Update `HandleGetCookiesStatus` to return `h.resolver.GetCookieDetails()`.
   - Include `health_status` from `h.resolver.GetCookieDetails().HealthStatus` in `HandleSetPremiumCookies` and `HandleClearCookies`.
   - Add `HandleTestCookies` with a `15 * time.Second` timeout context calling `h.resolver.TestCookies(ctx)`.

- [ ] **Step 4: Run backend test suite**

Run: `go test -race -count=1 ./...`
Expected: PASS across all Go packages.

- [ ] **Step 5: Commit**

```powershell
git add internal/handler/catalog.go internal/handler/playback.go internal/handler/playback_test.go internal/handler/series.go internal/handler/series_test.go internal/handler/admin.go internal/handler/admin_test.go
git commit -m "feat(handler): return structured playback error codes and cookie test endpoint"
```

---

### Task 3: Frontend `APIError.code`, `admin.testCookies` & Pure `playbackErrors.js` Helper

**Files:**
- Modify: `frontend/lib/api.js:17-25,420-435`
- Create: `frontend/lib/playbackErrors.js`
- Create: `frontend/lib/__tests__/playbackErrors.test.mjs`

**Interfaces:**
- Produces in `frontend/lib/api.js`:
  - `APIError.code` (`data?.code || null`)
  - `admin.testCookies(adminKey)` → `POST /admin/idlix-cookies/test`
- Produces in `frontend/lib/playbackErrors.js`:
  - `export function isSessionExpiredPlaybackError(err)` → `boolean`
  - `export function shouldRetryPlaybackError(err, attempt, maxAttempts = 3)` → `boolean`
  - `export function formatPlaybackError(err, mediaType = 'film')` → `{ title, message, isSessionExpired, canRetry }`

- [ ] **Step 1: Write failing unit tests in `frontend/lib/__tests__/playbackErrors.test.mjs`**

Test cases:
- `isSessionExpiredPlaybackError`:
  - returns `true` for `{ status: 502, code: 'idlix_session_expired' }`
  - returns `true` for `{ status: 502, data: { code: 'idlix_session_expired' } }`
  - returns `true` for legacy raw message containing `VERIFICATION_REQUIRED`, `play-info HTTP 401`, or `episode play-info HTTP 403`
  - returns `false` for `{ status: 502, code: 'upstream_unavailable', message: 'timeout' }` and `null`
- `shouldRetryPlaybackError`:
  - returns `false` immediately when `code === 'idlix_session_expired'` (even at `attempt = 1`)
  - returns `true` for transient `{ status: 502, code: 'upstream_unavailable' }` when `attempt < 3`
  - returns `false` when `attempt >= 3` or `status === 404` or `status === 403`
- `formatPlaybackError`:
  - session expired (film & series) → `isSessionExpired: true`, `canRetry: true`, Indonesian title & message directing user to refresh cookie in `/admin`
  - `403` → `isSessionExpired: false`, `canRetry: false`, Indonesian unavailable message
  - `404` → `isSessionExpired: false`, `canRetry: false`, Indonesian not-found message
  - transient `502` → `isSessionExpired: false`, `canRetry: true`, Indonesian busy/retry message
  - unknown error → safe fallback Indonesian message (never leaks empty string)

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend; node --test lib/__tests__/playbackErrors.test.mjs`
Expected: FAIL (`Cannot find module '../playbackErrors.js'`).

- [ ] **Step 3: Implement `frontend/lib/playbackErrors.js` and update `frontend/lib/api.js`**

- In `frontend/lib/api.js`:
  - Inside `APIError` constructor: `this.code = data && typeof data === 'object' ? data.code || null : null;`
  - Inside `admin`: add `async testCookies(adminKey)` calling `fetchAPI('/admin/idlix-cookies/test', { method: 'POST', headers: { 'X-Admin-Key': adminKey } })`.
- In `frontend/lib/playbackErrors.js`: implement the three pure exported functions with clean Indonesian copy matching MARU tone.

- [ ] **Step 4: Run frontend unit tests**

Run: `cd frontend; npm test`
Expected: PASS (all existing suites + new `playbackErrors.test.mjs`).

- [ ] **Step 5: Commit**

```powershell
git add frontend/lib/api.js frontend/lib/playbackErrors.js frontend/lib/__tests__/playbackErrors.test.mjs
git commit -m "feat(frontend): add APIError.code, admin.testCookies, and playback error helpers"
```

---

### Task 4: Film `/watch/[slug]` & Series `/series/[slug]` Playback Error UX

**Files:**
- Modify: `frontend/app/watch/[slug]/page.js:1-185,755-780`
- Modify: `frontend/app/series/[slug]/page.js:1-60,590-625,1400-1420`

**Interfaces:**
- Consumes: `shouldRetryPlaybackError`, `formatPlaybackError` from `@/lib/playbackErrors`

- [ ] **Step 1: Update `frontend/app/watch/[slug]/page.js`**

- Import `WarningCircle`, `Key`, `ArrowClockwise` (already imported) from `@phosphor-icons/react` and `{ shouldRetryPlaybackError, formatPlaybackError }` from `@/lib/playbackErrors`.
- Add `const [retryTick, setRetryTick] = useState(0);` and include `retryTick` in the stream fetch `useEffect` dependency array.
- Add `handleRetry` that resets `setElapsedSeconds(0)`, `setError(null)`, and increments `setRetryTick((n) => n + 1)`.
- In the fetch loop: replace the ad-hoc `VERIFICATION_REQUIRED` check with `if (shouldRetryPlaybackError(err, attempt, 3)) { await new Promise((r) => setTimeout(r, 2500 * attempt)); continue; } throw err;`.
- In `catch (err)`: store `setError(formatPlaybackError(err, 'film'))`.
- For non-fetch error states (e.g. `filmData.licensed === false` or empty `streamData.url`): store a consistent object `{ title, message, isSessionExpired: false, canRetry: false }`.
- Upgrade the Error Screen (`#0b0c0f` ground, `#14181c` card with `border-white/[0.08]`, `rounded-lg`, `p-6 sm:p-8`):
  - Show `errorInfo.title` and `errorInfo.message`.
  - Show **Coba Lagi** button (when `errorInfo.canRetry !== false`), **Buka Panel Admin** (`Link href="/admin"`) when `errorInfo.isSessionExpired`, and **Kembali ke Detail Film** (`Link href={`/film/${params.slug}`}`).

- [ ] **Step 2: Update `frontend/app/series/[slug]/page.js`**

- Import `{ formatPlaybackError }` from `@/lib/playbackErrors` (and `Key`, `WarningCircle` from `@phosphor-icons/react` if not already imported).
- Change `playerError` state from `''` to `null` (object `{ title, message, isSessionExpired, canRetry } | null`).
- In `handlePlayEpisode`:
  - `setPlayerError(null);`
  - On empty stream URL: `setPlayerError({ title: 'Episode Belum Tersedia', message: 'Stream URL untuk episode ini belum tersedia.', isSessionExpired: false, canRetry: true });`
  - In `catch (err)`: `setPlayerError(formatPlaybackError(err, 'series'));`
- In the Error Overlay inside the video viewport:
  - Display `playerError.title` + `playerError.message` cleanly centered in a MARU surface card (`bg-[#14181c]/95 border border-white/[0.08] rounded-lg p-6 max-w-md text-center`).
  - Pass `{ name: activeEpisode.name, still_path: activeEpisode.stillPath }` into `handlePlayEpisode` on the **Coba Muat Ulang** button so the episode title is preserved on retry.
  - Render **Buka Panel Admin** (`Link href="/admin"`) next to **Coba Muat Ulang** when `playerError.isSessionExpired` is true.

- [ ] **Step 3: Verify lint and tests**

Run: `cd frontend; npm test; npx next lint`
Expected: All tests PASS, 0 lint warnings/errors.

- [ ] **Step 4: Commit**

```powershell
git add frontend/app/watch/[slug]/page.js frontend/app/series/[slug]/page.js
git commit -m "feat(player): fail fast on expired IDLIX session with actionable error UI"
```

---

### Task 5: Admin Cookie Health Badge & "Uji Cookie" Action (`/admin`) + Final Verification

**Files:**
- Modify: `frontend/app/admin/page.js:180-260,370-430,600-670`

**Interfaces:**
- Consumes: `admin.getCookiesStatus(adminKey)` returning `{ configured, length, health_status, last_checked_at, last_error }` and `admin.testCookies(adminKey)` returning `{ ok, health_status, http_status, active_mirror, message, checked_at }`.

- [ ] **Step 1: Add cookie health state & `handleTestCookies` in `frontend/app/admin/page.js`**

- Add state:
  - `cookieHealthStatus` (`'unconfigured' | 'untested' | 'valid' | 'expired'`)
  - `cookieLastCheckedAt` (`string | null`)
  - `cookieLastError` (`string`)
  - `testingCookies` (`boolean`)
- Create helper `applyCookieStatus(cookieStatus)` used in both initial load and `handleAuthenticated` to sync `cookiesConfigured`, `cookiesLength`, `cookieHealthStatus`, `cookieLastCheckedAt`, and `cookieLastError`.
- Update `handleSaveCookies` and `handleClearCookies` to update `cookieHealthStatus` (`'untested'` / `'unconfigured'`), reset `cookieLastCheckedAt` & `cookieLastError`.
- Implement `handleTestCookies`:
  - Calls `admin.testCookies(adminKey)` with `setTestingCookies(true)`.
  - Syncs `cookieHealthStatus`, `cookieLastCheckedAt`, and `cookieLastError` from result (handling `401/403` admin key expiry via existing `handleAdminAuthError`).
  - Sets `feedback` banner (`type: 'success'` if `res.ok`, `type: 'error'` otherwise) with clear Indonesian text including HTTP status and active mirror.

- [ ] **Step 2: Render health badge, expiry notice, and "Uji Cookie" button in `/admin`**

- Replace the static 2-state cookie badge with a 4-state health badge using MARU palette:
  - `valid`: emerald — `Aktif & Valid (${cookiesLength} chars)`
  - `expired`: red/amber — `Kedaluwarsa · Perlu Diperbarui`
  - `untested` (when configured): amber — `Terkonfigurasi · Belum Diuji (${cookiesLength} chars)`
  - `unconfigured`: zinc — `Belum Diatur`
- When `cookieHealthStatus === 'expired'` (or `cookieLastError` is present), show a compact warning callout inside the cookie card displaying the last error summary and `last_checked_at` formatted in Indonesian locale (`id-ID`).
- Add **Uji Cookie** button (`type="button"`, `onClick={handleTestCookies}`, `disabled={testingCookies || savingCookies}`) next to **Simpan Cookie** & **Hapus Cookie** with `ArrowsClockwise` (spinning when testing).

- [ ] **Step 3: Full verification (Backend + Frontend + Production Build)**

Run:
```powershell
go test -race -count=1 ./...
go build -o api.exe ./cmd/api
cd frontend; npm test
cd frontend; npx next lint
cd frontend; npm run build
```
Expected:
- All Go test packages PASS with `-race`
- `api.exe` builds cleanly
- All Node unit tests PASS
- `next lint` 0 warnings/errors
- `next build` all routes compile green

- [ ] **Step 4: Commit**

```powershell
git add frontend/app/admin/page.js
git commit -m "feat(admin): add IDLIX cookie health badge and live Uji Cookie probe"
```
