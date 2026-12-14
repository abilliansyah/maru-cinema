# Fitur Personal ala Letterboxd di Profil (`/u/[username]`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a 4-Favorites Showcase (mixed Film & TV Series, editable by profile owner), a chronological monthly `Diary` tab, and a `Statistik` tab (total film watch hours, top 8 genres, decade distribution, 12-month activity) to `/u/[username]`.

**Architecture:** Add migration `0016_user_favorites`, extend `domain.UserProfile` + `ProfileRepository`/`UserStore`/`ProfileService`/`ProfileHandler` with `PUT /profile/me/favorites`, `GET /users/{username}/diary`, and `GET /users/{username}/stats`. Expose the new endpoints in `frontend/lib/api.js`, add pure grouping/formatting helpers in `frontend/lib/profileHelpers.js`, and modularize the UI into `frontend/components/profile/{FavoritesShowcase,EditFavoritesModal,ProfileDiaryTab,ProfileStatsTab}.jsx` wired lazily into `/u/[username]/page.js`.

**Tech Stack:** Go 1.x, chi/v5, MySQL 8 + go-sqlmock, Next.js 14 App Router, Tailwind CSS, `@phosphor-icons/react`, `node:test`.

**Spec:** `docs/superpowers/specs/2026-12-14-letterboxd-profile-features-design.md` (read alongside this plan).

## Global Constraints

- Layering: `domain` ← `service` (`internal/service/ports.go`) ← `repository`/`handler` ← `router` ← `cmd/api`. No `net/http` or `database/sql` imports in `domain` or `service`.
- Privacy & cache headers: never expose `email`, `password_hash`, or private lists on public `/users/{username}*` endpoints; `PUT /profile/me/favorites` requires `middleware.RequireAuth` and sets `Cache-Control: private, no-store`; `GET /users/{username}/diary` sets `Cache-Control: public, max-age=30, stale-while-revalidate=60`; `GET /users/{username}/stats` sets `Cache-Control: public, max-age=60, stale-while-revalidate=120`.
- Client bundle safety (AGENTS.md Gotcha #2): NEVER import `frontend/lib/tmdb.js` from any `'use client'` component.
- Frontend Design System (AGENTS.md §5): 100% Indonesian copy & ARIA labels, ground `#0b0c0f`, card surface `#14181c`, border `rgba(255,255,255,0.08)`, primary CTA `#e11d48` (`hover:bg-[#be123c]`), semantic `#f59e0b` (stars) & `#00e054`, `rounded-md`/`rounded-lg`, `@phosphor-icons/react` icons. Zero `indigo-*`, rainbow gradients, neon glows, `blur-3xl`, `hover:scale-*`, or raw emojis.
- Verification commands (Windows PowerShell 5.1; use `;` not `&&`): `go vet ./...; go test -race -count=1 ./...`, `cd frontend; npm test; npx next lint; npm run build`.

## Review Focus

1. **Duplicate `(media_type, media_slug)` or `> 4` items or invalid/unknown catalog slug sent to `PUT /profile/me/favorites`.** Service MUST reject `> 4` items and duplicate `(media_type, media_slug)` pairs with `ErrInvalidProfile` (`400`), and reject unknown slugs with `ErrMediaNotFound` (`404`) before modifying `user_favorites`. (Pinned in Task 2 & Task 3.)
2. **All non-nil slice guarantees in Go JSON (`favorites`, `available_years`, `entries`, `top_genres`, `decades`, `monthly_activity`) when a user has 0 logs or 0 favorites.** None of these fields may serialize as JSON `null`; all must be `[]` (and `monthly_activity` must always contain 12 buckets `1..12`). (Pinned in Task 1 & Task 2.)
3. **Old films with `release_year = 0` or `release_year < 1980` in `DetailedStats`.** `release_year = 0` MUST be excluded from decade buckets; `1 <= release_year < 1980` MUST group into `{ decade: 1970, label: "< 1980" }`. (Pinned in Task 1 & Task 2.)
4. **Switching between `/u/alice` and `/u/bob` without unmounting `ProfilePage`, or logging a new review while on `Diary`/`Statistik` tab.** Switching `username` MUST reset `diaryData`, `statsData`, and modal state cleanly; `EditFavoritesModal` MUST close on `Escape`/backdrop click and restore body overflow. (Wired in Task 6 & Task 7.)
5. **Spoiler-flagged review text inside `ProfileDiaryTab`.** If `entry.contains_spoiler` is `true`, review text MUST be hidden behind an explicit Indonesian spoiler toggle (`Tampilkan review (mengandung spoiler)`), never shown raw by default. (Pinned in Task 6.)

---

### Task 1: Migration `0016_user_favorites`, Domain Structs, & `UserStore` Repository Methods

**Files:**
- Create: `migrations/0016_user_favorites.up.sql`
- Create: `migrations/0016_user_favorites.down.sql`
- Modify: `internal/domain/community.go`
- Modify: `internal/service/ports.go` (update `ProfileRepository` + `ProfileService` test fakes if any)
- Modify: `internal/repository/user.go`, `internal/repository/user_test.go`

**Interfaces:**
- Produces (`internal/domain/community.go`):
  ```go
  type FavoriteInput struct {
  	MediaType string `json:"media_type"`
  	MediaSlug string `json:"media_slug"`
  }

  type FavoriteItem struct {
  	Position    int    `json:"position"`
  	MediaType   string `json:"media_type"`
  	MediaSlug   string `json:"media_slug"`
  	Title       string `json:"title"`
  	PosterURL   string `json:"poster_url"`
  	ReleaseYear int    `json:"release_year"`
  }

  // Add to UserProfile:
  Favorites []FavoriteItem `json:"favorites"`

  type DiaryEntry struct {
  	ID              int64    `json:"id"`
  	MediaType       string   `json:"media_type"`
  	MediaSlug       string   `json:"media_slug"`
  	Title           string   `json:"title"`
  	PosterURL       string   `json:"poster_url"`
  	ReleaseYear     int      `json:"release_year"`
  	WatchedDate     string   `json:"watched_date"`
  	Rating          *float64 `json:"rating"`
  	Liked           bool     `json:"liked"`
  	HasReview       bool     `json:"has_review"`
  	ContainsSpoiler bool     `json:"contains_spoiler"`
  	ReviewText      string   `json:"review_text"`
  }

  type DiaryResponse struct {
  	Year           int          `json:"year"`
  	AvailableYears []int        `json:"available_years"`
  	Entries        []DiaryEntry `json:"entries"`
  }

  type GenreStat struct {
  	Slug          string  `json:"slug"`
  	Name          string  `json:"name"`
  	Count         int     `json:"count"`
  	AverageRating float64 `json:"average_rating"`
  }

  type DecadeStat struct {
  	Decade int    `json:"decade"`
  	Label  string `json:"label"`
  	Count  int    `json:"count"`
  }

  type MonthlyStat struct {
  	Month int `json:"month"`
  	Count int `json:"count"`
  }

  type DetailedProfileStats struct {
  	Year             int           `json:"year"`
  	ActivityYear     int           `json:"activity_year"`
  	AvailableYears   []int         `json:"available_years"`
  	TotalWatched     int           `json:"total_watched"`
  	FilmCount        int           `json:"film_count"`
  	SeriesCount      int           `json:"series_count"`
  	TotalFilmMinutes int           `json:"total_film_minutes"`
  	AverageRating    float64       `json:"average_rating"`
  	TopGenres        []GenreStat   `json:"top_genres"`
  	Decades          []DecadeStat  `json:"decades"`
  	MonthlyActivity  []MonthlyStat `json:"monthly_activity"`
  }
  ```
- Produces (`internal/service/ports.go` — `ProfileRepository`):
  ```go
  type ProfileRepository interface {
  	ByID(ctx context.Context, id int64) (domain.User, error)
  	ByUsername(ctx context.Context, username string) (domain.User, error)
  	UpdateProfile(ctx context.Context, userID int64, displayName, username, bio string) (domain.User, error)
  	ProfileStats(ctx context.Context, userID int64) (domain.ProfileStats, error)
  	ListFavorites(ctx context.Context, userID int64) ([]domain.FavoriteItem, error)
  	ReplaceFavorites(ctx context.Context, userID int64, items []domain.FavoriteItem) error
  	Diary(ctx context.Context, userID int64, year int) (domain.DiaryResponse, error)
  	DetailedStats(ctx context.Context, userID int64, year int, currentYear int) (domain.DetailedProfileStats, error)
  }
  ```

- [ ] **Step 1: Create migration files** `migrations/0016_user_favorites.up.sql` & `.down.sql` matching the exact schema in spec §3.1.
- [ ] **Step 2: Write failing repository tests** in `internal/repository/user_test.go`:
  - `TestUserStore_ListFavorites` (ordered by `position ASC`, empty → non-nil `[]`).
  - `TestUserStore_ReplaceFavorites` (atomic transaction: `DELETE` + `INSERT` for items, and empty slice clears cleanly).
  - `TestUserStore_Diary` (available years + `watched = 1` entries formatted `"YYYY-MM-DD"`, year filter, empty → non-nil slices).
  - `TestUserStore_DetailedStats` (summary + film minutes, top genres `UNION ALL`, decade buckets `< 1980` vs `2020-an`, 12 monthly buckets `1..12` for `activity_year`).
  - Update any existing `ProfileRepository` test fakes across `service` / `handler` so `./...` compiles.
- [ ] **Step 3: Run tests to verify they fail.** Run: `go test -count=1 ./internal/repository/ ./internal/service/ ./internal/handler/`. Expected: FAIL.
- [ ] **Step 4: Implement** domain types, `ProfileRepository` interface, and `UserStore` methods in `internal/repository/user.go`.
- [ ] **Step 5: Run tests to verify they pass.** Run: `go vet ./...; go test -race -count=1 ./...`. Expected: ALL packages PASS.
- [ ] **Step 6: Commit.** `git add migrations/0016_user_favorites.* internal/domain/community.go internal/service/ internal/repository/ internal/handler/; git commit -m "feat(profile): add 0016 user_favorites schema and diary/stats repository queries"`

---

### Task 2: `ProfileService` & `ProfileHandler` Endpoints (`/users/{username}/diary`, `/users/{username}/stats`, `PUT /profile/me/favorites`)

**Files:**
- Modify: `internal/service/profile.go`, `internal/service/profile_test.go`
- Modify: `internal/handler/profile.go`, `internal/handler/profile_test.go`
- Modify: `cmd/api/main.go` (pass `films, seriesRepo` to `service.NewProfileService(users, films, seriesRepo)`)

**Interfaces:**
- Consumes: Task 1 `ProfileRepository`, `FilmRepository`, `SeriesRepository`.
- Produces (`internal/service/profile.go`):
  ```go
  func NewProfileService(users ProfileRepository, films FilmRepository, series SeriesRepository) *ProfileService
  func (s *ProfileService) PublicProfile(ctx context.Context, username string) (domain.UserProfile, error) // hydrates Favorites (non-nil [])
  func (s *ProfileService) SetFavorites(ctx context.Context, userID int64, items []domain.FavoriteInput) ([]domain.FavoriteItem, error)
  func (s *ProfileService) Diary(ctx context.Context, username string, year int) (domain.DiaryResponse, error)
  func (s *ProfileService) DetailedStats(ctx context.Context, username string, year int) (domain.DetailedProfileStats, error)
  ```
- Endpoints (`internal/handler/profile.go`):
  - `GET /users/{username}` → includes `favorites`.
  - `GET /users/{username}/diary?year=` → `200 DiaryResponse`, `Cache-Control: public, max-age=30, stale-while-revalidate=60`.
  - `GET /users/{username}/stats?year=` → `200 DetailedProfileStats`, `Cache-Control: public, max-age=60, stale-while-revalidate=120`.
  - `PUT /profile/me/favorites` (`RequireAuth`, `Cache-Control: private, no-store`, body `{ "items": [{ "media_type", "media_slug" }] }`) → `200 []domain.FavoriteItem`; `400` on `ErrInvalidProfile`/`ErrInvalidMediaType`; `404` on `ErrMediaNotFound`/`ErrFilmNotFound`/`ErrSeriesNotFound`.

- [ ] **Step 1: Write failing tests**
  - `internal/service/profile_test.go`: `SetFavorites` rejects `> 4` items, duplicate `(media_type, media_slug)`, invalid `media_type`, empty slug (`400`), unknown catalog slug (`ErrMediaNotFound` / `404`), and resolves canonical metadata from `films`/`series` for valid mixed film+series list; `Diary` & `DetailedStats` validate `year` (`1900..2100` or `0`), map `ErrUserNotFound`, and guarantee non-nil slices.
  - `internal/handler/profile_test.go`: tests `PUT /profile/me/favorites` (`401`, `400`, `404`, `200` with `Cache-Control: private, no-store`), `GET /users/{username}` (`favorites`), `GET /users/{username}/diary` (`400`, `404`, `200` + `Cache-Control`), and `GET /users/{username}/stats` (`400`, `404`, `200` + `Cache-Control`).
- [ ] **Step 2: Run tests to verify they fail.** Run: `go test -count=1 ./internal/service/ ./internal/handler/`. Expected: FAIL.
- [ ] **Step 3: Implement** `ProfileService`, `ProfileHandler`, and update `cmd/api/main.go` wiring.
- [ ] **Step 4: Run full backend test suite.** Run: `go vet ./...; go test -race -count=1 ./...`. Expected: ALL packages PASS.
- [ ] **Step 5: Commit.** `git add cmd/api/main.go internal/service/profile* internal/handler/profile*; git commit -m "feat(profile): add favorites, diary, and detailed stats endpoints"`

---

### Task 3: Frontend API Client (`profile.*`) & Pure `profileHelpers.js`

**Files:**
- Modify: `frontend/lib/api.js`, `frontend/lib/__tests__/api.test.mjs`
- Create: `frontend/lib/profileHelpers.js`, `frontend/lib/__tests__/profileHelpers.test.mjs`

**Interfaces:**
- Produces (`frontend/lib/api.js` — `profile`):
  ```js
  profile.updateFavorites(items)          // PUT /profile/me/favorites with { items }
  profile.getDiary(username, { year } = {}) // GET /users/{username}/diary?year=...
  profile.getStats(username, { year } = {}) // GET /users/{username}/stats?year=...
  ```
- Produces (`frontend/lib/profileHelpers.js`):
  ```js
  export const MONTH_LABELS_ID = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
  export function groupDiaryByMonth(entries)           // → [{ key: 'YYYY-MM', label: 'DESEMBER 2026', entries }]
  export function formatWatchDuration(totalMinutes)    // → '12 jam 35 mnt' | '45 mnt' | '0 mnt'
  export function moveFavoriteItem(items, index, dir)  // pure swap (-1 | +1) returning new array
  ```

- [ ] **Step 1: Write failing unit tests** in `api.test.mjs` and `profileHelpers.test.mjs`.
- [ ] **Step 2: Run tests to verify they fail.** Run: `cd frontend; npm test`. Expected: FAIL.
- [ ] **Step 3: Implement** `frontend/lib/profileHelpers.js` and `profile.*` methods in `frontend/lib/api.js`.
- [ ] **Step 4: Run tests to verify they pass.** Run: `cd frontend; npm test; npx next lint`. Expected: PASS.
- [ ] **Step 5: Commit.** `git add frontend/lib/api.js frontend/lib/profileHelpers.js frontend/lib/__tests__/; git commit -m "feat(frontend): add profile favorites/diary/stats API methods and helpers"`

---

### Task 4: `FavoritesShowcase` & `EditFavoritesModal` Components (`frontend/components/profile/`)

**Files:**
- Create: `frontend/components/profile/FavoritesShowcase.jsx`
- Create: `frontend/components/profile/EditFavoritesModal.jsx`

**Interfaces:**
- Produces:
  ```jsx
  <FavoritesShowcase favorites={[]} isOwner={false} onEdit={() => {}} />
  <EditFavoritesModal isOpen={false} onClose={() => {}} initialFavorites={[]} onSaved={(nextFavs) => {}} />
  ```

- [ ] **Step 1: Build `FavoritesShowcase.jsx`**
  - Renders nothing if `!isOwner && favorites.length === 0`.
  - Section title `4 Favorit` + `Atur Favorit` button (owner only).
  - 4-column responsive poster grid (`grid-cols-2 sm:grid-cols-4 gap-3.5`) linking to `/film/{slug}` or `/series/{slug}` with `Serial TV` pill for series; owner sees dashed `+ Pilih Favorit` buttons for empty slots.
- [ ] **Step 2: Build `EditFavoritesModal.jsx`**
  - Escape key, backdrop click, body scroll lock (`overflow: hidden` restored on cleanup), `role="dialog" aria-modal="true"`.
  - Shows 4 ordered slots (move left/right via `moveFavoriteItem`, remove button), live catalog search (`catalog.search` + `series.list` merged via `mergeSearchResults`) to add Film or Series up to 4 without duplicates, and `Simpan Favorit` calling `profile.updateFavorites`.
- [ ] **Step 3: Verify.** Run: `cd frontend; npx next lint`. Expected: 0 warnings/errors.
- [ ] **Step 4: Commit.** `git add frontend/components/profile/FavoritesShowcase.jsx frontend/components/profile/EditFavoritesModal.jsx; git commit -m "feat(profile): add FavoritesShowcase and EditFavoritesModal components"`

---

### Task 5: `ProfileDiaryTab` & `ProfileStatsTab` Components (`frontend/components/profile/`)

**Files:**
- Create: `frontend/components/profile/ProfileDiaryTab.jsx`
- Create: `frontend/components/profile/ProfileStatsTab.jsx`

**Interfaces:**
- Produces:
  ```jsx
  <ProfileDiaryTab diary={null} loading={false} error="" year={0} onYearChange={(y) => {}} onRetry={() => {}} />
  <ProfileStatsTab stats={null} loading={false} error="" year={0} onYearChange={(y) => {}} onRetry={() => {}} />
  ```

- [ ] **Step 1: Build `ProfileDiaryTab.jsx`**
  - Year filter dropdown (`Semua Tahun` + `available_years`).
  - Groups entries via `groupDiaryByMonth(diary?.entries)`; each row shows day box (`DD`), mini poster, title + `release_year` + `Serial TV` pill, `StarRating` read-only, `Heart` (`#e11d48`) if liked, and inline spoiler-guarded review toggle (`Tampilkan review (mengandung spoiler)` when `contains_spoiler === true`). (Review Focus 5)
- [ ] **Step 2: Build `ProfileStatsTab.jsx`**
  - Year filter (`Semua Waktu` + `available_years`).
  - 4 KPI cards (`Total Ditonton`, `Film & Serial`, `Total Jam Film` via `formatWatchDuration`, `Rata-rata Rating`), **Genre Terfavorit** horizontal bars (`#e11d48` + count + `#f59e0b` avg rating), **Distribusi Dekade** bars, and **Aktivitas Bulanan** (`activity_year`, 12 bars `MONTH_LABELS_ID`, pure CSS/Tailwind).
- [ ] **Step 3: Verify.** Run: `cd frontend; npx next lint`. Expected: 0 warnings/errors.
- [ ] **Step 4: Commit.** `git add frontend/components/profile/ProfileDiaryTab.jsx frontend/components/profile/ProfileStatsTab.jsx; git commit -m "feat(profile): add ProfileDiaryTab and ProfileStatsTab components"`

---

### Task 6: Wire Favorites, Diary, & Statistik into `frontend/app/u/[username]/page.js`

**Files:**
- Modify: `frontend/app/u/[username]/page.js`

- [ ] **Step 1: Update `TABS`** to 5 tabs: `Ditonton & Rating` (`logs`), `Diary` (`diary`, `CalendarBlank`), `Review` (`reviews`), `List` (`lists`), `Statistik` (`stats`, `ChartBar`).
- [ ] **Step 2: Mount `FavoritesShowcase` + `EditFavoritesModal`** under the profile header card; update `profileData.favorites` immediately when `EditFavoritesModal` saves.
- [ ] **Step 3: Lazy-load `profile.getDiary` and `profile.getStats`** when `activeTab === 'diary'` or `activeTab === 'stats'` (or when their `year` filter changes), resetting `diaryData`, `statsData`, and `editFavoritesOpen` whenever `username` route param changes. (Review Focus 4)
- [ ] **Step 4: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: 100% PASS, 0 lint warnings/errors, production build green.
- [ ] **Step 5: Commit.** `git add "frontend/app/u/[username]/page.js"; git commit -m "feat(profile): integrate Top 4 favorites, Diary tab, and Statistik tab on /u/[username]"`

---

### Task 7: Apply Migration `0016`, Update `AGENTS.md`, & Final Verification

**Files:**
- Modify: `AGENTS.md` (migrations `000001..0016`, `/users/{username}/diary`, `/users/{username}/stats`, `PUT /profile/me/favorites`, `components/profile/`, `lib/profileHelpers.js`)

- [ ] **Step 1: Apply migration `0016` to local MySQL** and verify status:
  - Run: `go run ./cmd/migrate; go run ./cmd/migrate -status`
  - Expected: `0016_user_favorites.up.sql` → `[APPLIED]`.
- [ ] **Step 2: Update `AGENTS.md`** concisely.
- [ ] **Step 3: Run full verification suite:**
  - `go vet ./...; go test -race -count=1 ./...`
  - `cd frontend; npm test; npx next lint; npm run build`
- [ ] **Step 4: Commit.** `git add AGENTS.md; git commit -m "docs: document user favorites, diary, and profile stats in AGENTS.md"`
