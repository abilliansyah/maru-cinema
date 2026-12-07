# MARU Cinema

Platform **streaming film & serial TV + komunitas penikmat film ala Letterboxd** yang dibangun dengan **Go (backend)**, **MySQL 8 (database)**, dan **Next.js 14 App Router (frontend)**.

Menggabungkan pengalaman sinematik **IDLIX** (Hero full-screen HD + logo judul resmi + auto-trailer + pemutar HLS dengan subtitle Indonesia) dengan kedalaman editorial **Letterboxd** (log tontonan, rating setengah bintang `0.5–5.0★`, ulasan dengan proteksi spoiler, custom list dengan kolase 4 poster, dan profil publik pengguna).

---

## Fitur Utama

### Streaming & Katalog
- **Hero Full-Screen HD**: Backdrop TMDB resolusi `/original`, logo judul resmi PNG transparan, tagline italic, dan pemutaran trailer YouTube otomatis (2 detik poster → 30 detik trailer).
- **Katalog Film & Serial TV**: Ribuan judul dengan filter, paginasi, detail 3 kolom (*IDLIX × Letterboxd*), pemilih season/episode, dan pemutar HLS (`hls.js`) dengan subtitle WebVTT Bahasa Indonesia.
- **Pencarian Cerdas 2-Tier**: Autocomplete prediktif di Navbar + halaman `/search` yang menggabungkan film & serial TV, kebal *stopword* InnoDB (`"the sixth"` → *The Sixth Sense*) dan spasi kata majemuk (`"avengers end game"` → *Avengers: Endgame*).
- **Lanjutkan Menonton & Daftar Tonton**: Pelacakan progres tontonan otomatis (`watch_history`) serta watchlist terpadu untuk Film & Serial TV (`/watchlist`).

### Komunitas ala Letterboxd
- **Log, Rating & Review**: Tandai **Ditonton**, **Suka (❤️)**, beri rating **`0.5–5.0★`**, tulis ulasan dengan flag **Mengandung Spoiler**, dan beri ❤️ pada ulasan pengguna lain.
- **Histogram Rating 10-Bar**: Distribusi rating komunitas MARU di setiap halaman detail film/serial dan profil pengguna.
- **Custom List Publik & Privat (`/lists`, `/lists/[id]`)**: Buat daftar film/serial bernomor (*ranked*) atau bebas, lengkap dengan kartu kolase 4 poster, catatan per judul, dan rating pribadi pembuat list.
- **Profil Publik (`/u/[username]`)**: Username unik otomatis (bisa diedit), bio, statistik tontonan, histogram rating, tab *Ditonton & Rating*, *Review*, dan *List*.

### Operasional & Admin (`/admin`)
- **Dynamic IDLIX Mirror Manager**: Auto-discovery mirror aktif, pemantauan latensi/kesehatan, tambah/aktifkan/hapus mirror yang tersimpan di MySQL.
- **Manajemen Cookie Sesi IDLIX**: Konfigurasi cookie sesi terverifikasi untuk playback HD yang tersimpan persisten di MySQL (`app_settings`).
- **Auto-Sync Katalog Berkala & Impor 1-Klik**: Sinkronisasi otomatis film & serial terbaru tiap 6 jam (`SYNC_INTERVAL_HOURS`), backfill halaman lama, serta pencarian langsung ke IDLIX + impor 1 klik (judul atau URL).

### Optimasi Performa
- Kompresi **Gzip** (`chimiddleware.Compress(5)`), header **`Cache-Control`** (khusus publik anonim; `private, no-store` untuk respons personal), `skip_total=1` & index komposit `idx_films_licensed_published`.
- Poster TMDB langsung dari CDN (`images: { unoptimized: true }`), deduplikasi *in-flight* + *stale-while-revalidate* di `/api/featured`, serta pemuatan paralel homepage tanpa terblokir TMDB.

---

## Prasyarat

- **Go** 1.22+
- **Node.js** 18+
- **MySQL** 8.0+
- **TMDB API Key (v3)** — untuk logo judul resmi, backdrop HD, tagline, dan daftar film populer

---

## Cara Menjalankan (Local Development)

### 1. Konfigurasi Environment

Buat file `.env` di root proyek (lihat `.env.example`):

```env
ADDR=:8080
MYSQL_DSN=root:@tcp(127.0.0.1:3306)/film_api?parseTime=true
JWT_SECRET=ganti-dengan-secret-panjang-minimal-32-karakter
ADMIN_KEY=ganti-dengan-admin-key-rahasia
ALLOWED_ORIGINS=http://localhost:3000
SYNC_INTERVAL_HOURS=6
```

Buat file `frontend/.env.local` (Next.js membaca `TMDB_API_KEYS` dari sini):

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
API_BASE_URL=http://localhost:8080
TMDB_API_KEYS=your_tmdb_v3_api_key_here
```

### 2. Migrasi Database MySQL

Jalankan migrasi di folder `migrations/` secara berurutan (`000001_init_schema.up.sql` / `0001_init.sql` hingga `0013_perf_indexes.up.sql`) pada database `film_api`.

### 3. Jalankan Backend Go (`:8080`)

```powershell
go mod download
go build -o api.exe ./cmd/api
.\api.exe
```

Verifikasi kesehatan backend: `GET http://localhost:8080/healthz`

### 4. Jalankan Frontend Next.js (`:3000`)

```powershell
cd frontend
npm install
npm run dev
```

Untuk performa mode produksi:

```powershell
cd frontend
npm run build
npm start
```

Buka `http://localhost:3000` (dan `http://localhost:3000/admin` untuk manajemen mirror, cookie sesi, auto-sync, dan impor IDLIX).

---

## Pengujian (Testing)

```powershell
# Backend Go (seluruh paket dengan race detector)
go test -race -count=1 ./...

# Frontend Next.js (unit test, ESLint, production build)
cd frontend
npm test
npx next lint
npm run build
```

---

## Dokumentasi Lanjutan

- [ARCHITECTURE.md](ARCHITECTURE.md) — Arsitektur sistem lengkap, skema database (`0001..0013`), peta API, dan alur data.
- [AGENTS.md](AGENTS.md) — Panduan teknis ringkas untuk AI coding assistant (aturan arsitektur, design system, dan daftar *gotcha*).
- [docs/superpowers/](docs/superpowers/) — Dokumen spesifikasi desain & rencana implementasi fitur.
