# MARU Letterboxd Community System & Homepage Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build MARU's public Letterboxd-style community system (watched logs, `0.5–5.0★` ratings, likes, reviews, custom lists, public user profiles) for both films and series, and redesign the homepage below the existing HD Hero to showcase community and streaming discovery.

**Architecture:** One MySQL migration (`0012_letterboxd_core`) adds lightweight profile columns on `users` plus `user_media_logs`, `review_likes`, `user_lists`, `user_list_items`, and `list_likes`. The Go backend adds layered `domain` → `repository` → `service` → `handler` modules for Profiles, Logs/Reviews, and Lists (plus `OptionalAuth` middleware so public endpoints return viewer-specific `liked_by_me` and private-list ownership). The Next.js frontend adds reusable Letterboxd UI components, Film/Series detail action bars & review sections, `/lists` & `/lists/[id]`, `/u/[username]`, Navbar links, and the 7-section homepage redesign while preserving `HeroSection.jsx` untouched.

**Tech Stack:** Go (`chi/v5`, `database/sql`, MySQL 8, `slog`, JWT), Next.js App Router (`frontend/`), React, Tailwind CSS, `@phosphor-icons/react`, Node test runner (`npm test`).

**Spec:** `docs/superpowers/specs/2026-12-07-letterboxd-community-homepage-design.md`

## Global Constraints

- Preserve `frontend/components/HeroSection.jsx` and `/api/featured` untouched (full-screen `95vh` HD backdrop, PNG logo, tagline, 2s/30s trailer).
- Do not break existing `/watchlist`, `/history` ("Lanjutkan Menonton"), or playback endpoints; `watch_history` and `user_media_logs` are strictly independent (logging `watched` is always manual).
- All user-facing UI copy must be in **Indonesian** and match MARU's dark (`#0a0a0c` / `bg-black`) + rose-red (`#e11d48`) + amber star (`#f59e0b`) palette.
- Never expose `email`, `password_hash`, or `is_public = 0` lists owned by other users on any public endpoint.
- Media identity across logs and lists uses `(media_type, media_slug)` where `media_type IN ('film', 'series')`; server validates existence against `FilmStore`/`SeriesStore` and snapshots `title`, `poster_url`, `release_year`.
- Ratings are stored in MySQL as `TINYINT UNSIGNED` `1..10` (`NULL` = unrated) and exposed in JSON as `0.5..5.0` (step `0.5`) or `null`.
- Shell on this machine is Windows PowerShell 5.1 (use `;` instead of `&&`).

## Review Focus

- **Private list leakage**: Anonymous users or non-owners requesting `GET /lists/{id}` or `GET /users/{username}/lists` must never see another user's private list (`404` on direct ID, omitted from list responses). *(Pinned in Task 4)*
- **Unwatching a rated/reviewed title & ghost rows**: `PUT /logs/{type}/{slug}` with `watched: false` when `rating != null` or `review_text != ""` must return `400`; clearing all fields (`watched: false, liked: false, rating: null, review_text: ""`) must auto-delete the row and return `204` so no ghost rows pollute profiles. *(Pinned in Task 3)*
- **Invalid/spoofed media or half-star ratings**: `PUT /logs/{type}/{slug}` and `POST /lists/{id}/items` must reject unknown `media_type`, nonexistent slugs (`404`), and non-0.5-increment ratings like `3.3` or `5.5` (`400`). *(Pinned in Task 3 & Task 4)*
- **Username collisions & invalid handles**: Existing users without `username` must be backfilled uniquely; new registrations with duplicate `display_name` must auto-suffix cleanly; `PATCH /profile/me` must reject malformed usernames (`400`) and taken usernames (`409`). *(Pinned in Task 2)*
- **Cold-start homepage with 0 community rows**: `GET /community/most-liked` must pad with top-rated catalog films (`source: "catalog"`), and homepage Review/List sections must render clean Indonesian CTAs rather than empty gaps or crashes. *(Pinned in Task 3 & Task 9)*

---

## File Map

| Area | Files | Responsibility |
|---|---|---|
| Migration | `migrations/0012_letterboxd_core.up.sql`, `.down.sql` | Schema for `users.username/bio`, `user_media_logs`, `review_likes`, `user_lists`, `user_list_items`, `list_likes` |
| Domain & Middleware | `internal/domain/user.go`, `internal/domain/community.go`, `internal/middleware/auth.go` | Entities, rating/username helpers, sentinel errors, `OptionalAuth` |
| Profile Backend | `internal/repository/user.go`, `internal/service/auth.go`, `internal/service/profile.go`, `internal/handler/profile.go` | Auto-username on register, `GET /auth/me`, `PATCH /profile/me`, `GET /users/{username}` |
| Logs/Reviews Backend | `internal/repository/log.go`, `internal/service/log.go`, `internal/handler/log.go` | Upsert/delete logs, review likes, media stats & histogram, user logs, `/community/most-liked` & `/community/recent-reviews` |
| Lists Backend & Wiring | `internal/repository/list.go`, `internal/service/list.go`, `internal/handler/list.go`, `internal/router/router.go`, `cmd/api/main.go` | Custom lists CRUD, items/reorder, list likes, `/community/popular-lists`, router & DI wiring |
| Frontend Core & Primitives | `frontend/lib/api.js`, `frontend/hooks/useAuth.js`, `frontend/components/community/{StarRating,RatingHistogram,ReviewCard,ListCollageCard}.jsx`, `frontend/lib/communityHelpers.js` | API client methods, auth profile hydration, shared Letterboxd UI components |
| Detail Integration | `frontend/components/community/{MediaActionBar,LogReviewModal,AddToListModal,CommunityReviewsSection}.jsx`, `frontend/app/film/[slug]/page.js`, `frontend/app/series/[slug]/page.js` | Interactive logging, rating, reviewing, adding to list, and viewing community reviews |
| Lists & Profile Pages | `frontend/components/community/ListFormModal.jsx`, `frontend/app/lists/page.js`, `frontend/app/lists/[id]/page.js`, `frontend/app/u/[username]/page.js`, `frontend/components/Navbar.jsx` | Browse/create/edit/view custom lists, public user profiles, navbar links |
| Homepage Redesign | `frontend/app/page.js` | 7-section layout below untouched `HeroSection` with cold-start fallbacks |

---

### Task 1: Database Migration `0012_letterboxd_core`, Domain Types & `OptionalAuth` Middleware

**Files:**
- Create: `migrations/0012_letterboxd_core.up.sql`
- Create: `migrations/0012_letterboxd_core.down.sql`
- Modify: `internal/domain/user.go`
- Create: `internal/domain/community.go`
- Create: `internal/domain/community_test.go`
- Modify: `internal/middleware/auth.go`
- Create: `internal/middleware/auth_test.go`

**Interfaces:**
- Produces (`internal/domain`):
  - `User` gains `Username string`, `Bio string`
  - `ErrUsernameTaken`, `ErrInvalidUsername`, `ErrInvalidRating`, `ErrCannotUnwatchRated`, `ErrListNotFound`, `ErrForbidden`, `ErrMediaNotFound`, `ErrInvalidMediaType`
  - `ValidateUsername(u string) error` (`^[a-z0-9_]{3,30}$`), `NormalizeUsername(u string) string`, `GenerateUsernameBase(displayName, email string) string`
  - `RatingToHalfSteps(r *float64) (*uint8, error)` (`0.5..5.0` step `0.5` -> `1..10`) & `HalfStepsToRating(s *uint8) *float64`
  - Structs: `MediaLog`, `MediaCommunityStats`, `RatingBucket`, `ReviewItem`, `MostLikedItem`, `UserList`, `ListItem`, `ListDetail`, `UserProfile`, `ProfileStats`
- Produces (`internal/middleware`):
  - `OptionalAuth(verifier TokenVerifier) func(http.Handler) http.Handler` (injects `userID` if valid token present; calls `next` without `userID` if missing/invalid, never returns 401)

- [ ] **Step 1: Write failing unit tests for domain helpers & `OptionalAuth`**

In `internal/domain/community_test.go`:
- `TestValidateUsername`: accepts `"budi_99"`, `"abc"`; rejects `"ab"`, `"Bad-Name"`, `"has space"`, 31-char string.
- `TestGenerateUsernameBase`: `"Abil Liansyah", "a@b.com"` -> `"abil_liansyah"`; `"", "Test.User+1@mail.com"` -> `"test_user_1"`; `"", "a@b.com"` -> `"user"`.
- `TestRatingHalfSteps`: `0.5` -> `1`, `3.5` -> `7`, `5.0` -> `10`, `nil` -> `nil`; rejects `0.0`, `3.3`, `5.5`, `-1.0` with `ErrInvalidRating`.

In `internal/middleware/auth_test.go`:
- `TestOptionalAuth_NoToken`: passes through with `UserID(ctx) == (0, false)` and status `200`.
- `TestOptionalAuth_ValidToken`: passes through with `UserID(ctx) == (42, true)` and status `200`.
- `TestOptionalAuth_InvalidToken`: passes through with `UserID(ctx) == (0, false)` and status `200` (does not return 401).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/domain/... ./internal/middleware/...`
Expected: FAIL (undefined functions/types).

- [ ] **Step 3: Create migration files `0012_letterboxd_core.up.sql` and `.down.sql`**

- `up.sql`:
  - `ALTER TABLE users ADD COLUMN username VARCHAR(40) NULL, ADD COLUMN bio VARCHAR(300) NOT NULL DEFAULT '';`
  - `UPDATE users SET username = CONCAT('user', id) WHERE username IS NULL OR username = '';`
  - `ALTER TABLE users MODIFY COLUMN username VARCHAR(40) NOT NULL, ADD UNIQUE KEY uq_users_username (username);`
  - Create `user_media_logs`, `review_likes`, `user_lists`, `user_list_items`, `list_likes` exactly per Spec Section 5.
- `down.sql`: Drop `list_likes`, `user_list_items`, `user_lists`, `review_likes`, `user_media_logs`, and drop `uq_users_username`, `username`, `bio` from `users`.

- [ ] **Step 4: Implement `internal/domain/user.go`, `internal/domain/community.go`, and `OptionalAuth` in `internal/middleware/auth.go`**

Implement the exact signatures listed in **Interfaces** above.

- [ ] **Step 5: Apply migration locally and run tests**

Run:
```powershell
go test -race -v ./internal/domain/... ./internal/middleware/...
```
Apply `0012_letterboxd_core.up.sql` to local MySQL (using the project's existing migrate command or `mysql` client) and verify tables exist (`SHOW TABLES LIKE 'user_%'`).
Expected: All tests PASS; all 5 new tables + `users.username`/`bio` exist in MySQL.

- [ ] **Step 6: Commit**

```powershell
git add migrations/0012_letterboxd_core.up.sql migrations/0012_letterboxd_core.down.sql internal/domain/user.go internal/domain/community.go internal/domain/community_test.go internal/middleware/auth.go internal/middleware/auth_test.go
git commit -m "feat(db): add 0012_letterboxd_core migration, domain models, and OptionalAuth"
```

---

### Task 2: User Profile Repository, Service & Handler (`GET /auth/me`, `PATCH /profile/me`, `GET /users/{username}`)

**Files:**
- Modify: `internal/repository/user.go`
- Modify: `internal/repository/user_test.go`
- Modify: `internal/service/ports.go`
- Modify: `internal/service/auth.go`
- Modify: `internal/service/auth_test.go`
- Create: `internal/service/profile.go`
- Create: `internal/service/profile_test.go`
- Create: `internal/handler/profile.go`
- Create: `internal/handler/profile_test.go`

**Interfaces:**
- Consumes: Task 1 (`domain.User.Username/Bio`, `ValidateUsername`, `GenerateUsernameBase`, `ErrUsernameTaken`, `UserProfile`, `ProfileStats`).
- Produces:
  - `UserStore.ByUsername(ctx, username string) (domain.User, error)`
  - `UserStore.UpdateProfile(ctx, userID int64, displayName, username, bio string) (domain.User, error)` (returns `domain.ErrUsernameTaken` on duplicate username)
  - `UserStore.ProfileStats(ctx, userID int64) (domain.ProfileStats, error)` (queries `user_media_logs` & `user_lists` for counts, average rating, and 10-bucket histogram)
  - `ProfileService`: `Me(ctx, userID)`, `UpdateMe(ctx, userID, displayName, username, bio)`, `PublicProfile(ctx, username)`
  - `ProfileHandler`: `PublicRoutes(r)` (`GET /users/{username}`), `ProtectedRoutes(r)` (`GET /auth/me`, `PATCH /profile/me`)

- [ ] **Step 1: Write failing tests for auto-username registration, profile update validation, and public profile**

In `internal/service/auth_test.go`:
- `TestAuthService_Register_AutoGeneratesUniqueUsername`: registering two users with same `display_name` `"Budi"` creates `"budi"` and `"budi2"` (or suffixed variant) without failing.

In `internal/service/profile_test.go`:
- `TestProfileService_UpdateMe_RejectsInvalidUsername`: `"Bad Name!"` -> `domain.ErrInvalidUsername`.
- `TestProfileService_UpdateMe_RejectsTakenUsername`: duplicate username -> `domain.ErrUsernameTaken`.
- `TestProfileService_UpdateMe_RejectsBioOver300`: 301-char bio -> error.
- `TestProfileService_PublicProfile_OmitsEmail`: returns `username`, `display_name`, `bio`, `stats`, never email.

In `internal/handler/profile_test.go`:
- `TestProfileHandler_Me_ReturnsUsernameAndBio`: `GET /auth/me` returns `200` with `id`, `username`, `display_name`, `bio`.
- `TestProfileHandler_UpdateMe_Conflict409`: duplicate username returns `409`.
- `TestProfileHandler_PublicProfile_NotFound404`: unknown username returns `404`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/service/... ./internal/handler/...`
Expected: FAIL.

- [ ] **Step 3: Implement `UserStore` extensions, `AuthService.Register` username generation, `ProfileService`, and `ProfileHandler`**

- Update `UserStore` `ByEmail`, `ByID`, `Create` SQL to select/insert `username` and `bio`. In `isDuplicate` distinguish `uq_users_username` vs `email` constraint message so `Create` / `UpdateProfile` returns `domain.ErrUsernameTaken` vs `domain.ErrEmailTaken`.
- In `AuthService.Register`, derive base via `domain.GenerateUsernameBase(displayName, email)` and retry with numeric suffix (`2..99` or random suffix) on `domain.ErrUsernameTaken`.
- Implement `ProfileService` and `ProfileHandler` per **Interfaces**.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -race -v ./internal/repository/... ./internal/service/... ./internal/handler/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/repository/user.go internal/repository/user_test.go internal/service/ports.go internal/service/auth.go internal/service/auth_test.go internal/service/profile.go internal/service/profile_test.go internal/handler/profile.go internal/handler/profile_test.go
git commit -m "feat(profile): add user profiles, auto-username generation, and /auth/me"
```

---

### Task 3: Media Logs, Ratings, Reviews & Community Aggregations Backend

**Files:**
- Create: `internal/repository/log.go`
- Create: `internal/repository/log_test.go`
- Create: `internal/service/log.go`
- Create: `internal/service/log_test.go`
- Create: `internal/handler/log.go`
- Create: `internal/handler/log_test.go`

**Interfaces:**
- Consumes: Task 1 (`domain.MediaLog`, `MediaCommunityStats`, `ReviewItem`, `MostLikedItem`, `RatingToHalfSteps`), existing `FilmRepository.BySlug` & `SeriesRepository.BySlug`.
- Produces:
  - `LogStore` implementing `service.LogRepository`:
    - `Upsert(ctx, log domain.MediaLog) (domain.MediaLog, error)`
    - `Delete(ctx, userID int64, mediaType, mediaSlug string) error`
    - `GetByUserAndMedia(ctx, userID int64, mediaType, mediaSlug string) (*domain.MediaLog, error)`
    - `GetMediaStats(ctx, mediaType, mediaSlug string) (domain.MediaCommunityStats, error)`
    - `ListMediaReviews(ctx, mediaType, mediaSlug, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error)`
    - `ListUserLogs(ctx, userID int64, filter, mediaType, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error)`
    - `SetReviewLike(ctx, userID, logID int64, liked bool) (int, error)` (returns updated `like_count`)
    - `MostLiked(ctx, limit int) ([]domain.MostLikedItem, error)` (community ranked by `liked_count DESC, avg_rating DESC, watched_count DESC`, padded with top-rated `films` with `Source: "catalog"` if fewer than `limit`)
    - `RecentReviews(ctx, viewerID int64, limit int) ([]domain.ReviewItem, error)`
  - `LogService` & `LogHandler`:
    - `OptionalAuthRoutes(r)`: `GET /media/{type}/{slug}/community`, `GET /media/{type}/{slug}/reviews`, `GET /users/{username}/logs`, `GET /community/most-liked`, `GET /community/recent-reviews`
    - `ProtectedRoutes(r)`: `PUT /logs/{type}/{slug}`, `DELETE /logs/{type}/{slug}`, `POST /reviews/{logId}/like`, `DELETE /reviews/{logId}/like`

- [ ] **Step 1: Write failing tests for log state transitions, validation, cold-start most-liked, and handlers**

In `internal/service/log_test.go`:
- `TestLogService_Upsert_RejectsUnwatchWithRatingOrReview`: `watched=false` with `rating=4.0` or `review_text="bagus"` -> `domain.ErrCannotUnwatchRated`.
- `TestLogService_Upsert_AllowsLikedWithoutWatched`: `watched=false, liked=true, rating=nil, review=""` succeeds and saves `watched=false, liked=true`.
- `TestLogService_Upsert_AutoDeletesEmptyGhostRow`: `watched=false, liked=false, rating=nil, review="  "` calls `Delete` and returns `(nil, true, nil)` (`deleted=true`).
- `TestLogService_Upsert_RejectsInvalidRatingAndUnknownMedia`: `rating=3.3` -> `ErrInvalidRating`; unknown slug -> `ErrMediaNotFound`; `type="anime"` -> `ErrInvalidMediaType`.
- `TestLogService_Upsert_PopulatesSnapshotFromCatalog`: verifies `title`, `poster_url`, `release_year` are loaded from `FilmRepository`/`SeriesRepository`.
- `TestLogService_MostLiked_ColdStartFallback`: when community returns 0 items, returns catalog top-rated items with `Source == "catalog"`.

In `internal/handler/log_test.go`:
- `TestLogHandler_PutLog_204OnGhostDelete`: returns `204 No Content`.
- `TestLogHandler_PutLog_400OnCannotUnwatchRated`: returns `400 Bad Request`.
- `TestLogHandler_GetCommunityStats_OptionalAuth`: includes `my_log` when authenticated, `null` when anonymous.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/service/... ./internal/handler/...`
Expected: FAIL.

- [ ] **Step 3: Implement `LogStore`, `LogService`, and `LogHandler`**

Follow exact state-transition rules from Spec Section 6.2 and Review Focus:
- `GET /users/{username}/logs`: `filter=all` filters `watched = 1`; `filter=rated` filters `rating IS NOT NULL`; `filter=liked` filters `liked = 1`; `filter=reviews` filters `review_text IS NOT NULL AND TRIM(review_text) <> ''`.
- `MostLiked`: query `user_media_logs` grouped by `(media_type, media_slug)` where `liked = 1 OR rating IS NOT NULL`; if `len < limit`, query remaining from `films` ordered by `rating DESC, release_year DESC` excluding already-selected film slugs, tagged `Source: "catalog"`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -race -v ./internal/repository/... ./internal/service/... ./internal/handler/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/repository/log.go internal/repository/log_test.go internal/service/log.go internal/service/log_test.go internal/handler/log.go internal/handler/log_test.go
git commit -m "feat(logs): add media logs, ratings, reviews, and community aggregations"
```

---

### Task 4: Custom Lists Backend (`ListStore`, `ListService`, `ListHandler`) & Router/Main Wiring

**Files:**
- Create: `internal/repository/list.go`
- Create: `internal/repository/list_test.go`
- Create: `internal/service/list.go`
- Create: `internal/service/list_test.go`
- Create: `internal/handler/list.go`
- Create: `internal/handler/list_test.go`
- Modify: `internal/router/router.go`
- Modify: `cmd/api/main.go`

**Interfaces:**
- Consumes: Task 1–3 (`OptionalAuth`, `FilmRepository`, `SeriesRepository`, `UserRepository`, `ProfileHandler`, `LogHandler`).
- Produces:
  - `ListHandler`:
    - `OptionalAuthRoutes(r)`: `GET /lists`, `GET /lists/{id}`, `GET /users/{username}/lists`, `GET /community/popular-lists`
    - `ProtectedRoutes(r)`: `GET /lists/me`, `POST /lists`, `PATCH /lists/{id}`, `DELETE /lists/{id}`, `POST /lists/{id}/items`, `DELETE /lists/{id}/items/{type}/{slug}`, `PUT /lists/{id}/reorder`, `POST /lists/{id}/like`, `DELETE /lists/{id}/like`
  - `router.Deps` gains `Profile *handler.ProfileHandler`, `Log *handler.LogHandler`, `List *handler.ListHandler`.

- [ ] **Step 1: Write failing tests for private list isolation, owner-only mutations, item validation, and owner rating join**

In `internal/service/list_test.go`:
- `TestListService_GetDetail_PrivateListHiddenFromNonOwner`: non-owner or anonymous (`viewerID=0`) gets `domain.ErrListNotFound`; owner gets full `ListDetail`.
- `TestListService_ListByUser_PrivateListsOnlyForOwner`: anonymous gets only `is_public=true` lists; owner gets both public and private lists.
- `TestListService_AddItem_ValidatesMediaAndOwnership`: non-owner gets `domain.ErrForbidden`; invalid slug gets `domain.ErrMediaNotFound`.
- `TestListService_LikeList_RejectsPrivateList`: cannot like a private list (`domain.ErrListNotFound`).

In `internal/handler/list_test.go`:
- `TestListHandler_PrivateListReturns404`: anonymous `GET /lists/{id}` for private list -> `404`.
- `TestListHandler_OwnerCanCreateAddReorderAndDelete`: full happy-path lifecycle.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/service/... ./internal/handler/...`
Expected: FAIL.

- [ ] **Step 3: Implement `ListStore`, `ListService`, `ListHandler`, and wire into `router.go` and `cmd/api/main.go`**

- In `ListStore.GetDetail`, left-join `user_media_logs` on `(l.user_id, i.media_type, i.media_slug)` so each `ListItem` includes `owner_rating` (`*float64`) and `owner_liked` (`bool`).
- In `ListStore` list summary queries (`Browse`, `ByUser`, `PopularLists`, `Mine`), attach up to 4 `poster_urls` (ordered by `position ASC, added_at ASC`) in one batched query (no N+1).
- In `router.go`, mount `OptionalAuthRoutes` under a route group with `middleware.RateLimit(120, 1*time.Minute)` and `middleware.OptionalAuth(deps.Tokens)`; mount `ProtectedRoutes` under the existing `RequireAuth` group.
- Wire all stores, services, and handlers in `cmd/api/main.go`.

- [ ] **Step 4: Run full Go test suite & build `api.exe`**

Run:
```powershell
go test -race -count=1 ./...
go build -o api.exe ./cmd/api
```
Expected: All Go tests PASS with 0 race conditions; `api.exe` compiles cleanly.

- [ ] **Step 5: Commit**

```powershell
git add internal/repository/list.go internal/repository/list_test.go internal/service/list.go internal/service/list_test.go internal/handler/list.go internal/handler/list_test.go internal/router/router.go cmd/api/main.go
git commit -m "feat(lists): add custom lists backend and wire community routes"
```

---

### Task 5: Frontend API Client, `useAuth` Hydration & Shared Letterboxd UI Components

**Files:**
- Modify: `frontend/lib/api.js`
- Modify: `frontend/hooks/useAuth.js`
- Create: `frontend/lib/communityHelpers.js`
- Create: `frontend/lib/__tests__/community.test.mjs`
- Create: `frontend/components/community/StarRating.jsx`
- Create: `frontend/components/community/RatingHistogram.jsx`
- Create: `frontend/components/community/ReviewCard.jsx`
- Create: `frontend/components/community/ListCollageCard.jsx`

**Interfaces:**
- Consumes: Task 2–4 HTTP endpoints.
- Produces:
  - `frontend/lib/api.js`:
    - `auth.me()`
    - `profile`: `{ get(username), updateMe(data), getLogs(username, params), getLists(username, params) }`
    - `logs`: `{ getCommunity(type, slug), getReviews(type, slug, params), upsert(type, slug, data), remove(type, slug), likeReview(logId), unlikeReview(logId) }`
    - `lists`: `{ browse(params), mine(), create(data), get(id), update(id, data), remove(id), addItem(id, data), removeItem(id, type, slug), reorder(id, items), like(id), unlike(id) }`
    - `community`: `{ mostLiked(limit), recentReviews(limit), popularLists(limit) }`
  - `useAuth()` now exposes `user` (`{ id, username, display_name, bio }` when authenticated) and `refreshUser()`.
  - `StarRating({ value, onChange, size, readOnly })`, `RatingHistogram({ buckets, average, count })`, `ReviewCard({ review, onToggleLike, showMedia })`, `ListCollageCard({ list })`.

- [ ] **Step 1: Write failing unit tests for `communityHelpers.js`**

In `frontend/lib/__tests__/community.test.mjs`:
- `formatStarLabel`: `4.5` -> `"4.5"`, `3` -> `"3.0"`, `null` -> `""`.
- `normalizeHistogram`: fills all 10 buckets (`0.5`..`5.0`) with `count` and percentage `heightPct` (`0..100`) even when API returns sparse buckets or empty array.
- `getUserInitials`: `"Abil Liansyah"` -> `"AL"`, `"maru"` -> `"MA"`, `""` -> `"U"`.
- `getMediaHref`: `("film", "inception")` -> `"/film/inception"`, `("series", "dark")` -> `"/series/dark"`.

- [ ] **Step 2: Run frontend tests to verify they fail**

Run: `cd frontend; npm test`
Expected: FAIL (module not found).

- [ ] **Step 3: Implement `communityHelpers.js`, `api.js` namespaces, `useAuth.js` hydration, and the 4 shared UI components**

- `useAuth.js`: When `auth.isAuthenticated()` is true (or right after `login`/`register`), fetch `auth.me()` and store `{ id, username, display_name, bio }` in `user`; if `auth.me()` returns 401, existing `auth:unauthorized` handler clears state.
- `StarRating.jsx`: Supports hover + left/right-half click for `0.5` increments, clicking the currently selected value clears rating to `null`, accessible `aria-label` in Indonesian.
- `RatingHistogram.jsx`: 10 slim vertical amber bars (`0.5★`–`5.0★`) with hover tooltip showing count + average rating display.
- `ReviewCard.jsx`: Mini `2:3` poster (when `showMedia=true`), title link, author `@username` link (`/u/[username]`), stars + ❤️ badge, spoiler blur overlay (`"Mengandung spoiler — klik untuk lihat"`), and interactive ❤️ like button.
- `ListCollageCard.jsx`: Signature Letterboxd 4-poster overlapping horizontal collage (with dark fallback placeholders when `< 4` items), list title, author `@username`, item count (`"12 judul"`), and ❤️ like count.

- [ ] **Step 4: Run tests & lint**

Run:
```powershell
cd frontend; npm test; npx next lint --file lib/api.js --file hooks/useAuth.js --file lib/communityHelpers.js --file components/community/StarRating.jsx --file components/community/RatingHistogram.jsx --file components/community/ReviewCard.jsx --file components/community/ListCollageCard.jsx
```
Expected: All tests PASS; 0 lint errors.

- [ ] **Step 5: Commit**

```powershell
git add frontend/lib/api.js frontend/hooks/useAuth.js frontend/lib/communityHelpers.js frontend/lib/__tests__/community.test.mjs frontend/components/community/
git commit -m "feat(frontend): add community API client, auth profile sync, and Letterboxd UI primitives"
```

---

### Task 6: Detail Page Letterboxd Action Bar, Log/Review Modal & Community Reviews

**Files:**
- Create: `frontend/components/community/MediaActionBar.jsx`
- Create: `frontend/components/community/LogReviewModal.jsx`
- Create: `frontend/components/community/AddToListModal.jsx`
- Create: `frontend/components/community/CommunityReviewsSection.jsx`
- Modify: `frontend/app/film/[slug]/page.js`
- Modify: `frontend/app/series/[slug]/page.js`

**Interfaces:**
- Consumes: Task 5 (`logs`, `lists`, `useAuth`, `StarRating`, `RatingHistogram`, `ReviewCard`).
- Produces:
  - `MediaActionBar({ mediaType, mediaSlug, title, posterUrl, communityStats, onStatsChange })`
  - `CommunityReviewsSection({ mediaType, mediaSlug, communityStats, onOpenLogModal })`

- [ ] **Step 1: Implement `LogReviewModal.jsx` and `AddToListModal.jsx`**

- `LogReviewModal`: Form with watched date (`watched_at` `<input type="date">`), `StarRating`, ❤️ like toggle, review textarea, `"Mengandung Spoiler"` checkbox, `"Simpan Log"` button, and `"Hapus Log"` button (if existing log). Calls `logs.upsert` / `logs.remove` and triggers parent refresh.
- `AddToListModal`: Fetches `lists.mine()`, shows checklist of user's lists with `+ Tambah` / `✓ Ditambahkan` toggle, optional note field, and inline `"Buat List Baru"` quick form (`lists.create` then immediately `lists.addItem`).

- [ ] **Step 2: Implement `MediaActionBar.jsx` and `CommunityReviewsSection.jsx`**

- `MediaActionBar`:
  - Quick buttons: **Ditonton (👁)**, **Suka (❤️)**, inline `StarRating`, **Tulis Review**, and **+ List**.
  - Unauthenticated click redirects to `/login`.
  - Clicking **Ditonton (👁)** to unmark when `my_log` has a `rating` or `review_text` opens a confirmation prompt (`"Hapus log termasuk rating dan review-mu?"`) and calls `logs.remove` on confirm.
- `CommunityReviewsSection`:
  - Renders `RatingHistogram` + MARU stats (ditonton, disukai, rata-rata rating) + sort tabs (`Populer` / `Terbaru`) + list of `ReviewCard` (`showMedia={false}`) with interactive ❤️ review like toggle + empty-state CTA (`"Belum ada review — tulis review pertamamu"`).

- [ ] **Step 3: Integrate into `frontend/app/film/[slug]/page.js` and `frontend/app/series/[slug]/page.js`**

- Fetch `logs.getCommunity('film'|'series', slug)` alongside film/series detail.
- Render `MediaActionBar` right below the primary `Tonton` / `Watchlist` buttons and `CommunityReviewsSection` below the synopsis/episodes section.

- [ ] **Step 4: Lint & build check**

Run:
```powershell
cd frontend; npx next lint --file components/community/MediaActionBar.jsx --file components/community/LogReviewModal.jsx --file components/community/AddToListModal.jsx --file components/community/CommunityReviewsSection.jsx --file "app/film/[slug]/page.js" --file "app/series/[slug]/page.js"
```
Expected: 0 ESLint errors.

- [ ] **Step 5: Commit**

```powershell
git add frontend/components/community/MediaActionBar.jsx frontend/components/community/LogReviewModal.jsx frontend/components/community/AddToListModal.jsx frontend/components/community/CommunityReviewsSection.jsx "frontend/app/film/[slug]/page.js" "frontend/app/series/[slug]/page.js"
git commit -m "feat(detail): add Letterboxd action bar, log/review modal, and community reviews"
```

---

### Task 7: Custom Lists Pages (`/lists` & `/lists/[id]`) + Create/Edit Modal

**Files:**
- Create: `frontend/components/community/ListFormModal.jsx`
- Create: `frontend/app/lists/page.js`
- Create: `frontend/app/lists/[id]/page.js`

**Interfaces:**
- Consumes: Task 5 (`lists`, `catalog`, `series`, `mergeSearchResults`, `useAuth`, `ListCollageCard`, `StarRating`).
- Produces: Public & owner routes `/lists` and `/lists/[id]`.

- [ ] **Step 1: Implement `ListFormModal.jsx`**

Reusable modal for creating (`POST /lists`) and editing (`PATCH /lists/{id}`): title (required, max 120), description, `Publik / Privat` switch, `Bernomor (Ranked)` switch.

- [ ] **Step 2: Implement `frontend/app/lists/page.js`**

- Wrap `useSearchParams()` in `<Suspense>` (required for Next.js static build).
- Tabs: `Jelajahi` (public lists, sort `Populer` / `Terbaru`, search input) and `List Saya` (when authenticated).
- Header button `+ Buat List Baru` (redirects to `/login` if logged out, else opens `ListFormModal`).
- Renders responsive grid of `ListCollageCard`.

- [ ] **Step 3: Implement `frontend/app/lists/[id]/page.js`**

- Header: Title, description, author link (`/u/[username]`), `Privat` badge if private, ❤️ like button with live count (hidden/disabled for private lists), and owner controls (`Edit List`, `Hapus List`).
- Owner inline **"Tambah Film / Serial"** search bar using `catalog.search` + `series.list` + `mergeSearchResults`, with optional note input to call `lists.addItem`.
- Poster grid of list items: rank badge (`#1`, `#2`, ...) if `is_ranked`, poster link to `/film/[slug]` or `/series/[slug]`, **list owner's personal star rating** (`owner_rating`) & ❤️ badge, optional item note, and owner up/down reorder (`lists.reorder`) & remove (`lists.removeItem`) buttons.

- [ ] **Step 4: Lint check**

Run:
```powershell
cd frontend; npx next lint --file components/community/ListFormModal.jsx --file app/lists/page.js --file "app/lists/[id]/page.js"
```
Expected: 0 ESLint errors.

- [ ] **Step 5: Commit**

```powershell
git add frontend/components/community/ListFormModal.jsx frontend/app/lists/page.js "frontend/app/lists/[id]/page.js"
git commit -m "feat(lists-ui): add /lists directory, list detail page, and create/edit modal"
```

---

### Task 8: Public User Profile (`/u/[username]`) & Navbar Updates

**Files:**
- Create: `frontend/app/u/[username]/page.js`
- Modify: `frontend/components/Navbar.jsx`

**Interfaces:**
- Consumes: Task 5 (`profile`, `logs`, `useAuth`, `StarRating`, `RatingHistogram`, `ReviewCard`, `ListCollageCard`, `getUserInitials`, `getMediaHref`).
- Produces: Public profile page `/u/[username]` and updated `Navbar` links.

- [ ] **Step 1: Implement `frontend/app/u/[username]/page.js`**

- Header: Initials avatar, `display_name`, `@username`, `bio`, member-since date, and `Edit Profil` button (visible only when `user?.username === profile.username`).
- Edit Profil modal: edits `display_name`, `username`, `bio` via `profile.updateMe`, calls `refreshUser()`, and navigates to `/u/${newUsername}` if username changed.
- Stats strip: Total Ditonton, Total Disukai, Total Review, Total List + `RatingHistogram`.
- Tabs:
  - **Ditonton & Rating**: Filter pills (`Semua Ditonton`, `Diberi Rating`, `Disukai`) + media filter (`Semua`, `Film`, `Serial TV`) + poster grid showing user's `StarRating` & ❤️ under each poster.
  - **Review**: List of `ReviewCard` (`showMedia={true}`) with ❤️ like toggle.
  - **List**: Grid of `ListCollageCard` (shows `Privat` badge on owner's private lists).

- [ ] **Step 2: Update `frontend/components/Navbar.jsx`**

- Add `{ href: '/lists', label: 'List', icon: ListBullets }` (from `@phosphor-icons/react`) to `NAV_LINKS`.
- In the authenticated user dropdown (and mobile menu), add **Profil Saya** (`/u/${user.username}`, fallback `/watchlist` while loading) and **List Saya** (`/lists?tab=mine`) above existing `Watchlist` and `Keluar`.

- [ ] **Step 3: Lint check**

Run:
```powershell
cd frontend; npx next lint --file "app/u/[username]/page.js" --file components/Navbar.jsx
```
Expected: 0 ESLint errors.

- [ ] **Step 4: Commit**

```powershell
git add "frontend/app/u/[username]/page.js" frontend/components/Navbar.jsx
git commit -m "feat(profile-ui): add /u/[username] public profile page and navbar links"
```

---

### Task 9: Redesigned Homepage (`/`) & Full-Stack Verification

**Files:**
- Modify: `frontend/app/page.js`

**Interfaces:**
- Consumes: Existing `HeroSection`, `FilmRow`, `SeriesRow`, `FilmGrid`, `history`, `catalog`, `series`, `/api/featured` + Task 5 `community` (`mostLiked`, `recentReviews`, `popularLists`), `ReviewCard`, `ListCollageCard`.

- [ ] **Step 1: Redesign `frontend/app/page.js` below `HeroSection`**

Keep `<HeroSection initialSlides={heroSlides} />` untouched at the top. Fetch `/api/featured`, `community.mostLiked(16)`, `community.recentReviews(6)`, `community.popularLists(6)`, `seriesApi.list({ limit: 20 })`, and `catalog.list({ limit: 24, offset: 0 })` in parallel. Render the exact 7 sections below the Hero:
1. **Lanjutkan Menonton** (only when `isAuthenticated && continueWatching.length > 0`)
2. **Sedang Populer** (`popularThisYear` from `/api/featured`, fallback to `recentFilms.slice(0, 16)`)
3. **Paling Banyak Disukai** (`mostLiked` row — shows ❤️ count badge on `source === 'community'` items and ★ rating badge on fallback items)
4. **Review Terbaru Komunitas** (3-column responsive grid of `ReviewCard` with interactive ❤️ like toggle; when empty, shows compact dark CTA card `"Jadilah yang pertama menulis review di MARU"` linking to `/films`)
5. **List Populer** (3-column responsive grid of `ListCollageCard` + header `+ Buat List` button linking to `/lists`; when empty, shows compact dark CTA card `"Buat List Film Pertamamu"` linking to `/lists`)
6. **Serial TV Populer** (`SeriesRow`)
7. **Jelajahi / Baru Ditambahkan** (`FilmGrid` with `viewAllHref="/films"`)

Remove the old duplicate `Trending Hari Ini` and `Populer Minggu Ini` rows.

- [ ] **Step 2: Run full backend + frontend verification suite**

Run:
```powershell
go test -race -count=1 ./...
cd frontend; npm test; npx next lint; npm run build
```
Expected:
- Go tests: all PASS, 0 race warnings.
- Frontend tests: all PASS.
- `next lint`: 0 errors.
- `npm run build`: exits 0 cleanly.

- [ ] **Step 3: Live smoke test against running Go API (`:8080`) and Next.js (`:3000`)**

Restart `.\api.exe` with the newly built binary and verify:
- `GET http://localhost:8080/healthz` -> `200 healthy`
- `GET http://localhost:8080/community/most-liked` -> `200` with 16 items (fallback populated)
- `GET http://localhost:8080/community/recent-reviews` -> `200` `[]` (or items)
- `GET http://localhost:8080/community/popular-lists` -> `200` `[]` (or items)
- `GET http://localhost:3000/` -> `200` HTML
- `GET http://localhost:3000/lists` -> `200` HTML

- [ ] **Step 4: Commit**

```powershell
git add frontend/app/page.js
git commit -m "feat(home): redesign homepage with Letterboxd community sections"
```
