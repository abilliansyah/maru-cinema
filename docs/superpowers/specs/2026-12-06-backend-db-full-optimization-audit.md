# Audit Menyeluruh & Roadmap Full Optimization (Backend Go & Database MySQL)

**Tanggal:** 2026-12-06  
**Target Sistem:** MARU Film & TV Series Streaming Platform (`cmd/api`, `internal/`, `migrations/`)  
**Skala Data Saat Ini:** ~11.195 `films`, ~5.136 `series`, ~12.623 `series_episodes`, 24 `genres`, ~17.358 `film_genres`.

---

## 1. Ringkasan Eksekutif

Secara fondasi, arsitektur backend MARU **sudah memenuhi standar Clean/Hexagonal Architecture** dengan pemisahan layer yang disiplin (`domain` → `service` → `handler`/`repository`/`idlix`), connection pooling MySQL yang wajar (`25` max open/idle, `5m` lifetime di `internal/repository/mysql.go`), parameterized SQL, serta pengamanan auth & rate limiting yang kuat.

Namun pada skala ribuan hingga puluhan ribu data, terdapat **8 bottleneck utama** (4 di sisi Database MySQL, 4 di sisi Logic Backend Go) yang menghambat efisiensi query, konsistensi katalog, dan stabilitas memori jangka panjang.

| Aspek | Kondisi Saat Ini | Target Full Optimization |
| :--- | :--- | :--- |
| **Search Film/Series** | Full Table Scan (`LIKE '%...%'` pada `TEXT`) + *filesort* | `FULLTEXT INDEX` (`MATCH ... AGAINST`) + prefix ranking cepat |
| **Browse & Filter Genre** | *Filesort* di setiap halaman `/films` & scan `film_genres` | Composite index `(licensed, release_year, published_at)` + reverse index `(genre_id, film_id)` |
| **Detail Series (`BySlug`)** | N+1 query (`GetEpisodes` di dalam loop season) + single-row insert | Batch load `WHERE series_id = ?` (1 query) + multi-row batch `INSERT` |
| **Konsistensi Katalog** | `FilmStore` tidak memfilter `licensed = 1` | Konsisten `licensed = 1 AND published_at <= NOW()` di `FilmStore` & `SeriesStore` |
| **Stabilitas Memori & Timeout** | `idlix.Resolver.cache` tanpa *eviction* & `WriteTimeout` (30s) < Resolver (45s) | Periodic/lazy cache pruning + `WriteTimeout` selaras (60s) |

---

## 2. Audit Database (MySQL 8.0)

### DB-1 [Kritis] Full Table Scan pada Search (`films` & `series`)
- **Lokasi:**
  - `internal/repository/film.go:147-162` (`FilmStore.Search`)
  - `internal/repository/series.go:311-314` (`buildSeriesListQuery`)
- **Masalah:**
  - `FilmStore.Search` menjalankan `WHERE title LIKE ? OR title LIKE '% ...%' OR title LIKE '%...%' OR synopsis LIKE '%...%'` ditambah `ORDER BY CASE WHEN LOWER(title) ...`.
  - Leading wildcard (`%...%`) pada kolom `VARCHAR` dan `TEXT` (`synopsis`) membuat B-Tree index tidak dapat digunakan. Setiap ketikan user di search bar (autocomplete) memaksa MySQL membaca seluruh 11.195 baris + *filesort*.
- **Solusi Full Optimization:**
  1. Tambahkan `FULLTEXT INDEX ft_films_search (title, synopsis)` pada tabel `films` dan `FULLTEXT INDEX ft_series_title (title, original_title)` pada tabel `series`.
  2. Ubah `FilmStore.Search` agar menggunakan `MATCH(title, synopsis) AGAINST(? IN BOOLEAN MODE)` untuk query ≥ 3 karakter (dengan fallback prefix `title LIKE 'q%'` untuk query 1–2 karakter).
  3. Hapus `LOWER(title)` di `ORDER BY` karena collation tabel sudah `utf8mb4_unicode_ci` (case-insensitive secara default).

### DB-2 [Tinggi] Missing Composite Index untuk Sorting & Reverse Index untuk Genre
- **Lokasi:** `migrations/000001_init_schema.up.sql:35-46, 66-77, 110-117`
- **Masalah:**
  - `FilmStore.List` selalu mengurutkan `ORDER BY f.release_year DESC, f.published_at DESC`, tetapi index yang ada hanya `(release_year)` dan `(licensed, published_at)` terpisah → memicu `Using filesort`.
  - Tabel pivot `film_genres` dan `series_genres` hanya punya `PRIMARY KEY (film_id, genre_id)` / `(series_id, genre_id)`. Saat query memfilter berdasarkan `genre` (`WHERE g.slug = ?`), MySQL mencari dari `genre_id` ke `film_id`, sehingga membutuhkan reverse index.
  - `watchlist_items` belum punya index `(user_id, added_at DESC)` untuk mengurutkan watchlist terbaru tanpa *filesort*.
- **Solusi Full Optimization:**
  - `ALTER TABLE films ADD INDEX idx_films_catalog (licensed, release_year DESC, published_at DESC);`
  - `ALTER TABLE series ADD INDEX idx_series_catalog (licensed, first_air_year DESC, published_at DESC);`
  - `ALTER TABLE film_genres ADD INDEX idx_fg_genre_film (genre_id, film_id);`
  - `ALTER TABLE series_genres ADD INDEX idx_sg_genre_series (genre_id, series_id);`
  - `ALTER TABLE watchlist_items ADD INDEX idx_watchlist_user_added (user_id, added_at DESC);`

### DB-3 [Tinggi] N+1 Query Episode & Single-Row Insert pada Series
- **Lokasi:**
  - `internal/service/series.go:39-48` (`SeriesService.BySlug`)
  - `internal/service/series.go:154-156` (`fetchAndPersistSeasonEpisodes`)
  - `internal/repository/series.go:75-95` (`SeriesStore.List`)
- **Masalah:**
  - Pada `SeriesService.BySlug`, loop `for i := range seasons` memanggil `s.series.GetEpisodes(ctx, seasons[i].ID)` satu per satu. Series dengan 10 season menghasilkan 10 query SQL terpisah.
  - Saat on-demand sync episode dari IDLIX, `fetchAndPersistSeasonEpisodes` memanggil `SaveEpisode` di dalam loop (20 episode = 20 round-trip `INSERT` tanpa transaksi).
  - `SeriesStore.List` tidak memuat `Genres` secara batch (berbeda dengan `FilmStore.List` yang sudah punya `loadGenresForFilms`).
- **Solusi Full Optimization:**
  1. Tambahkan `GetEpisodesBySeriesID(ctx, seriesID)` (1 query `WHERE series_id = ? ORDER BY season_id, episode_number ASC`) lalu kelompokkan ke masing-masing season di memori Go.
  2. Tambahkan `SaveEpisodesBatch(ctx, seriesID, seasonID, episodes)` menggunakan 1 multi-row `INSERT ... ON DUPLICATE KEY UPDATE` di dalam transaksi.
  3. Tambahkan `loadGenresForSeries(ctx, series)` dengan pola batch `IN (...)` seperti di `FilmStore`.

### DB-4 [Sedang] Redundant / Duplicate Indexes
- **Lokasi:** `migrations/000001_init_schema.up.sql:8-12, 17-19, 24-35, 51-66`
- **Masalah:**
  - Kolom `users.email`, `genres.slug`, `films.slug`, dan `series.slug` sudah memiliki constraint `UNIQUE` (otomatis membuat B-Tree index), namun masih ditambahkan `INDEX idx_users_email`, `idx_genres_slug`, `idx_films_slug`, dan `idx_series_slug`.
  - Index ganda memakan ruang memori InnoDB Buffer Pool dan menambah overhead setiap `INSERT`/`UPDATE`.
- **Solusi Full Optimization:**
  - Hapus 4 index duplikat tersebut dalam migrasi baru (`0008_optimize_indexes.up.sql`).

---

## 3. Audit Backend Logic (Go)

### BE-1 [Kritis] Inkonsistensi Filter `licensed = 1` pada `FilmStore`
- **Lokasi:** `internal/repository/film.go:73-162` vs `internal/repository/series.go:295`
- **Masalah:**
  - `SeriesStore` secara eksplisit memfilter `WHERE s.licensed = 1 AND s.published_at <= NOW()`.
  - `FilmStore.List`, `FilmStore.Count`, dan `FilmStore.Search` **tidak memfilter `licensed = 1`**, sehingga film yang tidak berlisensi tetap tampil di homepage & hasil search, namun gagal dengan HTTP `403 Forbidden` saat user klik "Tonton" (`PlaybackService` mengecek `film.IsPlayable()`).
- **Solusi Full Optimization:**
  - Tambahkan kondisi default `f.licensed = 1 AND f.published_at <= NOW()` di `buildFilmFilterClauses` dan `FilmStore.Search`.

### BE-2 [Tinggi] Konflik Timeout: `http.Server.WriteTimeout` (30s) < `idlix.Resolver` (45s)
- **Lokasi:** `cmd/api/main.go:109` vs `internal/idlix/resolver.go:180, 489` & `cmd/api/main.go:149`
- **Masalah:**
  - `http.Server.WriteTimeout` diset `30 * time.Second`, sedangkan `idlix.Resolver` (termasuk menunggu *gate unlock* hingga 16 detik + HTTP calls) dan `seriesEpisodeResolver` menggunakan timeout **45 detik**.
  - Jika upstream IDLIX sedikit lambat (>30 detik), HTTP server memutus koneksi ke frontend lebih dulu sebelum resolver sempat mengembalikan stream URL.
- **Solusi Full Optimization:**
  - Naikkan `WriteTimeout` menjadi `60 * time.Second` (atau gunakan `http.TimeoutHandler` per grup rute: `15s` untuk katalog/auth, `60s` untuk playback), serta teruskan `r.Context()` dari `SeriesHandler.playback` ke `ResolveEpisodeStream` (saat ini `seriesEpisodeResolver` di `cmd/api/main.go:149` membuat `context.Background()` baru sehingga membatalkan request di browser tidak membatalkan proses scraping di backend).

### BE-3 [Tinggi] Unbounded In-Memory Cache di `idlix.Resolver`
- **Lokasi:** `internal/idlix/resolver.go:32, 398-404, 650-656`
- **Masalah:**
  - Map `r.cache` (`map[string]idlixStreamEntry`) tidak pernah menghapus entry yang sudah kedaluwarsa (`expiresAt`). Pada server yang berjalan terus-menerus (*long-running*), penggunaan RAM akan terus tumbuh tanpa batas.
- **Solusi Full Optimization:**
  - Tambahkan *periodic cleanup* (atau *lazy prune* saat `Set` + batas kapasitas maksimum mis. 1.000–2.000 entry dengan eviksi entry expired/tertua).

### BE-4 [Sedang] Raw Error Leak & Status Code Tidak Tepat di `SeriesHandler`
- **Lokasi:** `internal/handler/series.go:47-50`
- **Masalah:**
  - `SeriesHandler.seasonEpisodes` menuliskan `writeError(w, http.StatusInternalServerError, err.Error())`, yang berpotensi membocorkan pesan error internal/SQL ke client, dan mengembalikan HTTP `500` untuk error `season not found` atau `domain.ErrSeriesNotFound` (seharusnya `404`).
- **Solusi Full Optimization:**
  - Map `domain.ErrSeriesNotFound` dan `ErrSeasonNotFound` ke HTTP `404 Not Found`; untuk error internal lainnya log via `slog.Error` dan kembalikan pesan generik `"could not load season episodes"` dengan HTTP `500`.

### BE-5 [Rendah — Bonus Optimasi] `Count` + `List` Sequential Round-Trip & Error Logging
- **Lokasi:** `internal/handler/catalog.go:47-55`, `internal/handler/series.go:78-87`
- **Masalah:**
  - Setiap request `GET /films` atau `GET /series` menjalankan `Count` lalu `List` secara berurutan (2 round-trip DB), dan kegagalan `Count` diabaikan diam-diam tanpa log.
- **Solusi Full Optimization:**
  - Log warning via `slog.Warn` jika `Count` gagal, dan pertimbangkan menjalankan `Count` + `List` secara paralel (`errgroup`) atau menambahkan cache singkat (30–60 detik) untuk total count katalog tanpa filter.

---

## 4. Roadmap Eksekusi Full Optimization (Urutan yang Disarankan)

1. **Fase 1 — Migrasi Optimasi Index (`migrations/0008_optimize_indexes.up.sql`)**
   - Drop 4 redundant index (`idx_users_email`, `idx_genres_slug`, `idx_films_slug`, `idx_series_slug`).
   - Tambah `FULLTEXT INDEX` (`ft_films_search`, `ft_series_title`), composite index katalog, reverse genre index, dan watchlist index.
   - Verifikasi dengan `EXPLAIN` pada query `List`, `Search`, dan filter genre.
2. **Fase 2 — Optimasi Query Repository & Service**
   - Tambahkan `licensed = 1 AND published_at <= NOW()` di `FilmStore`.
   - Upgrade `FilmStore.Search` & `SeriesStore.List` ke `MATCH ... AGAINST` dengan fallback prefix.
   - Hilangkan N+1 di `SeriesService.BySlug` (`GetEpisodesBySeriesID`), tambah `SaveEpisodesBatch`, dan batch-load genre di `SeriesStore.List`.
3. **Fase 3 — Hardening Logic, Timeout, & Memory Hygiene**
   - Tambah eviksi cache expired di `idlix.Resolver`.
   - Selaraskan `WriteTimeout` (`60s`) dan propagasikan `r.Context()` ke `ResolveEpisodeStream`.
   - Perbaiki error handling & status code `404`/`500` di `SeriesHandler.seasonEpisodes`.
4. **Fase 4 — Benchmark & Verifikasi**
   - Jalankan `go test -race -count=1 ./...` dan bandingkan latency `GET /search`, `GET /films?genre=...`, dan `GET /series/{slug}` sebelum vs sesudah optimasi menggunakan `EXPLAIN ANALYZE`.
