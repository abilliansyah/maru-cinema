# Binge-Watching Serial TV & Manajemen Riwayat Tontonan Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add per-episode TV series progress tracking (`0015` migration), watch-history deletion, a dedicated homepage `ContinueWatchingRow`, and full binge-watching UX (smart resume CTA, auto-save/resume, per-episode progress/completed badges, and 8s Auto-Next Episode overlay) on `/series/[slug]`.

**Architecture:** Extend `watch_history` with `season_number`/`episode_number` and add `series_episode_progress` via migration `0015`, keeping `watch_history` strictly independent from Letterboxd `user_media_logs`. Expose `DELETE /history/{mediaType}/{slug}` and `GET /history/series/{slug}` behind `RequireAuth` with `Cache-Control: private, no-store`. Add pure JS playback helpers (`seriesPlayback.js`), a dedicated homepage `ContinueWatchingRow`, and `AutoNextOverlay` wired into `/series/[slug]` inside `<Suspense>`.

**Tech Stack:** Go 1.x, chi/v5, MySQL 8 + go-sqlmock, Next.js 14 App Router, Tailwind CSS, `@phosphor-icons/react`, `hls.js`, `node:test`.

**Spec:** `docs/superpowers/specs/2026-12-13-series-binge-watching-and-history-design.md` (read alongside this plan).

## Global Constraints

- Layering: `domain` ← `service` (`internal/service/ports.go`) ← `repository`/`handler` ← `router` ← `cmd/api`. No `net/http` or `database/sql` imports in `domain` or `service`.
- Independence invariant (AGENTS.md §4): `watch_history` and `series_episode_progress` MUST NEVER mutate `user_media_logs` (Letterboxd `watched` remains strictly manual).
- Privacy & cache headers: every `/history*` endpoint MUST live behind `middleware.RequireAuth`, scope queries strictly to authenticated `userID`, and set `Cache-Control: private, no-store`.
- Client bundle safety (AGENTS.md Gotcha #2): NEVER import `frontend/lib/tmdb.js` from any `'use client'` component.
- Next.js 14 `<Suspense>` (AGENTS.md Gotcha #3): `/series/[slug]` now uses `useSearchParams()`, so it MUST wrap its inner component in `<Suspense fallback={...}>` or `npm run build` fails.
- Frontend Design System (AGENTS.md §5): 100% Indonesian copy & ARIA labels, ground `#0b0c0f`, card surface `#14181c`, border `rgba(255,255,255,0.08)`, primary CTA `#e11d48` (`hover:bg-[#be123c]`), semantic `#00e054` (`Selesai`), `rounded-md`/`rounded-lg`, `@phosphor-icons/react` icons. Zero `indigo-*`, rainbow gradients, neon glows, `blur-3xl`, `hover:scale-*`, or raw emojis.
- Verification commands (Windows PowerShell 5.1; use `;` not `&&`): `go vet ./...; go test -race -count=1 ./...`, `cd frontend; npm test; npx next lint; npm run build`.

## Review Focus

1. **Partial series coordinates (`season_number > 0` with `episode_number == 0`, or vice versa) or non-zero film coordinates sent to `POST /history`.** Service MUST reject partial series coordinates with `ErrInvalidHistoryInput` (`400`) and force `season_number = 0, episode_number = 0` for `media_type == "film"` without touching `series_episode_progress`. (Pinned in Task 2 tests.)
2. **Rewatching a completed episode (`progress < 90%`) wiping its `Selesai` badge or auto-resuming at the end credits.** SQL `UpsertEpisodeProgress` MUST use `completed = GREATEST(completed, VALUES(completed))`, and `shouldResumeFromPosition` MUST return `false` when `progress >= 90%` (or `< 5s`) so rewatching starts cleanly at `0:00`. (Pinned in Task 1 & Task 3 tests.)
3. **Finishing the season finale when Season N+1 exists (episodes not yet loaded) vs finishing the final episode of the final season.** `findNextEpisode` MUST return `{ seasonNumber: N+1, episodeNumber: 1, episode: null, needsSeasonFetch: true }` for unloaded next seasons and `null` on the series finale; `/series/[slug]` MUST fetch the next season's episodes on demand before auto-playing. (Pinned in Task 3 tests & wired in Task 6.)
4. **Overwriting saved progress with `0` before `loadedmetadata` fires, or infinitely re-triggering `?autoplay=1` when closing the player.** `/series/[slug]` MUST guard periodic/pause/unmount saves behind `duration > 0 && currentTime >= 5` (except explicit `onEnded` which saves full duration) and consume the URL deep-link once per `slug` via a ref. (Wired & checked in Task 6.)
5. **Clicking the `×` delete button in `ContinueWatchingRow` accidentally navigating to the watch/series page, or a failed `DELETE` leaving removed UI state.** Delete button MUST stop link navigation cleanly (positioned as sibling above `<Link>` or stopping propagation+default) and `page.js` MUST roll back the optimistic removal if `history.remove` rejects. (Wired & checked in Task 4.)

---

### Task 1: Migration `0015_series_episode_progress`, Domain Entities, & MySQL Repository

**Files:**
- Create: `migrations/0015_series_episode_progress.up.sql`
- Create: `migrations/0015_series_episode_progress.down.sql`
- Modify: `internal/domain/history.go`
- Modify: `internal/service/ports.go`
- Modify: `internal/repository/history.go`, `internal/repository/history_test.go`
- Modify: `internal/service/history_test.go`, `internal/handler/history_test.go` (update `stubHistoryRepo` fakes to satisfy new `HistoryRepository` methods so `./...` compiles)

**Interfaces:**
- Produces (`internal/domain/history.go`):
  ```go
  type WatchHistoryItem struct {
  	UserID          int64     `json:"user_id"`
  	MediaType       string    `json:"media_type"`
  	MediaSlug       string    `json:"media_slug"`
  	Title           string    `json:"title"`
  	PosterURL       string    `json:"poster_url"`
  	ProgressSeconds int       `json:"progress_seconds"`
  	DurationSeconds int       `json:"duration_seconds"`
  	SeasonNumber    int       `json:"season_number"`
  	EpisodeNumber   int       `json:"episode_number"`
  	UpdatedAt       time.Time `json:"updated_at"`
  }

  type EpisodeProgress struct {
  	SeriesSlug      string    `json:"series_slug"`
  	SeasonNumber    int       `json:"season_number"`
  	EpisodeNumber   int       `json:"episode_number"`
  	ProgressSeconds int       `json:"progress_seconds"`
  	DurationSeconds int       `json:"duration_seconds"`
  	Completed       bool      `json:"completed"`
  	UpdatedAt       time.Time `json:"updated_at"`
  }

  type SeriesWatchProgress struct {
  	LastWatched *WatchHistoryItem `json:"last_watched"`
  	Episodes    []EpisodeProgress `json:"episodes"`
  }
  ```
- Produces (`internal/service/ports.go` — `HistoryRepository`):
  ```go
  type HistoryRepository interface {
  	Upsert(ctx context.Context, item domain.WatchHistoryItem) error
  	List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error)
  	Delete(ctx context.Context, userID int64, mediaType, mediaSlug string) error
  	GetByMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.WatchHistoryItem, error)
  	UpsertEpisodeProgress(ctx context.Context, userID int64, ep domain.EpisodeProgress) error
  	ListEpisodeProgress(ctx context.Context, userID int64, seriesSlug string) ([]domain.EpisodeProgress, error)
  }
  ```
- SQL notes (`internal/repository/history.go`):
  - `Upsert`: includes `season_number, episode_number` in `INSERT` and `ON DUPLICATE KEY UPDATE`.
  - `List` & `GetByMedia`: select `user_id, media_type, media_slug, title, COALESCE(poster_url, ''), progress_seconds, duration_seconds, season_number, episode_number, updated_at`. `GetByMedia` returns `(nil, nil)` on `sql.ErrNoRows`.
  - `Delete`: `DELETE FROM watch_history WHERE user_id = ? AND media_type = ? AND media_slug = ?` (idempotent; 0 rows affected is not an error).
  - `UpsertEpisodeProgress`:
    ```sql
    INSERT INTO series_episode_progress (user_id, series_slug, season_number, episode_number, progress_seconds, duration_seconds, completed)
    VALUES (?, ?, ?, ?, ?, ?, ?)
    ON DUPLICATE KEY UPDATE
        progress_seconds = VALUES(progress_seconds),
        duration_seconds = VALUES(duration_seconds),
        completed = GREATEST(completed, VALUES(completed)),
        updated_at = CURRENT_TIMESTAMP
    ```
  - `ListEpisodeProgress`: ordered by `season_number ASC, episode_number ASC`; returns non-nil `[]domain.EpisodeProgress{}` when 0 rows.

- [ ] **Step 1: Create migration files** `migrations/0015_series_episode_progress.up.sql` (alters `watch_history` adding `season_number INT NOT NULL DEFAULT 0`, `episode_number INT NOT NULL DEFAULT 0` and creates `series_episode_progress` with `PRIMARY KEY (user_id, series_slug, season_number, episode_number)`, `INDEX idx_series_ep_progress_user_slug (user_id, series_slug)`, FK `users(id) ON DELETE CASCADE`) and `.down.sql` (`DROP TABLE IF EXISTS series_episode_progress;` + drop columns).

- [ ] **Step 2: Write failing repository tests** in `internal/repository/history_test.go`:
  - Update `TestHistoryStore_Upsert` and `TestHistoryStore_List` to assert `season_number` & `episode_number`.
  - Add `TestHistoryStore_Delete`, `TestHistoryStore_GetByMedia` (found + `sql.ErrNoRows` → `nil, nil`), `TestHistoryStore_UpsertEpisodeProgress` (asserts `GREATEST(completed, VALUES(completed))`), and `TestHistoryStore_ListEpisodeProgress` (rows + empty non-nil slice).
  - Update `stubHistoryRepo` in `internal/service/history_test.go` and `internal/handler/history_test.go`.

- [ ] **Step 3: Run tests to verify they fail.** Run: `go test -count=1 ./internal/repository/ ./internal/service/ ./internal/handler/`. Expected: FAIL.

- [ ] **Step 4: Implement** domain structs, `HistoryRepository` port methods, and `HistoryStore` methods.

- [ ] **Step 5: Run tests to verify they pass.** Run: `go vet ./...; go test -race -count=1 ./...`. Expected: ALL packages PASS.

- [ ] **Step 6: Commit.** `git add migrations/0015_series_episode_progress.* internal/domain/history.go internal/service/ports.go internal/repository/history.go internal/repository/history_test.go internal/service/history_test.go internal/handler/history_test.go; git commit -m "feat(history): add 0015 series episode progress schema and repository methods"`

---

### Task 2: Backend History Service & HTTP Endpoints (`DELETE /history/{mediaType}/{slug}`, `GET /history/series/{slug}`)

**Files:**
- Modify: `internal/service/history.go`, `internal/service/history_test.go`
- Modify: `internal/handler/history.go`, `internal/handler/history_test.go`

**Interfaces:**
- Consumes: Task 1 `domain.WatchHistoryItem`, `domain.EpisodeProgress`, `domain.SeriesWatchProgress`, `service.HistoryRepository`.
- Produces (`internal/service/history.go`):
  ```go
  func (s *HistoryService) RecordProgress(ctx context.Context, item domain.WatchHistoryItem) error
  func (s *HistoryService) List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error)
  func (s *HistoryService) DeleteHistory(ctx context.Context, userID int64, mediaType, mediaSlug string) error
  func (s *HistoryService) GetSeriesProgress(ctx context.Context, userID int64, seriesSlug string) (domain.SeriesWatchProgress, error)
  ```
- Business rules:
  - `RecordProgress`: rejects negative `SeasonNumber`/`EpisodeNumber`; forces `0, 0` when `MediaType == "film"`; rejects partial series coordinates (`(SeasonNumber > 0) != (EpisodeNumber > 0)`) with `ErrInvalidHistoryInput` (Review Focus 1). After `Upsert`, when `MediaType == "series" && SeasonNumber > 0 && EpisodeNumber > 0`, computes `completed := item.DurationSeconds > 0 && item.ProgressSeconds*100 >= item.DurationSeconds*90` and calls `UpsertEpisodeProgress`.
  - `DeleteHistory`: validates `mediaType` (`"film"` or `"series"`) and trimmed `mediaSlug != ""` (`ErrInvalidHistoryInput`), calls `repo.Delete` (only `watch_history`).
  - `GetSeriesProgress`: validates trimmed `seriesSlug != ""` (`ErrInvalidHistoryInput`), loads `GetByMedia(ctx, userID, "series", slug)` + `ListEpisodeProgress(ctx, userID, slug)`, guarantees non-nil `Episodes` slice.
- Endpoints (`internal/handler/history.go` — all set `Cache-Control: private, no-store`):
  - `GET /history?limit=20` → `200 []domain.WatchHistoryItem`
  - `POST /history` → accepts optional `season_number`, `episode_number`; `200 {"status":"ok"}`
  - `DELETE /history/{mediaType}/{slug}` → `204 No Content` (`400` on `ErrInvalidHistoryInput`)
  - `GET /history/series/{slug}` → `200 domain.SeriesWatchProgress` (`400` on `ErrInvalidHistoryInput`)

- [ ] **Step 1: Write failing tests**
  - `internal/service/history_test.go`:
    - `RecordProgress`: film forces `0,0` and never calls `UpsertEpisodeProgress`; series with `season=1, episode=0` returns `ErrInvalidHistoryInput`; series with `season=1, episode=4, progress=2700, duration=3000` (90%) calls `UpsertEpisodeProgress` with `Completed: true`; series at 89% calls with `Completed: false`. (Review Focus 1)
    - `DeleteHistory`: rejects invalid media type / empty slug; calls `repo.Delete` with trimmed slug.
    - `GetSeriesProgress`: rejects empty slug; returns `LastWatched` + non-nil `Episodes`.
  - `internal/handler/history_test.go`:
    - `POST /history` with `season_number` & `episode_number` sets `Cache-Control: private, no-store` and forwards coordinates.
    - `DELETE /history/series/dark-2017` returns `204` + `Cache-Control: private, no-store`; `DELETE /history/invalid/slug` returns `400`; unauthenticated returns `401`.
    - `GET /history/series/dark-2017` returns `200` with `{last_watched, episodes: []}` + `Cache-Control: private, no-store`; unauthenticated returns `401`.

- [ ] **Step 2: Run tests to verify they fail.** Run: `go test -count=1 ./internal/service/ ./internal/handler/`. Expected: FAIL.

- [ ] **Step 3: Implement** updated `HistoryService` and `HistoryHandler`.

- [ ] **Step 4: Run full backend test suite.** Run: `go vet ./...; go test -race -count=1 ./...`. Expected: ALL packages PASS.

- [ ] **Step 5: Commit.** `git add internal/service/history.go internal/service/history_test.go internal/handler/history.go internal/handler/history_test.go; git commit -m "feat(history): add series progress tracking, delete history, and series progress endpoints"`

---

### Task 3: Frontend History API Client & Pure `seriesPlayback.js` Helpers

**Files:**
- Modify: `frontend/lib/api.js`, `frontend/lib/__tests__/api.test.mjs`
- Create: `frontend/lib/seriesPlayback.js`, `frontend/lib/__tests__/seriesPlayback.test.mjs`

**Interfaces:**
- Produces (`frontend/lib/api.js` — `history`):
  ```js
  history.list(limit = 12)                                        // GET /history?limit=...
  history.record({ media_type, media_slug, title, poster_url, progress_seconds, duration_seconds, season_number = 0, episode_number = 0 }) // POST /history
  history.remove(mediaType, slug)                                 // DELETE /history/{mediaType}/{encodeURIComponent(slug)}
  history.getSeriesProgress(slug)                                 // GET /history/series/{encodeURIComponent(slug)}
  ```
- Produces (`frontend/lib/seriesPlayback.js`):
  ```js
  export const COMPLETION_THRESHOLD = 0.9;
  export const AUTO_NEXT_SECONDS = 8;
  export const AUTO_NEXT_STORAGE_KEY = 'maru_series_autonext';

  export function computeProgressPercent(progressSeconds, durationSeconds)   // → integer 0..100
  export function formatRemainingMinutes(progressSeconds, durationSeconds)   // → "sisa X mnt" | "< 1 mnt lagi" | "" (empty when >= 90% or invalid)
  export function shouldResumeFromPosition(progressSeconds, durationSeconds) // → true iff progress >= 5 && duration > 0 && progress / duration < 0.90 (Review Focus 2)
  export function findNextEpisode(seasons, currentSeasonNum, currentEpisodeNum)
  // → { seasonNumber, episodeNumber, episode, needsSeasonFetch } | null
  // Finds next episode in same season (sorted by episode_number), else rolls over to next higher season_number:
  // if nextSeason.episodes?.length > 0 returns first episode (needsSeasonFetch: false), else returns { seasonNumber: nextSeason.season_number, episodeNumber: 1, episode: null, needsSeasonFetch: true }.
  // Returns null if at final episode of final season. (Review Focus 3)
  export function buildContinueWatchingHref(item)
  // film → /watch/{slug}
  // series with season_number > 0 && episode_number > 0 → /series/{slug}?season={s}&episode={e}&autoplay=1
  // series fallback → /series/{slug}
  export function buildEpisodeProgressMap(episodes) // → plain object keyed by `${season_number}:${episode_number}` (e.g. map['1:4'])
  ```

- [ ] **Step 1: Write failing tests**
  - `frontend/lib/__tests__/api.test.mjs`: tests `history.record` forwarding `season_number`/`episode_number`, `history.remove('series', 'dark-2017')` sending `DELETE /api/history/series/dark-2017` (204), and `history.getSeriesProgress('dark-2017')` sending `GET /api/history/series/dark-2017`.
  - `frontend/lib/__tests__/seriesPlayback.test.mjs`:
    - `computeProgressPercent`: 0/0→0, negative→0, 1500/3000→50, overflow→100.
    - `formatRemainingMinutes`: `"sisa 24 mnt"`, `"< 1 mnt lagi"`, `""` when ≥ 90% or duration ≤ 0.
    - `shouldResumeFromPosition`: `< 5s`→false, `50%`→true, `90%`→false, `95%`→false. (Review Focus 2)
    - `findNextEpisode`: same-season next, cross-season with loaded episodes, cross-season with empty/unloaded episodes (`needsSeasonFetch: true`), and final episode of final season → `null`. (Review Focus 3)
    - `buildContinueWatchingHref`: film → `/watch/...`, series with S/E → `/series/...?season=2&episode=4&autoplay=1`, series with 0/0 → `/series/...`.

- [ ] **Step 2: Run tests to verify they fail.** Run: `cd frontend; npm test`. Expected: FAIL.

- [ ] **Step 3: Implement** `frontend/lib/seriesPlayback.js` and update `history` in `frontend/lib/api.js`.

- [ ] **Step 4: Run tests to verify they pass.** Run: `cd frontend; npm test`. Expected: PASS.

- [ ] **Step 5: Commit.** `git add frontend/lib/api.js frontend/lib/seriesPlayback.js frontend/lib/__tests__/; git commit -m "feat(frontend): add history remove/series progress API methods and seriesPlayback helpers"`

---

### Task 4: Homepage `ContinueWatchingRow` Component & Wiring in `frontend/app/page.js`

**Files:**
- Create: `frontend/components/ContinueWatchingRow.jsx`
- Modify: `frontend/app/page.js`

**Interfaces:**
- Consumes: `history.remove` from `@/lib/api`; `computeProgressPercent`, `formatRemainingMinutes`, `buildContinueWatchingHref` from `@/lib/seriesPlayback`.
- Produces (`frontend/components/ContinueWatchingRow.jsx`):
  ```jsx
  'use client';
  export default function ContinueWatchingRow({ items = [], onRemove })
  ```

- [ ] **Step 1: Build `frontend/components/ContinueWatchingRow.jsx`**
  - Renders `null` when `!Array.isArray(items) || items.length === 0`.
  - Matches homepage section rhythm (`py-7 bg-[#0b0c0f] border-t border-white/[0.06]`, `max-w-[1440px] mx-auto px-4 sm:px-6 lg:px-8`), heading `Lanjutkan Menonton` with crimson vertical bar (`w-1 h-5 rounded-sm bg-[#e11d48]`), left/right desktop scroll arrows matching `MostLikedRow`.
  - Each card (`relative w-44 sm:w-52 shrink-0 rounded-lg overflow-hidden bg-[#14181c] border border-white/[0.08] hover:border-white/25 transition-colors group/card`):
    - Delete button placed cleanly as a sibling above `<Link>` (or `onClick={(e) => { e.preventDefault(); e.stopPropagation(); onRemove?.(item); }}`) at `top-2 right-2 z-20`, `type="button"`, `aria-label={`Hapus ${item.title} dari riwayat`}`, `X` icon, dark surface `bg-black/80 hover:bg-[#e11d48] text-zinc-200 hover:text-white rounded-md p-1.5` (visible on mobile, subtle opacity fade-in on desktop hover/focus-visible). (Review Focus 5)
    - `<Link href={buildContinueWatchingHref(item)} className="block">` wrapping:
      - `relative aspect-[2/3] bg-zinc-900 overflow-hidden`: poster (`next/image`) or fallback icon; `S{s} · E{e}` badge at `top-2 left-2` for series when `season_number > 0 && episode_number > 0`; crisp play circle on hover; bottom progress track (`absolute inset-x-0 bottom-0 h-1 bg-zinc-800`) with fill (`bg-[#00e054]` if percent >= 90 else `bg-[#e11d48]`).
      - Card footer (`p-3`): 1-line title + status line (`Selesai` in `#00e054` when percent >= 90, else `formatRemainingMinutes(...)` or `Film` / `Serial TV`).

- [ ] **Step 2: Wire into `frontend/app/page.js`**
  - Replace `<FilmRow title="Lanjutkan Menonton" films={continueWatching} />` with `<ContinueWatchingRow items={continueWatching} onRemove={handleRemoveContinueWatching} />`.
  - Implement `handleRemoveContinueWatching(item)`: optimistically removes `(item.media_type, item.media_slug)` from `continueWatching`, calls `await history.remove(item.media_type, item.media_slug)`, and restores previous list if the call rejects. (Review Focus 5)

- [ ] **Step 3: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: all tests pass, 0 lint warnings/errors, production build green.

- [ ] **Step 4: Commit.** `git add frontend/components/ContinueWatchingRow.jsx frontend/app/page.js; git commit -m "feat(frontend): add ContinueWatchingRow with progress bars, episode badges, and remove action"`

---

### Task 5: `AutoNextOverlay` Component (`frontend/components/detail/AutoNextOverlay.jsx`)

**Files:**
- Create: `frontend/components/detail/AutoNextOverlay.jsx`

**Interfaces:**
- Consumes: `AUTO_NEXT_SECONDS` from `@/lib/seriesPlayback`.
- Produces:
  ```jsx
  'use client';
  export default function AutoNextOverlay({
    visible = false,
    nextEpisode = null,       // { seasonNumber, episodeNumber, episode } | null
    isSeriesFinale = false,
    autoNextEnabled = true,
    countdownSeconds = AUTO_NEXT_SECONDS,
    loadingNext = false,
    onPlayNow,
    onCancel,
  })
  ```
- Behavior & styling (AGENTS.md §5):
  - Returns `null` when `!visible`.
  - Positioned inside the video viewport (`absolute inset-0 z-30 bg-black/80 backdrop-blur-sm flex items-center justify-center p-4`).
  - Card (`w-full max-w-md rounded-lg bg-[#14181c] border border-white/[0.08] p-5 space-y-4`):
    - When `isSeriesFinale || !nextEpisode`: shows `CheckCircle` (`#00e054`) + heading `Semua episode selesai ditonton` + `Tutup` button (`onCancel`).
    - When `nextEpisode` exists:
      - Label `Episode Berikutnya` + countdown pill `dalam {countdownSeconds} dtk` when `autoNextEnabled && !loadingNext` (or `Siap diputar` when `!autoNextEnabled`).
      - Episode identifier `S{nextEpisode.seasonNumber} · E{nextEpisode.episodeNumber}` + `nextEpisode.episode?.name || ''`.
      - Progress bar (`h-1 bg-zinc-800 rounded-full`) shrinking smoothly with `countdownSeconds / AUTO_NEXT_SECONDS` when `autoNextEnabled`.
      - Buttons: crimson `Putar Sekarang` (`bg-[#e11d48] hover:bg-[#be123c]`, disabled while `loadingNext`) + secondary `Batal` (`bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08]`).

- [ ] **Step 1: Implement `frontend/components/detail/AutoNextOverlay.jsx`** cleanly following AGENTS.md §5 (100% Indonesian, `@phosphor-icons/react`, zero gradients/glows/hover-scale/emojis).

- [ ] **Step 2: Verify.** Run: `cd frontend; npx next lint`. Expected: 0 warnings/errors.

- [ ] **Step 3: Commit.** `git add frontend/components/detail/AutoNextOverlay.jsx; git commit -m "feat(frontend): add AutoNextOverlay component for series binge-watching"`

---

### Task 6: Wire Per-Episode Progress, Auto-Save/Resume, Deep-Link, & Auto-Next into `/series/[slug]`

**Files:**
- Modify: `frontend/app/series/[slug]/page.js`

**Interfaces:**
- Consumes: `history.getSeriesProgress`, `history.record` from `@/lib/api`; `AUTO_NEXT_SECONDS`, `AUTO_NEXT_STORAGE_KEY`, `buildEpisodeProgressMap`, `computeProgressPercent`, `findNextEpisode`, `shouldResumeFromPosition` from `@/lib/seriesPlayback`; `AutoNextOverlay` from `@/components/detail/AutoNextOverlay`.

- [ ] **Step 1: Wrap `SeriesDetailPage` in `<Suspense>`**
  - Rename existing default export to inner `SeriesDetailContent()` using `useSearchParams()`, and export default `SeriesDetailPage()` wrapping `<Suspense fallback={...}><SeriesDetailContent /></Suspense>` (AGENTS.md Gotcha #3!).

- [ ] **Step 2: Hydrate `seriesProgress`, smart Hero CTA, and one-shot deep-link auto-resume**
  - Fetch `history.getSeriesProgress(slug)` when `isAuthenticated` (resetting `seriesProgress(null)`, `autoNextState`, `deepLinkHandledRef.current = false` when `slug` changes).
  - Build `episodeProgressMap = buildEpisodeProgressMap(seriesProgress?.episodes)`.
  - Hero CTA: if `seriesProgress?.last_watched?.season_number > 0 && seriesProgress?.last_watched?.episode_number > 0`, show **`Lanjutkan S{s} · E{e}`** (and clicking it loads that season if needed and plays that episode); else keep **`Putar Episode 1`**.
  - Deep-link (`?season=S&episode=E&autoplay=1`): once `seriesData` is loaded and `!deepLinkHandledRef.current`, mark `deepLinkHandledRef.current = true`; switch to season `S` (fetching episodes on demand if missing) and if `autoplay === '1'` and `isAuthenticated`, call `handlePlayEpisode(S, E, epObj)`. (Review Focus 4)

- [ ] **Step 3: Auto-resume & Auto-save progress**
  - Track `pendingResumeRef` (seconds to seek on `loadedmetadata` if `shouldResumeFromPosition(saved.progress_seconds, saved.duration_seconds)`), `lastSavedAtRef`, `activeEpisodeRef`, and `seriesDataRef` so callbacks & cleanups never read stale state.
  - On `handleLoadedMetadata`: if `pendingResumeRef.current > 0` and `< video.duration - 2`, set `video.currentTime = pendingResumeRef.current` and clear `pendingResumeRef.current = 0`.
  - Helper `saveEpisodeProgress(force = false, overrideSeconds = null)`: only sends when `isAuthenticated`, `activeEpisodeRef.current` exists, `video.duration > 0`, and (`force && overrideSeconds != null` OR `currentTime >= 5`) — prevents saving `0` before metadata loads! (Review Focus 4). Throttle periodic saves in `handleTimeUpdate` to every ≥ 10 seconds; flush on `onPause`, on `onEnded` (with `overrideSeconds = Math.round(duration)` so `completed = true`), on closing player, and on switching episodes. Update local `seriesProgress` state optimistically after saving so episode badges update immediately.

- [ ] **Step 4: Per-episode progress UI on episode cards & Auto-Next Episode flow**
  - On each episode card thumbnail: lookup `epProg = episodeProgressMap[\`${activeSeason}:${ep.episode_number}\`]`.
    - If `epProg?.completed`: render `#00e054` badge (`CheckCircle` + `Selesai`) at `top-2 right-2` and full bottom `#00e054` bar.
    - Else if `epProg?.progress_seconds > 0`: render bottom progress bar (`bg-zinc-800` track + `bg-[#e11d48]` fill via `computeProgressPercent`).
  - Add `Putar Otomatis` toggle in player bar (initialized from `localStorage.getItem(AUTO_NEXT_STORAGE_KEY) !== 'false'`, saved on toggle).
  - Wire `<video onEnded={handleEpisodeEnded} ... />`: saves completion, calls `findNextEpisode(seriesData.seasons, activeEpisode.seasonNumber, activeEpisode.episodeNumber)`, opens `<AutoNextOverlay />` with 8s countdown timer when `autoNextEnabled` and `nextEpisode` exists (or finale banner when `null`). When user clicks `Putar Sekarang` or countdown hits `0`: if `nextEpisode.needsSeasonFetch`, calls `series.getSeasonEpisodes(slug, nextEpisode.seasonNumber)` first, updates `seriesData.seasons`, switches `activeSeason`, and calls `handlePlayEpisode(...)`. (Review Focus 3)
  - Clean up legacy `indigo-*` classes in the CC subtitle button & menu (`lines 970-1018`) to MARU tokens (`border-[#e11d48] bg-[#e11d48]/15 text-rose-300`, `bg-[#14181c] border-white/[0.08]`, `text-[#e11d48]`).

- [ ] **Step 5: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: 100% PASS, 0 lint warnings/errors, production build green (confirms `<Suspense>` on `/series/[slug]`!).

- [ ] **Step 6: Commit.** `git add "frontend/app/series/[slug]/page.js"; git commit -m "feat(series): add episode progress tracking, auto-resume, auto-next overlay, and MARU CC styling"`

---

### Task 7: Apply Migration `0015`, Update `AGENTS.md`, & Final Verification

**Files:**
- Modify: `AGENTS.md` (migrations `000001..0015`, `/history*` endpoints, `ContinueWatchingRow`, `AutoNextOverlay`, `seriesPlayback.js`, `<Suspense>` list)

- [ ] **Step 1: Apply migration `0015` to local MySQL** (if MySQL is running) and confirm status:
  - Run: `go run ./cmd/migrate; go run ./cmd/migrate -status`
  - Expected: `0015_series_episode_progress.up.sql` shows `[APPLIED]`.
- [ ] **Step 2: Update `AGENTS.md`** concisely with the new migration, `/history*` endpoints, and frontend modules (`ContinueWatchingRow`, `AutoNextOverlay`, `seriesPlayback.js`, `/series/[slug]` in `<Suspense>` list).
- [ ] **Step 3: Run full automated verification suite:**
  - Run: `go vet ./...; go test -race -count=1 ./...`
  - Run: `cd frontend; npm test; npx next lint; npm run build`
  - Expected: ALL Go & frontend tests PASS, 0 lint warnings/errors, production Next.js build green.
- [ ] **Step 4: Commit.** `git add AGENTS.md; git commit -m "docs: document series episode progress, history endpoints, and binge-watching components in AGENTS.md"`
