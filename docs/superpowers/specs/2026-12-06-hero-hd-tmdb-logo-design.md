# Hero HD Backdrop & Official TMDB Title Logo Design (Option 1)

**Date:** 2026-12-06  
**Status:** Draft — Awaiting Approval

## 1. Intent & Why

Match the cinematic visual quality of the IDLIX hero banner reference (`CLAYFACE`): razor-sharp full-HD/4K backdrop photography, italic tagline, official transparent PNG movie/series title logo (`logoUrl`), crisp metadata row, and clean solid `Tonton` CTA—powered reliably by the official TMDB API (Option 1).

## 2. Changes

1. **`frontend/lib/tmdb.js`:**
   - Add `upgradeTMDBImageUrl(url, size = 'original')` to upgrade `/t/p/w500/` or `/t/p/w780/` URLs to `/t/p/original/`.
   - Add `getMediaVideos(type, id)` to fetch official YouTube trailers directly from TMDB `/${type}/${id}/videos` when `TMDB_API_KEYS` is configured.
2. **`frontend/app/api/featured/route.js`:**
   - Upgrade all `heroSlides` `backdropUrl` values to `/original/` resolution.
   - Enrich both **films** and **series** in `heroSlides` with TMDB `logoUrl` (PNG title logo from `getMediaImages`, preferring `en` / `null` aspect-wide logos), `tagline`, `overview`, `/original` `backdropUrl`, and official YouTube trailer (via `getMediaVideos`, falling back to `findYouTubeTrailer`).
   - Add `searchMedia` lookup for local series/films that don't yet have a `tmdbId`.
3. **`frontend/components/HeroSection.jsx`:**
   - Prioritize `upgradeTMDBImageUrl(tmdbBackdrop, 'original')` as the Hero Layer 1 background instead of overwriting it with low-res YouTube thumbnails before trailer playback starts.
   - Polish visual styling to match the reference:
     - Full-clarity HD backdrop (`opacity-100` with subtle left & bottom dark vignettes so the right/center imagery stays vivid).
     - Solid crimson `FILM` / indigo `SERIAL TV` badge, italic tagline, prominent official PNG title logo (`max-h-24 sm:max-h-32 max-w-[320px] sm:max-w-[460px]`), clean metadata row, 3-line overview, and sleek `Tonton` CTA button (`rounded-lg bg-rose-600 hover:bg-rose-500`).
4. **Configuration (User Action):**
   - Set a real free TMDB v3 API key in `frontend/.env.local` (`TMDB_API_KEYS=<your_key>`).

## 3. Verification Plan
- Unit tests in `frontend/lib/__tests__/tmdb.test.mjs` covering `upgradeTMDBImageUrl`.
- `cd frontend && npm test && npx next lint --file lib/tmdb.js --file app/api/featured/route.js --file components/HeroSection.jsx && npm run build`.
