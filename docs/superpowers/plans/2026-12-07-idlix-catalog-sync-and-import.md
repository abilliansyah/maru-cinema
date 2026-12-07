# IDLIX Catalog Auto-Sync & Admin Search/Import Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add automatic periodic incremental catalog syncing from the active IDLIX mirror, plus `/admin` controls for manual sync, page backfill, and live IDLIX search & 1-click import into MARU's MySQL database.

**Architecture:** `internal/idlix/catalog_syncer.go` encapsulates periodic background syncing, manual/backfill job execution with concurrency protection, live IDLIX JSON search (`/api/search?q=...`), and single-item import (`/api/movies/{slug}` & `/api/series/{slug}` + seasons/episodes) using `MirrorManager.GetActiveMirror()`. Four `X-Admin-Key`-protected routes in `AdminHandler` expose status, trigger, search, and import to two new Indonesian UI panels (`CatalogSyncPanel` and `IDLIXImportPanel`) in `frontend/app/admin/page.js`.

**Tech Stack:** Go (`chi/v5`, `database/sql`, MySQL 8, `slog`), Next.js App Router (`frontend/`), Tailwind CSS, `@phosphor-icons/react`.

**Spec:** `docs/superpowers/specs/2026-12-07-idlix-catalog-sync-and-import-design.md`

## Global Constraints

- Never hardcode a mirror domain in `CatalogSyncer` — always read `MirrorManager.GetActiveMirror()`.
- Never run two sync jobs concurrently (`ErrSyncAlreadyRunning` → HTTP `409 Conflict`).
- Every new `/admin/*` endpoint MUST remain behind existing `middleware.RequireAdminKey`.
- Do not modify public `/search` or slow down server startup (first auto-sync runs 2 minutes after startup; `SYNC_INTERVAL_HOURS=0` disables ticker).
- All UI copy in `/admin` panels must be in **Indonesian** and match MARU's dark `#0a0a0c` / `#14181c` + crimson `#e11d48` aesthetic.
- Shell on this machine is Windows PowerShell 5.1 (use `;` instead of `&&`).

## Review Focus

- **Concurrent sync race**: Calling `POST /admin/sync/run` twice rapidly must run only 1 job and return `409` to the second caller without data races (`go test -race`). *(Pinned in Task 1 & Task 3)*
- **Incremental stop boundary**: When page 1 contains all already-existing slugs, incremental sync must stop after page 1 and NOT crawl pages 2..5. *(Pinned in Task 1)*
- **Malformed URL / missing slug on import**: `POST /admin/idlix/import` with invalid URL, unsupported host/path, or empty slug must return `400` without panicking or making outbound calls. *(Pinned in Task 2 & Task 3)*
- **Empty search results / null JSON**: `GET /admin/idlix/search?q=xyznotfound` must return `[]` (never `null`) and not fail SQL `IN ()` when checking `already_in_db`. *(Pinned in Task 2)*
- **Graceful shutdown**: Canceling the server context during a sync or while the ticker is idle must stop `CatalogSyncer` cleanly without goroutine leaks. *(Pinned in Task 1 & Task 3)*

---

## File Map

| Area | Files | Responsibility |
|---|---|---|
| Config | `internal/config/config.go` | Parse `SYNC_INTERVAL_HOURS` (default `6`, `0` = disabled) |
| Syncer Core & Import | `internal/idlix/catalog_syncer.go`, `internal/idlix/catalog_syncer_test.go` | Background auto-sync, incremental/backfill movie & series upsert, `SearchIDLIX`, `ImportItem`, `ParseIDLIXURL` |
| Admin Handler & Wiring | `internal/handler/admin.go`, `internal/handler/admin_test.go`, `cmd/api/main.go` | 4 admin routes (`/admin/sync/status`, `/admin/sync/run`, `/admin/idlix/search`, `/admin/idlix/import`) + DI & graceful shutdown |
| Frontend Admin UI | `frontend/lib/api.js`, `frontend/components/admin/CatalogSyncPanel.jsx`, `frontend/components/admin/IDLIXImportPanel.jsx`, `frontend/app/admin/page.js` | Admin API methods + two Indonesian panels in `/admin` |

---

### Task 1: Config `SYNC_INTERVAL_HOURS` & `CatalogSyncer` Core (Auto-Sync + Incremental/Backfill)

**Files:**
- Modify: `internal/config/config.go`
- Create: `internal/idlix/catalog_syncer.go`
- Create: `internal/idlix/catalog_syncer_test.go`

**Interfaces:**
- Consumes: `internal/idlix/mirror.go` (`MirrorManager.GetActiveMirror()`), `internal/idlix/series_fetcher.go` (`SeriesFetcher`), `internal/ingest/util.go` (`SetBrowserHeaders`, `NewBrowserClient`, `FormatImagePath`, `ParseYear`, `Slugify`).
- Produces (`internal/config`): `Config.SyncIntervalHours int` (default `6`).
- Produces (`internal/idlix`):
  - `ErrSyncAlreadyRunning`
  - `SyncOptions{ Target string ("all"|"movies"|"series"), Mode string ("incremental"|"backfill"), StartPage int, Pages int }`
  - `SyncResult{ MoviesAdded int, MoviesUpdated int, SeriesAdded int, SeriesUpdated int, PagesScanned int, Error string }`
  - `CatalogCounts{ Films int, Series int }`
  - `SyncStatus{ Running bool, Mode string, Target string, StartedAt *time.Time, FinishedAt *time.Time, NextAutoSyncAt *time.Time, LastResult *SyncResult, CatalogCounts CatalogCounts }`
  - `NewCatalogSyncer(db *sql.DB, mirrors *MirrorManager, interval time.Duration) *CatalogSyncer`
  - `Start(ctx context.Context)`, `TriggerSync(ctx context.Context, opts SyncOptions) error`, `RunSync(ctx context.Context, opts SyncOptions) SyncResult`, `GetStatus(ctx context.Context) SyncStatus`

- [ ] **Step 1: Write failing tests in `internal/idlix/catalog_syncer_test.go`**

Test cases:
- `TestCatalogSyncer_IncrementalStopsWhenPageAllKnown`: mock HTTP server serves page 1 (2 slugs already in DB) and page 2; verify `PagesScanned == 1` and page 2 is never requested.
- `TestCatalogSyncer_IncrementalUpsertsNewMoviesAndContinues`: mock HTTP server serves page 1 (1 new slug + 1 existing) and page 2 (all existing); verify new movie is upserted (`MoviesAdded == 1`) and stops after page 2.
- `TestCatalogSyncer_ConcurrencyGuardReturnsErrSyncAlreadyRunning`: while one sync blocks on a channel, a second `TriggerSync` returns `ErrSyncAlreadyRunning`.
- `TestCatalogSyncer_StartStopsCleanlyOnContextCancel`: `Start(ctx)` exits cleanly when `ctx` is canceled.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/idlix/...`
Expected: FAIL (undefined `CatalogSyncer`).

- [ ] **Step 3: Implement `Config.SyncIntervalHours` and `CatalogSyncer` core**

- In `internal/config/config.go`: parse `SYNC_INTERVAL_HOURS` (default `6`; if `"0"` -> `0`).
- In `internal/idlix/catalog_syncer.go`:
  - Support injectable `*http.Client` and base mirror override (via `MirrorManager`) for clean unit testing.
  - Fetch `{mirror}/api/movies?page={N}` and `{mirror}/api/series?page={N}` with `ingest.SetBrowserHeaders` + `Accept: application/json` + `Referer: {mirror}/`.
  - Check existing slugs per page in one batched `SELECT slug FROM films/series WHERE slug IN (...)` query.
  - Upsert new/updated movies into `films` (`licensed = 1`, `stream_url = {mirror}/movie/{slug}`) + `genres`/`film_genres`, and series into `series` (`stream_url = {mirror}/series/{slug}`) + `genres`/`series_genres` (+ fetch detail for synopsis/runtime/seasons/episodes when missing or new).
  - `Start(ctx)` waits 2 minutes (or exits early on `ctx.Done()`), runs incremental sync (`target: "all", mode: "incremental", pages: 5`), then ticks every `interval`.

- [ ] **Step 4: Run tests with `-race`**

Run: `go test -race -v ./internal/config/... ./internal/idlix/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/config/config.go internal/idlix/catalog_syncer.go internal/idlix/catalog_syncer_test.go
git commit -m "feat(sync): add CatalogSyncer background incremental/backfill engine"
```

---

### Task 2: On-Demand IDLIX Search (`SearchIDLIX`) & 1-Click Import (`ImportItem`)

**Files:**
- Modify: `internal/idlix/catalog_syncer.go`
- Modify: `internal/idlix/catalog_syncer_test.go`

**Interfaces:**
- Consumes: Task 1 (`CatalogSyncer`, movie/series upsert helpers, `MirrorManager`).
- Produces (`internal/idlix`):
  - `IDLIXSearchResult{ MediaType string ("film"|"series"), Slug string, Title string, ReleaseYear int, PosterURL string, Rating float64, Overview string, AlreadyInDB bool }`
  - `ImportResult{ MediaType string, Slug string, Title string, PosterURL string }`
  - `ParseIDLIXURL(raw string) (mediaType, slug string, ok bool)`
  - `(s *CatalogSyncer) SearchIDLIX(ctx context.Context, query string) ([]IDLIXSearchResult, error)`
  - `(s *CatalogSyncer) ImportItem(ctx context.Context, mediaType, slugOrURL string) (ImportResult, error)`

- [ ] **Step 1: Write failing tests in `internal/idlix/catalog_syncer_test.go`**

Test cases:
- `TestParseIDLIXURL`: parses `https://z3.idlixku.com/movie/inception-2010` -> `("film", "inception-2010", true)`; `https://z3.idlixku.com/series/dark-2017/` -> `("series", "dark-2017", true)`; rejects `""`, `"https://example.com/about"`, `"not-a-url"`.
- `TestCatalogSyncer_SearchIDLIX_MarksAlreadyInDBAndHandlesEmpty`:
  - Mock `{mirror}/api/search?q=inception` returning 1 movie (present in DB) + 1 `tv_series` (not in DB); verifies `AlreadyInDB` flags and normalized `MediaType` (`"film"`, `"series"`).
  - Empty results returns non-nil `[]IDLIXSearchResult{}` without running empty `IN ()` SQL.
- `TestCatalogSyncer_ImportItem_MovieAndInvalidInput`:
  - Mock `{mirror}/api/movies/inception-2010` imports movie into DB and returns `ImportResult{MediaType: "film", Slug: "inception-2010", Title: "Inception"}`.
  - Invalid slug/URL returns validation error without making outbound HTTP calls.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/idlix/...`
Expected: FAIL.

- [ ] **Step 3: Implement `ParseIDLIXURL`, `SearchIDLIX`, and `ImportItem`**

- `SearchIDLIX`: calls `{mirror}/api/search?q={url.QueryEscape(query)}`, maps `contentType == "tv_series"` (or `"series"`) -> `"series"`, `"movie"` -> `"film"`, batch-checks `films` and `series` tables only for non-empty slug slices, returns `[]IDLIXSearchResult` (always non-nil).
- `ImportItem`: if `slugOrURL` starts with `http://` or `https://`, extracts `(mediaType, slug)` via `ParseIDLIXURL`; otherwise validates `mediaType` (`"film"` or `"series"`) and clean slug regex `^[a-zA-Z0-9-]+$`. Fetches `{mirror}/api/movies/{slug}` or `{mirror}/api/series/{slug}` (+ seasons/episodes for series) and upserts into MySQL.

- [ ] **Step 4: Run tests with `-race`**

Run: `go test -race -v ./internal/idlix/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/idlix/catalog_syncer.go internal/idlix/catalog_syncer_test.go
git commit -m "feat(sync): add live IDLIX search and on-demand single-item import"
```

---

### Task 3: Admin HTTP Endpoints & `cmd/api/main.go` Wiring

**Files:**
- Modify: `internal/handler/admin.go`
- Modify: `internal/handler/admin_test.go`
- Modify: `cmd/api/main.go`

**Interfaces:**
- Consumes: Tasks 1–2 (`idlix.CatalogSyncer`, `config.Config.SyncIntervalHours`).
- Produces (`internal/handler/admin.go`):
  - `AdminHandler` accepts optional `syncer *idlix.CatalogSyncer` (via `SetSyncer(s *idlix.CatalogSyncer)` or `NewAdminHandlerWithSyncer` so existing `NewAdminHandler(resolver, mirrors)` callers/tests never break!).
  - Routes (under existing `/admin` with `RequireAdminKey`):
    - `GET /admin/sync/status` -> `200` `SyncStatus`
    - `POST /admin/sync/run` -> `202` `{ success: true, message: "Sync dimulai", status: ... }`, `400` on invalid target/mode/pages, `409` on `ErrSyncAlreadyRunning`
    - `GET /admin/idlix/search?q=...` -> `200` `[]IDLIXSearchResult`, `400` if `q` empty
    - `POST /admin/idlix/import` -> `200` `{ success: true, item: ImportResult }`, `400` on invalid input, `502` on upstream fetch error

- [ ] **Step 1: Write failing tests in `internal/handler/admin_test.go`**

Test cases:
- `TestAdminHandler_SyncEndpoints`: `GET /admin/sync/status` returns `200`; `POST /admin/sync/run` returns `202` and concurrent call returns `409`; invalid `mode` returns `400`.
- `TestAdminHandler_IDLIXSearchAndImport`: `GET /admin/idlix/search` without `q` returns `400`; `POST /admin/idlix/import` with empty body returns `400`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/handler/...`
Expected: FAIL.

- [ ] **Step 3: Implement endpoints in `internal/handler/admin.go` and wire `CatalogSyncer` in `cmd/api/main.go`**

- In `cmd/api/main.go`:
  - Create `syncCtx, syncCancel := context.WithCancel(context.Background())` + `defer syncCancel()` (canceled on SIGINT/SIGTERM graceful shutdown).
  - Construct `catalogSyncer := idlix.NewCatalogSyncer(db, mirrorMgr, time.Duration(cfg.SyncIntervalHours)*time.Hour)`.
  - If `cfg.SyncIntervalHours > 0`, call `catalogSyncer.Start(syncCtx)`.
  - Attach to `adminHandler.SetSyncer(catalogSyncer)`.

- [ ] **Step 4: Run full Go test suite & rebuild `api.exe`**

Run:
```powershell
go test -race -count=1 ./...
go build -o api_check.exe ./cmd/api; Remove-Item api_check.exe -Force
```
Expected: All Go packages PASS with `-race`; binary builds cleanly.

- [ ] **Step 5: Commit**

```powershell
git add internal/handler/admin.go internal/handler/admin_test.go cmd/api/main.go
git commit -m "feat(admin): expose catalog sync and IDLIX search/import endpoints"
```

---

### Task 4: Frontend Admin API & `/admin` UI Panels + Live Verification

**Files:**
- Modify: `frontend/lib/api.js`
- Create: `frontend/components/admin/CatalogSyncPanel.jsx`
- Create: `frontend/components/admin/IDLIXImportPanel.jsx`
- Modify: `frontend/app/admin/page.js`

**Interfaces:**
- Consumes: Task 3 (`/admin/sync/status`, `/admin/sync/run`, `/admin/idlix/search`, `/admin/idlix/import`).
- Produces:
  - `admin` namespace in `frontend/lib/api.js` gains:
    - `getSyncStatus(adminKey)`
    - `runSync(adminKey, payload)`
    - `searchIDLIX(adminKey, query)`
    - `importIDLIX(adminKey, payload)`
  - `CatalogSyncPanel({ adminKey })` & `IDLIXImportPanel({ adminKey, onImported })` rendered inside `frontend/app/admin/page.js`.

- [ ] **Step 1: Add the 4 `admin` methods in `frontend/lib/api.js`**

Follow existing `admin.getMirrors(adminKey)` header pattern (`X-Admin-Key`).

- [ ] **Step 2: Create `CatalogSyncPanel.jsx` and `IDLIXImportPanel.jsx`, and mount in `frontend/app/admin/page.js`**

- `CatalogSyncPanel.jsx`:
  - Fetches `admin.getSyncStatus(adminKey)` on mount; polls every 3s automatically while `status.running === true`.
  - Displays live total Film & Serial TV count, status badge (`Idle` / `Sedang Sync...`), last run result (`+N film baru`, `+N serial baru`, halaman dipindai, atau error), and next scheduled auto-sync timestamp.
  - Primary button **"Sync Terbaru Sekarang"** (`{ target: 'all', mode: 'incremental', pages: 5 }`).
  - Inline **"Backfill Halaman"** form (`target`: `movies` / `series`, `start_page`, `pages` max 50) + button **"Jalankan Backfill"**.
- `IDLIXImportPanel.jsx`:
  - Input accepting either a movie/series title OR a direct IDLIX URL (`https://.../movie/...` or `.../series/...`).
  - If input starts with `http`, shows button **"Impor URL Langsung"**; otherwise **"Cari di IDLIX"**.
  - Results list showing `2:3` poster, title, year, `FILM` / `SERIAL TV` badge, short overview, and either emerald pill **"Sudah Ada di MARU"** (linking to `/film/${slug}` or `/series/${slug}`) or crimson button **"+ Impor ke MARU"** (calls `admin.importIDLIX`, updates card state to `"✓ Berhasil Diimpor"` with link, and triggers `onImported()` so catalog counts refresh).
- Mount both panels cleanly inside `frontend/app/admin/page.js` alongside the existing Mirror & Cookie panels.

- [ ] **Step 3: Run frontend tests, lint, and production build**

Run:
```powershell
cd frontend; npm test; npx next lint; npm run build
```
Expected: All tests PASS, 0 lint errors, `npm run build` exits 0 cleanly.

- [ ] **Step 4: Commit**

```powershell
git add frontend/lib/api.js frontend/components/admin/CatalogSyncPanel.jsx frontend/components/admin/IDLIXImportPanel.jsx frontend/app/admin/page.js
git commit -m "feat(admin-ui): add catalog sync and IDLIX search/import panels"
```
