# Post-Migration Internet Archive Hardening Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fix Nobar MP4 CORS playback, add same-origin Internet Archive SRT-to-WebVTT subtitle delivery, clean up Admin/error UX for Internet Archive, and route production Nobar SSE directly from Caddy to the Go backend.

**Architecture:** Extend `internal/archive.Resolver` to discover both `.vtt` and `.srt` files and fetch/convert allowlisted subtitle files into WebVTT. Expose a same-origin `GET /films/{slug}/subtitles?file=...` endpoint through `PlaybackService` and `PlaybackHandler`, update Nobar and Admin frontend components without breaking legacy API routes, and route `/api/nobar/rooms/*/events` directly to `backend:8080` in Caddy.

**Tech Stack:** Go (`chi/v5`, `net/http`, `testing`, `httptest`), Next.js 14 App Router (`React`, Tailwind CSS, `node:test`), Caddy 2, Docker Compose.

**Spec:** `docs/superpowers/specs/2026-12-16-archive-hardening-design.md`

## Global Constraints

- Preserve all existing `internal/idlix` code, `/admin/idlix-*` routes, existing user data, and existing unit tests (zero breaking contract changes).
- Never allow arbitrary URL proxying (SSRF) in the subtitle endpoint: every requested filename MUST match an entry in the item's `/metadata/{identifier}` file list, with a 2 MB response body cap and 15s HTTP timeout.
- Never set `crossOrigin="anonymous"` on non-HLS `<video>` elements (which breaks `archive.org` CDN MP4 playback).
- All user-facing UI copy remains 100% Indonesian, following the obsidian/charcoal/crimson design system (`#0b0c0f`, `#14181c`, `#e11d48`).
- Commands run on Windows PowerShell 5.1 (use `;` instead of `&&`).

## Review Focus

- **Path traversal or unverified filename on `?file=`** (e.g., `?file=../../etc/passwd` or a file not listed in item metadata): `FetchSubtitleVTT` must reject with `ErrSubtitleNotFound` and `PlaybackHandler` must return `404`.
- **Oversized subtitle payload (> 2 MB)**: `FetchSubtitleVTT` must cap reads at 2 MB and reject oversized responses rather than buffering unbounded memory.
- **SRT with UTF-8 BOM, Windows CRLF (`\r\n`), and comma timestamps (`00:00:01,500 --> 00:00:04,000`)**: `ConvertSRTToWebVTT` must strip BOM, normalize line endings, prepend `WEBVTT\n\n`, and convert timestamp commas to dots without mangling commas inside dialogue text.
- **Non-archive film requesting `/films/{slug}/subtitles`**: `PlaybackHandler` must return `404` cleanly without panicking or attempting an upstream call.
- **Nobar `<video>` switching between HLS and progressive MP4**: `crossOrigin` must be `'anonymous'` only when `isHls` is true, and `undefined` for MP4.

---

### Task 1: Internet Archive Subtitle Discovery & SRT-to-WebVTT Converter

**Files:**
- Modify: `internal/archive/resolver.go`
- Test: `internal/archive/resolver_test.go`

**Interfaces:**
- Consumes: `domain.Subtitle`, `domain.PlaybackInfo`
- Produces:
  - `var ErrSubtitleNotFound = errors.New("subtitle file not found on internet archive")`
  - `func ConvertSRTToWebVTT(srt string) string`
  - `func (r *Resolver) FetchSubtitleVTT(ctx context.Context, identifier, fileName string) (string, error)`
  - `func (r *Resolver) ResolveStreamForSlug(ctx context.Context, identifier, filmSlug string) (domain.PlaybackInfo, error)`

- [ ] **Step 1: Write the failing tests in `internal/archive/resolver_test.go`**

```go
func TestConvertSRTToWebVTT(t *testing.T) {
	input := "\xef\xbb\xbf1\r\n00:00:01,500 --> 00:00:04,250\r\nHello, world!\r\nSecond line, still here.\r\n\r\n2\r\n00:01:02,000 --> 00:01:05,100\r\nNext cue\r\n"
	got := ConvertSRTToWebVTT(input)
	if !strings.HasPrefix(got, "WEBVTT\n\n") {
		t.Fatalf("missing WEBVTT header: %q", got)
	}
	if !strings.Contains(got, "00:00:01.500 --> 00:00:04.250") {
		t.Fatalf("timestamp comma not converted: %q", got)
	}
	if !strings.Contains(got, "Hello, world!") {
		t.Fatalf("dialogue comma was mangled: %q", got)
	}
}

func TestResolveStreamForSlugIncludesSRTAndFetchSubtitleVTT(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metadata/his_girl_friday":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"metadata": {"title": "His Girl Friday"},
				"files": [
					{"name": "his_girl_friday.mp4", "format": "h.264", "size": "575274912"},
					{"name": "his_girl_friday.asr.srt", "format": "SubRip", "size": "131456"}
				]
			}`))
		case "/download/his_girl_friday/his_girl_friday.asr.srt":
			_, _ = w.Write([]byte("1\r\n00:00:01,200 --> 00:00:03,400\r\nHi, Walter!\r\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	res := NewResolver()
	res.SetBaseURL(srv.URL)
	res.SetHTTPClient(srv.Client())

	info, err := res.ResolveStreamForSlug(context.Background(), "his_girl_friday", "his-girl-friday")
	if err != nil {
		t.Fatalf("ResolveStreamForSlug failed: %v", err)
	}
	if len(info.Subtitles) != 1 || info.Subtitles[0].Src != "/api/films/his-girl-friday/subtitles?file=his_girl_friday.asr.srt" {
		t.Fatalf("unexpected subtitles: %+v", info.Subtitles)
	}

	vtt, err := res.FetchSubtitleVTT(context.Background(), "his_girl_friday", "his_girl_friday.asr.srt")
	if err != nil {
		t.Fatalf("FetchSubtitleVTT failed: %v", err)
	}
	if !strings.HasPrefix(vtt, "WEBVTT\n\n") || !strings.Contains(vtt, "00:00:01.200 --> 00:00:03.400") {
		t.Fatalf("unexpected VTT output: %q", vtt)
	}

	if _, err := res.FetchSubtitleVTT(context.Background(), "his_girl_friday", "../secret.srt"); !errors.Is(err, ErrSubtitleNotFound) {
		t.Fatalf("expected ErrSubtitleNotFound for traversal, got %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -v ./internal/archive/...`
Expected: FAIL with undefined `ConvertSRTToWebVTT`, `ResolveStreamForSlug`, `FetchSubtitleVTT`, `ErrSubtitleNotFound`.

- [ ] **Step 3: Implement subtitle discovery, allowlisted fetch (2 MB cap), and SRT→WebVTT conversion in `internal/archive/resolver.go`**

Add `ErrSubtitleNotFound`, `maxSubtitleBytes = 2 << 20`, `ConvertSRTToWebVTT(srt string) string`, `pickSubtitles(baseURL, identifier, filmSlug string, files []archiveFile) []domain.Subtitle` (prefers `.vtt`, also includes `.srt`; emits `/api/films/{slug}/subtitles?file={escaped}` when `filmSlug != ""`, otherwise direct download URL for `.vtt`), `ResolveStreamForSlug(ctx, identifier, filmSlug)`, and `FetchSubtitleVTT(ctx, identifier, fileName)` (validates identifier, rejects empty/`..` filenames, fetches metadata and requires exact filename match in `meta.Files` with `.vtt`/`.srt` suffix, reads up to `maxSubtitleBytes + 1` bytes and errors if exceeded, converts `.srt` via `ConvertSRTToWebVTT`). Keep existing `ResolveStream` delegating cleanly so existing tests remain green.

- [ ] **Step 4: Add oversized subtitle test (> 2 MB) and run tests**

Add a test case in `internal/archive/resolver_test.go` where the mock subtitle endpoint returns `2<<20 + 10` bytes and assert `FetchSubtitleVTT` returns an error.
Run: `go test -race -v ./internal/archive/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/archive/resolver.go internal/archive/resolver_test.go
git commit -m "feat(archive): support SRT subtitle discovery and WebVTT conversion"
```

---

### Task 2: Same-Origin Film Subtitle Proxy Endpoint & Playback Wiring

**Files:**
- Modify: `internal/service/playback.go`
- Modify: `internal/handler/playback.go`
- Modify: `internal/handler/playback_test.go`
- Modify: `cmd/api/main.go`

**Interfaces:**
- Consumes: `archive.Resolver.ResolveStreamForSlug`, `archive.Resolver.FetchSubtitleVTT`, `archive.ErrSubtitleNotFound`, `archive.IsArchiveReference`
- Produces:
  - `type SubtitleFetcher interface { FetchSubtitle(ctx context.Context, film domain.Film, fileName string) (string, error) }` in `internal/service/playback.go`
  - `func (s *PlaybackService) SetSubtitleFetcher(f SubtitleFetcher)` and `func (s *PlaybackService) Subtitle(ctx context.Context, slug, fileName string) (string, error)` in `internal/service/playback.go`
  - `GET /films/{slug}/subtitles` registered in `PlaybackHandler.Routes(r chi.Router)` returning `Content-Type: text/vtt; charset=utf-8` and `Cache-Control: private, max-age=3600`

- [ ] **Step 1: Write the failing handler tests in `internal/handler/playback_test.go`**

Add `TestPlaybackHandler_Subtitles` covering:
1. Valid subtitle request `GET /films/his-girl-friday/subtitles?file=his_girl_friday.asr.srt` returns `200`, `Content-Type: text/vtt; charset=utf-8`, `Cache-Control: private, max-age=3600`, and VTT body.
2. Missing `file` query param returns `400`.
3. Non-archive / missing film or `ErrFilmNotFound` / `ErrSubtitleNotFound` returns `404`.
4. Unlicensed film returns `403`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -v ./internal/handler -run TestPlaybackHandler_Subtitles`
Expected: FAIL (missing `SetSubtitleFetcher` / route `/films/{slug}/subtitles`).

- [ ] **Step 3: Implement `SubtitleFetcher` in `internal/service/playback.go`, route in `internal/handler/playback.go`, and wire in `cmd/api/main.go`**

- In `internal/service/playback.go`: add `ErrSubtitleNotFound` sentinel error, `SubtitleFetcher` interface, `SetSubtitleFetcher(f SubtitleFetcher)`, and `Subtitle(ctx, slug, fileName)` (looks up film via `s.films.BySlug`, checks `film.IsPlayable()`, delegates to `s.subtitles.FetchSubtitle`, returns `ErrSubtitleNotFound` if fetcher is nil).
- In `internal/handler/playback.go`: register `r.Get("/films/{slug}/subtitles", h.subtitle)` in `Routes`; validate non-empty `file` param (`400`), map `domain.ErrFilmNotFound` and `service.ErrSubtitleNotFound` to `404`, unlicensed to `403`, other errors to `502`, and write `text/vtt; charset=utf-8` on `200`.
- In `cmd/api/main.go`: update `productionSigner.Sign` to call `s.resolver.ResolveStreamForSlug(ctx, streamURL, film.Slug)`; implement `FetchSubtitle` on `productionSigner` (returns `service.ErrSubtitleNotFound` if `!archive.IsArchiveReference(film.StreamURL)`, maps `archive.ErrSubtitleNotFound` to `service.ErrSubtitleNotFound`); call `playbackSvc.SetSubtitleFetcher(signer)`.

- [ ] **Step 4: Run Go test suite and build**

Run: `go test -race -count=1 ./... ; if ($LASTEXITCODE -eq 0) { go build -o api.exe ./cmd/api }`
Expected: PASS on all packages, `api.exe` builds with exit code `0`.

- [ ] **Step 5: Commit**

```powershell
git add internal/service/playback.go internal/handler/playback.go internal/handler/playback_test.go cmd/api/main.go
git commit -m "feat(playback): add same-origin WebVTT subtitle proxy for Internet Archive films"
```

---

### Task 3: Nobar Player CORS Fix & Admin / Playback Error UX Cleanup

**Files:**
- Modify: `frontend/app/nobar/[code]/page.js:1024-1030`
- Modify: `frontend/app/admin/page.js`
- Modify: `frontend/lib/playbackErrors.js`
- Test: `frontend/lib/__tests__/playbackErrors.test.mjs`

**Interfaces:**
- Consumes: `admin.getSyncStatus`, `admin.getMirrors`, `admin.getCookiesStatus`, `CatalogSyncPanel`, `IDLIXImportPanel`, `formatPlaybackError`
- Produces:
  - Nobar `<video crossOrigin={isHls ? 'anonymous' : undefined}>`
  - `/admin` validates Admin Key via `admin.getSyncStatus(trimmed)`, displays `CatalogSyncPanel` & `IDLIXImportPanel` first, and collapses legacy IDLIX Mirror & Cookie panels under a toggleable `<details>` section ("Pengaturan Legacy (IDLIX)").

- [ ] **Step 1: Verify existing `playbackErrors.test.mjs` and inspect assertions**

Run: `cd frontend; node --test lib/__tests__/playbackErrors.test.mjs`
Expected: PASS (baseline check so we preserve all existing behavior while ensuring non-session-expired errors remain source-agnostic).

- [ ] **Step 2: Fix Nobar `<video>` `crossOrigin` in `frontend/app/nobar/[code]/page.js`**

Change `crossOrigin="anonymous"` at line 1027 to `crossOrigin={isHls ? 'anonymous' : undefined}`.

- [ ] **Step 3: Reorder & clean up `frontend/app/admin/page.js`**

- In `AdminKeyGate`: validate the key via `await admin.getSyncStatus(trimmed)` (so login does not depend on IDLIX mirror endpoints), and update the helper copy to `"Masukkan Admin Key untuk mengelola katalog & sinkronisasi MARU."`.
- In `AdminPage` main layout:
  1. Render `CatalogSyncPanel` and `IDLIXImportPanel` at the top of the page.
  2. Wrap the legacy IDLIX Mirror Management and Session/Premium Cookies Management sections inside a collapsed `<details>` block labeled `"Pengaturan Legacy (Mirror & Cookie IDLIX)"` with `bg-[#14181c] border border-white/[0.08] rounded-lg p-4`, preserving all existing handlers and state.

- [ ] **Step 4: Run frontend unit tests, lint, and production build**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint }; if ($LASTEXITCODE -eq 0) { npm run build }`
Expected: All 210+ tests pass, `No ESLint warnings or errors`, `next build` exits with code `0`.

- [ ] **Step 5: Commit**

```powershell
git add frontend/app/nobar/[code]/page.js frontend/app/admin/page.js frontend/lib/playbackErrors.js
git commit -m "fix(frontend): fix Nobar MP4 CORS and prioritize Internet Archive in admin panel"
```

---

### Task 4: Production Caddy Direct SSE Routing & Compose Dependency

**Files:**
- Modify: `deploy/Caddyfile:1-17`
- Modify: `docker-compose.prod.yml`

**Interfaces:**
- Consumes: Go backend service `backend:8080` exposing `/nobar/rooms/{code}/events`
- Produces: Direct Caddy SSE proxy bypassing Next.js rewrites

- [ ] **Step 1: Update `deploy/Caddyfile`**

In `@nobar_sse` (`path /api/nobar/rooms/*/events`), add `uri strip_prefix /api` and change `reverse_proxy frontend:3000` to `reverse_proxy backend:8080` keeping `flush_interval -1` and `read_timeout 0`.

- [ ] **Step 2: Update `docker-compose.prod.yml`**

Under `services.caddy.depends_on`, add:
```yaml
      backend:
        condition: service_started
```

- [ ] **Step 3: Validate Docker Compose config syntax**

Run: `docker compose -f docker-compose.yml -f docker-compose.prod.yml config --quiet` (if Docker CLI is installed; otherwise verify YAML indentation & Caddyfile syntax directly).
Expected: Exit code `0` (or confirmed clean syntax if Docker is not installed on this workstation).

- [ ] **Step 4: Commit**

```powershell
git add deploy/Caddyfile docker-compose.prod.yml
git commit -m "fix(deploy): proxy Nobar SSE directly from Caddy to Go backend"
```
