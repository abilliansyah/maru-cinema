# Series Player Settings & Cast/Director/Collection Explore Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add full quality/subtitle/speed/PiP settings parity to the TV series episode player and connect cast, director/creator, and franchise/collection links to a new `/explore` page matched against MARU's local catalog.

**Architecture:** Extract pure TMDB credit/collection normalization and local-catalog matching into `frontend/lib/exploreHelpers.js` (unit-tested with `node --test`), expose server-side TMDB fetching via `/api/tmdb-explore` (keeping `lib/tmdb.js` server-only), wire the Settings popover + PiP into `frontend/app/series/[slug]/page.js`, and build `/explore` + clickable detail links.

**Tech Stack:** Next.js 14 App Router, React, Tailwind CSS, `@phosphor-icons/react`, `hls.js`, Node test runner (`node --test`).

**Spec:** `docs/superpowers/specs/2026-12-15-series-player-settings-and-explore-design.md`

## Global Constraints

- **Client bundle safety:** NEVER import `frontend/lib/tmdb.js` from any `'use client'` file. Only `frontend/app/api/tmdb-explore/route.js` imports `lib/tmdb.js`.
- **Next.js 14 `useSearchParams()`:** `frontend/app/explore/page.js` MUST wrap its inner component in `<Suspense>` or `npm run build` will fail.
- **100% Indonesian UI copy & MARU design system:** Ground `#0b0c0f`, surface `#14181c`, border `rgba(255,255,255,0.08)`, primary CTA `#e11d48`, Phosphor icons only (no emojis, no rainbow gradients, no neon shadows, no bouncy `hover:scale-105`).
- **Shared quality logic:** Reuse `getSortedQualityLevels`, `formatLevelMenuLabel`, and `classifyResolution` from `frontend/lib/hlsQuality.js` in `series/[slug]/page.js` (zero duplicate label logic).
- **Windows PowerShell 5.1:** Chain commands with `;` (never `&&`).

## Review Focus

1. **Mutually exclusive popovers in series player:** Opening Settings (`Gear`) must close `showSubtitleMenu`, and opening `CC` must close `showSettings` (also reset `settingsTab` to `'main'` when closing). Pinned in Task 3.
2. **Director/creator lookup by name vs cast by TMDB ID:** `CastCarousel` links cast by `person.id` + `name`, while `directors` (strings) link by `name` + `role=crew`. `getPersonExploreData` must handle missing `personId` cleanly by searching `/search/person`. Pinned in Task 2 & Task 4.
3. **Deduplicating multi-credit people:** An actor/director appearing in multiple roles on the same movie/series in `combined_credits` must be deduplicated by `mediaType + tmdbId` with combined role labels. Pinned in Task 1.
4. **False-positive title matching:** Matching `"Spider-Man"` from TMDB against local catalog must require normalized exact title match (or year tolerance `±1` when years exist) so unrelated sequels aren't mismatched. Pinned in Task 1.
5. **Bounded concurrency on `/explore` catalog matching:** Matching up to 24 TMDB items against Go `/search` & `/series` must run in small batches (e.g. concurrency 4) and clean up on unmount (`active` flag) without hammering the API. Pinned in Task 4.

---

### Task 1: Pure `frontend/lib/exploreHelpers.js` & Unit Tests

**Files:**
- Create: `frontend/lib/exploreHelpers.js`
- Create: `frontend/lib/__tests__/exploreHelpers.test.mjs`

**Interfaces:**
- Produces in `frontend/lib/exploreHelpers.js`:
  - `export function normalizeTitleForMatch(title)` → `string`
  - `export function extractPersonCredits(personData, roleFilter = 'all', limit = 24)` → `Array<{ tmdbId, mediaType, title, year, posterUrl, voteAverage, roleLabel }>`
  - `export function extractCollectionParts(collectionData)` → `Array<{ tmdbId, mediaType, title, year, posterUrl, voteAverage, overview }>`
  - `export function matchExploreItemToCatalog(tmdbItem, localCandidates)` → `{ ...tmdbItem, availableInCatalog: boolean, localItem: object | null }`

- [ ] **Step 1: Write failing unit tests in `frontend/lib/__tests__/exploreHelpers.test.mjs`**

Test cases:
- `normalizeTitleForMatch`: strips punctuation, collapses whitespace, lowercases (`"Spider-Man: Brand New Day"` → `"spider man brand new day"`).
- `extractPersonCredits`:
  - `roleFilter === 'crew'` prioritizes `Director` / `Creator` / `Executive Producer` credits and merges duplicate `mediaType + id` entries.
  - `roleFilter === 'cast'` extracts cast credits, maps `tv` → `'series'` and `movie` → `'film'`, sorts by popularity/release year descending, and caps at `limit`.
- `extractCollectionParts`:
  - sorts parts chronologically by `release_date` ascending (entries without date last), maps `poster_path` to TMDB `w500` URL.
- `matchExploreItemToCatalog`:
  - matches normalized title + year (`±1`) to local film/series candidate and returns `availableInCatalog: true, localItem`.
  - rejects mismatched year when another year is clearly different (`2002` vs `2026`), returning `availableInCatalog: false, localItem: null`.

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend; node --test lib/__tests__/exploreHelpers.test.mjs`
Expected: FAIL (`Cannot find module '../exploreHelpers.js'`).

- [ ] **Step 3: Implement `frontend/lib/exploreHelpers.js`**

Implement the 4 pure exported functions cleanly using `https://image.tmdb.org/t/p/w500` for poster URLs.

- [ ] **Step 4: Run frontend unit tests**

Run: `cd frontend; npm test`
Expected: PASS across all suites including `exploreHelpers.test.mjs`.

- [ ] **Step 5: Commit**

```powershell
git add frontend/lib/exploreHelpers.js frontend/lib/__tests__/exploreHelpers.test.mjs
git commit -m "feat(explore): add pure TMDB credit/collection and catalog matching helpers"
```

---

### Task 2: Server TMDB Explore Fetchers & `/api/tmdb-explore` Route

**Files:**
- Modify: `frontend/lib/tmdb.js`
- Create: `frontend/app/api/tmdb-explore/route.js`

**Interfaces:**
- Consumes: `fetchTMDB`, `TMDB_IMAGE_BASE_URL` in `frontend/lib/tmdb.js`, `extractPersonCredits`, `extractCollectionParts` from `@/lib/exploreHelpers`
- Produces in `frontend/lib/tmdb.js`:
  - `export async function getPersonExploreData(personId, queryName, roleFilter = 'all')`
  - `export async function getCollectionExploreData(collectionId)`
- Produces HTTP endpoint:
  - `GET /api/tmdb-explore?kind=person&id=...&name=...&role=cast|crew`
  - `GET /api/tmdb-explore?kind=collection&id=...&name=...`

- [ ] **Step 1: Add `getPersonExploreData` and `getCollectionExploreData` to `frontend/lib/tmdb.js`**

- `getPersonExploreData(personId, queryName, roleFilter)`:
  - Resolve `resolvedId`: if `personId` is positive integer, use it; otherwise query `/search/person` with `queryName` and pick `results[0]?.id`. Return `null` if not found.
  - Fetch `/person/${resolvedId}` with `{ append_to_response: 'combined_credits', language: 'en-US' }`.
  - Return `{ kind: 'person', id: person.id, title: person.name, subtitle: roleFilter === 'crew' ? 'Sutradara & Kreator' : 'Pemeran', biography: person.biography || '', imageUrl: person.profile_path ? `${TMDB_IMAGE_BASE_URL}/w500${person.profile_path}` : null, backdropUrl: null, items: extractPersonCredits(person, roleFilter, 24) }`.
- `getCollectionExploreData(collectionId)`:
  - Fetch `/collection/${collectionId}` with `{ language: 'en-US' }`.
  - Return `{ kind: 'collection', id: col.id, title: col.name, subtitle: 'Koleksi Franchise', biography: col.overview || '', imageUrl: col.poster_path ? `${TMDB_IMAGE_BASE_URL}/w500${col.poster_path}` : null, backdropUrl: col.backdrop_path ? `${TMDB_IMAGE_BASE_URL}/original${col.backdrop_path}` : null, items: extractCollectionParts(col) }`.

- [ ] **Step 2: Create `frontend/app/api/tmdb-explore/route.js`**

- Validate `kind` (`'person'` | `'collection'`). For `'person'`, require `id` or `name`; for `'collection'`, require numeric `id`. Return `400` on invalid/missing params.
- Bounded in-memory `Map` cache (`MAX_CACHE_ENTRIES = 300`).
- Wrap TMDB call in `try/catch`, returning `200` with fallback payload `{ kind, title: name || '', subtitle: '', biography: '', imageUrl: null, backdropUrl: null, items: [] }` on upstream failure so UI degrades gracefully.

- [ ] **Step 3: Verify lint**

Run: `cd frontend; npx next lint`
Expected: 0 warnings/errors.

- [ ] **Step 4: Commit**

```powershell
git add frontend/lib/tmdb.js frontend/app/api/tmdb-explore/route.js
git commit -m "feat(api): add /api/tmdb-explore route for person credits and collections"
```

---

### Task 3: Series Player Settings Popover & PiP Parity (`/series/[slug]`)

**Files:**
- Modify: `frontend/app/series/[slug]/page.js`

**Interfaces:**
- Consumes: `classifyResolution`, `getSortedQualityLevels`, `formatLevelMenuLabel` from `@/lib/hlsQuality`

- [ ] **Step 1: Add Settings handlers & PiP to `frontend/app/series/[slug]/page.js`**

- Import `getSortedQualityLevels`, `formatLevelMenuLabel` from `@/lib/hlsQuality` alongside existing `classifyResolution` and `pickHighestQualityLevelIndex`.
- Add `handleQualityChange(levelIdx)`, `handleSpeedChange(rate)`, and `togglePiP()`.
- Ensure toggling `showSubtitleMenu` closes `showSettings` (`setShowSettings(false)`) and toggling `showSettings` resets `settingsTab` to `'main'` and closes `showSubtitleMenu`.

- [ ] **Step 2: Render Gear Settings Popover & PiP button in the bottom controller bar**

- Place the Gear button + popover right after the `CC` subtitle button and before Mute/Fullscreen:
  - `main` tab: `Kualitas Resolusi`, `Subtitle`, `Kecepatan Putar`
  - `quality` tab: `getSortedQualityLevels(levels)` + `Otomatis (Adaptif)` (`-1`)
  - `subtitles` tab: `Nonaktifkan`, `Bahasa Indonesia`, extra subtitles
  - `speed` tab: `[0.5, 0.75, 1, 1.25, 1.5, 2]`
- Style strictly with MARU tokens (`bg-[#14181c] border border-white/[0.08] rounded-lg`, active accent `#e11d48`).
- Add `PictureInPicture` button (`hidden sm:inline-flex`).

- [ ] **Step 3: Verify lint & tests**

Run: `cd frontend; npm test; npx next lint`
Expected: PASS, 0 lint warnings/errors.

- [ ] **Step 4: Commit**

```powershell
git add "frontend/app/series/[slug]/page.js"
git commit -m "feat(series): add quality, subtitle, speed, and PiP settings to episode player"
```

---

### Task 4: Clickable Cast/Director/Collection Links & `/explore` Page + Full Verification

**Files:**
- Modify: `frontend/components/detail/CastCarousel.jsx`
- Modify: `frontend/components/detail/RelatedMediaRow.jsx`
- Modify: `frontend/app/film/[slug]/page.js`
- Modify: `frontend/app/series/[slug]/page.js`
- Create: `frontend/app/explore/page.js`

**Interfaces:**
- Consumes: `GET /api/tmdb-explore`, `catalog.search`, `series.list`, `matchExploreItemToCatalog` from `@/lib/exploreHelpers`, `FilmCard`, `SeriesCard`

- [ ] **Step 1: Make Cast, Directors/Creators, and Collection clickable links**

- `frontend/components/detail/CastCarousel.jsx`:
  - Wrap each cast card in `<Link href={`/explore?kind=person&${person.id ? `id=${encodeURIComponent(person.id)}&` : ''}name=${encodeURIComponent(name)}&role=cast`}>` with subtle `hover:border-[#e11d48]/50 transition-colors`.
  - Render each name in `directorList` as `<Link href={`/explore?kind=person&name=${encodeURIComponent(name)}&role=crew`} className="text-zinc-200 hover:text-white underline decoration-white/20 hover:decoration-[#e11d48] underline-offset-4 transition-colors">`.
- `frontend/app/film/[slug]/page.js` & `frontend/app/series/[slug]/page.js`:
  - Render each director/creator name in the hero credit line as `<Link href={`/explore?kind=person&name=${encodeURIComponent(name)}&role=crew`}>` (comma-separated).
- `frontend/components/detail/RelatedMediaRow.jsx`:
  - Render `collection` badge as `<Link href={`/explore?kind=collection&id=${encodeURIComponent(collection.id)}&name=${encodeURIComponent(collection.name)}`}>` with `hover:border-[#e11d48]/50 hover:text-white transition-colors`.

- [ ] **Step 2: Create `frontend/app/explore/page.js`**

- Wrap `ExploreContent` in `<Suspense fallback={...}>` for Next.js 14 `useSearchParams()`.
- Fetch `/api/tmdb-explore?...` using `kind`, `id`, `name`, `role` query params.
- For returned `items`, run bounded-concurrency (batch size 4) lookup against `catalog.search(item.title)` (for `film`) or `series.list({ q: item.title, limit: 8 })` (for `series`) and apply `matchExploreItemToCatalog`.
- Render:
  - Compact MARU hero header (`#14181c` card / `#0b0c0f` ground) with portrait/poster, title, subtitle badge, biography/overview (`line-clamp-3` with expand toggle if long), and count of available MARU titles.
  - **Tersedia di MARU** grid (`FilmCard` / `SeriesCard`) when matches > 0 (or clean empty state if 0 titles in MARU yet).
  - **Daftar Lengkap di TMDB (Belum di Katalog MARU)** muted grid below for unmatched titles so franchise order & full filmography remain visible.

- [ ] **Step 3: Full Verification**

Run:
```powershell
cd frontend; npm test
cd frontend; npx next lint
cd frontend; npm run build
```
Expected: All unit tests PASS, `next lint` 0 warnings/errors, `next build` builds `/explore` and `/api/tmdb-explore` cleanly.

- [ ] **Step 4: Commit**

```powershell
git add frontend/components/detail/CastCarousel.jsx frontend/components/detail/RelatedMediaRow.jsx "frontend/app/film/[slug]/page.js" "frontend/app/series/[slug]/page.js" frontend/app/explore/page.js
git commit -m "feat(explore): link cast, directors, and collections to /explore catalog matcher"
```
