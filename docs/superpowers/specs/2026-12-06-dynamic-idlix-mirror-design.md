# Dynamic IDLIX Mirror Adaptation & Admin Page Design

**Date:** 2026-12-06  
**Status:** Draft — Awaiting Approval

## 1. Intent & Why

IDLIX periodically changes its active domain (e.g., `z2.idlixku.com` → `z3.idlixku.com`), and Indonesian ISPs block older mirrors. Previously, adapting required manually updating `.env`, code defaults, and running bulk SQL `UPDATE` queries across 28,952+ rows in `films`, `series`, and `series_episodes`.

The goal is for the platform to **automatically adapt** when IDLIX changes domains (without needing to update tens of thousands of catalog rows) and provide a **simple `/admin` web page** as a one-click fallback if IDLIX ever moves to an unpredictable domain.

## 2. Goals, Non-Goals & Anti-Goals

- **Goals:**
  - Decouple video playback and ingestion from hardcoded mirror domains stored in `stream_url`.
  - Automatically detect new IDLIX mirrors via HTTP redirect following (`301`/`302`) and pattern probing (`z3`..`z10`, `tv2`..`tv10`).
  - Persist candidate mirrors, health status, and the active mirror in MySQL (`idlix_mirrors` table) so changes survive server restarts.
  - Provide a simple `/admin` page in Next.js protected by `ADMIN_KEY` (`X-Admin-Key`) to view mirror health, trigger auto-discovery, add a new domain, or switch the active mirror.
- **Non-Goals:**
  - Full user RBAC/role-based admin accounts (reuses existing `ADMIN_KEY` middleware).
  - Scraping external Telegram channels or third-party aggregator websites.
- **Anti-Goals:**
  - Bulk-updating `films`/`series` rows whenever a mirror changes.
  - Requiring a backend restart or `.env` edit to add or switch an active mirror.

## 3. Approaches Considered

1. **Probing + Redirects Only (Config/Memory):** Auto-probes `z3`..`z10` and follows redirects, keeping mirrors in memory/`.env`. *Rejected* because manual additions are lost on restart and unpredictable domains still require `.env` edits.
2. **External Remote Config (GitHub Gist / Scraper):** Fetch mirror list from a remote JSON file. *Rejected* as primary mechanism because it adds external dependency and still requires manual Gist updates.
3. **Hybrid: Smart Probing + Persistent DB Mirrors + Simple `/admin` Page (Selected):** Combines automatic redirect/pattern discovery with MySQL persistence (`idlix_mirrors`) and a lightweight `/admin` UI. Gives zero-touch recovery for sequential domain shifts and 10-second manual recovery for completely new domains.

## 4. Architecture & Design

### 4.1 Database (`migrations/000002_idlix_mirrors.up.sql`)
Create table `idlix_mirrors`:
- `id` (BIGINT AUTO_INCREMENT PK)
- `url` (VARCHAR(255) UNIQUE NOT NULL)
- `is_active` (BOOLEAN NOT NULL DEFAULT FALSE)
- `status` (VARCHAR(32) NOT NULL DEFAULT 'untested') — `online`, `degraded`, `offline`, `untested`
- `latency_ms` (INT NOT NULL DEFAULT 0)
- `last_check` (DATETIME NULL)
- `last_error` (TEXT NULL)
- `created_at` (DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)

On startup, if `idlix_mirrors` is empty, seed it from `IDLIX_MIRRORS` env / `defaultIDLIXMirrors`.

### 4.2 Smart Mirror Discovery (`internal/idlix/mirror.go`)
- **DB-backed Store:** `MirrorManager` accepts an optional mirror store interface (`ListMirrors`, `SaveMirror`, `SetActiveMirror`) so discovered or admin-added mirrors persist in MySQL.
- **Redirect Following:** During `CheckMirror`, inspect `301`/`302` `Location` headers (using a non-redirecting check or inspecting `resp.Request.URL` after redirect) to capture new target domains automatically and register them as candidates.
- **Pattern Probing:** When all known mirrors are `offline` (either unreachable, `404`, or returning ISP block HTML `"Situs Diblokir"` / `"Internet Positif"`), `DiscoverActiveMirror` generates candidate variants around the last known patterns (`https://z{3..10}.idlixku.com`, `https://tv{2..10}.idlixku.com`, `https://z{1..5}.idlix.icu`) and tests them concurrently.
- **Validation:** A candidate is only marked `online` if `GET /api/movies/inception-2010` (or `/api/movies/guardians-of-the-galaxy-2014`) returns HTTP 200 with valid JSON (`"id"` present) and not an ISP block page.

### 4.3 Domain-Independent Playback & Ingestion
- `productionSigner` (`cmd/api/main.go`), `idlix.Resolver`, and `idlix.SeriesFetcher` already resolve streams using `MirrorManager.GetActiveMirror()` + `slug`.
- `cmd/ingest` will read the active mirror dynamically (or via `-mirror` / `IDLIX_MIRRORS` / `MirrorManager`) instead of hardcoding `z3.idlixku.com` everywhere.

### 4.4 Backend Admin Endpoints (`internal/handler/admin.go`)
Existing `/admin` routes (protected by `RequireAdminKey` via `X-Admin-Key`):
- `GET /admin/idlix-mirrors` — list all mirrors, health status, latency, and `active_mirror`
- `POST /admin/idlix-mirrors/discover` — trigger immediate smart discovery + probing
- `POST /admin/idlix-mirrors/set` — set `active_mirror` (persisted to DB)
- `POST /admin/idlix-mirrors/add` *(new)* — add a new mirror URL, validate it, optionally set it active, and persist to DB
- `DELETE /admin/idlix-mirrors` *(new)* — remove a dead/unwanted mirror from DB

CORS in `internal/router/router.go` will allow `X-Admin-Key` in `Access-Control-Allow-Headers` so the Next.js `/admin` page can call `/admin/*` directly.

### 4.5 Frontend `/admin` Page (`frontend/app/admin/page.js`)
Simple dark-themed page matching MARU UI:
1. **Admin Key Gate:** Prompts for `Admin Key` (stored in `sessionStorage`), verified against `GET /admin/idlix-mirrors`.
2. **Mirror Status Table:** Shows `active_mirror` badge, status (`online`/`offline`/`degraded`), latency, last check, and action buttons (**Set Active**, **Delete**).
3. **Quick Actions:**
   - Input + **"Tambah & Aktifkan Mirror"** button (e.g. paste `https://z4.idlixku.com`).
   - **"Auto-Discover Sekarang"** button to run smart probing immediately.

## 5. Verification Plan
- Unit tests for `MirrorManager` (redirect detection, ISP block detection, pattern probing with `httptest.Server`) and `MirrorStore` (`sqlmock`).
- Handler tests for `/admin/idlix-mirrors/add` and `DELETE /admin/idlix-mirrors` + CORS `X-Admin-Key` header.
- End-to-end verification: `go test ./...`, `npm run build` / `npm test`, and live check of `/admin` UI + `/admin/idlix-mirrors`.
