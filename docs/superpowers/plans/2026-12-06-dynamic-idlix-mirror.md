# Dynamic IDLIX Mirror Adaptation & Admin Page Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enable MARU Film Streaming Platform to automatically adapt when IDLIX changes its active domain (via HTTP redirects, pattern probing, and MySQL-backed mirror persistence) and provide a simple `/admin` web page in Next.js for one-click manual mirror management.

**Architecture:** We add an `idlix_mirrors` MySQL table backed by `repository.MirrorStore`, inject it as a port into `idlix.MirrorManager` so discovered and admin-added mirrors persist across restarts, enhance `MirrorManager` with redirect capture and sequential pattern probing (`z3`..`z10`, `tv2`..`tv10`), expose `add`/`delete` endpoints on `AdminHandler` with `X-Admin-Key` CORS support, and build a dark-themed `/admin` page in Next.js.

**Tech Stack:** Go 1.22+ (Chi, `database/sql`, `sqlmock`, `httptest`), MySQL 8.0, Next.js 14 (App Router, Tailwind CSS, `@phosphor-icons/react`, `node --test`).

**Spec:** `docs/superpowers/specs/2026-12-06-dynamic-idlix-mirror-design.md`

---

## Global Constraints

- Do not bulk-update `films`, `series`, or `series_episodes` rows when IDLIX mirrors change; playback and series fetching resolve dynamically via `MirrorManager.GetActiveMirror()`.
- Reuse existing `middleware.RequireAdminKey` (`X-Admin-Key` header) for `/admin/*` protection; do not add user role/RBAC columns.
- Maintain Go Clean Architecture boundaries: `idlix` defines or consumes a small store interface without importing `internal/repository`.
- All new Go code must compile and pass `go test ./...`; all frontend changes must pass `npm test` and `npm run build`.
- Preserve TLS `InsecureSkipVerify: true` and ISP block detection (`"Situs Diblokir"`, `"Internet Positif"`) in `MirrorManager`.

## Review Focus

- **Invalid/empty mirror URL submitted via `/admin/idlix-mirrors/add`:** Must reject non-HTTP(S) URLs, empty strings, or trailing-slash duplicates with HTTP `400`, normalizing `https://z4.idlixku.com/` → `https://z4.idlixku.com`.
- **Deleting the currently active mirror via `DELETE /admin/idlix-mirrors`:** Must either reject with HTTP `400` or automatically promote the next healthy mirror so `active_mirror` never becomes empty.
- **Database unavailable or empty `idlix_mirrors` table on startup:** `MirrorManager` must gracefully fall back to `IDLIX_MIRRORS` env / `defaultIDLIXMirrors` and seed the table when empty without crashing startup.
- **CORS preflight (`OPTIONS`) with `X-Admin-Key` header from `http://localhost:3000`:** Must return `Access-Control-Allow-Headers` containing `X-Admin-Key` so browser requests from `/admin` succeed.
- **Redirect loop or redirect to an ISP block page during `CheckMirror`:** Must cap redirects and still inspect the final response body for `"Situs Diblokir"` / `"Internet Positif"` before promoting a redirected host.

---

### Task 1: MySQL Migration & `MirrorStore` Repository

**Files:**
- Create: `migrations/0007_idlix_mirrors.up.sql`
- Create: `migrations/0007_idlix_mirrors.down.sql`
- Create: `internal/repository/mirror.go`
- Test: `internal/repository/mirror_test.go`

**Interfaces:**
- Produces:
  - `type MirrorRecord struct { URL string; IsActive bool; Status string; StatusCode int; LatencyMs int64; LastCheck time.Time; LastError string }` (in `internal/repository`)
  - `type MirrorStore struct` with `NewMirrorStore(db *sql.DB) *MirrorStore`
  - `List(ctx context.Context) ([]MirrorRecord, error)`
  - `Upsert(ctx context.Context, m MirrorRecord) error`
  - `SetActive(ctx context.Context, url string) error`
  - `Delete(ctx context.Context, url string) error`

- [ ] **Step 1: Write migration files**

Create `migrations/0007_idlix_mirrors.up.sql`:
```sql
CREATE TABLE IF NOT EXISTS idlix_mirrors (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    url VARCHAR(255) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(32) NOT NULL DEFAULT 'untested',
    status_code INT NOT NULL DEFAULT 0,
    latency_ms BIGINT NOT NULL DEFAULT 0,
    last_check DATETIME NULL,
    last_error TEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

Create `migrations/0007_idlix_mirrors.down.sql`:
```sql
DROP TABLE IF EXISTS idlix_mirrors;
```

- [ ] **Step 2: Write failing tests in `internal/repository/mirror_test.go`**

Write `sqlmock` unit tests covering:
- `List` returning seeded mirrors ordered by `is_active DESC, id ASC`
- `Upsert` inserting/updating health status & latency
- `SetActive` clearing previous `is_active` and setting the target URL active inside a transaction
- `Delete` removing a mirror by URL

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/repository -run TestMirrorStore -v`
Expected: FAIL with undefined `MirrorStore` / `MirrorRecord`.

- [ ] **Step 4: Implement `internal/repository/mirror.go`**

Implement `MirrorRecord` and `MirrorStore` with parameterized queries, `sql.NullTime`/`sql.NullString` handling, and transactional `SetActive`.

- [ ] **Step 5: Run tests and verify they pass**

Run: `go test ./internal/repository -run TestMirrorStore -v`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add migrations/0007_idlix_mirrors.up.sql migrations/0007_idlix_mirrors.down.sql internal/repository/mirror.go internal/repository/mirror_test.go
git commit -m "feat(db): add idlix_mirrors migration and MirrorStore repository"
```

---

### Task 2: Smart Discovery & Persistent Store in `MirrorManager`

**Files:**
- Modify: `internal/idlix/mirror.go`
- Test: `internal/idlix/mirror_test.go`

**Interfaces:**
- Consumes: `MirrorStore` interface defined inside `internal/idlix`:
  ```go
  type MirrorPersistence interface {
      ListMirrors(ctx context.Context) ([]MirrorHealth, string, error)
      SaveMirror(ctx context.Context, h MirrorHealth, isActive bool) error
      SetActiveMirrorDB(ctx context.Context, url string) error
      DeleteMirrorDB(ctx context.Context, url string) error
  }
  ```
- Produces:
  - `NewMirrorManagerWithStore(initialMirrors []string, store MirrorPersistence) *MirrorManager` (keep `NewMirrorManager(initialMirrors []string) *MirrorManager` calling `NewMirrorManagerWithStore(initialMirrors, nil)` for backwards compatibility)
  - `AddMirror(ctx context.Context, rawURL string, activate bool) (MirrorHealth, error)`
  - `RemoveMirror(ctx context.Context, rawURL string) error`

- [ ] **Step 1: Write failing tests in `internal/idlix/mirror_test.go`**

Use `net/http/httptest` servers to test:
1. `CheckMirror` marks `"Situs Diblokir"` / `"Internet Positif"` HTML as `offline` even on HTTP 200.
2. `CheckMirror` captures HTTP `301`/`302` redirect target domain into `MirrorHealth.RedirectURL` and `DiscoverActiveMirror` registers & promotes the valid redirected server.
3. Pattern probing helper (`generateProbeCandidates`) produces `z3`..`z10.idlixku.com` and `tv2`..`tv10.idlixku.com` without duplicates.
4. `AddMirror` normalizes URLs, rejects non-HTTP(S) URLs, checks health, and persists via mock `MirrorPersistence`.
5. `RemoveMirror` refuses to delete the sole/active mirror (or promotes next online mirror) and removes inactive mirrors.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/idlix -v`
Expected: FAIL with undefined `NewMirrorManagerWithStore`, `AddMirror`, `RemoveMirror`.

- [ ] **Step 3: Implement enhancements in `internal/idlix/mirror.go`**

- Add `MirrorPersistence` interface and `NewMirrorManagerWithStore`.
- On startup, load persisted mirrors from `store` if available; if empty, seed `list`.
- Update `CheckMirror` to use a `CheckRedirect` hook (max 3 redirects) that records the final host if redirected, and validate HTTP 200 JSON (`strings.Contains(bodyStr, "\"id\"")` or non-block HTML).
- Add pattern probing in `DiscoverActiveMirror` when all known mirrors are `offline`, testing candidate patterns concurrently and persisting any newly discovered healthy mirror.
- Implement `AddMirror` and `RemoveMirror` with URL validation (`url.ParseRequestURI`, scheme `http`/`https`).

- [ ] **Step 4: Run tests and verify they pass**

Run: `go test ./internal/idlix -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/idlix/mirror.go internal/idlix/mirror_test.go
git commit -m "feat(idlix): add redirect capture, pattern probing, and DB persistence to MirrorManager"
```

---

### Task 3: Admin Endpoints, CORS Header, & API Wiring

**Files:**
- Modify: `internal/handler/admin.go`
- Create: `internal/handler/admin_test.go`
- Modify: `internal/router/cors.go:18`
- Modify: `internal/router/router_test.go`
- Modify: `cmd/api/main.go:56-64`

**Interfaces:**
- Consumes: `MirrorManager.AddMirror`, `MirrorManager.RemoveMirror`, `idlix.NewMirrorManagerWithStore`, `repository.NewMirrorStore`
- Produces:
  - `POST /admin/idlix-mirrors/add` (`{"mirror":"https://...","activate":true}`)
  - `DELETE /admin/idlix-mirrors` (`{"mirror":"https://..."}` or `?mirror=...`)
  - Adapter in `cmd/api/main.go` bridging `*repository.MirrorStore` to `idlix.MirrorPersistence`

- [ ] **Step 1: Write failing tests in `internal/handler/admin_test.go` & `internal/router/router_test.go`**

- Test `POST /admin/idlix-mirrors/add` with invalid URL → `400`, valid URL → `200` with updated mirror details.
- Test `DELETE /admin/idlix-mirrors` removing an inactive mirror → `200`, deleting active mirror → `400`.
- Test CORS `OPTIONS /admin/idlix-mirrors` with `Origin: http://localhost:3000` and `Access-Control-Request-Headers: X-Admin-Key, Content-Type` returns `X-Admin-Key` in `Access-Control-Allow-Headers`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/handler ./internal/router -v`
Expected: FAIL.

- [ ] **Step 3: Implement `AdminHandler` endpoints, CORS update, and `cmd/api/main.go` wiring**

- Update `internal/router/cors.go` line 18 to:
  `w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Admin-Key")`
- Add `HandleAddMirror` and `HandleDeleteMirror` in `internal/handler/admin.go`.
- Wire `repository.NewMirrorStore(db)` into `idlix.NewMirrorManagerWithStore(nil, mirrorStoreAdapter)` in `cmd/api/main.go`.

- [ ] **Step 4: Run tests and verify they pass**

Run: `go test ./...`
Expected: PASS across all packages.

- [ ] **Step 5: Commit**

```bash
git add internal/handler/admin.go internal/handler/admin_test.go internal/router/cors.go internal/router/router_test.go cmd/api/main.go
git commit -m "feat(admin): add mirror add/delete endpoints, CORS X-Admin-Key, and DB store wiring"
```

---

### Task 4: Remove Hardcoded Mirror Assumptions in `cmd/ingest`

**Files:**
- Modify: `cmd/ingest/main.go`
- Modify: `cmd/ingest/series.go`

**Interfaces:**
- Consumes: `IDLIX_MIRRORS` env var / `-mirror` CLI flag

- [ ] **Step 1: Inspect and update `cmd/ingest/main.go` & `cmd/ingest/series.go`**

- Add a helper `resolveIngestBaseURL(flagVal string) string` that reads `-mirror` flag, then first entry in `IDLIX_MIRRORS` env, falling back to `https://z3.idlixku.com`.
- Replace hardcoded `https://z3.idlixku.com` in `ingestIDLIXSeries` and movie URL builders with the resolved base URL.

- [ ] **Step 2: Verify compilation & tests**

Run: `go build ./cmd/ingest && go test ./internal/ingest/...`
Expected: PASS with exit code 0.

- [ ] **Step 3: Commit**

```bash
git add cmd/ingest/main.go cmd/ingest/series.go
git commit -m "refactor(ingest): resolve IDLIX base mirror from flag or IDLIX_MIRRORS env"
```

---

### Task 5: Frontend Admin API Client & `/admin` Page

**Files:**
- Modify: `frontend/lib/api.js`
- Create: `frontend/app/admin/page.js`
- Create: `frontend/lib/__tests__/admin-api.test.mjs`

**Interfaces:**
- Consumes:
  - `GET /admin/idlix-mirrors`
  - `POST /admin/idlix-mirrors/discover`
  - `POST /admin/idlix-mirrors/set`
  - `POST /admin/idlix-mirrors/add`
  - `DELETE /admin/idlix-mirrors`
- Produces:
  - `export const admin` in `frontend/lib/api.js`
  - Route `/admin` in `frontend/app/admin/page.js`

- [ ] **Step 1: Write failing unit test in `frontend/lib/__tests__/admin-api.test.mjs`**

Test that `admin.getMirrors(adminKey)`, `admin.addMirror(adminKey, url, true)`, `admin.setMirror(adminKey, url)`, `admin.discoverMirrors(adminKey)`, and `admin.deleteMirror(adminKey, url)` send the `X-Admin-Key` header and expected HTTP method/body using a mocked `global.fetch`.

- [ ] **Step 2: Run frontend tests to verify failure**

Run: `cd frontend && npm test`
Expected: FAIL (`admin` is not exported from `lib/api.js`).

- [ ] **Step 3: Add `admin` client to `frontend/lib/api.js` and build `frontend/app/admin/page.js`**

- In `frontend/lib/api.js`, export `admin` object passing `'X-Admin-Key': adminKey`.
- In `frontend/app/admin/page.js`:
  - Admin Key login card (saved to `sessionStorage`, clearable via "Ganti Key").
  - Active mirror status banner (`online`/`degraded`/`offline` badge + latency).
  - Input form to add & activate a new mirror URL (`Tambah & Aktifkan Mirror`).
  - Button to trigger `Auto-Discover Sekarang`.
  - Table of all mirrors with **Set Active** and **Hapus** buttons + error feedback toast/alert.

- [ ] **Step 4: Run frontend tests and production build**

Run: `cd frontend && npm test && npm run build`
Expected: All tests PASS and `next build` exits with 0.

- [ ] **Step 5: Commit**

```bash
git add frontend/lib/api.js frontend/app/admin/page.js frontend/lib/__tests__/admin-api.test.mjs
git commit -m "feat(frontend): add /admin IDLIX mirror management page"
```

---

## Final Verification

- [ ] Run migration: `go run ./cmd/migrate`
- [ ] Run full backend test suite: `go test ./...`
- [ ] Run frontend tests & build: `cd frontend && npm test && npm run build`
- [ ] Smoke test `/admin` page and `GET/POST/DELETE /admin/idlix-mirrors` against running MySQL + Go API + Next.js.
