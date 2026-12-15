# Penjelasan Alur (Flow) & Logika (Logic) — MARU Film Streaming Platform

Dokumen ini menjelaskan secara menyeluruh bagaimana alur kerja (*flow*) dan logika internal (*logic*) pada aplikasi **MARU Film Streaming Platform**, mulai dari frontend, backend API, database MySQL, hingga negosiasi stream video.

---

## 1. Gambaran Arsitektur (Clean / Hexagonal Architecture)

Project ini dibagi menjadi 3 lapisan utama yang saling terpisah:

1. **Frontend (`frontend/`)** — Next.js 14 (App Router), Tailwind CSS, dan `Hls.js` (Port `3000`).
2. **Backend (`cmd/api` & `internal/`)** — Go 1.22+ menggunakan Chi Router (Port `8080`):
   - [`internal/domain/`](internal/domain/film.go): Entitas bisnis murni (`Film`, `Series`, `User`, `PlaybackInfo`) dan aturan validasi tanpa ketergantungan framework/SQL.
   - [`internal/service/`](internal/service/playback.go): *Use case* aplikasi (`AuthService`, `CatalogService`, `SeriesService`, `PlaybackService`, `WatchlistService`) yang berkomunikasi melalui *interface* (*ports*).
   - [`internal/handler/`](internal/handler/auth.go), [`internal/router/`](internal/router/router.go), [`internal/middleware/`](internal/middleware/auth.go): Adapter HTTP (routing, rate limiter, security headers, CORS, validasi JWT).
   - [`internal/repository/`](internal/repository/film.go): Adapter MySQL (`FilmStore`, `SeriesStore`, `UserStore`, `WatchlistStore`).
   - [`internal/idlix/`](internal/idlix/resolver.go): Adapter eksternal untuk *mirror discovery*, *on-demand series fetcher*, dan negosiasi stream video.
3. **Database (MySQL 8.0)** — Menyimpan tabel `users`, `films`, `genres`, `film_genres`, `series`, `series_seasons`, `series_episodes`, `series_genres`, dan `watchlist_items`.

```text
Browser (Next.js :3000)
   │  HTTP/JSON + JWT (Bearer / HttpOnly Cookie)
   ▼
Backend API (Go Chi :8080)
   ├── Middleware (RequestID, RealIP, Logger, Recoverer, SecurityHeaders, CORS, RateLimit, RequireAuth)
   ├── Handlers ──► Services (Business Logic) ──► Repositories ──► MySQL (:3306)
   └── Playback / Series Fetcher ──► idlix.Resolver & MirrorManager ──► Upstream Mirror
```

---

## 2. Alur & Logika per Fitur

### A. Alur Autentikasi (Register, Login, Logout)

1. **Request dari Frontend**:
   - User mengisi form pada `/login` atau `/register`.
   - [`frontend/lib/api.js`](frontend/lib/api.js) mengirim `POST /auth/login` atau `POST /auth/register` dengan `credentials: 'include'`.
2. **Rate Limiting**:
   - [`internal/router/router.go`](internal/router/router.go) membatasi rute `/auth/*` maksimal **15 request/menit per IP** untuk mencegah *brute-force*.
3. **Logika Bisnis ([`internal/service/auth.go`](internal/service/auth.go))**:
   - **Register**:
     - Normalisasi email (`NormalizeEmail`) dan validasi format (`ValidateEmail`).
     - Validasi panjang password minimal 8 karakter.
     - Hash password menggunakan `bcrypt` (`bcrypt.DefaultCost`).
     - Simpan user ke tabel `users` via `UserStore.Create`.
     - Terbitkan token JWT (HMAC-SHA256, masa berlaku **24 jam**).
   - **Login**:
     - Cari user berdasarkan email yang dinormalisasi (`UserStore.ByEmail`).
     - Verifikasi password dengan hash `bcrypt`.
     - Terbitkan token JWT.
4. **Session Delivery ([`internal/handler/auth.go`](internal/handler/auth.go))**:
   - Backend mengembalikan `{"token": "..."}` di response JSON **sekaligus** menanamkan cookie `auth_token` bertipe `HttpOnly` (`SameSite=Lax`, `MaxAge=86400`).
   - Saat `POST /auth/logout` dipanggil, cookie `auth_token` dihapus (`MaxAge: -1`).

---

### B. Alur Katalog, Pencarian, & Lazy-Loading Series

1. **Rute Publik & Rate Limiting**:
   - Dibatasi **120 request/menit per IP** di [`internal/router/router.go`](internal/router/router.go).
   - Endpoint Film: `GET /films` (filter `limit`, `offset`, `genre`), `GET /films/{slug}`, `GET /search?q=...`.
   - Endpoint Series: `GET /series`, `GET /series/{slug}`, `GET /series/{slug}/seasons/{season}`.
2. **Optimasi Query ([`internal/repository/film.go`](internal/repository/film.go))**:
   - `FilmStore` memuat genre secara *batch* (`loadGenresForFilms`) agar terhindar dari masalah **N+1 query**.
   - Response list menyertakan header `X-Total-Count` untuk kebutuhan *pagination* di frontend.
3. **Logika On-Demand Sync pada Series ([`internal/service/series.go`](internal/service/series.go))**:
   - Database awal menyimpan daftar metadata series, namun tidak selalu langsung memiliki seluruh data season & episode.
   - Saat user membuka detail series (`BySlug`) atau memilih season (`SeasonEpisodes`):
     1. `SeriesService` mengecek tabel `series_seasons` dan `series_episodes`.
     2. Jika kosong, backend memanggil `SeriesFetcher` ([`internal/idlix/series_fetcher.go`](internal/idlix/series_fetcher.go)) untuk mengambil daftar season/episode dari mirror aktif IDLIX.
     3. Hasilnya langsung disimpan ke MySQL agar request berikutnya cukup dibaca dari database lokal.

---

### C. Alur Watchlist (Daftar Tontonan)

1. **Proteksi Rute ([`internal/middleware/auth.go`](internal/middleware/auth.go))**:
   - Semua rute `/watchlist` dilindungi middleware `RequireAuth`.
   - Middleware mengekstrak token dari header `Authorization: Bearer <token>` atau cookie `auth_token`, memverifikasi JWT, lalu menyuntikkan `userID` ke `context.Context`.
2. **Logika Bisnis ([`internal/service/watchlist.go`](internal/service/watchlist.go))**:
   - `POST /watchlist/{slug}`: Resolve `slug` menjadi `film.ID`, lalu simpan `(user_id, film_id)` ke tabel `watchlist_items`.
   - `DELETE /watchlist/{slug}`: Hapus relasi film dari `watchlist_items`.
   - `GET /watchlist`: Mengambil seluruh film yang disimpan oleh `userID` tersebut.

---

### D. Alur & Logika Inti: Streaming & Playback Video

```text
User klik "Tonton" (/watch/[slug] atau /series/[slug])
  │
  ├─► Frontend cek auth (jika belum login → redirect ke /login)
  │
  ├─► GET /films/{slug}/playback  (atau /series/{slug}/seasons/{s}/episodes/{e}/playback)
  │     │
  │     ▼ [Middleware RequireAuth: validasi JWT / cookie]
  │     │
  │     ▼ [PlaybackService / SeriesHandler]
  │       • Film: cek film.IsPlayable() (Licensed == true && !PublishedAt.IsZero())
  │       • Cek pola stream_url di database:
  │
  │       ├──► Cabang 1: Direct Stream URL (.m3u8 / .mp4 non-IDLIX)
  │       │      └─► Langsung kembalikan { url, subtitles }
  │       │
  │       └──► Cabang 2: IDLIX Stream (mengandung "idlix" atau "api/watch")
  │              └─► Masuk ke idlix.Resolver (Pentos Negotiation)
```

#### Logika di dalam [`internal/idlix/resolver.go`](internal/idlix/resolver.go):
1. **Cache & In-Flight Deduplication**:
   - Jika URL hasil *resolve* untuk `slug` tersebut masih valid di memory cache (sebelum `expiresAt - 5 menit`), langsung kembalikan dari cache.
   - Jika beberapa user meminta film yang sama secara bersamaan, request berikutnya menunggu pada channel `inflight[slug]` agar tidak memicu negosiasi ganda ke server upstream.
2. **Mirror Management & Failover ([`internal/idlix/mirror.go`](internal/idlix/mirror.go))**:
   - `MirrorManager` melakukan *auto-discovery* secara periodik (setiap 10 menit) dan saat terjadi kegagalan (`ReportFailure`).
   - Setiap mirror diuji ke `/api/movies/inception-2010`. Jika merespons halaman blokir ISP (*"Situs Diblokir"* / *"Internet Positif"*), mirror ditandai `offline`. Mirror `online` dengan latensi terendah dipilih sebagai `activeMirror`.
3. **5-Step Pentos Stream Negotiation**:
   - **Step 0**: *Warming* session cookie dengan mengakses `/movie/{slug}?play=1` atau `/series/{slug}?play=1`.
   - **Step 1**: Ambil ID internal video dari `/api/movies/{slug}` (atau fallback HTML scraping via `extractMetaFromHTML`).
   - **Step 2**: Panggil `/api/watch/play-info/movie/{id}` (atau `/episode/{id}`) untuk mendapatkan `gateToken`, `serverNow`, dan `unlockAt`.
   - **Step 3**: Tunggu *gate countdown* (`unlockAt - serverNow`, dibatasi maksimal **16 detik**).
   - **Step 4**: `POST /api/watch/session/claim` dengan `gateToken` untuk memperoleh `claim` dan `redeemUrl`.
   - **Step 5**: `POST /api{redeemUrl}` dengan `claim` untuk menukar tiket menjadi URL playlist HLS asli (`.m3u8`), `expiresAt`, dan daftar subtitle (`.vtt`).

#### Logika Player di Frontend ([`frontend/app/watch/[slug]/page.js`](frontend/app/watch/%5Bslug%5D/page.js) & [`frontend/app/series/[slug]/page.js`](frontend/app/series/%5Bslug%5D/page.js)):
- Jika stream mengandung `.m3u8`, player menggunakan `Hls.js` dengan custom loader (`MajorplayHlsLoader`) yang otomatis meneruskan query token (`?t=...`) ke setiap request segmen video HLS.
- Subtitle WebVTT dimuat ke elemen `<video>` dalam mode `hidden` lalu dirender ke **overlay teks kustom** agar tampilannya konsisten di mode normal maupun *fullscreen*.

---

### E. Alur Ingestion Data & Endpoint Admin

- **CLI Ingestor ([`cmd/ingest/main.go`](cmd/ingest/main.go) & [`cmd/ingest/series.go`](cmd/ingest/series.go))**:
  - Utilitas CLI dengan *worker pool* konkuren untuk meng-scrape katalog film dan series dari mirror IDLIX lalu melakukan *upsert* ke MySQL.
- **Admin Endpoints (`/admin/*`, [`internal/handler/admin.go`](internal/handler/admin.go))**:
  - Dilindungi middleware `RequireAdminKey` (header `X-Admin-Key`).
  - Digunakan untuk memantau status mirror (`GET /admin/idlix-mirrors`), memicu *discovery* ulang (`POST /admin/idlix-mirrors/discover`), mengganti mirror manual (`POST /admin/idlix-mirrors/set`), dan mengatur cookie premium IDLIX.
