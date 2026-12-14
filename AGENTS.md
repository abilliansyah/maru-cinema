# AGENTS.md — MARU Cinema Project Guide for AI Coding Assistants

This document is the primary context file for AI coding agents working on **MARU Cinema** (`film-api` + Next.js frontend). Read this before making architectural, backend, database, or UI changes.

---

## 1. Project Overview

**MARU Cinema** is a full-stack **hybrid streaming + Letterboxd-style film community platform** built with:
- **Backend**: Go (`chi/v5`, `database/sql` + MySQL 8, `slog`, opaque `maru_session` HttpOnly cookie auth, bcrypt, `net/smtp`) serving port `8080`.
- **Frontend**: Next.js 14 App Router (`frontend/`, React, Tailwind CSS, `@phosphor-icons/react`, `hls.js`) serving port `3000`.
- **Database**: MySQL 8 (`InnoDB`, `utf8mb4_unicode_ci`) with migrations `000001` through `0016` in `migrations/` (including `0015_series_episode_progress` for `watch_history` `season_number`/`episode_number` + `series_episode_progress`, and `0016_user_favorites` for user Top 4 favorites).
- **External Integrations**:
  - **IDLIX dynamic mirrors** (`internal/idlix/`): auto-discovery & persistence (`MirrorManager`), HLS/subtitle stream resolution (`Resolver` with MySQL-persisted session cookies), periodic incremental auto-sync & on-demand search/import (`CatalogSyncer`), and series season/episode fetching (`SeriesFetcher`).
  - **TMDB API** (`frontend/lib/tmdb.js`, `frontend/app/api/featured/route.js`, `frontend/app/api/tmdb/route.js`): key rotation manager, HD `/original` backdrops, official PNG title logos, taglines, ratings, and YouTube trailer auto-lookup.
  - **Transactional Email / Mailpit** (`internal/mail/`): SMTP delivery for email verification, password reset, email change confirmation, and security change notices (defaults to local Mailpit on `localhost:1025`).

---

## 2. Repository Map

```text
cmd/
  api/main.go               # HTTP API composition root (wires DB, IDLIX, services, handlers, graceful shutdown)
  ingest/                   # CLI bulk ingester (-idlix, -series)
  migrate/                  # Migration runner
  seed/                     # Initial seed utility
internal/
  config/config.go          # Env loader (.env): ADDR, MYSQL_DSN, ADMIN_KEY, ALLOWED_ORIGINS, SYNC_INTERVAL_HOURS, SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASS, MAIL_FROM, APP_BASE_URL, COOKIE_SECURE
  domain/                   # Pure business entities, validation helpers, sentinel errors (film, series, user, watchlist, history, community)
  service/                  # Use cases & repository ports (auth, account, session, catalog, series, playback, watchlist, history, profile, log, list)
  repository/               # MySQL adapters (sqlmock-tested)
  handler/                  # HTTP adapters (JSON DTOs, status mapping, Cache-Control)
  mail/                     # SMTPMailer & transactional email templates (verify email, password reset, email change, security notices)
  middleware/               # RequireAuth, OptionalAuth, RequireAdminKey, RequireSameOrigin, RateLimit, SecurityHeaders, session_cookie
  router/                   # Chi router wiring, CORS (GET/POST/PUT/PATCH/DELETE/OPTIONS), Gzip Compress(5)
  idlix/                    # MirrorManager, Resolver, CatalogSyncer, SeriesFetcher, cookie parser
  ingest/                   # Shared scraper HTTP client & normalization utilities
migrations/                 # SQL schema & index migrations (000001..0016)
frontend/
  app/                      # Next.js App Router pages & server API routes (/api/featured, /api/tmdb, /api/tmdb-status)
  components/               # Navbar, HeroSection, FilmCard, SeriesCard, FilmRow, SeriesRow, ContinueWatchingRow, FilmGrid, CatalogFilterBar, EmailVerificationBanner, ToastViewport, Footer
  components/detail/        # CastCarousel, TrailerModal, RelatedMediaRow, AutoNextOverlay
  components/community/     # StarRating, RatingHistogram, ReviewCard, ListCollageCard, MediaActionBar, modals, CommunityReviewsSection
  components/profile/       # FavoritesShowcase, EditFavoritesModal, ProfileDiaryTab, ProfileStatsTab
  components/settings/      # Account & security management panels (/pengaturan)
  components/admin/         # CatalogSyncPanel, IDLIXImportPanel
  hooks/                    # useAuth (hydrates GET /auth/me), useWatchlist, useToast
  lib/                      # api.js (Go API client), tmdb.js (server-only!), youtube.js, catalogFilters.js, communityHelpers.js, profileHelpers.js, seriesPlayback.js, searchHistory.js, shareLink.js
  lib/__tests__/            # Node test runner unit tests (*.test.mjs)
docs/superpowers/           # Design specs & implementation plans
```

---

## 3. Essential Commands

> **OS Note**: Development environment is **Windows PowerShell 5.1**. Use `;` instead of `&&` when chaining commands.

```powershell
# Backend tests (with race detector) & build
go test -race -count=1 ./...
go build -o api.exe ./cmd/api
.\api.exe

# Frontend tests, lint, dev & production build
cd frontend; npm test
cd frontend; npx next lint
cd frontend; npm run build
cd frontend; npm run dev      # dev server (:3000)
cd frontend; npm start        # production server (:3000)
```

---

## 4. Architecture & Backend Contracts

### Clean Layered Dependency Rule
`domain` ← `service` (declares repository ports) ← `repository` & `handler` ← `router` ← `cmd/api/main.go`.
Never import `net/http` or `database/sql` inside `internal/domain` or `internal/service`.

### Authentication & Privacy Rules
- `middleware.RequireAuth`: enforces a valid `maru_session` HttpOnly cookie (`SameSite=Lax`, opaque token hashed with SHA-256 in MySQL `sessions` table) — **no `Authorization: Bearer` header or JWT**; performs sliding refresh on persistent cookies when `last_seen_at` is older than `SessionTouchInterval` (`1h`); returns `401` otherwise.
- `middleware.OptionalAuth`: extracts and verifies the `maru_session` cookie if present, injecting `userID` and `sessionID` into context, otherwise continues anonymously (never returns `401`). Used on public community endpoints (`GET /media/{type}/{slug}/community`, `/reviews`, `GET /lists`, `GET /lists/{id}`, `GET /users/{username}/lists`, `GET /community/*`) and optional-auth endpoints (`POST /auth/logout`, `POST /account/email/confirm`).
- `middleware.RequireSameOrigin`: enforces same-origin CSRF protection on state-changing requests (`POST`, `PUT`, `PATCH`, `DELETE`) using `Origin` (with `Referer` `scheme://host` fallback) against `ALLOWED_ORIGINS`; requests with neither header are allowed for non-browser callers.
- `middleware.RequireAdminKey`: protects all `/admin/*` endpoints via `X-Admin-Key` header.
- **Privacy invariants**:
  - Never expose `email` or `password_hash` on public endpoints (`GET /users/{username}`, reviews, lists).
  - Private lists (`is_public = 0`) MUST return `404` to anonymous users and non-owners, MUST be omitted from public listings, and CANNOT be liked (`404`).
  - Never set `Cache-Control: public` on responses containing user-specific data (`liked_by_me`, `my_log`, private lists). Optional-auth community endpoints MUST set `Cache-Control: private, no-store` when `viewerID > 0`.

### Letterboxd Log State-Transition Rules (`PUT /logs/{type}/{slug}`)
- Ratings are stored in MySQL `user_media_logs.rating` as `TINYINT UNSIGNED` `1..10` (`NULL` = unrated) and exposed in JSON as `0.5..5.0` (step `0.5`) or `null`.
- `watch_history` ("Lanjutkan Menonton") and `user_media_logs` (Letterboxd watched/rating/review) are **strictly independent** — marking `watched` is always manual.
- `watched: false` when `rating != null` or trimmed `review_text != ""` returns `400` (`ErrCannotUnwatchRated`).
- `liked: true` without `watched: true` is allowed.
- Clearing all fields (`!watched && !liked && rating == nil && trimmed review_text == ""`) auto-deletes the row and returns `204 No Content`.

### Watch History & Series Episode Progress (`/history*`)
- `GET /history`, `POST /history`, `DELETE /history/{mediaType}/{slug}`, and `GET /history/series/{slug}` require `middleware.RequireAuth` and set `Cache-Control: private, no-store`.
- `watch_history` (with `season_number`/`episode_number`) and `series_episode_progress` are strictly independent from `user_media_logs`.

### Profile, Favorites, Diary & Stats (`/users/{username}*`, `/profile/me/favorites`)
- `GET /users/{username}` returns public profile data including `favorites` (Top 4); `GET /users/{username}/diary` returns chronological `user_media_logs` entries (`watched_at`/`created_at`, `COALESCE(watched_at, DATE(created_at))`); `GET /users/{username}/stats` returns aggregate rating/genre/activity stats.
- `PUT /profile/me/favorites` requires `middleware.RequireAuth` and sets `Cache-Control: private, no-store`.

### Search & Catalog Rules
- `FilmStore.Search` uses 2-tier search:
  1. **Tier 1**: MySQL FULLTEXT `BOOLEAN MODE` with **InnoDB default stopwords** (`the`, `of`, `in`, `a`, `to`, `for`, etc.) and tokens `< 3` chars stripped so titles like `"the sixth"` match `"The Sixth Sense"`.
  2. **Tier 2 fallback** (when Tier 1 returns 0 rows): compact alphanumeric title match (`REPLACE(LOWER(title), ...)` stripping spaces/hyphens/colons/apostrophes/dots) so `"avengers end game"` matches `"Avengers: Endgame"` and `"spiderman"` matches `"Spider-Man"`.
- `GET /genres?type=film|series` returns distinct genres with counts and `Cache-Control: public, max-age=300, stale-while-revalidate=600`.
- Whitelisted `sort` modes: `GET /films` supports `year` (default), `recent` (`ORDER BY f.published_at DESC, f.id DESC`, backed by `idx_films_licensed_published`), `rating`, `popular`, and `title`, plus `skip_total=1` (skips `SELECT COUNT(*)` for non-paginated callers like homepage); `GET /series` supports default (`id DESC`), `recent`, `year`, `rating`, `popular`, and `title`.
- `GET /films/{slug}/related` and `GET /series/{slug}/related` return genre-overlap recommendations backed 100% by local MySQL.
- `GET /api/tmdb` performs a single enriched TMDB call via `append_to_response`, returning `directors`, `cast`, `certification`, `trailerKey`, `collection`, and `runtime` behind a 500-entry bounded in-memory cache.

---

## 5. Frontend Design System (IDLIX × Letterboxd Hybrid — Anti-AI-Slop)

- **Language**: 100% **Indonesian** for all user-facing copy, labels, errors, empty states, and ARIA labels.
- **Color Palette**:
  - Ground canvas: `#0b0c0f` (obsidian dark)
  - Card / panel surface: `#14181c` (Letterboxd slate-charcoal) with `1px solid rgba(255,255,255,0.08)` borders
  - Primary CTA: matte crimson `#e11d48` (`hover:bg-[#be123c]`) — **never** use `#E50914`, `indigo-*`, or rainbow gradients
  - Semantic accents only: `#00e054` (watched), `#f59e0b` (star ratings), `#e11d48` (likes / primary CTA)
- **Anti-AI-Slop Rules**:
  - **No** multi-stop rainbow gradients on buttons/badges/bars (`from-rose-600 via-rose-500 to-amber-500`), **no** neon aura shadows (`shadow-[0_0_...]`, `shadow-rose-600/40`), **no** decorative `blur-3xl` glow blobs, **no** bouncy card/button hover scaling (`hover:scale-105`, `hover:scale-110`), **no** raw emojis in UI chrome (use `@phosphor-icons/react`).
  - Use crisp `rounded-md` / `rounded-lg` corners (reserve `rounded-full` only for avatars, floating scrolled navbar, and circular play icons).
  - Keep `frontend/components/HeroSection.jsx` intact (full-screen `95vh` HD backdrop, PNG title logo, italic tagline, 2s/30s YouTube trailer).

---

## 6. Critical Gotchas (Do Not Reintroduce)

1. **TMDB API keys live in `frontend/.env.local`**, NOT only root `.env` — Next.js only reads `frontend/.env.local`. Never print or commit actual keys/cookies.
2. **Client bundle safety**: Never import `frontend/lib/tmdb.js` from a `'use client'` component (e.g., `HeroSection.jsx`) because `tmdb.js` instantiates `TMDBKeyManager` at module top level.
3. **`useSearchParams()` in Next.js 14**: Any page using `useSearchParams()` (`/films`, `/series`, `/series/[slug]`, `/search`, `/login`, `/lists`) MUST wrap the inner component in `<Suspense>` or `npm run build` will fail.
4. **Next.js `images.unoptimized: true`**: Keep `unoptimized: true` in `frontend/next.config.js` so TMDB CDN posters load directly without Node.js CPU re-encoding.
5. **Dev server after `npm run build`**: Running `npm run build` while `npm run dev` is active invalidates `.next/`; always restart `npm run dev` afterwards.
6. **CORS methods & headers**: `internal/router/cors.go` MUST allow `GET, POST, PUT, PATCH, DELETE, OPTIONS`, `Access-Control-Allow-Credentials: true`, and headers `Content-Type, X-Admin-Key` (`Authorization` was dropped with `maru_session` cookie-only auth).
7. **IDLIX mirror discipline**: Never hardcode an IDLIX mirror domain in runtime services; always read `MirrorManager.GetActiveMirror()`.
8. **MySQL `films` vs `series`**: IDLIX's `/api/browse` mixes movies and TV series; always use `/api/movies?page=N` for movies and `/api/series?page=N` for series (as `CatalogSyncer` does).
9. **Security & anti-bot boundaries**: Never attempt to bypass IDLIX verification/CAPTCHA gates programmatically. Verified browser cookies are configured manually by the admin via `/admin` and persisted in MySQL `app_settings`.
10. **Browser API proxy & no `localStorage` tokens**: Browser calls Go only via the `/api` rewrite (`/api/:path*` → `API_BASE_URL/:path*` in `frontend/next.config.js`) with `credentials: 'include'` and the `maru_session` HttpOnly cookie; never reintroduce `localStorage` tokens or `Authorization: Bearer` headers.
