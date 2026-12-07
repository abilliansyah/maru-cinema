# Design Doc: IDLIX Auto-Sync Catalog & On-Demand Search/Import in `/admin`

**Date**: 2026-12-07  
**Status**: Ready for User Approval  
**Project Size**: Focused Feature (Backend Syncer + Admin Endpoints + `/admin` UI Panels)

---

## 1. Intent & The Why

New movies and TV series are added to IDLIX daily, and some existing IDLIX titles are still missing from MARU's local MySQL database. Currently, ingestion only runs manually via CLI (`cmd/ingest`), which requires terminal access and does not let the admin search IDLIX for a specific missing title.

This feature keeps MARU's catalog automatically up-to-date in the background and gives `/admin` a 1-click UI to trigger syncs, backfill missed pages, and search + import any missing film or series directly from the active IDLIX mirror.

---

## 2. Goals, Non-Goals, and Anti-Goals

### Goals
1. **Automatic Periodic Incremental Sync**: Go backend periodically fetches the newest pages of movies (`/api/movies?page=N`) and series (`/api/series?page=N`) from the active `MirrorManager` mirror (default every **6 hours**, configurable via `SYNC_INTERVAL_HOURS`), stopping early once an entire page already exists in MySQL.
2. **Manual Sync & Page Backfill from `/admin`**: Admin can trigger an immediate incremental sync or a targeted page-range backfill (`movies` or `series`, `start_page`, `pages`) and see live progress & last-run summary.
3. **Search & 1-Click Import from IDLIX in `/admin`**: Admin can search IDLIX live via `{mirror}/api/search?q={query}` (or paste an IDLIX movie/series URL), see which results are already in MARU (`Sudah Ada`) vs missing, and click **"+ Impor ke MARU"** to fetch full metadata (and seasons/episodes for series) and upsert into MySQL immediately.

### Non-Goals
- Live IDLIX fallback inside public user `/search` (deferred — user selected Option 1 so public search remains 100% fast local MySQL).
- Full 1000-page scrape on startup (startup stays fast; first background incremental sync runs after a 2-minute delay).

### Anti-Goals
- Never run two sync jobs concurrently (in-memory mutex/atomic guard prevents duplicate overlapping syncs).
- Never hardcode a mirror domain inside the syncer — always read `MirrorManager.GetActiveMirror()`.
- Never bypass `X-Admin-Key` protection on any new `/admin/*` endpoint.

---

## 3. Approaches Considered

1. **Option 1 — Background Auto-Sync + `/admin` Sync & IDLIX Search/Import Panel (Selected)**: Uses live IDLIX JSON APIs (`/api/movies`, `/api/series`, `/api/search`) via `MirrorManager`, keeps public search instant on local MySQL, and gives full browser control in `/admin`.
2. **Option 2 — Option 1 + Live Public Search Fallback**: Adds latency (+0.5–1.5s) and mirror coupling to public user searches.
3. **Option 3 — CLI-Only `cmd/ingest` Enhancement**: Fast to build, but no web UI control or 1-click import from `/admin`.

**Decision**: User selected **Option 1**.

---

## 4. Technical Design

### 4.1 Live IDLIX JSON Endpoints Verified on Active Mirror (`https://z3.idlixku.com`)
All requests use `ingest.SetBrowserHeaders` + `Accept: application/json` + `Referer: {mirror}/`:
- **Movies list**: `GET {mirror}/api/movies?page={N}` → `{ data: [...], pagination: {...} }`
- **Series list**: `GET {mirror}/api/series?page={N}` → `{ data: [...], pagination: {...} }`
- **Search**: `GET {mirror}/api/search?q={query}` → `{ results: [{ id, contentType ("movie"|"tv_series"), title, slug, overview, posterPath, backdropPath, releaseDate, voteAverage }] }`
- **Movie detail**: `GET {mirror}/api/movies/{slug}` (reuses existing detail structure for runtime, genres, trailer, synopsis)
- **Series detail**: `GET {mirror}/api/series/{slug}` + seasons/episodes (reuses existing `idlix.SeriesFetcher`)

### 4.2 Backend Service (`internal/idlix/catalog_syncer.go`)
`CatalogSyncer` constructed with `(db *sql.DB, mirrors *idlix.MirrorManager, seriesFetcher *idlix.SeriesFetcher, interval time.Duration)`:
- **Lifecycle**: `Start(ctx)` launches a background goroutine (2-minute initial delay, then `time.Ticker` every `interval`, default 6h) that runs incremental sync (`maxPages = 5` for movies + `maxPages = 5` for series) and stops cleanly on `ctx.Done()`.
- **Concurrency & Status**: Protected by `sync.Mutex` so only 1 sync runs at a time (`ErrSyncAlreadyRunning` -> `409 Conflict`). Tracks `SyncStatus`:
  - `running` (bool), `mode`, `target`, `started_at`, `finished_at`, `next_auto_sync_at`
  - `last_result`: `{ movies_added, movies_updated, series_added, series_updated, pages_scanned, error }`
  - `catalog_counts`: `{ films, series }` (live `SELECT COUNT(*)` from MySQL)
- **Incremental Stop Rule**: On incremental mode, after scanning a page where **0 new slugs** were found (all slugs already exist in `films` or `series`), stop advancing to further pages.
- **On-Demand Search**: `SearchIDLIX(ctx, query)` queries `{mirror}/api/search?q=...`, checks existing slugs in `films` & `series` in one batched `IN (...)` query, and returns normalized items with `media_type` (`"film"` | `"series"`), `slug`, `title`, `release_year`, `poster_url`, `rating`, `already_in_db`.
- **On-Demand Import**: `ImportItem(ctx, mediaType, slugOrURL)`:
  - Parses direct IDLIX URLs (`.../movie/{slug}` or `.../series/{slug}`) or explicit `(mediaType, slug)`.
  - Fetches full movie/series details from active mirror and upserts into `films` (+ `film_genres`) or `series` (+ `series_genres`, `seasons`, `episodes`).

### 4.3 Admin HTTP Endpoints (`internal/handler/admin.go`)
All mounted under existing `/admin` (`RequireAdminKey`):
- `GET /admin/sync/status` → `200` `SyncStatus`
- `POST /admin/sync/run` → body `{ target: "all"|"movies"|"series", mode: "incremental"|"backfill", start_page: 1, pages: 5 }` → `202 Accepted` (starts async job, or `409` if already running)
- `GET /admin/idlix/search?q=...` → `200` array of `IDLIXSearchResult` (`400` if `q` empty)
- `POST /admin/idlix/import` → body `{ media_type: "film"|"series", slug: "..." }` or `{ url: "https://..." }` → `200` `{ success: true, media_type, slug, title }`

### 4.4 Admin UI (`frontend/app/admin/page.js`)
Add two Indonesian panels matching MARU's dark `/admin` UI:
1. **Sinkronisasi Katalog Otomatis**:
   - Shows total Film & Serial TV di DB, status sync (`Idle` / `Sedang Berjalan...` with auto-polling every 3s while running), hasil sync terakhir, dan jadwal auto-sync berikutnya.
   - Quick button **"Sync Terbaru Sekarang"** (incremental films + series).
   - Collapsible/inline **"Backfill Halaman"** form (`Film` / `Serial TV`, `Mulai Halaman`, `Jumlah Halaman`) for sweeping older missed pages.
2. **Cari & Impor dari IDLIX**:
   - Search bar (ketik judul film/serial atau tempel URL IDLIX) + tombol **"Cari di IDLIX"** / **"Impor URL"**.
   - Result cards showing poster, title, year, `FILM` / `SERIAL TV` badge, and either green badge **"Sudah Ada di MARU"** (with link to open it) or crimson button **"+ Impor ke MARU"** (switches to `"✓ Berhasil Diimpor"` after import).

---

## 5. What Is Left to the Builder
- Exact SQL upsert helper reuse/extraction between `internal/idlix/catalog_syncer.go` and `internal/repository` (`SeriesStore` / `FilmStore`).
- Exact `SYNC_INTERVAL_HOURS` env parsing in `internal/config/config.go` (default `6`, `0` disables auto-sync ticker for tests).
- Unit tests for incremental stop logic, concurrency guard (`409`), URL/slug parsing, and mocked IDLIX search/import HTTP responses.
