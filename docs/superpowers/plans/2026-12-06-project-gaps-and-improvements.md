# Project Gaps, Bug Fixes & Feature Improvements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Resolve all 4 technical/functional bugs (Next.js build blocker, 401 expired-token handling, `FilmCard` series routing, series playback auth guard) and implement the missing platform features (Series search, persistent IDLIX cookies in MySQL, custom 404 page, Series watchlist support, and Continue Watching history).

**Architecture:** Frontend fixes target Next.js App Router pages, hooks (`useAuth`), and `lib/api.js` without breaking existing API contracts. Backend additions extend MySQL via idempotent migrations (`0009`, `0010`), Clean Architecture ports in `internal/service/ports.go`, repository adapters, and Chi handlers while keeping `go test -race ./...` and `npm run build` green at every step.

**Tech Stack:** Go 1.22+ (Chi, `database/sql`, `sqlmock`), MySQL 8.0, Next.js 14 (App Router, Tailwind CSS, `node --test`).

**Spec:** `docs/superpowers/specs/2026-12-06-project-gaps-and-improvements.md`

---

## Global Constraints

- Preserve Clean Architecture boundaries in Go (`domain` has no external imports; `service` uses ports).
- Keep all MySQL migrations compatible with `cmd/migrate/main.go` (`multiStatements=true`, idempotent where altering existing tables).
- Do not add `TMDB_API_KEYS` secrets to git (`F5` in spec is manual `.env.local` configuration by the user).
- Verify `go test -race -count=1 ./...`, `cd frontend && npm test`, and `cd frontend && npm run build` pass after the final task.

## Review Focus

- **401 on `/auth/login` or `/auth/register`:** Invalid credentials must NOT trigger the global `auth:unauthorized` redirect loop—only non-`/auth/` endpoints returning `401` should clear `localStorage.auth_token` and dispatch `auth:unauthorized`.
- **Series vs Film slug collisions in Search & Watchlist:** Merging films and series in search results must preserve `type: 'film' | 'series'` so `FilmCard` routes to the right detail page.
- **Database restart with saved IDLIX cookies:** `Resolver` must load persisted cookies from MySQL on startup without exposing raw cookie values on `GET /admin/idlix-cookies`.
- **Unauthenticated episode click on `/series/[slug]`:** Must redirect to `/login?redirect=/series/<slug>` instead of firing an unauthenticated `401` request.
- **Anonymous user visiting `/` or `/film/[slug]`:** `useWatchlist` must not call `GET /watchlist` when `isAuthenticated` is false.

---

### Task 1: Fix Next.js Production Build (`B1`)

**Files:**
- Delete: `frontend/app/api/watch/session/media/route.js`

- [ ] **Step 1: Verify current build failure**

Run: `cd frontend; npm run build`
Expected: FAIL with `Module not found: Can't resolve '@/app/api/proxy/media/route'`.

- [ ] **Step 2: Remove orphaned route file**

Delete `frontend/app/api/watch/session/media/route.js` (and empty parent dirs `frontend/app/api/watch/...` if unused), since playback is served directly by the Go backend (`/films/{slug}/playback`).

- [ ] **Step 3: Verify `npm run build` succeeds**

Run: `cd frontend; npm run build`
Expected: Exit code `0` with all routes compiled cleanly.

- [ ] **Step 4: Commit**

```bash
git rm frontend/app/api/watch/session/media/route.js
git commit -m "fix(frontend): remove orphaned watch session route blocking next build"
```

---

### Task 2: Auto-Logout & Token Expiry Handling on `401` (`B2`)

**Files:**
- Modify: `frontend/lib/api.js`
- Modify: `frontend/hooks/useAuth.js`
- Modify: `frontend/lib/__tests__/api.test.mjs`

**Interfaces:**
- Produces: `auth.isAuthenticated()` checks JWT `exp` claim (if present and parseable in browser `atob`) and clears expired tokens; `fetchAPI` dispatches `window.dispatchEvent(new Event('auth:unauthorized'))` on `401` for non-`/auth/` endpoints.

- [ ] **Step 1: Write failing unit tests in `frontend/lib/__tests__/api.test.mjs`**

Test that:
1. `auth.isAuthenticated()` returns `false` and clears `auth_token` when a JWT's `exp` is in the past.
2. `fetchAPI` clears `auth_token` and dispatches `auth:unauthorized` on `401` for `/watchlist`, but does NOT clear/dispatch on `401` from `/auth/login`.

- [ ] **Step 2: Run test to verify failure**

Run: `cd frontend; npm test`
Expected: FAIL.

- [ ] **Step 3: Implement token expiry check & `auth:unauthorized` listener**

- In `frontend/lib/api.js`: add `isTokenExpired(token)` (decodes JWT payload safely) used by `auth.isAuthenticated()`, and in `fetchAPI` when `response.status === 401 && !endpoint.startsWith('/auth/')`, remove `auth_token` from `localStorage` and dispatch `auth:unauthorized` on `window`.
- In `frontend/hooks/useAuth.js`: subscribe to `window.addEventListener('auth:unauthorized', ...)` to set `user` to `null`.

- [ ] **Step 4: Run tests and lint**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint --file lib/api.js --file hooks/useAuth.js }`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/lib/api.js frontend/hooks/useAuth.js frontend/lib/__tests__/api.test.mjs
git commit -m "fix(auth): auto-clear expired JWT and sync logout on 401 responses"
```

---

### Task 3: Fix `FilmCard` Series Routing & Series Episode Auth Guard (`B3`, `B4`)

**Files:**
- Modify: `frontend/components/FilmCard.jsx:17-35`
- Modify: `frontend/app/series/[slug]/page.js:1-35,173-215`

- [ ] **Step 1: Update `frontend/components/FilmCard.jsx`**

- Destructure `type` from `film`.
- Compute `const detailHref = type === 'series' ? \`/series/${slug}\` : \`/film/${slug}\`;` and pass `href={detailHref}` to `<Link>`.
- Optionally render a small `SERIAL TV` badge when `type === 'series'`.

- [ ] **Step 2: Update `frontend/app/series/[slug]/page.js`**

- Import `{ useAuth } from '@/hooks/useAuth'`.
- In `handlePlayEpisode`, check `if (!isAuthenticated)`: redirect via `router.push(\`/login?redirect=/series/${slug}\`)` and return before calling `series.getEpisodeStream`.

- [ ] **Step 3: Verify lint & build**

Run: `cd frontend; npx next lint --file components/FilmCard.jsx --file "app/series/[slug]/page.js"; if ($LASTEXITCODE -eq 0) { npm run build }`
Expected: PASS with exit code `0`.

- [ ] **Step 4: Commit**

```bash
git add frontend/components/FilmCard.jsx "frontend/app/series/[slug]/page.js"
git commit -m "fix(frontend): route series cards to /series and require login before episode playback"
```

---

### Task 4: Include TV Series in Search Page & Navbar Autocomplete (`F1`)

**Files:**
- Modify: `frontend/app/search/page.js`
- Modify: `frontend/components/Navbar.jsx`

- [ ] **Step 1: Update `frontend/app/search/page.js`**

- Import `series as seriesApi` from `@/lib/api`.
- Fetch `Promise.all([catalog.search(query), seriesApi.list({ q: query, limit: 20 }).catch(() => [])])`.
- Tag series items with `type: 'series'` and merge into the displayed grid (`FilmCard` already handles `type === 'series'` from Task 3!).

- [ ] **Step 2: Update `frontend/components/Navbar.jsx`**

- In the autocomplete effect, fetch `catalog.search(q)` and `seriesApi.list({ q, limit: 5 }).catch(() => [])`, tag series results with `type: 'series'`, and route autocomplete `<Link>` items to `/series/${f.slug}` when `f.type === 'series'` (otherwise `/film/${f.slug}`).

- [ ] **Step 3: Verify lint & tests**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint --file app/search/page.js --file components/Navbar.jsx }`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add frontend/app/search/page.js frontend/components/Navbar.jsx
git commit -m "feat(search): include TV series in /search results and navbar autocomplete"
```

---

### Task 5: Persist IDLIX Session Cookies in MySQL (`F2`)

**Files:**
- Create: `migrations/0009_app_settings.up.sql`
- Create: `migrations/0009_app_settings.down.sql`
- Create: `internal/repository/settings.go`
- Create: `internal/repository/settings_test.go`
- Modify: `internal/idlix/resolver.go`
- Modify: `cmd/api/main.go`

**Interfaces:**
- Produces in `internal/idlix/resolver.go`:
  - `type CookiePersistence interface { GetSetting(ctx context.Context, key string) (string, error); SetSetting(ctx context.Context, key, val string) error; DeleteSetting(ctx context.Context, key string) error }`
  - `NewResolverWithStore(mirrors *MirrorManager, store CookiePersistence) *Resolver` (keep `NewResolver(mirrors)` delegating with `nil`).

- [ ] **Step 1: Create `0009_app_settings.up.sql` & `.down.sql` and run `go run ./cmd/migrate`**

Table `app_settings (setting_key VARCHAR(100) PRIMARY KEY, setting_value TEXT NOT NULL, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP)`.

- [ ] **Step 2: Write TDD tests in `internal/repository/settings_test.go` & implement `internal/repository/settings.go`**

Test `GetSetting`, `SetSetting` (`ON DUPLICATE KEY UPDATE`), and `DeleteSetting` with `sqlmock`.

- [ ] **Step 3: Wire `CookiePersistence` into `idlix.Resolver` & `cmd/api/main.go`**

- On `NewResolverWithStore`, load `idlix_cookies` from `store` (if present).
- In `SetPremiumCookies` and `ClearPremiumCookies`, persist/delete via `store` if non-nil.
- Wire `repository.NewSettingsStore(db)` in `cmd/api/main.go`.

- [ ] **Step 4: Run Go tests**

Run: `go test -race -count=1 ./...`
Expected: PASS across all packages.

- [ ] **Step 5: Commit**

```bash
git add migrations/0009_app_settings.up.sql migrations/0009_app_settings.down.sql internal/repository/settings.go internal/repository/settings_test.go internal/idlix/resolver.go cmd/api/main.go
git commit -m "feat(idlix): persist session cookies in MySQL app_settings across restarts"
```

---

### Task 6: Custom 404 Page (`F4`)

**Files:**
- Create: `frontend/app/not-found.js`

- [ ] **Step 1: Create `frontend/app/not-found.js`**

Render a dark-themed 404 page matching MARU UI with a link back to `/` and `/films`.

- [ ] **Step 2: Run lint & production build**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint --file app/not-found.js }; if ($LASTEXITCODE -eq 0) { npm run build }`
Expected: PASS with exit code `0`.

- [ ] **Step 3: Commit**

```bash
git add frontend/app/not-found.js
git commit -m "feat(frontend): add custom dark-themed 404 not-found page"
```

---

### Task 7 (Phase 2): Continue Watching / Watch History (`F4`)

**Files:**
- Create: `migrations/0010_watch_history.up.sql` & `.down.sql`
- Modify: `internal/domain/`, `internal/service/ports.go`, `internal/repository/`, `internal/handler/`, `internal/router/router.go`, `cmd/api/main.go`
- Modify: `frontend/lib/api.js`, `frontend/app/watch/[slug]/page.js`, `frontend/app/page.js`

- [ ] **Step 1:** Add `watch_history (user_id, media_type, media_slug, progress_seconds, duration_seconds, updated_at)` migration + repository + `GET /history` & `POST /history` authenticated endpoints with unit tests.
- [ ] **Step 2:** Report playback progress every 15s from `watch/[slug]/page.js` and resume from saved `progress_seconds`; display a "Lanjutkan Menonton" row on `frontend/app/page.js` when authenticated.
- [ ] **Step 3:** Run `go test -race -count=1 ./...` and `cd frontend && npm test && npm run build`.
- [ ] **Step 4:** Commit `feat(history): add Continue Watching progress tracking and homepage row`.

---

### Task 8 (Phase 2): Series Support in Watchlist (`F3`)

**Files:**
- Create: `migrations/0011_series_watchlist.up.sql` & `.down.sql`
- Modify: `internal/repository/watchlist.go`, `internal/service/watchlist.go`, `internal/handler/watchlist.go`
- Modify: `frontend/app/series/[slug]/page.js`, `frontend/app/watchlist/page.js`

- [ ] **Step 1:** Add `series_watchlist_items (user_id, series_id, added_at)` (or polymorphic extension) migration, repository methods, and `/watchlist/series/{slug}` endpoints with `sqlmock` + handler tests.
- [ ] **Step 2:** Add "Tambah ke Watchlist" button on `frontend/app/series/[slug]/page.js` and render saved series alongside films on `frontend/app/watchlist/page.js`.
- [ ] **Step 3:** Run `go test -race -count=1 ./...` and `cd frontend && npm test && npm run build`.
- [ ] **Step 4:** Commit `feat(watchlist): support saving TV series in user watchlist`.
