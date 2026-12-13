# Desain: Eksplorasi Katalog & Detail Film Kaya (MARU Cinema)

**Tanggal:** 2026-12-13
**Status:** Disetujui (Pendekatan A — Hybrid Cepat)
**Bagian dari Roadmap 5 Kekurangan Website Film:**
1. **[Cakupan proyek ini]** Filter & urutan katalog `/films` & `/series` + genre bisa diklik.
2. **[Cakupan proyek ini]** Detail sinema kaya (Sutradara/Kreator, Pemeran + foto, batas usia, Trailer YouTube otomatis, info Koleksi/Franchise).
3. **[Cakupan proyek ini]** Rekomendasi "Film Serupa" / "Serial Serupa" yang 100% tersedia di katalog lokal MARU.
4. *(Tahap berikutnya)* Binge-watching Serial TV: Auto-Next Episode countdown & progres tontonan per episode.
5. *(Tahap berikutnya)* Fitur personal ala Letterboxd: Diary kronologis per bulan, 4 Film Favorit di profil, & Statistik tontonan pribadi.

---

## 1. Tujuan & Alasan

Pengalaman yang paling terasa kurang saat memakai MARU sebagai website film adalah saat **mencari tontonan baru** (katalog `/films` & `/series` saat ini hanya paginasi polos tanpa filter/urutan, dan tidak ada rekomendasi lanjutan di halaman detail) dan saat **melihat halaman detail film/serial** (info sinema masih terbatas pada sinopsis, rating, tagline, dan logo tanpa pemeran, sutradara, batas usia, maupun trailer otomatis).

### Goals
1. Pengguna bisa menyaring `/films` dan `/series` berdasarkan **genre**, **tahun/dekade**, dan **urutan** (`Tahun Rilis`, `Baru Ditambahkan`, `Rating Tertinggi`, `Paling Populer`, `Judul A–Z`), dengan filter tersinkron ke URL agar bisa dibagikan dan aman saat tombol Back ditekan.
2. Genre chip pada halaman detail `/film/[slug]` dan `/series/[slug]` bisa diklik menuju katalog terfilter.
3. Halaman detail menampilkan **batas usia**, **Sutradara / Kreator**, **daftar Pemeran (foto + nama karakter)**, **Trailer YouTube otomatis** (via modal pemutar & fallback seksi trailer), serta badge **Koleksi/Franchise** bila ada.
4. Halaman detail menampilkan baris **"Film Serupa"** / **"Serial Serupa"** yang 100% tersedia di katalog lokal MARU berdasarkan kemiripan genre.

### Non-goals
- Menyimpan tabel `people` / `media_credits` di MySQL atau halaman filmografi `/person/[slug]` (ditunda ke Pendekatan B jika suatu saat dibutuhkan).
- Migrasi database baru — seluruh fitur memakai tabel & indeks yang sudah ada (`films`, `series`, `genres`, `film_genres`, `series_genres`, `user_media_logs`).

### Anti-goals
- Menampilkan judul di "Film/Serial Serupa" yang tidak ada di database lokal (link 404).
- Menambah kuota panggilan TMDB (detail kaya harus diambil dalam **1 request** `append_to_response`, bukan banyak request terpisah).
- Melanggar aturan AGENTS.md §5 (Bahasa Indonesia 100%, palet `#0b0c0f` / `#14181c` / `#e11d48`, tanpa AI slop) atau Gotcha #2/#3 (`tmdb.js` server-only, `useSearchParams` dibungkus `<Suspense>`).

---

## 2. Approaches yang Dipertimbangkan

| | Pendekatan | Trade-off |
|---|---|---|
| **A** | **Hybrid Cepat: Filter & Related di Go/MySQL, Detail Sinema via `/api/tmdb`** | **Dipilih.** Tanpa migrasi DB dan tanpa backfill ribuan film; semua film langsung punya cast/trailer saat dibuka, dan rekomendasi 100% bisa ditonton. Trade-off: nama aktor/sutradara belum bisa diklik ke halaman filmografi lokal. |
| B | Skema penuh di MySQL (`people`, `media_credits`, `collections`) | Mendukung halaman `/person/[slug]` dan cari aktor di search bar, tapi butuh migrasi `0015`, pemindahan kunci TMDB ke Go, dan backfill ribuan judul. |
| C | Frontend-only (genre hardcode + rekomendasi TMDB) | Ditolak: genre tidak sinkron dengan DB dan rekomendasi TMDB banyak mengarah ke judul yang tidak ada di katalog lokal. |

---

## 3. Desain Ringkas

### 3.1 Backend Go (Tanpa Migrasi DB)
- **`GET /genres?type=film|series`**: mengembalikan daftar genre yang memiliki minimal 1 judul terbit (`licensed = 1 AND published_at <= NOW()`), terurut abjad (`slug`, `name`, `count`), `Cache-Control: public, max-age=300, stale-while-revalidate=600`.
- **Perluasan `sort` pada `GET /films` & `GET /series`**:
  - `year` / default (film): `release_year DESC, published_at DESC, id DESC` (series: `first_air_year DESC, id DESC`)
  - `recent`: `published_at DESC, id DESC`
  - `rating`: `COALESCE(vote_average, 0) DESC, release_year/first_air_year DESC, id DESC`
  - `popular`: jumlah aktivitas komunitas (`user_media_logs` `watched = 1 OR liked = 1`) tertinggi, tie-break `vote_average DESC, id DESC`
  - `title`: `title ASC, id ASC`
  - Nilai `sort` tak dikenal jatuh ke default secara aman (tidak pernah injeksi SQL — pakai whitelist `switch`).
- **`GET /films/{slug}/related?limit=12`** & **`GET /series/{slug}/related?limit=12`**:
  - Mengembalikan 404 jika `slug` tidak ditemukan.
  - Mengambil hingga `limit` (default 12, batas 1..24) judul lain yang beririsan genre terbanyak dengan judul target, diurutkan oleh `COUNT(*) DESC, COALESCE(vote_average, 0) DESC, release_year/first_air_year DESC, id DESC`.
  - Jika judul target belum punya genre, mengembalikan `[]` (200 OK).

### 3.2 Server Next.js (`/api/tmdb`)
- `frontend/lib/tmdb.js`: tambah `getMediaDetailRich(type, id)` dengan `append_to_response=images,credits,videos,release_dates` (movie) / `images,credits,videos,content_ratings` (tv) + `include_image_language: 'en,null,id'` — menggantikan 2 panggilan paralel sebelumnya menjadi **1 panggilan**.
- Tambah helper murni yang mudah dites: `extractDirectors`, `extractTopCast` (maks 12 pemeran dengan foto `w185`), `extractCertification` (prioritas `ID` → `US` → non-kosong pertama), `extractYouTubeTrailerKey` (`YouTube` saja; prioritas `Official Trailer` → `Trailer` → `Teaser`), `extractCollection`.
- Cache memori di `/api/tmdb/route.js` dibatasi maksimal 500 entri (evict tertua saat penuh).

### 3.3 Frontend UI
- **`CatalogFilterBar`** (dipakai di `/films` dan `/series`): pil genre gulir horizontal (`Semua` + daftar dari `GET /genres`), dropdown Tahun/Dekade, dropdown Urutkan, dan tombol `Reset Filter`. State tersinkron ke URL query (`?genre=&year_from=&year_to=&sort=&page=`) dalam `<Suspense>`.
- **Halaman Detail `/film/[slug]` & `/series/[slug]`**:
  - Metadata hero menambah badge batas usia (`certification`) dan baris kredit `Disutradarai oleh ...` / `Kreator: ...`.
  - Chip genre menjadi `<Link>` ke `/films?genre=<slug>` atau `/series?genre=<slug>`.
  - Tombol `Trailer` membuka `TrailerModal` (`youtube-nocookie.com`) bila `trailerKey` atau `trailer_url` tersedia.
  - Seksi baru di bawah hero: `CastCarousel` (Pemeran Utama) → `CommunityReviewsSection` (tetap tinggi) → `RelatedMediaRow` (`Film Serupa` / `Serial Serupa` + badge koleksi bila ada).

---

## 4. Constraints
- Layering Go sesuai AGENTS.md (`domain` ← `service` ← `repository`/`handler`).
- `tmdb.js` tetap server-only; seluruh komponen baru menggunakan `@phosphor-icons/react`, 100% Bahasa Indonesia, palet `#0b0c0f` / `#14181c` / `#e11d48`, tanpa gradien/glow/hover-scale.
- Semua halaman yang memakai `useSearchParams()` wajib dibungkus `<Suspense>`.
- Basis kerja: branch `feat/akun-keamanan` (atau setelah di-merge ke `feat/hero-hd-tmdb-logo`).
