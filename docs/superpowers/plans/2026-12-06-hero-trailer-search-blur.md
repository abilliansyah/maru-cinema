# Hero YouTube Trailer Auto-Lookup & Search Blur Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Automatically resolve YouTube trailers for Hero Carousel slides (2s poster → 30s trailer → auto-next slide) and fix the transparent/unblurred search dropdown in `Navbar.jsx`.

**Architecture:** We add a server-side `findYouTubeTrailer` helper in `frontend/lib/youtube.js` invoked by `frontend/app/api/featured/route.js` when `trailer_url` is missing (cached in-memory for 1h), update `HeroSection.jsx` timing to `2000ms` poster delay + `32000ms` slide duration (`10000ms` when no trailer), and fix `Navbar.jsx` dropdown opacity (`bg-[#0c0d12]/[0.96] backdrop-blur-xl`), input wrapper background, and page backdrop (`z-40`).

**Tech Stack:** Next.js 14 (App Router), React 18, Tailwind CSS v3, `node --test`.

**Spec:** `docs/superpowers/specs/2026-12-06-hero-trailer-search-blur-design.md`

---

## Global Constraints

- Keep Go backend and MySQL schema untouched.
- Do not break existing `HeroSection` or `Navbar` props/interfaces.
- All frontend unit tests (`cd frontend && npm test`) and `next lint` on modified files must pass with exit code `0`.

## Review Focus

- **YouTube search timeout or HTML layout change:** `findYouTubeTrailer` must abort after 3 seconds and return `null` cleanly without crashing `/api/featured`.
- **Empty or invalid `title` passed to `findYouTubeTrailer`:** Must return `null` immediately without making an HTTP request.
- **Slide with no YouTube trailer (`ytId === null`):** `HeroSection` must auto-advance in `10000ms` instead of waiting `32000ms` on a static poster.
- **Manual slide click (`goTo(idx)`):** Must reset the timer cleanly so the newly selected slide gets its full `2s` poster + `30s` trailer window.
- **Search open when page is scrolled:** Clicking the `z-40` backdrop or outside `searchContainerRef` must close the search dropdown cleanly, and `ghostText` overlay must stay legible inside the search input.

---

### Task 1: YouTube Trailer Auto-Lookup Helper & `/api/featured` Integration

**Files:**
- Create: `frontend/lib/youtube.js`
- Create: `frontend/lib/__tests__/youtube.test.mjs`
- Modify: `frontend/app/api/featured/route.js:1-169`

**Interfaces:**
- Produces:
  - `export async function findYouTubeTrailer(title, year, mediaType = 'movie', fetchImpl = fetch)` in `frontend/lib/youtube.js` returning `string | null` (`https://www.youtube.com/watch?v=<11-char-id>` or `null`).

- [ ] **Step 1: Write failing unit tests in `frontend/lib/__tests__/youtube.test.mjs`**

Test using `node:test` and `node:assert/strict` with mocked `fetchImpl`:
1. Empty/whitespace title returns `null` without calling `fetchImpl`.
2. Valid YouTube HTML containing `"videoId":"dQw4w9WgXcQ"` returns `"https://www.youtube.com/watch?v=dQw4w9WgXcQ"`.
3. Non-OK HTTP status or network error/abort returns `null` gracefully.

- [ ] **Step 2: Run test to verify failure**

Run: `cd frontend; npm test`
Expected: FAIL (`Cannot find module '../youtube.js'`).

- [ ] **Step 3: Implement `frontend/lib/youtube.js` and wire into `frontend/app/api/featured/route.js`**

- In `frontend/lib/youtube.js`, implement `findYouTubeTrailer` with `AbortController` (3000ms timeout), User-Agent header, and regex `/\"videoId\":\"([a-zA-Z0-9_-]{11})\"/`.
- In `frontend/app/api/featured/route.js`, for the top `heroSlides` (`matchedItems.slice(0, 8)`), resolve missing `trailer_url` in parallel via `Promise.all` calling `findYouTubeTrailer(item.title, item.release_year || item.first_air_year, item.type)` before caching `cachedFeatured`.

- [ ] **Step 4: Run tests & lint**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint --file lib/youtube.js --file app/api/featured/route.js }`
Expected: All tests PASS and `No ESLint warnings or errors`.

- [ ] **Step 5: Commit**

```bash
git add frontend/lib/youtube.js frontend/lib/__tests__/youtube.test.mjs frontend/app/api/featured/route.js
git commit -m "feat(frontend): auto-resolve missing YouTube trailers in /api/featured"
```

---

### Task 2: Hero Carousel Timing (2s Poster + 30s Trailer) & Navbar Search Blur Fix

**Files:**
- Modify: `frontend/components/HeroSection.jsx:53-68,269-286`
- Modify: `frontend/components/Navbar.jsx:131-141,182-233`

**Interfaces:**
- Preserves existing props on `HeroSection({ initialSlides = [] })` and `Navbar()`.

- [ ] **Step 1: Update `frontend/components/HeroSection.jsx`**

- In `HeroSlide`, change poster-to-video timeout from `2500` to `2000` (2 seconds poster).
- In `HeroSection`, compute active slide's `hasTrailer = Boolean(extractYouTubeId(slides[current]?.trailer_url))`, and set auto-advance duration to `32000` (2s poster + 30s trailer) when `hasTrailer` is true, or `10000` when false. Reset timer cleanly whenever `current`, `slides.length`, or `hasTrailer` changes.

- [ ] **Step 2: Update `frontend/components/Navbar.jsx`**

- Render a full-screen dimmed/blurred backdrop right before `<nav>` when `isSearchOpen` is true:
  ```jsx
  {isSearchOpen && (
    <div
      aria-hidden="true"
      onClick={() => setIsSearchOpen(false)}
      className="fixed inset-0 bg-black/60 backdrop-blur-sm z-40 transition-opacity duration-200"
    />
  )}
  ```
- Move `bg-zinc-900/95` onto the input wrapper `<div className="relative flex items-center bg-zinc-900/95 rounded-full ...">` and keep `<input>` `bg-transparent` so `ghostText` stays visible and the input background is never washed out.
- Replace invalid `bg-[#0c0d12]/98` on the search dropdown with `bg-[#0c0d12]/[0.96] backdrop-blur-xl`.

- [ ] **Step 3: Run lint & unit tests**

Run: `cd frontend; npm test; if ($LASTEXITCODE -eq 0) { npx next lint --file components/HeroSection.jsx --file components/Navbar.jsx }`
Expected: All tests PASS and `No ESLint warnings or errors`.

- [ ] **Step 4: Commit**

```bash
git add frontend/components/HeroSection.jsx frontend/components/Navbar.jsx
git commit -m "fix(frontend): set 2s+30s hero trailer timing and fix search dropdown blur"
```
