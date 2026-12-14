# Desain: Fitur Personal ala Letterboxd di Profil `/u/[username]` (MARU Cinema)

**Tanggal:** 2026-12-14
**Status:** Disetujui (Pendekatan A — Full Letterboxd Profile: Top 4 Favorit + Diary + Statistik)
**Bagian dari Roadmap Pengalaman Pengguna:**
1. *(Selesai)* Binge-Watching Serial TV & Manajemen Riwayat Tontonan (`0015`).
2. **[Cakupan proyek ini]** Fitur Personal ala Letterboxd di Profil `/u/[username]` (4 Favorit Campur Film/Serial, Diary Kronologis per Bulan, Statistik Tontonan Mendalam).
3. *(Proyek berikutnya)* Polish interaksi harian (Toast notifikasi global, pintasan keyboard `/` pencarian + riwayat pencarian).

---

## 1. Tujuan & Alasan

Halaman profil [u/[username]/page.js](file:///c:/semster%205/continue/frontend/app/u/%5Busername%5D/page.js) saat ini baru menampilkan bio, 4 angka ringkas + rating histogram, serta 3 tab (`Ditonton & Rating`, `Review`, `List`). Padahal kolom `watched_at` sudah tersedia di `user_media_logs` (migrasi `0012`) dan bisa diisi lewat `LogReviewModal`.

### Goals
1. **Etalase 4 Favorit (Top 4 Showcase)** di bagian atas profil publik, mendukung **campuran Film & Serial TV** (maksimal 4 slot terurut `1..4`), dengan modal pencarian katalog lokal & pengaturan urutan khusus pemilik profil.
2. **Tab `Diary` Kronologis per Bulan** ala Letterboxd yang mengelompokkan log `watched = 1` berdasarkan `COALESCE(watched_at, DATE(created_at))`, menampilkan kotak tanggal, poster mini, judul, rating bintang, ikon suka, indikator ulasan/spoiler, serta filter tahun.
3. **Tab `Statistik` Tontonan Pribadi** dengan filter `Semua Waktu` / per tahun: total judul ditonton (Film vs Serial TV), **total jam menonton film** (akurat dari `films.runtime_min`), **Top 8 Genre Terfavorit** (jumlah judul + rata-rata rating via JOIN `film_genres`/`series_genres`), **Distribusi Dekade Rilis**, dan **Aktivitas Bulanan (Jan–Des)** menggunakan komponen Tailwind/CSS murni (tanpa library chart berat).

### Non-goals
- Sistem sosial Follow/Following atau feed "Aktivitas Teman" (proyek terpisah).
- Multi-log rewatch (beberapa entri diary berbeda untuk film yang sama — skema `user_media_logs` saat ini 1 baris per `(user_id, media_type, media_slug)`).
- Mengestimasi durasi total serial secara spekulatif (mis. `episodes * 45 mnt`); total jam hanya menghitung durasi film yang pasti dari `films.runtime_min` agar angka 100% jujur dan akurat.

### Anti-goals
- Mengekspos `email`, `password_hash`, atau list privat pada endpoint profil publik `/users/{username}*`.
- Menyimpan item Top 4 yang tidak ada di katalog lokal MySQL (`films`/`series`) atau memperbolehkan duplikat dalam 4 slot.
- Membebani muat awal halaman profil dengan query diary/statistik saat user masih di tab default (`Ditonton & Rating`) — tab `Diary` & `Statistik` wajib di-fetch secara lazy saat tab dibuka.
- Memperbesar file `frontend/app/u/[username]/page.js` secara berlebihan — semua UI baru dipecah ke `frontend/components/profile/`.

---

## 2. Approaches yang Dipertimbangkan

| | Pendekatan | Trade-off |
|---|---|---|
| **A** | **Full Letterboxd Profile: Migrasi `0016` (`user_favorites`) + Endpoint `/diary` & `/stats` di Go/MySQL** | **Dipilih.** Top 4 tersimpan terstruktur & tervalidasi katalog lokal (campur Film & Serial); Diary dan Statistik genre/dekade/durasi diagregasi cepat di MySQL. Trade-off: menambah 1 migrasi DB ringan `0016`. |
| B | Tanpa Migrasi DB (hanya Diary & Statistik) | Ditolak: kehilangan etalase 4 Favorit yang menjadi identitas utama profil ala Letterboxd. |
| C | Simpan Top 4 sebagai JSON di `users` + hitung statistik di frontend | Ditolak: `user_media_logs` tidak menyimpan genre/durasi, sehingga statistik genre tidak bisa dihitung akurat di frontend tanpa N+1 request. |

---

## 3. Desain Teknis

### 3.1 Migrasi Database (`migrations/0016_user_favorites.{up,down}.sql`)
```sql
CREATE TABLE IF NOT EXISTS user_favorites (
    user_id BIGINT NOT NULL,
    position TINYINT UNSIGNED NOT NULL,
    media_type ENUM('film', 'series') NOT NULL,
    media_slug VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    poster_url TEXT,
    release_year INT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, position),
    UNIQUE KEY uq_user_fav_media (user_id, media_type, media_slug),
    CONSTRAINT fk_user_favorites_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT chk_user_favorites_position CHECK (position >= 1 AND position <= 4)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```
- Down migration: `DROP TABLE IF EXISTS user_favorites;`

### 3.2 Backend Go (`domain` ← `service` ← `repository` / `handler`)
- **Domain (`internal/domain/community.go`)**:
  - `FavoriteItem`: `Position`, `MediaType`, `MediaSlug`, `Title`, `PosterURL`, `ReleaseYear`.
  - Tambah `Favorites []FavoriteItem` (`json:"favorites"`) pada `UserProfile` (selalu non-nil `[]`).
  - `DiaryEntry`: `ID`, `MediaType`, `MediaSlug`, `Title`, `PosterURL`, `ReleaseYear`, `WatchedDate string` (`"YYYY-MM-DD"`), `Rating *float64`, `Liked bool`, `HasReview bool`, `ContainsSpoiler bool`, `ReviewText string`.
  - `DiaryResponse`: `Year int`, `AvailableYears []int`, `Entries []DiaryEntry` (semua slice non-nil `[]`).
  - `GenreStat`: `Slug`, `Name`, `Count`, `AverageRating`.
  - `DecadeStat`: `Decade int`, `Label string`, `Count int`.
  - `MonthlyStat`: `Month int` (`1..12`), `Count int`.
  - `DetailedProfileStats`: `Year int`, `ActivityYear int`, `AvailableYears []int`, `TotalWatched int`, `FilmCount int`, `SeriesCount int`, `TotalFilmMinutes int`, `AverageRating float64`, `TopGenres []GenreStat`, `Decades []DecadeStat`, `MonthlyActivity []MonthlyStat`.
- **Service (`internal/service/profile.go`)**:
  - `NewProfileService(users ProfileRepository, films FilmRepository, series SeriesRepository)` (wiring diperbarui di `cmd/api/main.go`).
  - `PublicProfile(ctx, username)`: memuat user + `ProfileStats` + `ListFavorites(ctx, u.ID)` (non-nil `[]`).
  - `SetFavorites(ctx, userID, items []FavoriteInput)`:
    - Validasi `len(items) <= 4` (`ErrInvalidProfile` → `400`).
    - Validasi tiap `media_type` (`"film"` | `"series"`), `media_slug` non-kosong, dan tolak duplikat `(media_type, media_slug)` (`ErrInvalidProfile` → `400`).
    - Resolve metadata kanonik (`Title`, `PosterURL`, `ReleaseYear`) dari `films.BySlug` / `series.BySlug` (`ErrMediaNotFound` → `404` bila slug tidak ditemukan).
    - Simpan atomik via transaksi `ReplaceFavorites(ctx, userID, resolved)` (hapus lama + insert posisi `1..N`), kembalikan `[]FavoriteItem`.
  - `Diary(ctx, username, year int)`:
    - Resolusi user via `ByUsername` (`ErrUserNotFound` → `404`).
    - Jika `year < 0 || (year > 0 && (year < 1900 || year > 2100))`, tolak `ErrInvalidProfile` (`400`).
    - Kembalikan `DiaryResponse` berisi daftar `AvailableYears` (`DESC`) dan `Entries` (`watched = 1`, terurut `COALESCE(watched_at, DATE(created_at)) DESC, id DESC`, limit 500).
  - `DetailedStats(ctx, username, year int)`:
    - Resolusi user via `ByUsername` (`ErrUserNotFound` → `404`), validasi `year`.
    - `ActivityYear`: jika `year > 0` pakai `year`; jika `year == 0` pakai tahun terbaru di `AvailableYears` (atau tahun berjalan jika kosong) agar grafik 12 bulan selalu bermakna.
    - Agregasi MySQL:
      1. Ringkasan tontonan (`total_watched`, `film_count`, `series_count`, `average_rating`) & `total_film_minutes` (`LEFT JOIN films f ON uml.media_type = 'film' AND f.slug = uml.media_slug`, `COALESCE(SUM(CASE WHEN uml.media_type = 'film' THEN COALESCE(f.runtime_min, 0) ELSE 0 END), 0)`).
      2. **Top 8 Genre** (`UNION ALL` dari `user_media_logs JOIN films JOIN film_genres JOIN genres` dan `user_media_logs JOIN series JOIN series_genres JOIN genres`, dikelompokkan per `g.id, g.slug, g.name`, urut `COUNT(*) DESC, AVG(rating) DESC, g.name ASC LIMIT 8`).
      3. **Distribusi Dekade**: `FLOOR(release_year / 10) * 10` untuk `release_year >= 1980` (`"2020-an"`, `"2010-an"`, dst.), dan gabungkan `release_year > 0 AND release_year < 1980` ke bucket `decade = 1970, label = "< 1980"`, urut terbaru ke terlama.
      4. **Aktivitas Bulanan**: selalu dikembalikan 12 entri `Month: 1..12` (isi `0` untuk bulan kosong) berdasarkan `MONTH(COALESCE(watched_at, DATE(created_at)))` pada `ActivityYear`.
- **Endpoint HTTP (`internal/handler/profile.go`)**:
  - `GET /users/{username}` → `200 UserProfile` (kini menyertakan `favorites`).
  - `GET /users/{username}/diary?year=2026` → `200 DiaryResponse`, `Cache-Control: public, max-age=30, stale-while-revalidate=60`.
  - `GET /users/{username}/stats?year=2026` → `200 DetailedProfileStats`, `Cache-Control: public, max-age=60, stale-while-revalidate=120`.
  - `PUT /profile/me/favorites` (`RequireAuth`, `Cache-Control: private, no-store`) → `200 []FavoriteItem` (`400` validasi/duplikat/>4, `404` media tidak ditemukan).

### 3.3 Frontend API, Helper, & Komponen Modular
- **`frontend/lib/api.js`** (`profile`):
  - `profile.updateFavorites(items)` → `PUT /profile/me/favorites`
  - `profile.getDiary(username, { year } = {})` → `GET /users/{username}/diary`
  - `profile.getStats(username, { year } = {})` → `GET /users/{username}/stats`
- **`frontend/lib/profileHelpers.js`** + **`frontend/lib/__tests__/profileHelpers.test.mjs`**:
  - `groupDiaryByMonth(entries)` → array grup `{ key: "2026-12", label: "DESEMBER 2026", entries: [...] }` dalam urutan kronologis terbaru.
  - `formatWatchDuration(totalMinutes)` → `"12 jam 35 mnt"` / `"45 mnt"` / `"0 mnt"`.
  - `moveFavoriteItem(items, index, direction)` → menggeser slot favorit kiri/kanan (`-1` / `+1`) tanpa mutasi.
  - `MONTH_LABELS_ID` (`['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']`).
- **Komponen baru di `frontend/components/profile/`**:
  1. `FavoritesShowcase.jsx`: 4 slot poster (`grid-cols-2 sm:grid-cols-4 gap-3.5`) di bawah kartu header profil. Pemilik melihat tombol `Atur Favorit` dan slot kosong ber-border putus-putus (`+ Pilih Favorit`); pengunjung publik hanya melihat bagian ini jika minimal ada 1 favorit.
  2. `EditFavoritesModal.jsx`: modal `#14181c` (`Escape`, backdrop click, body scroll lock), menampilkan 4 slot terpilih dengan kontrol geser kiri/kanan & hapus, plus input pencarian langsung ke `catalog.search` & `series.list` (via `mergeSearchResults`) untuk memilih Film maupun Serial TV, lalu tombol `Simpan Favorit`.
  3. `ProfileDiaryTab.jsx`: filter tahun (`Semua Tahun` + `available_years`), daftar entri dikelompokkan per bulan dengan kotak tanggal tonton (`DD`), poster mini `w-10 aspect-[2/3]`, judul + tahun + badge `Serial TV`, `StarRating` read-only, ikon hati `#e11d48`, dan ikon ulasan/spoiler.
  4. `ProfileStatsTab.jsx`: filter tahun (`Semua Waktu` + `available_years`), 4 kartu KPI (`Total Ditonton`, `Film & Serial`, `Total Jam Film`, `Rata-rata Rating`), seksi **Genre Terfavorit** (horizontal bar `#e11d48` + jumlah + bintang rata-rata `#f59e0b`), **Distribusi Dekade**, dan **Aktivitas Bulanan (Jan–Des)** (12 batang vertikal responsif murni CSS/Tailwind).
- **`frontend/app/u/[username]/page.js`**:
  - Tambah tab `Diary` (`CalendarBlank`) dan `Statistik` (`ChartBar`) sehingga total 5 tab: `Ditonton & Rating`, `Diary`, `Review`, `List`, `Statistik`.
  - Mount `FavoritesShowcase` + `EditFavoritesModal`; lazy-fetch `profile.getDiary` dan `profile.getStats` hanya saat tab aktif atau filter tahunnya berubah.

---

## 4. Constraints & Keputusan Desain
- **Aturan AGENTS.md**: Layering Go murni, privasi publik (tanpa `email`/`password_hash`), `Cache-Control: private, no-store` untuk `PUT /profile/me/favorites`, 100% Bahasa Indonesia, palet `#0b0c0f` / `#14181c` / `#e11d48` / `#f59e0b` / `#00e054`, `@phosphor-icons/react`, tanpa AI slop.
- **Keputusan desain yang ditetapkan**:
  - Top 4 boleh campur Film & Serial TV (maksimal 4 item, tanpa duplikat, diverifikasi terhadap katalog MySQL).
  - Total jam menonton hanya menghitung `films.runtime_min` dari film yang ditonton (dilabeli jujur sebagai *Total Jam Film*), tidak mengira-ngira durasi serial.
  - Grafik 12 bulan pada mode `Semua Waktu` menampilkan tahun aktivitas terbaru (`activity_year`) agar batang Jan–Des tetap representatif per tahun.
- **Diserahkan ke builder**: detail nama metode helper internal SQL pada `UserStore` (atau `ProfileStore`), penempatan responsif minor di layar mobile, dan cakupan sqlmock/unit test.
