# Desain: Binge-Watching Serial TV & Manajemen Riwayat Tontonan (MARU Cinema)

**Tanggal:** 2026-12-13
**Status:** Disetujui (Pendekatan A — Hybrid `watch_history` + `series_episode_progress`)
**Bagian dari Roadmap Pengalaman Pengguna:**
1. **[Cakupan proyek ini]** Binge-Watching Serial TV & Manajemen Riwayat Tontonan (`watch_history` + `series_episode_progress`, `ContinueWatchingRow`, Auto-Next Episode).
2. *(Proyek berikutnya)* Fitur personal ala Letterboxd di profil `/u/[username]` (Top 4 Favorit, Diary bulanan, Statistik tontonan).
3. *(Proyek berikutnya)* Polish interaksi harian (Toast notifikasi global, pintasan keyboard `/` pencarian + riwayat pencarian).

---

## 1. Tujuan & Alasan

Saat ini pengalaman menonton film di `/watch/[slug]` sudah menyimpan dan memulihkan posisi tontonan ke `watch_history`, namun pengalaman menonton serial TV di `/series/[slug]` masih tertinggal jauh:
- Tabel `watch_history` belum menyimpan `season_number` & `episode_number`, sehingga serial tidak pernah dicatat dari player `/series/[slug]` dan tidak muncul secara akurat di **"Lanjutkan Menonton"**.
- Baris **"Lanjutkan Menonton"** di beranda masih memakai `FilmRow` generik — tidak menampilkan bar progres, tidak menunjukkan label `S1 · E4` / sisa menit, tidak mengarahkan langsung ke player/episode terakhir, dan tidak punya tombol hapus item dari riwayat.
- Daftar episode di `/series/[slug]` belum memiliki indikator progres/selesai per episode, dan saat satu episode berakhir tidak ada **Auto-Next Episode** untuk lanjut menonton tanpa klik berulang.

### Goals
1. Menyimpan progres tontonan **per episode** (`series_episode_progress`) sekaligus posisi episode terakhir per serial di `watch_history` via migrasi `0015`, sehingga pengguna bisa langsung melanjutkan di episode & menit terakhir lintas perangkat.
2. Menyediakan endpoint `DELETE /history/{mediaType}/{slug}` agar pengguna bisa menghapus judul dari baris **"Lanjutkan Menonton"** secara idempoten.
3. Mengganti baris **"Lanjutkan Menonton"** di beranda dengan komponen khusus `ContinueWatchingRow` (bar progres merah, label `S1 · E4` / sisa menit, tombol hapus `×`, klik langsung ke player film atau episode serial).
4. Menghadirkan pengalaman binge-watching penuh di `/series/[slug]`: tombol hero cerdas (`Lanjutkan S1 · E4`), auto-save progres tiap 10 detik + pause/ended/ganti episode, auto-resume posisi terakhir, tanda progres & badge **`Selesai`** (`#00e054`, ≥ 90%) pada setiap kartu episode, serta overlay **Auto-Next Episode** (hitung mundur 8 detik dengan tombol `Putar Sekarang` & `Batal`, termasuk transisi lintas season `S1 akhir → S2 E1`).
5. Membersihkan sisa kelas warna `indigo-*` pada menu subtitle CC di player `/series/[slug]` agar 100% selaras dengan palet MARU (`#0b0c0f` / `#14181c` / `#e11d48`).

### Non-goals
- Mengubah atau menghubungkan progres tontonan dengan `user_media_logs` (Letterboxd `watched` harus tetap 100% manual sesuai aturan AGENTS.md §4).
- Mengubah UI player film `/watch/[slug]` (halaman film sudah mencatat & meresume `watch_history`; cukup menikmati peningkatan `ContinueWatchingRow` dan `DELETE /history/film/{slug}`).
- Membangun Toast global atau fitur profil Diary/Top 4 (masuk proyek terpisah).

### Anti-goals
- Menimpa progres episode lama saat `video.currentTime` masih `0` sebelum metadata video selesai dimuat.
- Memicu `autoplay=1` berulang kali saat pengguna menutup player atau berpindah episode manual di `/series/[slug]`.
- Melanggar Gotcha #3 (`useSearchParams()` tanpa `<Suspense>`) sehingga `npm run build` gagal.
- Mengembalikan `Cache-Control: public` pada endpoint riwayat pribadi (`/history*`).

---

## 2. Approaches yang Dipertimbangkan

| | Pendekatan | Trade-off |
|---|---|---|
| **A** | **Hybrid `watch_history` (posisi terakhir) + tabel baru `series_episode_progress` (Migrasi `0015`)** | **Dipilih.** Memberi 1 kartu bersih per judul di *Lanjutkan Menonton* sekaligus progres & status `Selesai` akurat untuk **semua** episode yang pernah ditonton. Lintas perangkat & tahan logout. Trade-off: menambah 1 migrasi MySQL ringan (`0015`). |
| B | Tambah kolom `season_number`/`episode_number` di `watch_history` saja (tanpa tabel episode) | Ditolak: hanya bisa mengingat 1 episode terakhir per serial; menonton ulang episode lama langsung menghapus progres episode terbaru dan kartu episode lain tidak bisa menampilkan badge `Selesai`. |
| C | Simpan progres episode di `localStorage` browser saja | Ditolak: tidak sinkron lintas perangkat/sesi dan terpisah dari `watch_history` backend. |

---

## 3. Desain Teknis

### 3.1 Migrasi Database (`migrations/0015_series_episode_progress.{up,down}.sql`)
- **`watch_history`** (alter, backward-compatible untuk data film yang sudah ada):
  - Tambah `season_number INT NOT NULL DEFAULT 0`
  - Tambah `episode_number INT NOT NULL DEFAULT 0`
- **Tabel baru `series_episode_progress`**:
  ```sql
  CREATE TABLE IF NOT EXISTS series_episode_progress (
      user_id BIGINT NOT NULL,
      series_slug VARCHAR(255) NOT NULL,
      season_number INT NOT NULL,
      episode_number INT NOT NULL,
      progress_seconds INT NOT NULL DEFAULT 0,
      duration_seconds INT NOT NULL DEFAULT 0,
      completed TINYINT(1) NOT NULL DEFAULT 0,
      updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
      PRIMARY KEY (user_id, series_slug, season_number, episode_number),
      INDEX idx_series_ep_progress_user_slug (user_id, series_slug),
      CONSTRAINT fk_series_ep_progress_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
  ```
- Down migration: `DROP TABLE IF EXISTS series_episode_progress;` lalu hapus kolom `season_number` & `episode_number` dari `watch_history`.

### 3.2 Backend Go (Layering `domain` ← `service` ← `repository` / `handler`)
Seluruh endpoint `/history*` berada di grup `RequireAuth` dan wajib menyetel `Cache-Control: private, no-store`.

- **Domain (`internal/domain/history.go`)**:
  - Tambah `SeasonNumber int` (`json:"season_number"`) & `EpisodeNumber int` (`json:"episode_number"`) pada `WatchHistoryItem`.
  - Tambah entity `EpisodeProgress`:
    ```go
    type EpisodeProgress struct {
        SeriesSlug      string    `json:"series_slug"`
        SeasonNumber    int       `json:"season_number"`
        EpisodeNumber   int       `json:"episode_number"`
        ProgressSeconds int       `json:"progress_seconds"`
        DurationSeconds int       `json:"duration_seconds"`
        Completed       bool      `json:"completed"`
        UpdatedAt       time.Time `json:"updated_at"`
    }
    ```
  - Tambah DTO domain `SeriesWatchProgress`:
    ```go
    type SeriesWatchProgress struct {
        LastWatched *WatchHistoryItem `json:"last_watched"`
        Episodes    []EpisodeProgress `json:"episodes"`
    }
    ```

- **Aturan Bisnis (`internal/service/history.go`)**:
  - `RecordProgress(ctx, item)`:
    - Validasi `MediaType` (`"film"` | `"series"`), `MediaSlug != ""`, `ProgressSeconds >= 0`, `DurationSeconds >= 0`, `SeasonNumber >= 0`, `EpisodeNumber >= 0`.
    - Untuk `MediaType == "film"`: paksa `SeasonNumber = 0`, `EpisodeNumber = 0`.
    - Untuk `MediaType == "series"`: bila salah satu dari `SeasonNumber` atau `EpisodeNumber` > 0 namun pasangannya `<= 0`, tolak dengan `ErrInvalidHistoryInput`.
    - Simpan ke `watch_history` via `Upsert`.
    - Jika `MediaType == "series" && SeasonNumber > 0 && EpisodeNumber > 0`: hitung `completed := item.DurationSeconds > 0 && item.ProgressSeconds*100 >= item.DurationSeconds*90` lalu simpan ke `series_episode_progress` via `UpsertEpisodeProgress` (SQL memakai `completed = GREATEST(completed, VALUES(completed))` — *keputusan desain:* sekali episode selesai ditonton, menggeser ulang ke menit tengah saat rewatch tidak menghapus tanda `Selesai`).
  - `DeleteHistory(ctx, userID, mediaType, mediaSlug)`:
    - Validasi `mediaType` (`"film"` | `"series"`) dan `mediaSlug` tidak kosong (`ErrInvalidHistoryInput` → `400`).
    - Hapus baris dari `watch_history` saja (idempoten, tetap mengembalikan `nil` walau baris tidak ada; progres episode di `series_episode_progress` tetap terjaga agar tanda `Selesai` tidak hilang hanya karena pengguna merapikan baris beranda).
  - `GetSeriesProgress(ctx, userID, seriesSlug)`:
    - Validasi `seriesSlug` tidak kosong.
    - Mengembalikan `LastWatched` (baris `watch_history` untuk `(userID, "series", seriesSlug)`, atau `nil` jika belum ada) + `Episodes` (`[]EpisodeProgress`, non-nil `[]` jika kosong).

- **Endpoint HTTP (`internal/handler/history.go`)**:
  - `GET /history?limit=20` → `200 []WatchHistoryItem` (sekarang menyertakan `season_number`, `episode_number`).
  - `POST /history` → menerima `season_number` & `episode_number` opsional; `200 {"status":"ok"}`.
  - `DELETE /history/{mediaType}/{slug}` → `204 No Content` (`400` jika `mediaType` bukan `film`/`series` atau `slug` kosong).
  - `GET /history/series/{slug}` → `200 SeriesWatchProgress` (`{"last_watched": ..., "episodes": [...]}`).

### 3.3 Frontend API & Helper Murni
- **`frontend/lib/api.js`** (`history`):
  - `history.list(limit = 20)` (sudah ada)
  - `history.record(payload)` (sudah ada — diteruskan juga `season_number`, `episode_number`)
  - `history.remove(mediaType, slug)` → `DELETE /history/${mediaType}/${encodeURIComponent(slug)}`
  - `history.getSeriesProgress(slug)` → `GET /history/series/${encodeURIComponent(slug)}`
- **`frontend/lib/seriesPlayback.js`** (helper murni ber-unit-test di `lib/__tests__/seriesPlayback.test.mjs`):
  - `computeProgressPercent(progressSeconds, durationSeconds)` → angka bulat `0..100` (aman terhadap `0`/NaN).
  - `formatRemainingMinutes(progressSeconds, durationSeconds)` → `"sisa X mnt"` atau `"< 1 mnt lagi"` atau `""` bila selesai/tak valid.
  - `shouldResumeFromPosition(progressSeconds, durationSeconds)` → `true` hanya jika `progressSeconds >= 5` dan rasio `< 0.90` (mencegah resume di akhir video/kredit).
  - `findNextEpisode(seasons, currentSeasonNum, currentEpisodeNum)` → mengembalikan `{ seasonNumber, episodeNumber, episode, needsSeasonFetch }` untuk episode berikutnya di season yang sama, atau `{ seasonNumber: nextSeason.season_number, episodeNumber: 1, episode: nextSeason.episodes?.[0] || null, needsSeasonFetch: !(nextSeason.episodes?.length > 0) }` saat akhir season, atau `null` bila episode terakhir dari season terakhir.
  - `buildContinueWatchingHref(item)` → `/watch/${slug}` untuk film; `/series/${slug}?season=${s}&episode=${e}&autoplay=1` untuk serial bila `s > 0 && e > 0`, selain itu `/series/${slug}`.

### 3.4 Frontend UI
1. **`frontend/components/ContinueWatchingRow.jsx`** (dipakai di `frontend/app/page.js` menggantikan `FilmRow` untuk *Lanjutkan Menonton*):
   - Baris gulir horizontal (gaya header selaras dengan `FilmRow` + garis aksen crimson `#e11d48`).
   - Tiap kartu (`w-44 sm:w-52 shrink-0 bg-[#14181c] border border-white/[0.08] rounded-lg overflow-hidden`):
     - Poster `aspect-[2/3]` dengan tombol Play di tengah saat hover, tombol `×` hapus riwayat di pojok kanan atas (`aria-label="Hapus {title} dari riwayat"`, `e.preventDefault(); e.stopPropagation()`), badge `S1 · E4` di pojok kiri atas untuk serial, dan **bar progres** tipis (`h-1 bg-zinc-800` + isi `bg-[#e11d48]`) di tepi bawah poster.
     - Footer kartu: judul 1 baris + keterangan sisa menit (`sisa 24 mnt`) atau `Selesai` (`#00e054`).
   - Penghapusan bersifat optimistik di `page.js` dengan rollback bila `DELETE /history/...` gagal.
2. **`frontend/app/series/[slug]/page.js`**:
   - Bungkus inner component dengan `<Suspense>` agar pembacaan `useSearchParams()` (`season`, `episode`, `autoplay`) aman untuk Next.js 14 build.
   - Ambil `history.getSeriesProgress(slug)` saat `isAuthenticated` (reset bersih saat `slug` berubah).
   - **Hero CTA cerdas**: bila `seriesProgress?.last_watched?.season_number > 0`, tombol utama menampilkan `Lanjutkan S{s} · E{e}` dan memutar episode tersebut; selain itu tetap `Putar Episode 1`.
   - **Deep-link auto-resume**: konsumsi `?season=S&episode=E&autoplay=1` tepat sekali per `slug` menggunakan `ref` agar tidak re-trigger saat player ditutup/berpindah episode.
   - **Auto-save & Auto-resume**:
     - Saat episode dimulai, simpan `pendingResumeRef` dari peta `episodeProgressMap["S:E"]` (hanya jika `shouldResumeFromPosition` bernilai `true`), lalu terapkan `video.currentTime = savedSeconds` sekali saat `loadedmetadata`.
     - Simpan progres via `history.record` setiap ≥ 10 detik saat diputar (throttled via ref), saat `pause`, saat `ended` (kirim `progress_seconds: Math.round(duration)` agar langsung ditandai `completed`), dan saat menutup/berpindah episode (hanya jika `duration > 0 && currentTime >= 5`). Perbarui state lokal `seriesProgress` langsung agar kartu episode langsung merefleksikan progres terbaru tanpa reload halaman.
   - **Kartu Episode**:
     - Jika `completed === true`: tampilkan badge hijau `#00e054` (`CheckCircle` + `Selesai`) di pojok kanan atas thumbnail + bar bawah penuh `#00e054`.
     - Jika `!completed && progress_seconds > 0`: tampilkan bar progres `#e11d48` di tepi bawah thumbnail.
   - **Auto-Next Episode Overlay (`frontend/components/detail/AutoNextOverlay.jsx`)**:
     - Toggle **`Putar Otomatis`** di bar kontrol player (default aktif, tersimpan di `localStorage` kunci `maru_series_autonext`).
     - Saat `onEnded`: jika `autoNextEnabled` aktif dan `findNextEpisode` menemukan episode berikutnya, tampilkan overlay di dalam viewport video dengan hitung mundur **8 detik**, judul episode berikutnya (`S1 · E5 — ...`), tombol crimson **`Putar Sekarang`**, dan tombol **`Batal`**. Saat hitung mundur mencapai `0`, otomatis memuat season (bila lintas season) dan memutar episode berikutnya. Jika `autoNextEnabled` mati tapi ada episode berikutnya, tampilkan kartu statis `Putar Episode Berikutnya` tanpa timer.
   - **Perapihan palet CC Subtitle**: ganti seluruh kelas `indigo-*` pada tombol & menu subtitle serial menjadi aksen MARU (`#e11d48`, `#14181c`, `border-white/[0.08]`).

---

## 4. Constraints & Keputusan Builder
- **Aturan AGENTS.md**: Layering Go murni, `Cache-Control: private, no-store` untuk `/history*`, `useSearchParams()` dalam `<Suspense>`, 100% Bahasa Indonesia, palet `#0b0c0f` / `#14181c` / `#e11d48` / `#00e054`, ikon `@phosphor-icons/react`, tanpa AI slop.
- **Keputusan desain yang sudah ditetapkan di atas**:
  - `completed` menggunakan `GREATEST(completed, VALUES(completed))` (tidak turun jadi belum selesai saat rewatch).
  - `DELETE /history/series/{slug}` hanya menghapus baris `watch_history` (kartu *Lanjutkan Menonton*), tidak menghapus riwayat tanda `Selesai` per episode.
  - Durasi hitung mundur Auto-Next adalah **8 detik** dan preferensi toggle disimpan di `localStorage` (`maru_series_autonext`).
- **Diserahkan ke builder**: detail nama helper internal repository, tata letak responsif minor pada overlay Auto-Next di layar sempit, dan penulisan test sqlmock/unit test.
