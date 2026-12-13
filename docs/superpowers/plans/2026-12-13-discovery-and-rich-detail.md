# Eksplorasi Katalog & Detail Film Kaya Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add genre/year/sort filtering to `/films` and `/series`, related-title recommendations backed by local MySQL genres, and rich TMDB cinema details (cast, director/creators, certification, auto YouTube trailer modal, collection badge) on `/film/[slug]` and `/series/[slug]`.

**Architecture:** Extend the existing Go catalog/series repositories, services, and handlers with `GET /genres`, whitelisted multi-criteria `sort`, and genre-overlap `/related` endpoints (zero DB migrations). Collapse `/api/tmdb` into a single `append_to_response` TMDB call with pure extraction helpers and a bounded cache. Build reusable Indonesian UI components (`CatalogFilterBar`, `CastCarousel`, `TrailerModal`, `RelatedMediaRow`) wired into catalog and detail pages.

**Tech Stack:** Go 1.x, chi/v5, MySQL 8 + go-sqlmock, Next.js 14 App Router, Tailwind CSS, `@phosphor-icons/react`, `node:test`.

**Spec:** `docs/superpowers/specs/2026-12-13-discovery-and-rich-detail-design.md` (read alongside this plan).

## Global Constraints

- Layering: `domain` ← `service` (`internal/service/ports.go`) ← `repository`/`handler` ← `router` ← `cmd/api`. No `net/http` or `database/sql` imports in `domain` or `service`.
- Zero DB migrations: reuse existing `films`, `series`, `genres`, `film_genres`, `series_genres`, and `user_media_logs` tables.
- SQL safety: `sort` MUST map through an explicit whitelist `switch`; never interpolate user input into `ORDER BY`.
- Cache headers: public read endpoints (`/genres`, `/related`) set `Cache-Control: public, max-age=300, stale-while-revalidate=600`.
- Client bundle safety (AGENTS.md Gotcha #2): NEVER import `frontend/lib/tmdb.js` from any `'use client'` component.
- Next.js 14 `<Suspense>` (AGENTS.md Gotcha #3): `/films` and `/series` now use `useSearchParams()`, so both MUST wrap their inner component in `<Suspense>`.
- Frontend Design System (AGENTS.md §5): 100% Indonesian user-facing copy, ground `#0b0c0f`, card surface `#14181c`, border `rgba(255,255,255,0.08)`, primary CTA `#e11d48` (`hover:bg-[#be123c]`), semantic `#f59e0b` (stars), `rounded-md`/`rounded-lg`, `@phosphor-icons/react` icons. Zero multi-stop gradients, neon glows, `blur-3xl`, or `hover:scale-*`.
- Verification commands (Windows PowerShell 5.1; use `;` not `&&`): `go test -race -count=1 ./...`, `cd frontend; npm test`, `cd frontend; npx next lint`, `cd frontend; npm run build`.

## Review Focus

1. **Changing a filter or sort while on page 3+ of `/films` or `/series` without resetting `page` to 1.** A filtered result with only 1 page would request `page=3` and render an empty state even though matches exist. Filter/sort updates MUST reset `page` to `1`. (Pinned by unit test in Task 4 + wired in Task 5.)
2. **A film/series with 0 genres in `film_genres`/`series_genres` hitting `/related`.** A naive `IN (...)` or `GROUP BY` query could produce invalid SQL or return 500; it MUST return `200 []` cleanly. (Pinned by repository/handler tests in Task 2.)
3. **Unknown or injected `sort` query param (e.g. `sort=DROP TABLE` or `sort=unknown`).** Both `/films` and `/series` MUST ignore unknown values and fall back to the default ordering without error. (Pinned by repository tests in Task 1.)
4. **TMDB returns a non-YouTube video (e.g., Vimeo) or only a Teaser, or fails/times out completely.** `extractYouTubeTrailerKey` MUST ignore non-YouTube sites, fall back `Official Trailer` → `Trailer` → `Teaser`, and `/api/tmdb` MUST return a safe fallback object with empty `cast: []`, `directors: []`, `trailerKey: null` so detail pages never crash. (Pinned by unit tests in Task 3.)
5. **Genre chip label vs slug mismatch on `/film/[slug]`** (e.g. `"Science Fiction"` → `science-fiction`, `"Sci-Fi & Fantasy"` → `sci-fi-fantasy`). Film detail DTO currently exposes genre names (`[]string`); clicking a genre chip MUST resolve to the canonical lowercase hyphenated slug matching `genres.slug` so `/films?genre=...` actually returns matches. (Pinned by unit test in Task 4 + verified in Task 7.)

---

### Task 1: Backend `GET /genres` & expanded `sort` on `/films` and `/series`

**Files:**
- Modify: `internal/domain/genre.go` (add `GenreWithCount`)
- Modify: `internal/service/ports.go` (add `ListGenres` to `FilmRepository`, add `Sort string` to `SeriesFilter`)
- Modify: `internal/service/catalog.go`, `internal/service/catalog_test.go`
- Modify: `internal/repository/film.go`, `internal/repository/film_test.go`
- Modify: `internal/repository/series.go`, `internal/repository/series_test.go`
- Modify: `internal/handler/catalog.go`, `internal/handler/catalog_test.go`
- Modify: `internal/handler/series.go`, `internal/handler/series_test.go`

**Interfaces:**
- Produces:
  ```go
  // internal/domain/genre.go
  type GenreWithCount struct {
  	Slug  string `json:"slug"`
  	Name  string `json:"name"`
  	Count int    `json:"count"`
  }

  // internal/service/ports.go
  // Add to FilmRepository:
  ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error)
  // Add to SeriesFilter:
  Sort string

  // internal/service/catalog.go
  func (s *CatalogService) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) // mediaType defaults to "film" unless "series"
  ```
- Sort whitelists (exact strings):
  - Films (`FilmStore.List`):
    - `""` or `"year"`: `ORDER BY f.release_year DESC, f.published_at DESC` (preserves existing `TestFilmStore_List` default contract)
    - `"recent"`: `ORDER BY f.published_at DESC, f.id DESC`
    - `"rating"`: `ORDER BY COALESCE(f.vote_average, 0) DESC, f.release_year DESC, f.id DESC`
    - `"popular"`: `ORDER BY (SELECT COUNT(*) FROM user_media_logs uml WHERE uml.media_type = 'film' AND uml.media_slug = f.slug AND (uml.watched = 1 OR uml.liked = 1)) DESC, COALESCE(f.vote_average, 0) DESC, f.id DESC`
    - `"title"`: `ORDER BY f.title ASC, f.id ASC`
    - Any other value → falls back to default (`ORDER BY f.release_year DESC, f.published_at DESC`). (Review Focus 3)
  - Series (`SeriesStore.List`):
    - `""` (default): `ORDER BY s.id DESC` (preserves existing `TestSeriesStore_List` default contract)
    - `"recent"`: `ORDER BY s.published_at DESC, s.id DESC`
    - `"year"`: `ORDER BY s.first_air_year DESC, s.id DESC`
    - `"rating"`: `ORDER BY COALESCE(s.vote_average, 0) DESC, s.first_air_year DESC, s.id DESC`
    - `"popular"`: `ORDER BY (SELECT COUNT(*) FROM user_media_logs uml WHERE uml.media_type = 'series' AND uml.media_slug = s.slug AND (uml.watched = 1 OR uml.liked = 1)) DESC, COALESCE(s.vote_average, 0) DESC, s.id DESC`
    - `"title"`: `ORDER BY s.title ASC, s.id ASC`
    - Any other value → falls back to default (`ORDER BY s.id DESC`). (Review Focus 3)
- Endpoint: `GET /genres?type=film|series` registered in `CatalogHandler.Routes`; sets `Cache-Control: public, max-age=300, stale-while-revalidate=600`; returns `200 []GenreWithCount` (non-nil `[]` when empty).
- `SeriesHandler.list`: reads `Sort: strings.TrimSpace(r.URL.Query().Get("sort"))` into `service.SeriesFilter`.

- [ ] **Step 1: Write failing tests**
  - `internal/repository/film_test.go`:
    - `TestFilmStore_ListGenres_FilmAndSeries`: verifies SQL joins `film_genres` + `films` (`licensed = 1 AND published_at <= NOW()`) for `"film"` and `series_genres` + `series` for `"series"`, returning `GenreWithCount` sorted by `g.name ASC`.
    - `TestFilmStore_List_SortModes`: tests `rating`, `popular`, `title`, and unknown `sort=invalid;DROP TABLE` falling back to default `f.release_year DESC`. (Review Focus 3)
  - `internal/repository/series_test.go`:
    - `TestSeriesStore_List_SortModes`: tests `year`, `rating`, `popular`, `title`, and unknown `sort=bad` falling back cleanly. (Review Focus 3)
  - `internal/handler/catalog_test.go`:
    - `TestCatalogHandler_ListGenres`: `GET /genres?type=film` returns `200`, JSON array `[{slug,name,count}]`, and `Cache-Control: public, max-age=300, stale-while-revalidate=600`.
  - Update any fake `FilmRepository` structs in `service/catalog_test.go`, `handler/catalog_test.go`, or other `*_test.go` files to implement `ListGenres`.

- [ ] **Step 2: Run tests to verify they fail.** Run: `go test -count=1 ./internal/repository/ ./internal/service/ ./internal/handler/`. Expected: FAIL (undefined `GenreWithCount` / `ListGenres` / `SeriesFilter.Sort`).

- [ ] **Step 3: Implement** `domain.GenreWithCount`, `FilmRepository.ListGenres`, `FilmStore.ListGenres`, `FilmStore.List` sort switch, `SeriesFilter.Sort`, `SeriesStore` sort switch, `CatalogService.ListGenres`, `CatalogHandler.genres`, and `SeriesHandler.list` sort parsing.

- [ ] **Step 4: Run tests to verify they pass.** Run: `go test -race -count=1 ./internal/domain/ ./internal/repository/ ./internal/service/ ./internal/handler/ ./internal/router/`. Expected: PASS.

- [ ] **Step 5: Commit.** `git add internal/domain/genre.go internal/service/ internal/repository/ internal/handler/; git commit -m "feat(catalog): add GET /genres and multi-criteria sorting for films and series"`

---

### Task 2: Backend `GET /films/{slug}/related` and `GET /series/{slug}/related`

**Files:**
- Modify: `internal/service/ports.go` (add `Related` to `FilmRepository` and `SeriesRepository`)
- Modify: `internal/service/catalog.go`, `internal/service/catalog_test.go`
- Modify: `internal/service/series.go`, `internal/service/series_test.go`
- Modify: `internal/repository/film.go`, `internal/repository/film_test.go`
- Modify: `internal/repository/series.go`, `internal/repository/series_test.go`
- Modify: `internal/handler/catalog.go`, `internal/handler/catalog_test.go`
- Modify: `internal/handler/series.go`, `internal/handler/series_test.go`

**Interfaces:**
- Produces:
  ```go
  // FilmRepository
  Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error)
  // SeriesRepository
  Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error)

  // CatalogService
  func (s *CatalogService) RelatedFilms(ctx context.Context, slug string, limit int) ([]FilmView, error) // ErrFilmNotFound if slug unknown; limit default 12, clamped 1..24
  // SeriesService
  func (s *SeriesService) RelatedSeries(ctx context.Context, slug string, limit int) ([]domain.Series, error) // ErrSeriesNotFound if slug unknown; limit default 12, clamped 1..24
  ```
- SQL pattern (`FilmStore.Related`):
  ```sql
  SELECT f.id, f.slug, f.title, f.synopsis, f.poster_url, f.trailer_url, f.stream_url,
         f.release_year, f.runtime_min, COALESCE(f.vote_average, 7.5), f.licensed, f.published_at
  FROM films f
  JOIN film_genres fg ON fg.film_id = f.id
  JOIN film_genres target ON target.genre_id = fg.genre_id AND target.film_id = ?
  WHERE f.id <> ? AND f.licensed = 1 AND f.published_at <= NOW()
  GROUP BY f.id
  ORDER BY COUNT(DISTINCT fg.genre_id) DESC, COALESCE(f.vote_average, 0) DESC, f.release_year DESC, f.id DESC
  LIMIT ?
  ```
  (Same pattern for `SeriesStore.Related` using `series_genres`, `s.first_air_year`, `s.id`.)
  Batch-load genres via `s.loadGenresForFilms` / `s.loadGenresForSeries` when `len(results) > 0` so related cards receive full genre metadata just like `List`.
  Notice: when target film has 0 rows in `film_genres`, the `INNER JOIN film_genres target` naturally returns 0 rows with valid SQL, and `Related` returns an empty non-nil slice `[]domain.Film{}` — zero risk of empty `IN ()` syntax error! (Review Focus 2)
- Endpoints:
  - `GET /films/{slug}/related?limit=12` in `CatalogHandler.Routes` → `404` on `ErrFilmNotFound`, `200` `[]filmResponse` with `Cache-Control: public, max-age=300, stale-while-revalidate=600`.
  - `GET /series/{slug}/related?limit=12` in `SeriesHandler.Routes` → `404` on `ErrSeriesNotFound`, `200` `[]domain.Series` (non-nil `[]`) with `Cache-Control: public, max-age=300, stale-while-revalidate=600`.

- [ ] **Step 1: Write failing tests**
  - `internal/repository/film_test.go`: `TestFilmStore_Related_ReturnsGenreMatches`, `TestFilmStore_Related_EmptyWhenNoGenres` (0 rows returned → `len(res) == 0`, `err == nil`, non-nil slice). (Review Focus 2)
  - `internal/repository/series_test.go`: `TestSeriesStore_Related_ReturnsGenreMatches`, `TestSeriesStore_Related_EmptyWhenNoGenres`. (Review Focus 2)
  - `internal/service/catalog_test.go`: `TestCatalogService_RelatedFilms_NotFound` (`ErrFilmNotFound`), `TestCatalogService_RelatedFilms_ClampsLimit`.
  - `internal/handler/catalog_test.go`: `TestCatalogHandler_Related_200And404` (checks `Cache-Control` and `404`).
  - `internal/handler/series_test.go`: `TestSeriesHandler_Related_200And404` (checks non-nil `[]` JSON when empty).
  - Update test fakes for `FilmRepository` and `SeriesRepository` across packages so `./...` compiles.

- [ ] **Step 2: Run tests to verify they fail.** Run: `go test -count=1 ./internal/repository/ ./internal/service/ ./internal/handler/`. Expected: FAIL.

- [ ] **Step 3: Implement** `Related` in `FilmStore`, `SeriesStore`, `CatalogService`, `SeriesService`, `CatalogHandler`, and `SeriesHandler`.

- [ ] **Step 4: Run full backend test suite.** Run: `go vet ./...; go test -race -count=1 ./...`. Expected: ALL packages PASS.

- [ ] **Step 5: Commit.** `git add internal/; git commit -m "feat(catalog): add related films and related series endpoints by genre overlap"`

---

### Task 3: Server-side `/api/tmdb` rich cinema metadata (single `append_to_response` call)

**Files:**
- Modify: `frontend/lib/tmdb.js`
- Modify: `frontend/app/api/tmdb/route.js`
- Modify: `frontend/lib/__tests__/tmdb.test.mjs`

**Interfaces:**
- Produces (exported from `frontend/lib/tmdb.js`, server-only!):
  ```js
  export async function getMediaDetailRich(type, id)
  // Movie: GET /movie/{id}?language=en-US&append_to_response=images,credits,videos,release_dates&include_image_language=en,null,id
  // TV:    GET /tv/{id}?language=en-US&append_to_response=images,credits,videos,content_ratings&include_image_language=en,null,id

  export function extractDirectors(detailData, type)       // → string[] (movie: crew where job==='Director'; tv: created_by[].name, fallback crew 'Executive Producer' max 3)
  export function extractTopCast(detailData, limit = 12)   // → Array<{ id, name, character, profileUrl }> (profileUrl = w185 or null)
  export function extractCertification(detailData, type)   // → string | null (priority: ID → US → first non-empty certification/rating)
  export function extractYouTubeTrailerKey(detailData)     // → string | null (site === 'YouTube' only; Official Trailer > Trailer > Teaser)
  export function extractCollection(detailData)            // → { id, name, posterUrl, backdropUrl } | null (from belongs_to_collection)
  ```
- `/api/tmdb` response shape (backward-compatible extension):
  ```json
  {
    "tmdbId": 123,
    "rating": 8.4,
    "voteCount": 1200,
    "tagline": "...",
    "logoUrl": "https://image.tmdb.org/t/p/original/...",
    "backdropUrl": "https://image.tmdb.org/t/p/original/...",
    "title": "...",
    "runtime": 145,
    "certification": "PG-13",
    "directors": ["Destin Daniel Cretton"],
    "cast": [{ "id": 1, "name": "Tom Holland", "character": "Peter Parker", "profileUrl": "https://..." }],
    "trailerKey": "abc123XYZ",
    "collection": { "id": 531241, "name": "Spider-Man (Avengers) Collection", "posterUrl": "...", "backdropUrl": "..." }
  }
  ```
- Bounded cache in `frontend/app/api/tmdb/route.js`: cap `cache` at `MAX_CACHE_ENTRIES = 500` (delete oldest key via `cache.keys().next().value` before inserting when full). Use `pickBestLogoUrl(detailData?.images?.logos)` so PNG logos are prioritized consistently with `/api/featured`.
- Fallback object on miss/error: `{ rating: null, tagline: '', logoUrl: null, backdropUrl: null, certification: null, directors: [], cast: [], trailerKey: null, collection: null }`. (Review Focus 4)

- [ ] **Step 1: Write failing unit tests** in `frontend/lib/__tests__/tmdb.test.mjs`:
  - `extractDirectors`: returns `Director` names for `movie` and `created_by` names for `tv`; handles empty/missing cleanly.
  - `extractTopCast`: caps at `limit`, maps `profile_path` to `w185` URL, leaves `null` when missing.
  - `extractCertification`: prefers `ID` over `US`, falls back to `US`, works for both `movie` (`release_dates`) and `tv` (`content_ratings`), returns `null` when absent.
  - `extractYouTubeTrailerKey`: ignores `Vimeo`, prefers `official: true` `Trailer` over unofficial `Trailer` over `Teaser`, returns `null` when none. (Review Focus 4)
  - `extractCollection`: maps `belongs_to_collection` and returns `null` when absent.

- [ ] **Step 2: Run tests to verify they fail.** Run: `cd frontend; npm test`. Expected: FAIL (exports not defined).

- [ ] **Step 3: Implement** helpers + `getMediaDetailRich` in `frontend/lib/tmdb.js`, and update `frontend/app/api/tmdb/route.js` to call `getMediaDetailRich` once, build the enriched payload, and enforce the 500-entry cache bound.

- [ ] **Step 4: Run tests to verify they pass.** Run: `cd frontend; npm test`. Expected: PASS.

- [ ] **Step 5: Commit.** `git add frontend/lib/tmdb.js frontend/app/api/tmdb/route.js frontend/lib/__tests__/tmdb.test.mjs; git commit -m "feat(tmdb): enrich /api/tmdb with cast, directors, certification, trailer, and collection in one call"`

---

### Task 4: Frontend API client & URL filter state helpers

**Files:**
- Modify: `frontend/lib/api.js`, `frontend/lib/__tests__/api.test.mjs`
- Create: `frontend/lib/catalogFilters.js`, `frontend/lib/__tests__/catalogFilters.test.mjs`

**Interfaces:**
- Produces (`frontend/lib/api.js`):
  ```js
  catalog.genres(type = 'film')                                          // GET /genres?type=...
  catalog.listWithPagination({ limit, page, genre, year_from, year_to, sort }) // passes year_from, year_to, genre, sort
  catalog.related(slug, limit = 12)                                      // GET /films/{slug}/related?limit=...
  series.listWithPagination({ limit, page, genre, year_from, year_to, sort, q }) // passes year_from, year_to, sort
  series.related(slug, limit = 12)                                       // GET /series/{slug}/related?limit=...
  ```
- Produces (`frontend/lib/catalogFilters.js`):
  ```js
  export const YEAR_PRESETS = [
    { id: '', label: 'Semua Tahun', yearFrom: '', yearTo: '' },
    { id: '2026', label: '2026', yearFrom: '2026', yearTo: '2026' },
    { id: '2025', label: '2025', yearFrom: '2025', yearTo: '2025' },
    { id: '2024', label: '2024', yearFrom: '2024', yearTo: '2024' },
    { id: '2020-2023', label: '2020–2023', yearFrom: '2020', yearTo: '2023' },
    { id: '2010s', label: '2010-an', yearFrom: '2010', yearTo: '2019' },
    { id: '2000s', label: '2000-an', yearFrom: '2000', yearTo: '2009' },
    { id: 'classic', label: 'Klasik (< 2000)', yearFrom: '', yearTo: '1999' },
  ];
  export const FILM_SORT_OPTIONS = [
    { value: '', label: 'Tahun Rilis Terbaru' },
    { value: 'recent', label: 'Baru Ditambahkan' },
    { value: 'rating', label: 'Rating Tertinggi' },
    { value: 'popular', label: 'Paling Populer' },
    { value: 'title', label: 'Judul A–Z' },
  ];
  export const SERIES_SORT_OPTIONS = [
    { value: '', label: 'Baru Ditambahkan' },
    { value: 'year', label: 'Tahun Rilis Terbaru' },
    { value: 'rating', label: 'Rating Tertinggi' },
    { value: 'popular', label: 'Paling Populer' },
    { value: 'title', label: 'Judul A–Z' },
  ];
  export function parseCatalogSearchParams(searchParams) // → { genre, yearPreset, yearFrom, yearTo, sort, page }
  export function buildCatalogQuery(nextState)           // → query string without empty defaults or page=1
  export function applyFilterPatch(currentState, patch)  // merges patch and resets page=1 unless patch explicitly sets page (Review Focus 1)
  export function genreNameToSlug(name)                  // "Science Fiction" → "science-fiction", "Sci-Fi & Fantasy" → "sci-fi-fantasy" (Review Focus 5)
  ```

- [ ] **Step 1: Write failing tests**
  - `frontend/lib/__tests__/catalogFilters.test.mjs`:
    - `applyFilterPatch` resets `page` from `4` to `1` when `genre`, `sort`, or `yearPreset` changes, while preserving explicit `{ page: 2 }`. (Review Focus 1)
    - `parseCatalogSearchParams` + `buildCatalogQuery` round-trip `genre`, `year_from`/`year_to`, `sort`, and `page` cleanly, omitting default `page=1`.
    - `genreNameToSlug`: `"Action"` → `"action"`, `"Science Fiction"` → `"science-fiction"`, `"Sci-Fi & Fantasy"` → `"sci-fi-fantasy"`, `"Action & Adventure"` → `"action-adventure"`. (Review Focus 5)
  - `frontend/lib/__tests__/api.test.mjs`:
    - `catalog.genres('series')` hits `/api/genres?type=series`.
    - `catalog.listWithPagination({ page: 2, genre: 'action', year_from: 2020, year_to: 2023, sort: 'rating' })` sends all 4 filter params.
    - `catalog.related('dune-2021', 8)` hits `/api/films/dune-2021/related?limit=8`.
    - `series.related('dark-2017', 8)` hits `/api/series/dark-2017/related?limit=8` and `series.listWithPagination` forwards `year_from`, `year_to`, `sort`.

- [ ] **Step 2: Run tests to verify they fail.** Run: `cd frontend; npm test`. Expected: FAIL.

- [ ] **Step 3: Implement** `frontend/lib/catalogFilters.js` and update `frontend/lib/api.js`.

- [ ] **Step 4: Run tests to verify they pass.** Run: `cd frontend; npm test`. Expected: PASS.

- [ ] **Step 5: Commit.** `git add frontend/lib/api.js frontend/lib/catalogFilters.js frontend/lib/__tests__/; git commit -m "feat(frontend): add catalog discovery API methods and URL filter state helpers"`

---

### Task 5: Reusable `CatalogFilterBar` & filterable `/films` + `/series` catalog pages

**Files:**
- Create: `frontend/components/CatalogFilterBar.jsx`
- Modify: `frontend/app/films/page.js`
- Modify: `frontend/app/series/page.js`

**Interfaces:**
- Consumes: `catalog.genres`, `catalog.listWithPagination`, `series.listWithPagination`, `YEAR_PRESETS`, `FILM_SORT_OPTIONS`, `SERIES_SORT_OPTIONS`, `parseCatalogSearchParams`, `buildCatalogQuery`, `applyFilterPatch`.
- Produces:
  ```jsx
  <CatalogFilterBar
    genres={genres}             // [{ slug, name, count }]
    selectedGenre={state.genre}
    selectedYearPreset={state.yearPreset}
    selectedSort={state.sort}
    sortOptions={FILM_SORT_OPTIONS} // or SERIES_SORT_OPTIONS
    onGenreChange={(slug) => ...}
    onYearChange={(presetId) => ...}
    onSortChange={(sort) => ...}
    onReset={() => ...}
  />
  ```

- [ ] **Step 1: Build `frontend/components/CatalogFilterBar.jsx`**
  - Surface `#14181c` with `border border-white/[0.08] rounded-lg p-4 space-y-3.5`.
  - Top row: `SlidersHorizontal` icon + label `Filter & Urutkan`, year `<select>` (`aria-label="Filter tahun rilis"`), sort `<select>` (`aria-label="Urutkan katalog"`), and `Reset Filter` button (`X` icon) shown only when `selectedGenre || selectedYearPreset || selectedSort`.
  - Bottom row: horizontally scrollable genre pills (`scrollbar-hide`, `Semua` + each genre with count badge) where active pill uses `bg-[#e11d48] text-white border-[#e11d48]` and inactive uses `bg-[#0b0c0f]/70 border-white/[0.08] text-zinc-300 hover:text-white hover:bg-white/[0.06]`.

- [ ] **Step 2: Wire into `frontend/app/films/page.js` & `frontend/app/series/page.js`**
  - Wrap inner component using `useSearchParams()` in `<Suspense fallback={...}>` (AGENTS.md Gotcha #3!).
  - Load genre options once via `catalog.genres('film')` / `catalog.genres('series')`.
  - Pass `{ limit, page: state.page, genre: state.genre, year_from: state.yearFrom, year_to: state.yearTo, sort: state.sort }` into `catalog.listWithPagination` / `series.listWithPagination`.
  - Sync state changes via `router.replace(qs ? '/films?' + qs : '/films', { scroll: false })` using `applyFilterPatch` so changing any filter or sort resets `page` to `1` (Review Focus 1).
  - Unify `/films` background from `bg-black` to `bg-[#0b0c0f]`.
  - Empty state when filtered: `Tidak ada film yang cocok dengan filter ini.` + `Reset Filter` crimson CTA button.

- [ ] **Step 3: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: 0 lint errors/warnings, build succeeds (verifies `<Suspense>` boundaries on `/films` and `/series`!).

- [ ] **Step 4: Commit.** `git add frontend/components/CatalogFilterBar.jsx frontend/app/films/page.js frontend/app/series/page.js; git commit -m "feat(frontend): add genre, year, and sort filters to /films and /series"`

---

### Task 6: Rich detail components (`CastCarousel`, `TrailerModal`, `RelatedMediaRow`)

**Files:**
- Create: `frontend/components/detail/CastCarousel.jsx`
- Create: `frontend/components/detail/TrailerModal.jsx`
- Create: `frontend/components/detail/RelatedMediaRow.jsx`

**Interfaces:**
- Produces:
  ```jsx
  // CastCarousel.jsx
  export default function CastCarousel({ cast = [], directors = [], mediaType = 'film' })
  // Renders nothing when cast.length === 0. Heading: "Pemeran Utama". Horizontal scroll cards (w-[128px] sm:w-[140px]) with aspect-[2/3] portrait photo (next/image unoptimized) or crisp dark initials fallback, actor name, and character name.

  // TrailerModal.jsx
  export default function TrailerModal({ isOpen, onClose, title, youtubeKey, embedUrl })
  // Builds safe YouTube embed URL from youtubeKey (`https://www.youtube-nocookie.com/embed/${youtubeKey}?autoplay=1&rel=0`) or falls back to embedUrl. Handles Escape key, backdrop click, body scroll lock, role="dialog" aria-modal="true", close button with aria-label="Tutup trailer".

  // RelatedMediaRow.jsx
  export default function RelatedMediaRow({ mediaType = 'film', items = [], loading = false, collection = null })
  // Renders nothing when !loading && items.length === 0. Section heading: mediaType === 'series' ? 'Serial Serupa' : 'Film Serupa' with crimson accent bar matching CommunityReviewsSection. Reuses FilmCard / SeriesCard in a 2→6 col responsive grid (or horizontal row on mobile). If collection?.name exists, shows a compact franchise pill ("Bagian dari koleksi: {collection.name}").
  ```

- [ ] **Step 1: Implement `CastCarousel.jsx`, `TrailerModal.jsx`, and `RelatedMediaRow.jsx`** strictly following AGENTS.md §5 (100% Indonesian, `#14181c` cards, `border-white/[0.08]`, `#e11d48` accent, `@phosphor-icons/react`, zero gradients/glows/hover-scaling, zero imports of `tmdb.js`).

- [ ] **Step 2: Verify.** Run: `cd frontend; npx next lint`. Expected: 0 warnings/errors.

- [ ] **Step 3: Commit.** `git add frontend/components/detail/; git commit -m "feat(frontend): add CastCarousel, TrailerModal, and RelatedMediaRow components"`

---

### Task 7: Wire Rich Details, Clickable Genres, Trailer Modal & Related Row into `/film/[slug]` & `/series/[slug]`

**Files:**
- Modify: `frontend/app/film/[slug]/page.js`
- Modify: `frontend/app/series/[slug]/page.js`

**Interfaces:**
- Consumes: `catalog.related`, `series.related`, `genreNameToSlug`, `CastCarousel`, `TrailerModal`, `RelatedMediaRow`, enriched `/api/tmdb` payload (`certification`, `directors`, `cast`, `trailerKey`, `collection`, `runtime`).

- [ ] **Step 1: Update `frontend/app/film/[slug]/page.js`**
  - Fetch `catalog.related(slug, 12)` in parallel (non-blocking, catches errors silently to `[]`).
  - Keep the full-bleed cinema hero & symmetrical 2-column layout intact!
  - In the hero metadata row: add `tmdb?.certification` pill (`border border-white/20 px-1.5 py-0.5 rounded text-[11px] text-zinc-200`) and use `film.runtime_min || tmdb?.runtime` for duration.
  - Beneath tagline (or title): show `Disutradarai oleh` + `tmdb.directors.join(', ')` when `tmdb?.directors?.length > 0`.
  - Turn every genre chip into a clickable `<Link href={`/films?genre=${encodeURIComponent(genreNameToSlug(genre))}`}>` with subtle `hover:border-[#e11d48]/50 hover:text-white transition-colors`. (Review Focus 5)
  - Add a `Trailer` button (when `tmdb?.trailerKey || film.trailer_url` exists) alongside `Daftar` and `Bagikan` (3-col button row `grid-cols-3` when trailer available, else `grid-cols-2`) opening `<TrailerModal />`.
  - Keep the lower embedded Trailer section only when a trailer URL is resolved (`tmdb?.trailerKey` → `youtube-nocookie.com/embed/...` or `film.trailer_url`).
  - Page section order below Hero:
    1. `<CastCarousel cast={tmdb?.cast} directors={tmdb?.directors} mediaType="film" />`
    2. `<CommunityReviewsSection ... />`
    3. `<RelatedMediaRow mediaType="film" items={relatedFilms} loading={relatedLoading} collection={tmdb?.collection} />`

- [ ] **Step 2: Update `frontend/app/series/[slug]/page.js`**
  - Fetch `series.related(slug, 12)` in parallel (non-blocking, catches errors silently to `[]`).
  - Add `tmdb` state (currently absent in `series/[slug]/page.js`) and fetch `/api/tmdb?title=${encodeURIComponent(data.title)}&year=${data.first_air_year || ''}&type=series` non-blockingly when `seriesData` loads, to hydrate `certification`, `directors` (displayed as `Kreator: ...`), `cast`, `trailerKey`, optional `tmdb?.logoUrl`, and `seriesData.backdrop_path || tmdb?.backdropUrl` fallback.
  - Turn every genre chip into `<Link href={`/series?genre=${encodeURIComponent(g.slug || genreNameToSlug(g.Name || g.name))}`}>` with hover styling matching `/film/[slug]`.
  - Add `Trailer` button opening `<TrailerModal />` when `tmdb?.trailerKey || seriesData.trailer_url` exists.
  - Render `<CastCarousel mediaType="series" cast={tmdb?.cast} directors={tmdb?.directors} />` and `<RelatedMediaRow mediaType="series" items={relatedSeries} loading={relatedLoading} />` cleanly around the Episodes & Community sections.

- [ ] **Step 3: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: all tests pass, 0 lint errors/warnings, build succeeds cleanly.

- [ ] **Step 4: Commit.** `git add "frontend/app/film/[slug]/page.js" "frontend/app/series/[slug]/page.js"; git commit -m "feat(frontend): enrich film and series detail pages with cast, trailer modal, clickable genres, and related titles"`

---

### Task 8: Docs & Final Automated Verification

**Files:**
- Modify: `AGENTS.md` (§2/§4 catalog endpoints `/genres`, `/films/{slug}/related`, `/series/{slug}/related`, extended `sort` modes, enriched `/api/tmdb` response, `CatalogFilterBar` & `components/detail/`)

- [ ] **Step 1: Update `AGENTS.md`** concisely to reflect the new catalog/related endpoints and detail components.
- [ ] **Step 2: Run full automated verification suite.**
  - Run: `go vet ./...; go test -race -count=1 ./...`
  - Run: `cd frontend; npm test; npx next lint; npm run build`
  - Expected: 100% PASS, 0 lint warnings/errors, production Next.js build green.
- [ ] **Step 3: Commit.** `git add AGENTS.md; git commit -m "docs: document catalog discovery endpoints and rich detail components in AGENTS.md"`
