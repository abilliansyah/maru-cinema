# Catatan Bug & Hal yang Masih Kurang di Project MARU

**Tanggal:** 2026-12-06  
**Status:** Tercatat untuk tindak lanjut (belum dieksekusi)

---

## 1. Bug Teknis / Fungsional yang Ditemukan

### [B1] Production Build Next.js Gagal (`npm run build`)
- **Lokasi:** `frontend/app/api/watch/session/media/route.js`
- **Masalah:** File berisi `export { GET, OPTIONS } from '@/app/api/proxy/media/route';`, namun file/folder `frontend/app/api/proxy/media/route.js` tidak ada. Akibatnya `npm run build` selalu gagal (`Module not found`).
- **Solusi:** Hapus file route yatim tersebut (karena playback sekarang ditangani langsung oleh Go backend `/films/{slug}/playback`) atau lengkapi jika masih dipakai.

### [B2] Token Expired (401) Tidak Auto-Logout & Mengganggu Watchlist
- **Lokasi:** `frontend/lib/api.js`, `frontend/hooks/useAuth.js`, `frontend/hooks/useWatchlist.js`
- **Masalah:** `auth.isAuthenticated()` hanya mengecek keberadaan `auth_token` di `localStorage` tanpa memeriksa masa berlaku JWT (24 jam). Jika token sudah expired, halaman masih menganggap user login lalu seluruh request ke `/playback` dan `/watchlist` gagal dengan `401 Unauthorized`.
- **Solusi:** Tambahkan interceptor di `fetchAPI` (jika `status === 401`, hapus `auth_token` & trigger event logout/redirect ke `/login`) serta pastikan `useWatchlist` tidak memanggil API saat user belum login.

### [B3] Card Series di "Sedang Populer Tahun Ini" Salah Mengarah ke `/film/[slug]`
- **Lokasi:** `frontend/components/FilmCard.jsx:28`, `frontend/app/page.js:66-71`
- **Masalah:** `/api/featured` mencampur film dan series (`type: 'series'`, misal `imperfect-women-2026`) ke dalam `popularThisYear`, namun `FilmCard` selalu membuat link `href={/film/${slug}}` sehingga saat diklik memanggil endpoint film dan error `metadata 404`.
- **Solusi:** Gunakan `href={type === 'series' ? \`/series/${slug}\` : \`/film/${slug}\`}` (dan tampilkan badge `SERIAL TV` jika `type === 'series'`).

### [B4] Halaman Series Tidak Redirect ke `/login` Saat Putar Episode
- **Lokasi:** `frontend/app/series/[slug]/page.js:174-214`
- **Masalah:** Berbeda dengan `watch/[slug]/page.js`, `handlePlayEpisode` di halaman detail series langsung memanggil `series.getEpisodeStream` tanpa mengecek `isAuthenticated`. User yang belum login langsung terkena `401` di console.
- **Solusi:** Cek `isAuthenticated` sebelum memanggil API playback episode dan arahkan ke `/login?redirect=/series/${slug}`.

---

## 2. Fitur & Kelengkapan yang Masih Kurang

### [F1] Pencarian Belum Mencakup Serial TV
- **Lokasi:** `frontend/app/search/page.js`, `frontend/components/Navbar.jsx`
- **Masalah:** Judul UI tertulis *"Cari Film & Serial TV"*, namun baik autocomplete navbar maupun halaman `/search` hanya memanggil `catalog.search(q)` (tabel `films`) dan belum menggabungkan hasil dari `series.list({ q })`.

### [F2] Cookie Sesi IDLIX Belum Tersimpan Permanen di Database
- **Lokasi:** `internal/idlix/resolver.go:82-102`
- **Masalah:** `r.premiumCookies` hanya disimpan di memori RAM Go. Setiap kali server backend di-restart, cookie yang sudah dimasukkan lewat `/admin` hilang dan harus di-input ulang.
- **Solusi:** Simpan ke tabel `app_settings` / `idlix_settings` di MySQL (opsional terenkripsi atau via repository), sehingga tetap bertahan saat server restart.

### [F3] Watchlist Belum Mendukung Serial TV
- **Lokasi:** `migrations/000001_init_schema.up.sql:110-117`, `internal/handler/watchlist.go`
- **Masalah:** Tabel `watchlist_items` hanya memiliki `film_id` (FK ke `films`), sehingga user tidak bisa menyimpan Serial TV ke daftar tontonan.

### [F4] Riwayat Tontonan (*Continue Watching*) & Halaman `not-found.js`
- **Masalah:** Belum ada penyimpanan progres detik terakhir ditonton (`watch_history`) dan belum ada halaman `frontend/app/not-found.js` kustom untuk URL yang tidak ditemukan.

### [F5] API Key TMDB Belum Diisi (`frontend/.env.local`)
- **Masalah:** `TMDB_API_KEYS` masih berisi nilai placeholder `your_tmdb_key_1,your_tmdb_key_2`, sehingga fitur ranking film populer TMDB + logo judul di `HeroSection` tidak aktif dan selalu jatuh ke fallback series.
