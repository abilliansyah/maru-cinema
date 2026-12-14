# Design Spec: Penanganan Error Playback Terstruktur & Diagnostik Cookie IDLIX (Pendekatan A)

**Tanggal:** 2026-12-14  
**Status:** Menunggu Persetujuan  
**Lingkup:** Backend (`internal/domain`, `internal/idlix`, `internal/handler`) & Frontend (`frontend/lib`, `/watch/[slug]`, `/series/[slug]`, `/admin`). Tanpa migrasi database baru.

---

## 1. Masalah & Tujuan

Ketika cookie sesi IDLIX di `app_settings` kedaluwarsa (`HTTP 401`/`403` atau `VERIFICATION_REQUIRED`), seluruh playback film maupun series gagal dengan `502 Bad Gateway` yang membingungkan:
1. `Resolver` membuang body error `play-info` dan tidak menandai status cookie sebagai kedaluwarsa.
2. `PlaybackHandler` & `SeriesHandler` mengirim pesan error teknis mentah ke klien tanpa kode terstruktur, dan `SeriesHandler` tidak mencatat `slog.Warn`.
3. Halaman `/watch/[slug]` tetap melakukan retry 3× (~10 detik) lalu menampilkan pesan menyesatkan (*"Server streaming sedang sibuk"*), sedangkan `/series/[slug]` menampilkan string mentah `"episode play-info HTTP 401"`.
4. Panel `/admin` menampilkan badge hijau `"Terkonfigurasi (N chars)"` meski cookie sudah ditolak `401` oleh mirror aktif, dan tidak ada cara cepat untuk menguji cookie baru setelah ditempel.

**Tujuan:** Memisahkan error sesi upstream kedaluwarsa dari gangguan server sementara secara bersih (tanpa bypass anti-bot/CAPTCHA apa pun), menghentikan retry sia-sia, menyajikan pesan & aksi yang jelas di UI, serta memberi indikator kesehatan + tombol **Uji Cookie** di `/admin`.

---

## 2. Desain Backend (Go)

### 2.1 Domain Sentinel Error (`internal/domain/film.go`)
Tambahkan sentinel error murni tanpa dependensi HTTP:
- `var ErrUpstreamSessionExpired = errors.New("upstream session expired or verification required")`

### 2.2 Klasifikasi Error & Status Runtime Cookie (`internal/idlix/resolver.go`)
1. **Deteksi error sesi upstream** di `ResolveIDLIXStream` dan `ResolveIDLIXEpisodeStream`:
   - Pada tahap `play-info` (film & episode), `claim`, dan `redeem`:
     - Baca cuplikan body error dengan batas aman (maks. 256 byte, disanitasi satu baris) untuk diagnosa di log server.
     - Jika status HTTP `401` / `403`, atau body mengandung `VERIFICATION_REQUIRED` / `unauthorized` / `forbidden`:
       - Bungkus error dengan `fmt.Errorf("%w: ...", domain.ErrUpstreamSessionExpired, ...)`.
       - Catat status kesehatan cookie di `Resolver`: `healthStatus = "expired"`, `lastCheckedAt = now`, `lastError = ringkasan singkat`.
     - Jika `play-info` berhasil `200 OK` (atau resolve stream sukses):
       - Perbarui status kesehatan cookie di `Resolver`: `healthStatus = "valid"`, `lastCheckedAt = now`, `lastError = ""`.
2. **State kesehatan cookie (in-memory, thread-safe dengan `r.mu`)**:
   - Struktur `CookieStatus`:
     ```go
     type CookieStatus struct {
         Configured    bool       `json:"configured"`
         Length        int        `json:"length"`
         HealthStatus  string     `json:"health_status"` // "unconfigured" | "untested" | "valid" | "expired"
         LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
         LastError     string     `json:"last_error,omitempty"`
     }
     ```
   - `GetCookieDetails() CookieStatus` (tetap pertahankan `GetCookiesStatus() (bool, int)` untuk kompatibilitas backward).
   - `SetPremiumCookies` mereset `healthStatus = "untested"`, `lastCheckedAt = nil`, `lastError = ""`.
   - `ClearPremiumCookies` mereset `healthStatus = "unconfigured"`, `lastCheckedAt = nil`, `lastError = ""`.
3. **Read-only Cookie Health Probe (`Resolver.TestCookies(ctx)`)**:
   - **Batasan keamanan:** Hanya memanggil endpoint standar mirror aktif dengan cookie yang sudah disimpan secara manual oleh admin — tidak pernah menyelesaikan atau mem-bypass CAPTCHA/gate.
   - Alur (timeout 15 detik, cepat <1–2 detik, tanpa menunggu countdown gate 15 detik dan tanpa `claim`/`redeem`):
     1. Ambil `baseMirror := r.mirrors.GetActiveMirror()`.
     2. Panggil `GET {baseMirror}/api/movies?page=1` untuk mengambil 1 ID film sampel (prioritaskan yang `hasVideo: true` atau item pertama).
     3. Panggil `GET {baseMirror}/api/watch/play-info/movie/{id}` dengan cookie aktif saat ini (atau sesi tamu jika kosong).
     4. Evaluasi respons:
        - `200 OK` dengan `gateToken != ""` → status `"valid"`, `ok: true`.
        - `401` / `403` atau body mengandung `VERIFICATION_REQUIRED` → status `"expired"`, `ok: false`.
        - Error jaringan / `5xx` / format tak terduga → status `"error"` (tidak menimpa state menjadi valid; `ok: false`).
     5. Perbarui state runtime cookie di `Resolver` dan kembalikan `CookieTestResult`:
        `{ ok, health_status, http_status, active_mirror, message, checked_at }`.

### 2.3 Kontrak HTTP Error Terstruktur (`internal/handler/`)
1. Tambah helper `writeErrorCode(w http.ResponseWriter, status int, code, msg string)` di `internal/handler/catalog.go` → mengirim `{"error": msg, "code": code}` (100% kompatibel dengan klien yang hanya membaca `error`).
2. **`PlaybackHandler.url` (`internal/handler/playback.go`) & `SeriesHandler.playback` (`internal/handler/series.go`)**:
   - Set `Cache-Control: private, no-store` pada response error playback.
   - Catat `slog.Warn(...)` seragam (slug, season/episode jika series, `error`, `code`) di kedua handler.
   - Pemetaan error:
     - `errors.Is(err, domain.ErrUpstreamSessionExpired)` → `502` dengan `code: "idlix_session_expired"`, `error: "Sesi sumber video IDLIX telah kedaluwarsa atau memerlukan verifikasi."`
     - Error `not found` / `ErrFilmNotFound` → tetap `404`.
     - Error policy (`not available for playback`) → tetap `403`.
     - Error upstream lainnya → `502` dengan `code: "upstream_unavailable"`, `error: "Server sumber video sedang sibuk atau tidak dapat dijangkau."`
3. **`AdminHandler` (`internal/handler/admin.go`)**:
   - `GET /admin/idlix-cookies`: kembalikan `CookieStatus` (`configured`, `length`, `health_status`, `last_checked_at`, `last_error`) + `Cache-Control: private, no-store`.
   - `POST /admin/idlix-cookies/test` (dilindungi `RequireAdminKey`): jalankan `h.resolver.TestCookies(ctx)` (timeout 15 detik) dan kembalikan `CookieTestResult` + `Cache-Control: private, no-store`.
   - `POST /admin/idlix-cookies` & `DELETE /admin/idlix-cookies`: sertakan `health_status` terbaru di JSON response agar UI `/admin` langsung sinkron.

---

## 3. Desain Frontend (Next.js)

### 3.1 API Client & Pure Error Helper
1. **`frontend/lib/api.js`**:
   - Tambahkan properti `this.code = data?.code || null;` pada kelas `APIError`.
   - Tambahkan `admin.testCookies(adminKey)` → `POST /admin/idlix-cookies/test` dengan header `X-Admin-Key`.
2. **`frontend/lib/playbackErrors.js`** (modul murni + unit test `frontend/lib/__tests__/playbackErrors.test.mjs`):
   - `isSessionExpiredPlaybackError(err)`: cek `err?.code === 'idlix_session_expired'`, dengan fallback pencocokan string (`VERIFICATION_REQUIRED`, `play-info HTTP 401`, `play-info HTTP 403`).
   - `shouldRetryPlaybackError(err, attempt, maxAttempts = 3)`: kembalikan `false` jika `isSessionExpiredPlaybackError(err)` atau `err?.status !== 502` atau `attempt >= maxAttempts`.
   - `formatPlaybackError(err, mediaType = 'film')`: kembalikan `{ title, message, isSessionExpired, canRetry }` dalam Bahasa Indonesia yang konsisten.

### 3.2 Halaman Pemutar Film (`/watch/[slug]`) & Series (`/series/[slug]`)
1. **`frontend/app/watch/[slug]/page.js`**:
   - Gunakan `shouldRetryPlaybackError` dalam loop retry → error `idlix_session_expired` langsung berhenti pada percobaan pertama (0 detik terbuang).
   - Simpan state error terstruktur `{ title, message, isSessionExpired, canRetry }`.
   - Kartu error memakai gaya MARU (`#14181c`, `border-white/[0.08]`, ikon Phosphor `WarningCircle` / `Key`):
     - Tombol primer **Coba Lagi** (increment `retryTick` tanpa reload halaman penuh).
     - Jika `isSessionExpired`: tombol sekunder **Buka Panel Admin** (`/admin`).
     - Tautan **Kembali ke Detail Film**.
2. **`frontend/app/series/[slug]/page.js`**:
   - Gunakan `formatPlaybackError(err, 'series')` di `handlePlayEpisode`.
   - Overlay error menampilkan `title` + `message` yang jelas, tombol **Coba Muat Ulang**, dan tombol **Buka Panel Admin** (`/admin`) saat `isSessionExpired`.

### 3.3 Panel Diagnostik Cookie di `/admin` (`frontend/app/admin/page.js`)
1. **Badge status kesehatan cookie**:
   - `unconfigured`: abu-abu `Belum Diatur`
   - `valid`: hijau (`emerald`) `Aktif & Valid (N chars)`
   - `expired`: amber/merah `Kedaluwarsa · Perlu Diperbarui` (menampilkan ringkasan `last_error` & waktu cek terakhir)
   - `untested`: netral/amber lembut `Terkonfigurasi · Belum Diuji (N chars)`
2. **Tombol "Uji Cookie"**:
   - Terletak di sebelah **Simpan Cookie** & **Hapus Cookie** (memanggil `admin.testCookies(adminKey)`).
   - Menampilkan state loading *"Menguji Cookie..."* dan banner feedback jelas hasil probe (`Valid` vs `Kedaluwarsa / HTTP 401` pada mirror aktif).
   - Juga bisa menguji sesi tamu jika cookie sedang kosong.

---

## 4. Rencana Verifikasi
- **Backend unit tests (`go test -race -count=1 ./...`)**:
  - `internal/idlix/resolver_test.go`: klasifikasi `401`/`403`/`VERIFICATION_REQUIRED` → `domain.ErrUpstreamSessionExpired`, update state `valid`/`expired`/`untested`, serta `TestCookies` via `httptest.Server` (skenario `200 OK`, `401`, `403`, `500`).
  - `internal/handler/playback_test.go` & `series_test.go` & `admin_test.go`: verifikasi JSON `{"error", "code"}`, status `502`, `Cache-Control: private, no-store`, `GET /admin/idlix-cookies`, dan `POST /admin/idlix-cookies/test`.
- **Frontend tests & checks**:
  - `frontend/lib/__tests__/playbackErrors.test.mjs`: semua kasus `isSessionExpiredPlaybackError`, `shouldRetryPlaybackError`, `formatPlaybackError`.
  - `cd frontend; npm test`, `npx next lint`, dan `npm run build`.
