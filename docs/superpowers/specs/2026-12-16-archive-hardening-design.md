# Design: Post-Migration Internet Archive Hardening & Audit Fixes

**Date:** 2026-12-16
**Scope:** Small-to-medium targeted hardening (4 fixes, zero breaking contract changes)

## 1. Intent & Why

After switching MARU Cinema's film catalog sync and streaming source from IDLIX to Internet Archive (`archive.org`), an audit identified four concrete gaps that break playback in Nobar rooms, leave most Internet Archive films without subtitles, expose outdated IDLIX UI/copy in Admin and playback errors, and route production Nobar SSE through Next.js rewrites instead of directly to the Go backend.

## 2. Goals, Non-Goals & Anti-Goals

- **Goals:**
  1. Make Internet Archive progressive MP4 streams play cleanly in both `/watch/[slug]` and `/nobar/[code]` without CORS errors.
  2. Support Internet Archive `.srt` and `.vtt` subtitles in both players via a same-origin WebVTT proxy endpoint (`GET /films/{slug}/subtitles?file=...`).
  3. Clean up `/admin` and playback error copy so Internet Archive is the primary experience while legacy IDLIX mirror/cookie controls stay tucked away (non-breaking).
  4. Route production Nobar SSE (`/api/nobar/rooms/*/events`) directly from Caddy to `backend:8080` with `uri strip_prefix /api`.
- **Non-Goals:**
  - Removing `internal/idlix/` or breaking existing admin/series/router tests.
  - Deleting existing user data (reviews, ratings, watchlist, diary, watch history) or legacy DB rows.
  - Replacing TV Series upstream with a new provider.
- **Anti-Goals:**
  - Allowing arbitrary URL proxying (SSRF) through the subtitle endpoint — every subtitle fetch MUST validate the film slug from MySQL and restrict the requested filename to the verified Internet Archive metadata file list for that item.
  - Re-introducing `crossOrigin="anonymous"` on non-HLS `<video>` elements (which breaks `archive.org` CDN MP4 playback).

## 3. Approaches Considered

1. **Approach A — Complete & Backwards-Compatible (Selected):** Fix Nobar `crossOrigin`, add a validated same-origin SRT→WebVTT subtitle endpoint, prioritize Internet Archive in `/admin` while collapsing legacy IDLIX panels, update generic playback error copy, and route Caddy SSE directly to `backend:8080`. Lowest regression risk; all existing tests and user data stay intact.
2. **Approach B — Hard Removal of IDLIX:** Same fixes plus deleting `internal/idlix/`, legacy admin routes, and mirror stores. Cleaner repo long-term, but high churn across unrelated tests and handlers.
3. **Approach C — Quick Fix Without Subtitle Proxy:** Skip SRT→WebVTT conversion. Faster, but leaves most `archive.org` feature films (which ship `.asr.srt`) without subtitles.

## 4. Concrete Design (Approach A)

### 4.1 Nobar Player CORS Fix
- File: `frontend/app/nobar/[code]/page.js`
- Change `<video ... crossOrigin="anonymous">` to `<video ... crossOrigin={isHls ? 'anonymous' : undefined}>`, matching `frontend/app/watch/[slug]/page.js`.

### 4.2 Same-Origin Subtitle Proxy & SRT→WebVTT Converter
- **Resolver (`internal/archive/resolver.go`):**
  - Extend subtitle discovery to include both `.vtt` and `.srt` files (preferring `.vtt`, then `.srt`, labeling Indonesian/English cleanly).
  - Add `FetchSubtitleVTT(ctx, identifier, fileName) (string, error)` that verifies `fileName` exists in the item's `/metadata/{identifier}` file list (preventing SSRF/path traversal), fetches the file with a strict size limit (2 MB), and converts `.srt` timestamps (`00:00:01,500 --> 00:00:04,000`) to valid `WEBVTT` when needed.
  - Expose `Subtitle.Src` as a relative same-origin API URL: `/api/films/{slug}/subtitles?file={escapedFileName}` when resolved via `productionSigner` in `cmd/api/main.go`.
- **Handler (`internal/handler/playback.go`):**
  - Register `GET /films/{slug}/subtitles` alongside `GET /films/{slug}/playback` (behind the existing authenticated/playback route group or public? Wait — `<track src="/api/films/{slug}/subtitles?file=...">` sends cookies automatically on same-origin requests, so placing it in the same group as `/films/{slug}/playback` keeps auth consistent!).
  - Return `Content-Type: text/vtt; charset=utf-8` and `Cache-Control: private, max-age=3600`.
- **Security:** Reject empty/path-traversal `file` params, require exact match against `meta.Files`, cap body at 2 MB, and enforce 15s HTTP timeout.

### 4.3 Admin & Playback Error UX Cleanup
- **Admin (`frontend/app/admin/page.js`):**
  - Validate Admin Key in `AdminKeyGate` via `admin.getSyncStatus(trimmed)` instead of `admin.getMirrors(trimmed)` and update subtitle text to "Masukkan Admin Key untuk mengelola katalog & sinkronisasi MARU."
  - Display `CatalogSyncPanel` and `IDLIXImportPanel` (Internet Archive sync + search/import) at the top of the dashboard.
  - Place the legacy IDLIX Mirror & Cookie panels inside a collapsed `<details>` / toggleable "Pengaturan Legacy (IDLIX)" section so existing functionality remains accessible without cluttering the primary workflow.
- **Playback Errors (`frontend/lib/playbackErrors.js`):**
  - Keep `isSessionExpiredPlaybackError` and existing exported function signatures/tests intact; ensure generic 502/unavailable messages never blame IDLIX cookies when the error is not `idlix_session_expired`.

### 4.4 Production Caddy SSE Routing
- **Caddy (`deploy/Caddyfile`):**
  - Update `@nobar_sse` (`path /api/nobar/rooms/*/events`) to strip the `/api` prefix (`uri strip_prefix /api`) and `reverse_proxy backend:8080` directly with `flush_interval -1` and `read_timeout 0`.
- **Docker Compose (`docker-compose.prod.yml`):**
  - Add `backend: condition: service_started` under `caddy.depends_on`.

## 5. Verification Plan

- Backend: `go test -race -count=1 ./...` (including new unit tests for SRT→WebVTT conversion, subtitle filename allowlist validation, and `PlaybackHandler` subtitle endpoint) + `go build -o api.exe ./cmd/api`.
- Frontend: `cd frontend; npm test; npx next lint; npm run build`.
- Manual smoke test note: start `api.exe` + `frontend`, import `his_girl_friday`, verify playback + subtitle in both `/watch/his-girl-friday` and a `/nobar` room.
