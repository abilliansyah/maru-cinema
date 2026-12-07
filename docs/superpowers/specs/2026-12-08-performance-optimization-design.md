# Design Doc: MARU Performance Optimization (Paket A — Production-Ready Speed)

**Date**: 2026-12-08  
**Status**: Ready for User Approval  
**Project Size**: Focused Optimization (DB Index + Go Middleware/Catalog + Next.js Image & Homepage Progressive Loading)

---

## 1. Intent & The Why

Measured latencies showed 3 concrete bottlenecks making MARU feel sluggish both locally and for future public deployment:
1. `frontend/app/page.js` awaits `GET /api/featured` (~3,750 ms on cold start) inside the same `Promise.all` as fast Go API calls (`60–168 ms`), blocking the entire homepage behind skeletons.
2. `frontend/next.config.js` proxies and re-encodes 60+ TMDB poster images per page through Node.js `/_next/image` on CPU even though TMDB CDN already serves pre-resized `w500` JPEGs.
3. The Go backend lacks HTTP Gzip compression, omits public `Cache-Control` headers, always runs `COUNT(DISTINCT f.id)` on `GET /films` even when callers don't need pagination totals, and lacks a composite index for `sort=recent` (`licensed, published_at DESC, id DESC`).

---

## 2. Approaches Considered

1. **Paket A — High-Impact Frontend + Go + MySQL Optimization (Selected)**: Decouple `/api/featured` from homepage blocking + SWR/in-flight dedupe, enable `images.unoptimized: true`, add Go Gzip + public `Cache-Control`, make `COUNT(*)` opt-in/skippable (`skip_total=1`), and add composite MySQL index `0013_perf_indexes`. Low risk, zero component restructuring, ideal for public VPS/CDN deployment.
2. **Paket B — Paket A + Full Next.js SSR (Server Components)**: Better for SEO/OpenGraph, but adds Node.js server rendering load per request and requires heavy client/server refactoring. Deferred (SEO `generateMetadata` can be added independently later).

---

## 3. Concrete Changes

### 3.1 MySQL Index (`migrations/0013_perf_indexes.up.sql` & `.down.sql`)
- Add composite index `idx_films_licensed_published (licensed, published_at DESC, id DESC)` on `films` so `GET /films?sort=recent` runs as a fast index scan instead of a filesort.

### 3.2 Go Backend (`internal/router/router.go`, `internal/handler/catalog.go`, `internal/handler/log.go`, `internal/handler/list.go`)
- Add `chimiddleware.Compress(5)` globally in `router.New` for automatic Gzip/Deflate compression on JSON responses (~70–80% smaller payloads).
- Add lightweight `Cache-Control: public, max-age=60, stale-while-revalidate=300` on anonymous public catalog/community GET responses (`GET /films`, `GET /films/{slug}`, `GET /community/most-liked`, and anonymous `GET /community/recent-reviews` / `GET /community/popular-lists`; never cache personalized/authenticated responses!).
- Support `skip_total=1` on `GET /films` (skips the extra `SELECT COUNT(DISTINCT f.id)` query when the caller doesn't need pagination totals, e.g., homepage).

### 3.3 Next.js Frontend (`frontend/next.config.js`, `frontend/app/api/featured/route.js`, `frontend/lib/api.js`, `frontend/app/page.js`)
- Set `images: { unoptimized: true, ... }` in `frontend/next.config.js` so TMDB CDN posters load directly without Node.js CPU re-encoding.
- In `frontend/app/api/featured/route.js`:
  - Deduplicate concurrent cold-start requests via an in-flight promise (`inFlightPromise`).
  - Support stale-while-revalidate: if cache is expired (`> 1 hour`) but a stale copy exists, return stale immediately and refresh in background.
  - Return `Cache-Control: public, s-maxage=300, stale-while-revalidate=3600`.
- In `frontend/lib/api.js` & `frontend/app/page.js`:
  - Pass `skip_total: 1` on `catalog.list(...)` (used by homepage, while `catalog.listWithPagination` still requests totals).
  - Decouple `fetch('/api/featured')` from the Go API `Promise.all` in `page.js` so `mostLiked`, `recentReviews`, `popularLists`, `series`, and `recentFilms` render immediately (~50–120 ms) without waiting on TMDB cold-start!

---

## 4. Verification
- Apply `0013_perf_indexes.up.sql` to local MySQL.
- Run `go test -race -count=1 ./...`, `cd frontend; npm test; npx next lint; npm run build`.
- Re-measure live latencies (`GET /films?limit=24&sort=recent&skip_total=1`, `GET /community/most-liked`, `Content-Encoding: gzip`, `Cache-Control` header) and compare before vs after.
