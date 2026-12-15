# Hero YouTube Trailer Auto-Lookup (2s + 30s) & Search Blur Fix Design

**Date:** 2026-12-06  
**Status:** Draft — Awaiting Approval

## 1. Intent & Why

Two UX issues were identified on the MARU homepage:
1. **Hero Trailer Not Playing & Wrong Duration:** `HeroSection.jsx` already supports YouTube iframe trailers, but featured slides (especially series fallback items like *Imperfect Women* when `TMDB_API_KEYS` is not configured) have empty `trailer_url`, and the slide interval is `40s` instead of `2s poster + 30s trailer`.
2. **Search Dropdown Transparent When Scrolled:** `Navbar.jsx` uses `bg-[#0c0d12]/98` which is not a valid Tailwind v3 opacity utility, leaving the search dropdown background completely transparent so underlying movie cards bleed through.

## 2. Goals & Non-Goals

- **Goals:**
  - Automatically resolve a YouTube trailer URL for every `heroSlides` item when `trailer_url` is missing (check existing DB `trailer_url` → TMDB `/videos` if key configured → server-side YouTube search fallback in `frontend/lib/youtube.js`, cached in `/api/featured`).
  - Play `2s` poster → `30s` YouTube trailer → auto-advance to next slide (`32s` total when trailer exists; `10s` fallback if no trailer).
  - Fix search dropdown background opacity (`bg-[#0c0d12]/[0.96] backdrop-blur-xl`), fix input wrapper background conflict, and add a dimmed/blurred page backdrop (`bg-black/60 backdrop-blur-sm`) when search is open.
- **Non-Goals:**
  - Modifying Go backend database schemas or running YouTube API quotas.

## 3. Architecture & Changes

1. **`frontend/lib/youtube.js` (new):**
   - `findYouTubeTrailer(title, year, mediaType)` with 3s timeout: fetches YouTube search results page for `"<title> <year> official trailer"`, extracts the first 11-character `videoId` from `ytInitialData`, and returns `https://www.youtube.com/watch?v=<id>` (or `null` on error/timeout).
   - Unit-tested in `frontend/lib/__tests__/youtube.test.mjs` with mocked `fetch`.
2. **`frontend/app/api/featured/route.js` (modify):**
   - For each `heroSlides` item missing `trailer_url`, resolve via `findYouTubeTrailer` in parallel (`Promise.all`) before caching `cachedFeatured` (1h TTL).
3. **`frontend/components/HeroSection.jsx` (modify):**
   - Poster delay before showing YouTube iframe: `2000ms` (2 seconds).
   - Auto-advance timer: `32000ms` (2s poster + 30s trailer) when active slide has a valid `ytId`, or `10000ms` if no trailer is available.
4. **`frontend/components/Navbar.jsx` (modify):**
   - Replace invalid `bg-[#0c0d12]/98` with `bg-[#0c0d12]/[0.96] backdrop-blur-xl`.
   - Fix input wrapper (`bg-zinc-900/95` on the wrapper container, `bg-transparent` on `<input>` so `ghostText` remains visible).
   - Render a `fixed inset-0 bg-black/60 backdrop-blur-sm z-40` overlay behind the navbar when `isSearchOpen` is true (clicking closes search).

## 4. Verification Plan

- Unit tests: `cd frontend && npm test` (covering `findYouTubeTrailer` extraction & error fallback).
- Lint check: `cd frontend && npx next lint --file components/HeroSection.jsx --file components/Navbar.jsx --file app/api/featured/route.js --file lib/youtube.js`.
- Live browser/API check on `http://localhost:3000` and `GET /api/featured`.
