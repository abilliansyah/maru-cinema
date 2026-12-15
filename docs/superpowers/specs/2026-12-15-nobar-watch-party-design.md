# Design Spec: Fitur Nobar (Nonton Bareng) Real-Time (Pendekatan A)

**Tanggal:** 2026-12-15  
**Status:** Menunggu Persetujuan  
**Lingkup:** Backend Go (`internal/domain`, `internal/service`, `internal/handler`, `internal/router`, `cmd/api/main.go`) & Frontend Next.js (`frontend/lib/api.js`, `frontend/lib/nobarSync.js`, `frontend/components/nobar/*`, `frontend/app/nobar/[code]/page.js`, tombol **Nobar** di `/film/[slug]` dan `/series/[slug]`). Tanpa migrasi database (room bersifat ephemeral in-memory).

---

## 1. Aturan Bisnis & Pengalaman Pengguna
1. **Akses & Autentikasi:**
   - Wajib login (`middleware.RequireAuth` + cookie `maru_session`) untuk membuat room, bergabung ke room, berlangganan SSE, atau mengirim chat. Pengguna anonim yang membuka `/nobar/[code]` otomatis diarahkan ke `/login?redirect=/nobar/[code]`.
   - Tidak pernah membocorkan `email` atau `password_hash` peserta di event/API room (hanya `user_id`, `username`, `display_name`).
2. **Kontrol Eksklusif Host (Host-Only Playback):**
   - Pembuat room adalah **Host**. Hanya Host yang dapat mengirim perintah **Play**, **Pause**, **Seek**, atau **Ganti Episode** (untuk series). Permintaan kontrol dari non-Host ditolak dengan `403 Forbidden`.
   - Peserta lain (*viewer*) tetap bisa mengatur **Volume/Mute**, **Kualitas Resolusi**, **Subtitle**, dan **Fullscreen** secara lokal tanpa mengganggu room.
3. **Sinkronisasi Otomatis & Toleransi Drift:**
   - Server menyimpan posisi referensi terakhir (`position_sec`, `playing`, `updated_at`) sehingga peserta yang baru masuk atau mengalami *buffering* langsung menghitung posisi real-time saat ini (`position_sec + elapsed` jika `playing`).
   - Di sisi klien (*viewer*), koreksi waktu dilakukan hanya jika selisih posisi (`|video.currentTime - targetTime|`) melebihi **1,5 detik** agar video tidak sering tersendat.
4. **Live Chat & Daftar Peserta:**
   - Semua peserta yang terhubung di room bisa mengirim pesan teks singkat (maks. 500 karakter, dibatasi anti-spam ringan per koneksi/user) yang langsung disiarkan ke seluruh anggota room.
   - Panel kanan menampilkan tab **Chat** dan daftar **Peserta** aktif (menandai siapa yang menjadi Host).
5. **Dukungan Film & Series:**
   - Room dapat dibuat untuk `media_type = "film"` atau `media_type = "series"` (dengan `season_number` dan `episode_number`). Untuk series, Host dapat berpindah episode dari dalam room dan seluruh peserta otomatis memuat stream episode baru tersebut.

---

## 2. Desain Backend (Go — SSE + HTTP POST)

### 2.1 Domain (`internal/domain/nobar.go`)
- Entitas murni tanpa `net/http` atau `database/sql`:
  - `NobarRoomState`: `Code`, `MediaType`, `MediaSlug`, `Title`, `PosterURL`, `SeasonNumber`, `EpisodeNumber`, `HostUserID`, `Playing`, `PositionSec`, `UpdatedAt`, `CreatedAt`.
  - `NobarParticipant`: `UserID`, `Username`, `DisplayName`, `IsHost`.
  - `NobarChatMessage`: `ID`, `UserID`, `Username`, `DisplayName`, `IsHost`, `Text`, `SentAt`.
  - `NobarEvent`: `Type` (`"sync"` | `"chat"` | `"presence"` | `"room_closed"`), `State`, `Participants`, `Message`.
- Sentinel errors: `ErrNobarRoomNotFound`, `ErrNobarForbidden`, `ErrNobarInvalidInput`.

### 2.2 Service (`internal/service/nobar.go`)
- `NobarService` (thread-safe in-memory hub dengan `sync.RWMutex`):
  - `CreateRoom(ctx, hostUserID, req)` → membuat kode unik 6–8 karakter (`MARU-XXXXXX` atau `XXXXXX` alfanumerik aman), validasi `media_type`, `media_slug`, dan eksistensi film/series melalui `FilmRepository` / `SeriesRepository`.
  - `GetRoom(code)` → mengembalikan snapshot `NobarRoomState` + `Participants` + riwayat chat terakhir (maks. 50 pesan).
  - `ControlRoom(userID, code, action, positionSec, seasonNum, episodeNum)` → validasi `userID == room.HostUserID` (`ErrNobarForbidden` jika bukan), perbarui state, dan siarkan event `"sync"` ke seluruh subscriber.
  - `SendChat(ctx, userID, code, text)` → validasi panjang teks (`1..500`), ambil `username`/`display_name` dari `UserRepository`, simpan ke buffer ring (maks. 50 pesan), dan siarkan event `"chat"`.
  - `Subscribe(ctx, userID, code)` → daftarkan channel subscriber ber-buffer per koneksi, siarkan event `"presence"` saat bergabung & keluar, serta bersihkan room kosong/kedaluwarsa (> 6 jam tidak aktif) secara periodik.

### 2.3 HTTP & SSE Handler (`internal/handler/nobar.go` + `internal/router/router.go`)
Semua rute dipasang di grup `RequireAuth` (`Cache-Control: private, no-store`):
- `POST /nobar/rooms` → buat room baru (`201 Created`).
- `GET /nobar/rooms/{code}` → ambil snapshot awal room (`200 OK` atau `404`).
- `GET /nobar/rooms/{code}/events` → stream **Server-Sent Events (`text/event-stream`)**:
  - Set header `Content-Type: text/event-stream`, `Cache-Control: private, no-store`, `Connection: keep-alive`, `X-Accel-Buffering: no`.
  - Gunakan `http.NewResponseController(w).Flush()` (kompatibel dengan wrapper middleware `chi`) + heartbeat `: ping\n\n` tiap 20 detik agar koneksi tidak terputus proxy.
- `POST /nobar/rooms/{code}/control` → kirim aksi Host (`play` | `pause` | `seek` | `episode`).
- `POST /nobar/rooms/{code}/chat` → kirim pesan chat.

*(Catatan `router.go`: pada endpoint SSE, pastikan middleware kompresi tidak menahan flush, misalnya melewati `Compress` untuk `Accept: text/event-stream` atau `/events`.)*

---

## 3. Desain Frontend (Next.js)

### 3.1 API & Pure Sync Helper
1. **`frontend/lib/api.js`:** tambahkan namespace `nobar` (`createRoom`, `getRoom`, `control`, `sendChat`, dan helper URL `/api/nobar/rooms/{code}/events`).
2. **`frontend/lib/nobarSync.js`** (+ unit test `nobarSync.test.mjs`):
   - `computeTargetPlaybackTime(state, nowMs)`: hitung posisi playback aktual berdasarkan `position_sec`, `playing`, dan selisih `nowMs - Date.parse(updated_at)`.
   - `shouldSeekForSync(currentTime, targetTime, thresholdSec = 1.5)`: kembalikan `true` hanya jika deviasi `> 1.5` detik.
   - `formatNobarRoomShareUrl(origin, code)`: bentuk tautan undangan `/nobar/{code}`.

### 3.2 Entry Point di Detail Film & Series
- Di [film/[slug]/page.js](file:///c:/semster%205/continue/frontend/app/film/%5Bslug%5D/page.js) dan [series/[slug]/page.js](file:///c:/semster%205/continue/frontend/app/series/%5Bslug%5D/page.js):
  - Tambahkan tombol **Nobar** (ikon `UsersThree` dari `@phosphor-icons/react`) di samping **Tonton Sekarang** / tombol aksi poster.
  - Saat diklik: jika belum login arahkan ke `/login`; jika sudah login panggil `nobar.createRoom(...)` (untuk series gunakan episode yang sedang dipilih atau S1E1) lalu redirect ke `/nobar/{code}`.

### 3.3 Halaman Room Nobar (`frontend/app/nobar/[code]/page.js` + `frontend/components/nobar/NobarChatPanel.jsx`)
- **Layout 2 kolom di desktop** (player di kiri ~70%, panel **Chat & Peserta** di kanan ~30% dengan toggle buka/tutup untuk mode fokus layar lebar; tersusun vertikal di mobile).
- **Header Room:** badge kode room (`MARU-XXXXXX`), tombol **Salin Link Undangan** (`shareOrCopyLink` + toast), badge peran (**Host** vs **Peserta**), dan jumlah peserta online.
- **Pemutar Video:** memakai `hls.js` + `hlsQuality.js` + `playbackErrors.js` (kualitas 1080p, subtitle WebVTT, fullscreen).
  - **Host:** melihat kontrol Play/Pause/Seek (plus pemilih episode jika series) yang mengirim `nobar.control(...)`.
  - **Peserta (Viewer):** tidak bisa memanggil `play`/`pause`/`seek` ke server; melihat indikator *"Dikontrol oleh Host"* + tombol lokal Volume/CC/Kualitas/Fullscreen, dan player otomatis tersinkronisasi lewat `EventSource('/api/nobar/rooms/{code}/events')`.
- **Panel Live Chat:** daftar pesan real-time dengan auto-scroll, badge `Host` di nama pengirim jika Host, input teks + Enter untuk kirim.

---

## 4. Verifikasi
- **Backend (`go test -race -count=1 ./...`):** unit test `NobarService` (host-only enforcement `403`, broadcast sync/chat, ring buffer 50 pesan, disconnect cleanup) dan `NobarHandler` (SSE stream + `401`/`403`/`404`).
- **Frontend (`npm test`, `npx next lint`, `npm run build`):** unit test `nobarSync.test.mjs` + `api.test.mjs` (`nobar.*`), serta verifikasi build `/nobar/[code]`.
