# Design Doc: MARU Letterboxd Community System & Homepage Redesign

**Date**: 2026-12-07  
**Status**: Ready for User Approval (Builder Check Complete)  
**Project Size**: Full Project (Full-Stack: MySQL Migrations + Go Backend + Next.js Frontend)  
**Target Branch**: `feat/letterboxd-community-homepage` (branched after `feat/hero-hd-tmdb-logo`)

---

## 1. Intent & The Why

MARU currently functions purely as a streaming catalog: users land on the homepage, pick a title from static rows, and watch it. The user wants MARU to become a **hybrid streaming + film-lover community platform** inspired by **Letterboxd**:
- Users can discover which films/series are **popular** and **most liked** by the community.
- Users can **log** films/series they have watched, give **half-star ratings (`0.5–5.0★`)**, **like (`❤️`)**, and write **reviews**.
- Users can create **custom lists** of films/series (with ratings and optional notes) and browse lists made by others.
- The **homepage** is redesigned below the existing full-screen HD Hero (with TMDB PNG logos and auto-trailer, which is preserved as-is) to blend streaming discovery with live community activity instead of repeating catalog rows.

---

## 2. Goals, Non-Goals, and Anti-Goals

### Goals
1. **Preserve the Hero**: Keep `HeroSection.jsx` (full-screen `95vh` HD `/original` TMDB backdrop, official PNG title logo, italic tagline, 2s/30s YouTube trailer auto-play) unchanged.
2. **Homepage Redesign**: Replace the repetitive rows below the Hero with a curated 7-section layout combining streaming discovery and Letterboxd community signals.
3. **Letterboxd Core (Public & Lightweight Community)**:
   - Log watched status (`watched`), half-star rating (`0.5–5.0` in `0.5` increments), like (`❤️`), optional review text (`review_text`), spoiler flag (`contains_spoiler`), and `watched_at` date for both **Film** and **Serial TV**.
   - Like other users' reviews (`review_likes`) and lists (`list_likes`).
   - Create, edit, reorder, and delete **Custom Lists** (`public` or `private`) containing films and/or series, with optional per-item notes.
   - Public **User Profile** (`/u/[username]`) showcasing watch stats, rated/watched catalog, reviews, and public lists.
4. **Graceful Cold-Start**: When the community database is brand new (0 likes, 0 reviews, or 0 lists), the homepage must still look rich and inviting—never broken or empty.

### Non-Goals (Deferred to Future Versions)
- **Follow / Unfollow & Friend Activity Feeds** (explicitly deferred from v1).
- **Threaded Comments on Reviews or Lists** (likes only in v1).
- **Multi-entry Rewatch Diary & `rewatch` flag** (each user has one unified log record per media item in v1 with an optional `watched_at` date; multi-entry rewatch tracking is deferred to v2 — *Agent call*).
- **Auto-logging from Streaming Playback** (`watch_history` for "Lanjutkan Menonton" and `user_media_logs` for Letterboxd logs are strictly independent; marking a title as `watched` is always an explicit manual user action — *User decision*).
- **Avatar image file upload / object storage** (v1 uses initials avatar + optional color/URL; no S3/R2 upload pipeline).

### Anti-Goals
- Do **not** degrade Hero load time or break the existing `/api/featured` TMDB pipeline.
- Do **not** break existing `/watchlist` or `/history` ("Lanjutkan Menonton") functionality.
- Do **not** expose `private` lists or user emails on any public endpoint.
- Do **not** require login just to browse the homepage, community reviews, public lists, or public profiles (login is only required for write actions: logging, rating, liking, reviewing, creating/editing lists, editing own profile).

---

## 3. Constraints

- **Stack**: Go (`chi/v5`, `database/sql` + MySQL 8, `slog`, JWT Bearer auth) + Next.js App Router (`frontend/`, Tailwind CSS, `@phosphor-icons/react`).
- **Database**: MySQL 8 (`InnoDB`, `utf8mb4_unicode_ci`). Migrations live in `migrations/` (`0012_letterboxd_core.up.sql` and `.down.sql`).
- **Media Identity**: Consistent with `watch_history` (`0010_watch_history.up.sql`), MARU stores films and series in separate tables (`films`, `series`) identified publicly by `(media_type, media_slug)` where `media_type IN ('film', 'series')`.
- **Auth & Optional Auth**: Existing `middleware.RequireAuth` enforces JWT on protected routes. Some public community endpoints (e.g., `GET /media/{type}/{slug}/reviews`, `GET /lists/{id}`, `GET /community/recent-reviews`) benefit from **optional authentication** (`middleware.OptionalAuth`) so logged-in viewers see `liked_by_me: true/false` and private-list ownership without blocking anonymous visitors.
- **Language**: All user-facing UI copy is in **Indonesian** (matching MARU's existing UI).

---

## 4. Approaches Considered

### Approach A — Unified Full-Stack Build in Go + MySQL (Selected)
- Add one clean migration (`0012_letterboxd_core`) with `user_media_logs`, `review_likes`, `user_lists`, `user_list_items`, `list_likes`, and lightweight profile columns (`username`, `bio`) on `users`.
- Build layered Go packages (`domain` → `repository` → `service` → `handler` → `router`) for Logs/Reviews, Lists, Profiles, and Community Aggregations.
- Build the frontend pages (`/film/[slug]` & `/series/[slug]` Action Bar + Reviews, `/lists` & `/lists/[id]`, `/u/[username]`, and redesigned `/`) in one cohesive architecture.
- **Trade-offs**: Full-project scope across DB/API/UI, but clean, unified, and directly delivers every requested feature without reworking the homepage twice.

### Approach B — Split into Two Sequential Projects
- Project 1: Logs/Ratings/Reviews + partial Homepage redesign (no Lists). Project 2: Custom Lists + Profiles + second Homepage pass.
- **Trade-offs**: Faster first milestone, but touches Homepage twice and delays Custom Lists (a core part of the user's request).

### Approach C — Strict Multi-Entry Diary Schema
- Separate `user_media_status` from multi-row `diary_entries` so every rewatch creates a distinct dated review/rating row.
- **Trade-offs**: Exact Letterboxd rewatch fidelity, but significantly higher query, aggregation, and modal complexity for v1.

**Decision**: User selected **Approach A**.

---

## 5. Data Model (`migrations/0012_letterboxd_core.up.sql`)

### 5.1 `users` Table Additions
Add public profile fields to `users`:
- `username VARCHAR(40) NULL UNIQUE` (backfilled on migration for existing rows as `CONCAT('user', id)`, and auto-generated on new registration from `display_name`/email prefix + numeric suffix if taken; editable by user with regex `^[a-z0-9_]{3,30}$`).
- `bio VARCHAR(300) NOT NULL DEFAULT ''`.

*(Agent call: Making `username` auto-generated for existing accounts avoids breaking existing users and keeps registration frictionless without forcing an extra required field immediately, while allowing users to customize it on their profile.)*

### 5.2 `user_media_logs`
Unified table for watched status, half-star rating, like, and review per user per media item:
```sql
CREATE TABLE IF NOT EXISTS user_media_logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    media_type ENUM('film', 'series') NOT NULL,
    media_slug VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    poster_url TEXT,
    release_year INT NOT NULL DEFAULT 0,
    watched TINYINT(1) NOT NULL DEFAULT 1,
    liked TINYINT(1) NOT NULL DEFAULT 0,
    rating TINYINT UNSIGNED NULL, -- 1..10 representing 0.5..5.0 stars (NULL = unrated)
    review_text TEXT NULL,
    contains_spoiler TINYINT(1) NOT NULL DEFAULT 0,
    watched_at DATE NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_user_media_log (user_id, media_type, media_slug),
    INDEX idx_logs_media_updated (media_type, media_slug, updated_at DESC),
    INDEX idx_logs_media_liked (media_type, media_slug, liked),
    INDEX idx_logs_user_updated (user_id, updated_at DESC),
    INDEX idx_logs_recent_reviews (updated_at DESC),
    CONSTRAINT fk_logs_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT chk_logs_rating CHECK (rating IS NULL OR (rating >= 1 AND rating <= 10))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```
- **Rating representation**: Stored as integer `1..10` in MySQL (`1` = `0.5★`, `10` = `5.0★`) to avoid floating-point rounding bugs; API accepts & returns decimal `0.5..5.0` (step `0.5`) or `null`.
- **Snapshot metadata (`title`, `poster_url`, `release_year`)**: Stored alongside `(media_type, media_slug)` (same pattern as `watch_history`) so community feeds, profiles, and list collages render in O(1) without polymorphic joins across `films` and `series`. Server populates/verifies these from `FilmStore`/`SeriesStore` on write so clients cannot spoof arbitrary titles.

### 5.3 `review_likes`
```sql
CREATE TABLE IF NOT EXISTS review_likes (
    user_id BIGINT NOT NULL,
    log_id BIGINT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, log_id),
    INDEX idx_review_likes_log (log_id),
    CONSTRAINT fk_rlike_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_rlike_log FOREIGN KEY (log_id) REFERENCES user_media_logs (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### 5.4 `user_lists`, `user_list_items`, and `list_likes`
```sql
CREATE TABLE IF NOT EXISTS user_lists (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(120) NOT NULL,
    description TEXT NULL,
    is_public TINYINT(1) NOT NULL DEFAULT 1,
    is_ranked TINYINT(1) NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_lists_user_updated (user_id, updated_at DESC),
    INDEX idx_lists_public_updated (is_public, updated_at DESC),
    CONSTRAINT fk_lists_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_list_items (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    list_id BIGINT NOT NULL,
    media_type ENUM('film', 'series') NOT NULL,
    media_slug VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    poster_url TEXT,
    release_year INT NOT NULL DEFAULT 0,
    position INT NOT NULL DEFAULT 0,
    note VARCHAR(500) NOT NULL DEFAULT '',
    added_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_list_media (list_id, media_type, media_slug),
    INDEX idx_list_items_order (list_id, position ASC, added_at ASC),
    CONSTRAINT fk_list_items_list FOREIGN KEY (list_id) REFERENCES user_lists (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS list_likes (
    user_id BIGINT NOT NULL,
    list_id BIGINT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, list_id),
    INDEX idx_list_likes_list (list_id),
    CONSTRAINT fk_llike_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_llike_list FOREIGN KEY (list_id) REFERENCES user_lists (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

---

## 6. Backend API Design (Go)

### 6.1 Auth & Profile Endpoints
- `GET /auth/me` (protected): Now also returns `username` and `bio`.
- `PATCH /profile/me` (protected): Update `display_name`, `username` (validated unique `^[a-z0-9_]{3,30}$`), `bio` (max 300 chars).
- `GET /users/{username}` (public): Returns public profile (`username`, `display_name`, `bio`, `created_at`, stats: `watched_count`, `liked_count`, `review_count`, `list_count`, `average_rating`, rating distribution histogram `0.5..5.0`).
- `GET /users/{username}/logs?filter=all|rated|liked|reviews&media_type=all|film|series&sort=recent|rating_desc&limit=24&offset=0` (public): Paginated logs/ratings/reviews for that user.
- `GET /users/{username}/lists?limit=20&offset=0` (public + optional auth): Public lists by that user (plus private lists if the authenticated requester is the owner), each including `item_count`, `like_count`, `liked_by_me`, and up to 4 preview `poster_urls` for the collage card.

### 6.2 Media Logs, Ratings & Reviews
- `GET /media/{type}/{slug}/community` (public + optional auth):
  - Returns aggregated stats for the title: `watched_count`, `liked_count`, `rating_count`, `average_rating` (`0.0–5.0`), `rating_histogram` (counts for `0.5` through `5.0`), and `my_log` (if logged in, else `null`).
- `GET /media/{type}/{slug}/reviews?sort=popular|recent&limit=10&offset=0` (public + optional auth):
  - Returns logs where `review_text` is non-empty, including author (`username`, `display_name`), `rating`, `liked`, `review_text`, `contains_spoiler`, `watched_at`, `like_count`, `liked_by_me`.
- `PUT /logs/{type}/{slug}` (protected):
  - Upserts the user's log for `(type, slug)`. Body: `{ watched, liked, rating, review_text, contains_spoiler, watched_at }`.
  - Validates `type` in `film|series`, verifies slug exists in `FilmStore` or `SeriesStore`, validates `rating` is `null` or multiple of `0.5` in `[0.5, 5.0]`.
  - **State-transition rules** *(Agent call)*:
    - If `rating != null` or trimmed `review_text != ""` and `watched == false`, return `400 Bad Request` (`"cannot unwatch while rating or review exists; delete log instead"`). In the UI, clicking **Ditonton (👁)** to unmark a rated/reviewed title prompts confirmation and calls `DELETE /logs/{type}/{slug}`.
    - Setting `liked = true` without `watched = true` is allowed (same as Letterboxd heart-without-log). `GET /users/{username}/logs?filter=all` returns rows where `watched = 1`, while `filter=liked` returns rows where `liked = 1`.
    - If an update results in `watched == false && liked == false && rating == null && trimmed(review_text) == ""`, the server automatically deletes the row and returns `204 No Content` so no empty ghost records exist.
- `DELETE /logs/{type}/{slug}` (protected): Removes the user's log completely.
- `POST /reviews/{logId}/like` & `DELETE /reviews/{logId}/like` (protected): Toggle like on a review.

### 6.3 Custom Lists
- `GET /lists?sort=popular|recent&q=&limit=20&offset=0` (public + optional auth): Browse public lists with 4-poster collage previews, author info, `item_count`, `like_count`, `liked_by_me`.
- `GET /lists/me` (protected): All lists owned by the current user (public + private), used by the "Tambah ke List" modal.
- `POST /lists` (protected): Create a list (`title`, `description`, `is_public`, `is_ranked`).
- `GET /lists/{id}` (public + optional auth): Full list detail + ordered items (each item also includes the list owner's rating from `user_media_logs` if they rated that title!). Returns `404` if private and requester is not the owner.
- `PATCH /lists/{id}` (protected, owner only): Update list metadata (`title`, `description`, `is_public`, `is_ranked`).
- `DELETE /lists/{id}` (protected, owner only): Delete list.
- `POST /lists/{id}/items` (protected, owner only): Add `(media_type, media_slug, note)` to list (verifies media exists in DB).
- `DELETE /lists/{id}/items/{type}/{slug}` (protected, owner only): Remove item from list.
- `PUT /lists/{id}/reorder` (protected, owner only): Reorder items by passing ordered `[{ media_type, media_slug }]`.
- `POST /lists/{id}/like` & `DELETE /lists/{id}/like` (protected): Toggle like on a public list.

### 6.4 Community Homepage Aggregation Endpoints
- `GET /community/most-liked?limit=16` (public):
  - Ranks media by `(liked_count DESC, avg_rating DESC, watched_count DESC)` from `user_media_logs`.
  - **Cold-start fallback**: If fewer than `limit` items have community likes/ratings, appends top-rated films from `films` (deduplicated) with `source: "catalog"` vs `source: "community"` so the row is always full and badges display accurately (❤️ count for community items, ★ TMDB/catalog rating for fallback items).
- `GET /community/recent-reviews?limit=6` (public + optional auth):
  - Returns latest public reviews (non-empty `review_text`), ordered by `created_at DESC`, with author, poster, title, rating, spoiler flag, `like_count`, `liked_by_me`.
- `GET /community/popular-lists?limit=6` (public + optional auth):
  - Returns public lists with at least 1 item, ordered by `(like_count DESC, updated_at DESC)`, with up to 4 preview posters, author, `item_count`, `like_count`.

---

## 7. Frontend Experience & Pages

### 7.1 Redesigned Homepage (`/`)
Preserves `HeroSection` (`95vh` full-screen HD backdrop, PNG logo, italic tagline, 2s/30s trailer) untouched. Below the Hero, renders 7 focused sections:

1. **Lanjutkan Menonton** *(conditional: authenticated users with watch history only)*
2. **Sedang Populer** *(horizontal poster row from `/api/featured` `popularThisYear`, falling back to trending catalog)*
3. **Paling Banyak Disukai (Most Liked)** *(horizontal poster row from `/community/most-liked`, showing ❤️ community likes + ★ rating badge)*
4. **Review Terbaru Komunitas** *(horizontal grid/row of 3–6 Letterboxd-style review cards: mini poster, title, user stars, truncated review with spoiler blur if flagged, author link `/u/[username]`, ❤️ like button)*
   - *Cold-start state*: If 0 reviews exist yet, shows a sleek compact dark card CTA (*"Jadilah yang pertama menulis review di MARU"*) linking to `/films` instead of an awkward empty gap.
5. **List Populer / Pilihan** *(grid/row of 3–4 Letterboxd-style 4-poster overlapping collage cards with list title, author, film count, ❤️ count + header button `+ Buat List`)*
   - *Cold-start state*: If 0 public lists exist yet, shows a clean compact CTA card (*"Buat List Film Pertamamu — kumpulkan film favorit beserta ratingmu"*).
6. **Serial TV Populer** *(existing `SeriesRow`)*
7. **Jelajahi / Baru Ditambahkan** *(existing `FilmGrid` with `"Lihat Semua"` → `/films`)*

*(Removed the duplicate `Populer Minggu Ini` row and redundant `Trending Hari Ini` duplication so every section on the homepage has a distinct purpose.)*

### 7.2 Film & Series Detail Pages (`/film/[slug]`, `/series/[slug]`)
- **Letterboxd Action Bar** (right alongside the existing `Tonton` & `Watchlist` buttons):
  - Quick toggles: **Ditonton (👁)**, **Suka (❤️)**, interactive **Half-Star Rating (`0.5–5★`)**, **Tulis Review / Log**, and **+ Tambah ke List**.
  - Clicking any write action while logged out redirects cleanly to `/login`.
- **Log & Review Modal**:
  - Set watched date (`watched_at`), half-star rating, like toggle, review textarea, `"Mengandung Spoiler"` checkbox, and Save / Delete Log.
- **Komunitas MARU Section** (below synopsis / episodes):
  - Compact **Rating Histogram** (10 bars from `0.5★` to `5.0★`) + average MARU rating + watched/liked counters.
  - **Review Komunitas** list with sort toggle (*Populer* / *Terbaru*), spoiler reveal toggle, and ❤️ like button per review.

### 7.3 Custom Lists (`/lists` & `/lists/[id]`)
- **`/lists`**: Browse public community lists (sort *Populer* / *Terbaru*, search by title), tab *"List Saya"* for logged-in users, and `+ Buat List Baru` button.
- **Create/Edit List Modal**: Title, description, `Publik / Privat` toggle, `Bernomor (Ranked 1, 2, 3...)` toggle.
- **Add-to-List Modal** (accessible from any film/series detail page): Shows checklist of user's existing lists + inline *"Buat List Baru"* input + optional note per item.
- **`/lists/[id]`**: Header with list title, description, author link, ❤️ like button, edit/delete controls (for owner), and poster grid showing each item's rank badge (if ranked), the **list creator's personal star rating** (if they rated it), and optional note. Owner can add films/series directly via inline search, remove items, or reorder items.

### 7.4 Public User Profile (`/u/[username]`)
- **Header**: Initials avatar, `DisplayName`, `@username`, `bio`, member-since date, and *"Edit Profil"* button (owner only).
- **Stats Strip**: Total Ditonton, Total Disukai, Total Review, Total List, plus mini Rating Histogram.
- **Tabs**:
  - **Ditonton & Rating**: Filterable poster grid showing each film/series with the user's star rating & ❤️ icon beneath the poster.
  - **Review**: Chronological list of the user's reviews with poster, stars, date, and ❤️ count.
  - **List**: Grid of the user's public custom lists (plus private badge for owner) with 4-poster collages.

### 7.5 Navigation Updates (`Navbar.jsx`)
- Add **List** (`/lists`) link to `NAV_LINKS` alongside `Beranda`, `Film`, `Serial TV`.
- In the authenticated user dropdown menu, add **Profil Saya** (`/u/[myUsername]`) and **List Saya** (`/lists?tab=mine`) alongside existing `Watchlist` and `Keluar`.

---

## 8. What Is Left to the Builder

The implementation planner / builder may decide:
- Exact visual styling details (border opacity, card spacing, star icon hover/half-click mechanics, skeleton loaders, toast notifications) consistent with MARU's dark `#0a0a0c` + rose-red (`#e11d48`) + amber star (`#f59e0b`) palette.
- Exact Go struct/interface naming and SQL query structuring inside `internal/domain`, `internal/repository`, `internal/service`, and `internal/handler`, following existing repository/service patterns (e.g., `WatchlistStore`, `HistoryStore`).
- Whether to implement drag-and-drop or up/down arrow buttons for list item reordering (up/down buttons are acceptable and mobile-friendly for v1).
- Exact unit test and integration test breakdown (Go `go test -race ./...` + frontend tests + `next lint` + `npm run build`).
