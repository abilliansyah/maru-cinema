# Admin IDLIX Session Cookies UI & Playback Error Fast-Fail Design

**Date:** 2026-12-06  
**Status:** Draft — Awaiting Approval

## 1. Intent & Why

Upstream IDLIX (`z3.idlixku.com`) now returns HTTP 403 `VERIFICATION_REQUIRED` on `POST /api/watch/session/claim` for unverified sessions. The Go backend already supports `POST /admin/idlix-cookies` (`Resolver.SetPremiumCookies`), which attaches user-supplied session cookies to all `ResolveIDLIXStream` and `ResolveIDLIXEpisodeStream` requests. However, `/admin` in Next.js has no UI for managing these cookies, and `watch/[slug]/page.js` wastes ~50s retrying 3 times on `VERIFICATION_REQUIRED`.

## 2. Architecture & Changes

1. **Backend (`internal/idlix/resolver.go` & `internal/handler/admin.go`):**
   - Add `GetCookiesStatus() (configured bool, length int)` (returns boolean + length only, never exposes raw cookie values) and `ClearPremiumCookies()` on `idlix.Resolver`.
   - Add `GET /admin/idlix-cookies` and `DELETE /admin/idlix-cookies` on `AdminHandler` (protected by `RequireAdminKey`).
2. **Frontend API & `/admin` UI (`frontend/lib/api.js` & `frontend/app/admin/page.js`):**
   - Add `admin.getCookiesStatus(adminKey)`, `admin.setCookies(adminKey, cookies)`, and `admin.clearCookies(adminKey)` in `frontend/lib/api.js` (+ unit tests in `admin-api.test.mjs`).
   - Add a **Cookie Sesi IDLIX** card in `frontend/app/admin/page.js` showing configured status, a password/textarea input to paste browser session cookies, short usage steps, and **Simpan Cookie** / **Hapus Cookie** buttons.
3. **Frontend Watch Fast-Fail (`frontend/app/watch/[slug]/page.js`):**
   - Skip the 3-attempt retry loop when `err.message` contains `VERIFICATION_REQUIRED` and show a clear Indonesian message explaining that upstream verification/cookie update is needed.

## 3. Verification Plan
- Go tests: `go test -race -count=1 ./internal/idlix ./internal/handler`
- Frontend tests & lint: `cd frontend && npm test && npx next lint --file lib/api.js --file app/admin/page.js --file "app/watch/[slug]/page.js"`
