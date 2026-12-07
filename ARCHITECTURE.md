# Architecture Documentation — MARU Cinema

Dokumen ini menjelaskan arsitektur end-to-end **MARU Cinema**: lapisan frontend Next.js 14, backend Go berlapis (*clean architecture*), skema database MySQL 8 (`0001..0013`), integrasi IDLIX & TMDB, serta strategi performa dan keamanan.

---

## 1. System Architecture Overview

```text
┌──────────────────────────────────────────────────────────────────────────┐
│                              CLIENT BROWSER                              │
│   Desktop / Tablet / Mobile  ·  HLS.js Video Player  ·  JWT Bearer/Cookie│
└────────────────────────────────────┬─────────────────────────────────────┘
                                     │ HTTP / HTTPS
                                     ▼
┌──────────────────────────────────────────────────────────────────────────┐
│                     FRONTEND LAYER (Next.js 14, :3000)                   │
│  App Router Pages:                                                       │
│    /  ·  /films  ·  /series  ·  /film/[slug]  ·  /series/[slug]          │
│    /watch/[slug]  ·  /search  ·  /watchlist  ·  /lists  ·  /lists/[id]   │
│    /u/[username]  ·  /login  ·  /register  ·  /admin  ·  404 / error     │
│                                                                          │
│  Next.js Server Route Handlers (TMDB + YouTube):                         │
│    /api/featured (SWR + in-flight dedupe)  ·  /api/tmdb  ·  /api/tmdb-status
│                                                                          │
│  Shared State & Client:                                                  │
│    hooks/useAuth.js (hydrates /auth/me) · hooks/useWatchlist.js          │
│    lib/api.js (auth, catalog, series, playback, watchlist, history,      │
│                profile, logs, lists, community, admin)                   │
└─────────────────────────┬───────────────────────────────┬────────────────┘
                          │ HTTP/JSON (Gzip) + JWT        │ Server-side HTTPS
                          ▼                               ▼
┌─────────────────────────────────────────────┐  ┌─────────────────────────┐
│          BACKEND LAYER (Go 1.22+, :8080)    │  │   TMDB API v3 + YT      │
│  Middleware: RequestID · RealIP · Logger ·  │  │   (Key Rotation, PNG    │
│    Recoverer · SecurityHeaders · CORS ·     │  │    Logos, /original     │
│    Compress(5) · RateLimit · RequireAuth ·  │  │    Backdrops, Trailers) │
│    OptionalAuth · RequireAdminKey           │  └─────────────────────────┘
│                                             │
│  Handlers: Auth · Catalog · Series ·        │
│    Playback · Watchlist · History ·         │
│    Profile · Log · List · Admin             │
│                                             │
│  Services (Business Rules & Ports):         │
│    Auth · Catalog · Series · Playback ·     │
│    Watchlist · History · Profile · Log ·    │
│    List                                     │
│                                             │
│  IDLIX Infrastructure (internal/idlix):     │
│    MirrorManager · Resolver · CatalogSyncer │──────────► Active IDLIX
│    SeriesFetcher                            │   HTTPS    Mirror (JSON API
│                                             │            & HLS Stream)
│  Repositories (MySQL Adapters):             │
│    User · Film · Series · Watchlist ·       │
│    History · Log · List · Mirror · Settings │
└─────────────────────────┬───────────────────┘
                          │ SQL/TCP (database/sql)
                          ▼
┌──────────────────────────────────────────────────────────────────────────┐
│                        DATABASE LAYER (MySQL 8.0)                        │
│  Core Catalog   : films · genres · film_genres · series · series_genres  │
│                   series_seasons · series_episodes                       │
│  Auth & User    : users · watchlist_items · series_watchlist_items       │
│                   watch_history                                          │
│  Community      : user_media_logs · review_likes · user_lists            │
│                   user_list_items · list_likes                           │
│  Operations     : idlix_mirrors · app_settings                           │
└──────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Backend Layering & Dependency Rule

Backend mengikuti arsitektur berlapis yang ketat:

1. **`internal/domain/`** — Entitas murni, validasi, helper rating (`RatingToHalfSteps`/`HalfStepsToRating`), normalisasi username/email, dan sentinel errors. Tidak boleh mengimpor `net/http` atau `database/sql`.
2. **`internal/service/`** — Use case bisnis & definisi interface port (`ports.go` dan narrow interfaces). Memvalidasi aturan state, kepemilikan resource, privasi, dan katalog.
3. **`internal/repository/`** — Adapter MySQL menggunakan parameterized SQL (`?`), batch loading untuk menghindari N+1 (genre, preview 4 poster list, episode), dan diuji dengan `sqlmock`.
4. **`internal/handler/`** — Adapter HTTP Chi: parsing request dengan `http.MaxBytesReader`, pemetaan sentinel error ke HTTP status code, serialisasi JSON DTO, dan header `Cache-Control`.
5. **`internal/middleware/`** — Cross-cutting concerns: `RequireAuth`, `OptionalAuth`, `RequireAdminKey`, `RateLimit`, `SecurityHeaders`.
6. **`internal/router/`** — Komposisi rute, CORS (`GET, POST, PUT, PATCH, DELETE, OPTIONS`), Gzip `Compress(5)`, dan `/healthz`.
7. **`internal/idlix/`** — Integrasi eksternal IDLIX (`MirrorManager`, `Resolver`, `CatalogSyncer`, `SeriesFetcher`).
8. **`cmd/api/main.go`** — Composition root: memuat config, koneksi MySQL, menyalakan `CatalogSyncer` background loop, mendaftarkan semua handler, dan menangani *graceful shutdown* (`SIGINT`/`SIGTERM`).

---

## 3. Database Schema & Migrations (`migrations/`)

| Migration | Isi Utama |
|---|---|
| `000001` / `0001`–`0006` | Skema awal (`users`, `films`, `genres`, `film_genres`, `watchlist_items`, `series`, `series_genres`, `series_seasons`, `series_episodes`), seed & `stream_url` |
| `0007_idlix_mirrors` | Tabel `idlix_mirrors` untuk persistensi daftar mirror aktif & status kesehatan |
| `0008_optimize_indexes` | FULLTEXT index `films(title, synopsis)`, composite & reverse genre indexes, hapus 4 index redundan |
| `0009_app_settings` | Tabel key-value `app_settings` (menyimpan cookie sesi IDLIX secara persisten) |
| `0010_watch_history` | Tabel `watch_history` (`user_id`, `media_type`, `media_slug`, `progress_seconds`, `duration_seconds`) |
| `0011_series_watchlist` | Tabel `series_watchlist_items` untuk watchlist Serial TV |
| `0012_letterboxd_core` | Tambah `users.username` (unique, auto-backfill) & `users.bio`; tabel `user_media_logs` (`rating` 1..10 = `0.5..5.0★`), `review_likes`, `user_lists`, `user_list_items`, `list_likes` |
| `0013_perf_indexes` | Composite index `idx_films_licensed_published (licensed, published_at DESC, id DESC)` untuk `sort=recent` |

---

## 4. API Endpoint Map

### Public & Optional-Auth Endpoints (`120 req/min`)
- `GET /healthz` — Status kesehatan server & ping MySQL.
- `GET /films` (`genre`, `year`, `year_from`, `year_to`, `sort=recent|year`, `skip_total=1`, `limit`, `offset`) — Katalog film (`Cache-Control: public, max-age=60, stale-while-revalidate=300`).
- `GET /films/{slug}` — Detail film.
- `GET /search?q=...` — Pencarian 2-tier film (FULLTEXT stopword-safe + compact-title fallback).
- `GET /series`, `GET /series/{slug}`, `GET /series/{slug}/seasons/{num}/episodes` — Katalog & detail serial TV.
- `GET /users/{username}` — Profil publik & statistik/histogram rating (tanpa email).
- `GET /users/{username}/logs`, `GET /users/{username}/lists` (`OptionalAuth`) — Log, review, dan list pengguna (list privat hanya tampil untuk pemilik).
- `GET /media/{type}/{slug}/community`, `GET /media/{type}/{slug}/reviews` (`OptionalAuth`) — Statistik komunitas, histogram 10-bar, `my_log`, dan ulasan (`sort=popular|recent`).
- `GET /lists`, `GET /lists/{id}` (`OptionalAuth`) — Jelajahi list publik & detail list (termasuk rating pribadi pembuat list; `404` untuk list privat non-pemilik).
- `GET /community/most-liked`, `GET /community/recent-reviews`, `GET /community/popular-lists` (`OptionalAuth`) — Agregasi homepage (`Cache-Control: public` untuk anonim, `private, no-store` untuk user login).

### Auth Endpoints (`15 req/min`)
- `POST /auth/register` — Registrasi user baru + auto-generate `username` unik.
- `POST /auth/login`, `POST /auth/logout` — Login JWT (Bearer + HttpOnly cookie) & logout.

### Protected Endpoints (`RequireAuth`)
- `GET /auth/me`, `PATCH /profile/me` — Profil akun aktif & edit `display_name`/`username`/`bio`.
- `GET /films/{slug}/playback`, `GET /series/{slug}/seasons/{s}/episodes/{e}/playback` — Resolusi HLS stream & subtitle Indonesia.
- `GET/POST/DELETE /watchlist`, `GET/POST/DELETE /watchlist/series` — Daftar tonton Film & Serial TV.
- `GET/POST /history` — Riwayat progres "Lanjutkan Menonton" (independen dari log Letterboxd).
- `PUT/DELETE /logs/{type}/{slug}`, `POST/DELETE /reviews/{logId}/like` — Log tontonan, rating `0.5–5.0★`, like, review, & like ulasan.
- `GET /lists/me`, `POST /lists`, `PATCH/DELETE /lists/{id}`, `POST/DELETE /lists/{id}/items`, `PUT /lists/{id}/reorder`, `POST/DELETE /lists/{id}/like` — Manajemen custom list.

### Admin Endpoints (`RequireAdminKey` via `X-Admin-Key`)
- `GET/POST/DELETE /admin/idlix-cookies` — Status, simpan, & hapus cookie sesi IDLIX.
- `GET /admin/idlix-mirrors`, `POST /admin/idlix-mirrors/{discover|set|add}`, `DELETE /admin/idlix-mirrors` — Manajemen mirror dinamis.
- `GET /admin/sync/status`, `POST /admin/sync/run` — Status & pemicu sync incremental/backfill (`409` jika sedang berjalan).
- `GET /admin/idlix/search?q=...`, `POST /admin/idlix/import` — Pencarian live IDLIX (`already_in_db`) & impor 1 klik berdasarkan slug atau URL.

---

## 5. Key Data Flows

### 5.1 Playback & IDLIX Mirror Resolution
1. User membuka `/watch/[slug]` (atau memutar episode di `/series/[slug]`) → frontend memanggil endpoint playback dengan JWT.
2. `idlix.Resolver` memakai URL dari `MirrorManager.GetActiveMirror()` + cookie sesi tersimpan (`app_settings`), mencegah duplicate in-flight resolution, dan mengembalikan master HLS URL + subtitle `.vtt`.
3. Jika slug seed tanpa tahun mendapat 404 metadata di IDLIX, `productionSigner` otomatis mencoba fallback `slug-<releaseYear>`.

### 5.2 Auto-Sync Katalog & Impor On-Demand
1. `CatalogSyncer` menjalankan goroutine background (delay awal 2 menit, lalu interval `SYNC_INTERVAL_HOURS`, default 6 jam) memanggil `{mirror}/api/movies?page=N` dan `/api/series?page=N`.
2. Mode **incremental** berhenti otomatis segera setelah 1 halaman penuh seluruh slug-nya sudah ada di MySQL.
3. Dari `/admin`, admin bisa memicu sync manual, backfill rentang halaman, atau mencari langsung ke `{mirror}/api/search?q=...` lalu mengimpor film/serial dalam 1 klik.

### 5.3 Progressive Homepage Loading & `/api/featured` SWR
1. `frontend/app/page.js` memisahkan fetch data lokal Go API (`mostLiked`, `recentReviews`, `popularLists`, `series`, `recentFilms` dengan `sort=recent&skip_total=1`) dari `fetch('/api/featured')` agar baris konten langsung tampil (~100 ms) tanpa menunggu panggilan TMDB.
2. `frontend/app/api/featured/route.js` menggunakan in-memory cache 1 jam, deduplikasi *in-flight* (`inFlightPromise`), dan *stale-while-revalidate* (`Cache-Control: public, s-maxage=300, stale-while-revalidate=3600`).

---

## 6. Design System (IDLIX × Letterboxd Hybrid)

- **Canvas & Surfaces**: Latar utama `#0b0c0f`, permukaan kartu `#14181c`, border tipis `rgba(255, 255, 255, 0.08)`, sudut `rounded-md` / `rounded-lg`.
- **Accent Tokens**: Primer merah matte `#e11d48` (`#be123c` hover), ditonton `#00e054`, rating bintang `#f59e0b`.
- **Detail Page Layout**: Backdrop widescreen HD penuh tanpa blur → grid editorial 3 kolom (`220px` Poster + Streaming CTA | Fluid Title/Logo + Full Synopsis | `268px` Letterboxd Action Sidebar) → `CommunityReviewsSection` (`max-w-[1200px]`).
- **Navbar**: Transparan di posisi paling atas, berubah menjadi bar mengambang `rounded-full` kaca hitam transparan (`bg-black/75 backdrop-blur-xl`) saat di-scroll, dengan avatar inisial + nama user di kanan atas.
