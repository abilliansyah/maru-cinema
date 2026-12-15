# Hero HD Backdrop & Official TMDB Title Logo Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Upgrade the Hero Carousel to display razor-sharp `/original` TMDB backdrops, official transparent PNG title logos (`logoUrl`), italic taglines, official TMDB YouTube trailers, and refined IDLIX-style visual hierarchy for both films and TV series.

**Architecture:** Add `upgradeTMDBImageUrl` and `getMediaVideos` to `frontend/lib/tmdb.js`, enrich both film and series `heroSlides` in `frontend/app/api/featured/route.js` (with graceful fallback when `TMDB_API_KEYS` is not yet configured), and refine `frontend/components/HeroSection.jsx` so HD backdrops are never overwritten by YouTube thumbnails and visual styling matches the cinematic reference.

**Tech Stack:** Next.js 14 (App Router), React 18, Tailwind CSS v3, `node --test`.

**Spec:** `docs/superpowers/specs/2026-12-06-hero-hd-tmdb-logo-design.md`

---

## Global Constraints

- Preserve existing `HeroSection({ initialSlides = [] })` props and 2s poster + 30s trailer auto-advance behavior.
- Never crash `/api/featured` when `TMDB_API_KEYS` is missing or invalid—degrade gracefully to upgraded `/original` local DB backdrops + `findYouTubeTrailer`.
- All frontend unit tests (`cd frontend && npm test`), `next lint`, and `npm run build` must pass with exit code `0`.

## Review Focus

- **Non-TMDB URLs passed to `upgradeTMDBImageUrl`:** Must be returned unchanged (no broken URLs for YouTube or external CDN images).
- **TMDB `/images` returning multiple languages or SVG logos:** Prefer highest-voted PNG logo (`iso_639_1 === 'en'` first, then `null`, avoiding `.svg` if PNG exists) at `w500` or `original`.
- **Fallback series without `tmdbId`:** `searchMedia` lookup must be wrapped in `try/catch` so invalid TMDB keys still return upgraded `/original` local backdrops without failing `/api/featured`.
- **Backdrop image load failure:** `HeroSlide` `onError` must fall back cleanly from `/original` → `/w1280` → YouTube thumbnail without infinite loops.

---

### Task 1: TMDB Helpers (`upgradeTMDBImageUrl`, `getMediaVideos`) & `/api/featured` Enrichment

**Files:**
- Modify: `frontend/lib/tmdb.js`
- Modify: `frontend/lib/__tests__/tmdb.test.mjs`
- Modify: `frontend/app/api/featured/route.js`

**Interfaces:**
- Produces in `frontend/lib/tmdb.js`:
  - `export function upgradeTMDBImageUrl(url, size = 'original')`
  - `export async function getMediaVideos(type, id)`
  - `export function pickBestLogoUrl(logos)`

- [ ] **Step 1: Write failing unit tests in `frontend/lib/__tests__/tmdb.test.mjs`**

Test:
1. `upgradeTMDBImageUrl` upgrades `https://image.tmdb.org/t/p/w500/abc.jpg` and `/w780/abc.jpg` to `/original/abc.jpg`, and leaves non-TMDB / empty URLs untouched.
2. `pickBestLogoUrl` prefers English PNG logos over other languages/SVGs and returns `null` on empty input.

- [ ] **Step 2: Run test to verify failure**

Run: `cd frontend; npm test`
Expected: FAIL (`upgradeTMDBImageUrl` / `pickBestLogoUrl` not exported).

- [ ] **Step 3: Implement helpers in `frontend/lib/tmdb.js` and enrich `frontend/app/api/featured/route.js`**

- Add `upgradeTMDBImageUrl`, `pickBestLogoUrl`, and `getMediaVideos` to `frontend/lib/tmdb.js`.
- In `frontend/app/api/featured/route.js`:
  - Upgrade all `backdropUrl` values via `upgradeTMDBImageUrl(..., 'original')`.
  - For `heroSlides` items missing `logoUrl` or `tagline` (such as local series fallback), attempt `searchMedia` + `getMediaDetail` + `getMediaImages` + `getMediaVideos` inside `try/catch`.
  - For movies/series with TMDB videos, prefer official YouTube `Trailer` (`site === 'YouTube' && type === 'Trailer'`), falling back to `findYouTubeTrailer`.

- [ ] **Step 4: Run tests and lint**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint --file lib/tmdb.js --file app/api/featured/route.js }`
Expected: PASS with exit code `0`.

- [ ] **Step 5: Commit**

```bash
git add frontend/lib/tmdb.js frontend/lib/__tests__/tmdb.test.mjs frontend/app/api/featured/route.js
git commit -m "feat(tmdb): upgrade Hero backdrops to original HD and enrich series/films with official logos"
```

---

### Task 2: Cinematic Hero Visual Polish in `HeroSection.jsx`

**Files:**
- Modify: `frontend/components/HeroSection.jsx`

- [ ] **Step 1: Update `HeroSlide` in `frontend/components/HeroSection.jsx`**

- Always prefer `upgradeTMDBImageUrl(tmdbBackdrop, 'original')` as Layer 1 poster instead of replacing it with `img.youtube.com/vi/.../maxresdefault.jpg` (use YouTube thumbnail only if `tmdbBackdrop` is absent or fails to load).
- Update `onError` fallback chain: `/original/` → `/w1280/` → YouTube `maxresdefault.jpg` → `hqdefault.jpg`.
- Refine Hero visual styling to match the IDLIX `CLAYFACE` reference:
  - Full-clarity HD backdrop (`opacity-100` instead of `opacity-70`) with balanced left vignette (`from-[#07080b]/90 via-[#07080b]/45 to-transparent`) and bottom vignette (`from-[#07080b] via-[#07080b]/35 to-transparent`).
  - Solid crimson `FILM` / indigo `SERIAL TV` badge (`bg-rose-600 text-white` / `bg-indigo-600 text-white`).
  - Italic tagline (`italic text-slate-200/90 text-sm`).
  - Prominent official PNG title logo (`max-h-24 sm:max-h-32 max-w-[300px] sm:max-w-[460px] object-contain object-left drop-shadow-[0_6px_24px_rgba(0,0,0,0.85)]`).
  - Clean solid crimson `Tonton` CTA (`rounded-lg bg-rose-600 hover:bg-rose-500 px-6 py-3`) alongside mute/unmute button when trailer plays.

- [ ] **Step 2: Run tests, lint, and production build**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint --file components/HeroSection.jsx }; if ($LASTEXITCODE -eq 0) { npm run build }`
Expected: All tests PASS, 0 lint errors, `npm run build` exits with `0`.

- [ ] **Step 3: Commit**

```bash
git add frontend/components/HeroSection.jsx
git commit -m "style(hero): display full-HD original backdrops, prominent title logos, and refined IDLIX-style CTA"
```
