# MARU Performance Optimization (Paket A) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Eliminate the 3 measured performance bottlenecks in MARU (homepage blocking on `/api/featured`, Next.js CPU image re-encoding, and uncompressed/unindexed Go catalog queries) so the site loads 3–5× faster locally and is ready for public deployment.

**Architecture:** Add a composite MySQL index (`0013_perf_indexes`) for `sort=recent`, enable Gzip compression (`chimiddleware.Compress(5)`), public `Cache-Control` (strictly anonymous-only for viewer-aware endpoints), and `skip_total=1` on `GET /films` in the Go backend. On Next.js, serve TMDB CDN posters directly (`images.unoptimized: true`), deduplicate & SWR-cache `/api/featured`, and decouple `/api/featured` from the main Go API `Promise.all` in `frontend/app/page.js`.

**Tech Stack:** MySQL 8, Go (`chi/v5`), Next.js App Router (`frontend/`).

**Spec:** `docs/superpowers/specs/2026-12-08-performance-optimization-design.md`

## Global Constraints

- Never set `Cache-Control: public` on responses containing user-specific data (`liked_by_me`, `my_log`, private lists, or authenticated `/auth/me`, `/watchlist`, `/history`). Authenticated responses on optional-auth community routes MUST send `Cache-Control: private, no-store`.
- `catalog.listWithPagination` (used by `/films`) MUST still omit `skip_total` so `X-Total-Count` pagination continues working identically.
- Preserve `frontend/components/HeroSection.jsx` untouched.
- Shell on this machine is Windows PowerShell 5.1 (use `;` instead of `&&`).

## Review Focus

- **Personalized response cache leak**: Authenticated request to `GET /community/recent-reviews` or `GET /community/popular-lists` must receive `Cache-Control: private, no-store` (never `public`). *(Pinned in Task 1)*
- **Pagination regression**: `GET /films?limit=24&offset=0` (without `skip_total=1`) must still emit `X-Total-Count`; `GET /films?limit=24&skip_total=1` must skip `CountFilms`. *(Pinned in Task 1)*
- **Stale-while-revalidate stampede**: Two concurrent cold requests to `/api/featured` must share a single `inFlightPromise`, and a failed background refresh must clear `inFlightPromise` so subsequent requests can retry. *(Pinned in Task 2)*

---

### Task 1: MySQL Index `0013_perf_indexes` & Go Backend Compression, `Cache-Control`, and `skip_total=1`

**Files:**
- Create: `migrations/0013_perf_indexes.up.sql`
- Create: `migrations/0013_perf_indexes.down.sql`
- Modify: `internal/router/router.go`
- Modify: `internal/router/router_test.go`
- Modify: `internal/handler/catalog.go`
- Modify: `internal/handler/catalog_test.go`
- Modify: `internal/handler/log.go`
- Modify: `internal/handler/log_test.go`
- Modify: `internal/handler/list.go`
- Modify: `internal/handler/list_test.go`

- [ ] **Step 1: Write failing tests for Gzip, `skip_total=1`, and anonymous vs authenticated `Cache-Control`**
  - `internal/router/router_test.go`: `TestRouter_GzipCompression` sends `Accept-Encoding: gzip` to `/healthz` or `/films` and asserts `Content-Encoding == "gzip"`.
  - `internal/handler/catalog_test.go`: `TestCatalogHandler_ListFilms_SkipTotal` verifies `skip_total=1` skips `CountFilms` and omits `X-Total-Count`, while default still sets `X-Total-Count` and `Cache-Control: public, max-age=60, stale-while-revalidate=300`.
  - `internal/handler/log_test.go` & `internal/handler/list_test.go`: verify anonymous `GET /community/recent-reviews` and `GET /community/popular-lists` set `Cache-Control: public, max-age=60, stale-while-revalidate=300`, whereas authenticated requests (`viewerID > 0`) set `Cache-Control: private, no-store`.

- [ ] **Step 2: Create & apply `migrations/0013_perf_indexes.up.sql` and `.down.sql`**
  - `up.sql`: `CREATE INDEX idx_films_licensed_published ON films (licensed, published_at DESC, id DESC);`
  - `down.sql`: `DROP INDEX idx_films_licensed_published ON films;`
  - Apply to local MySQL and verify index exists via `SHOW INDEX FROM films WHERE Key_name = 'idx_films_licensed_published'`.

- [ ] **Step 3: Implement `chimiddleware.Compress(5)`, `skip_total=1`, and `Cache-Control` headers**
  - Add `r.Use(chimiddleware.Compress(5))` in `internal/router/router.go`.
  - In `internal/handler/catalog.go`: if `r.URL.Query().Get("skip_total") != "1"`, call `CountFilms` and set `X-Total-Count`; set `Cache-Control: public, max-age=60, stale-while-revalidate=300` on `list` and `get`.
  - In `internal/handler/log.go` (`mostLiked`, `recentReviews`) and `internal/handler/list.go` (`popularLists`): set `public, max-age=60, stale-while-revalidate=300` when `viewerID == 0` (and always on `mostLiked`), else `private, no-store`.

- [ ] **Step 4: Run `go test -race -count=1 ./...` and commit**
  - Commit message: `perf(backend): add composite index, gzip compression, cache-control, and skip_total`.

---

### Task 2: Next.js Direct CDN Posters (`unoptimized: true`) & `/api/featured` Dedupe + SWR

**Files:**
- Modify: `frontend/next.config.js`
- Modify: `frontend/app/api/featured/route.js`

- [ ] **Step 1: Set `unoptimized: true` in `frontend/next.config.js`**
  - Add `unoptimized: true` inside `images` config so all TMDB CDN posters load directly from TMDB's edge CDN without Node.js CPU re-encoding.

- [ ] **Step 2: Add in-flight deduplication, stale-while-revalidate, and `Cache-Control` to `frontend/app/api/featured/route.js`**
  - Extract the TMDB build logic into `refreshFeaturedCache()` guarded by module-level `let inFlightPromise = null` (always cleared in `finally`).
  - In `GET()`:
    - Fresh cache (`now - lastCacheTime < CACHE_DURATION`): return immediately with `Cache-Control: public, s-maxage=300, stale-while-revalidate=3600`.
    - Stale cache (`cachedFeatured` exists, expired): trigger `refreshFeaturedCache()` in background (ignoring errors) and return `cachedFeatured` immediately!
    - Cold cache (`!cachedFeatured`): `await refreshFeaturedCache()` (deduped across concurrent requests) and return with `Cache-Control`.

- [ ] **Step 3: Lint & commit**
  - Run `cd frontend; npx next lint --file app/api/featured/route.js`.
  - Commit message: `perf(frontend): serve TMDB posters directly and add SWR deduplication to /api/featured`.

---

### Task 3: Decoupled Progressive Homepage Loading & Before/After Live Verification

**Files:**
- Modify: `frontend/lib/api.js`
- Modify: `frontend/app/page.js`

- [ ] **Step 1: Pass `skip_total: 1` in `catalog.list` (`frontend/lib/api.js`)**
  - Update `catalog.list(params = {})` to include `skip_total: '1'` in query params (leaving `catalog.listWithPagination` untouched so `/films` pagination retains `X-Total-Count`).

- [ ] **Step 2: Decouple `fetch('/api/featured')` in `frontend/app/page.js`**
  - Move `fetch('/api/featured')` into its own independent `useEffect` (updating `heroSlides` & `popularThisYear` as soon as it resolves) so the primary `Promise.all` only waits on fast local Go API endpoints (`mostLiked`, `recentReviews`, `popularLists`, `series`, `recentFilms`), rendering all content rows in ~50–120 ms!

- [ ] **Step 3: Full verification, server restart & before/after benchmark**
  - Run `go test -race -count=1 ./...` and rebuild/restart `api.exe`.
  - Run `cd frontend; npm test; npx next lint; npm run build`, restart `next dev`.
  - Measure live:
    - `GET http://localhost:8080/films?limit=24&sort=recent&skip_total=1` (compare ms against previous 168 ms, verify `Content-Encoding: gzip` & `Cache-Control`).
    - `GET http://localhost:8080/community/most-liked?limit=16` (verify `Cache-Control` & ms).
    - `GET http://localhost:3000/api/featured` (warm cache ms & `Cache-Control`).
  - Commit message: `perf(home): decouple /api/featured and skip catalog count on homepage`.
