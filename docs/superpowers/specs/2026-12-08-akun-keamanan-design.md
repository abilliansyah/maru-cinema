# Desain: Akun & Keamanan (MARU Cinema)

**Tanggal:** 2026-12-08
**Status:** Draf, menunggu persetujuan
**Proyek:** 1 dari 2 (berikutnya: Fitur Film)

---

## 1. Tujuan & Alasan

MARU dipakai pribadi (tidak dipublikasikan), tetapi pemiliknya ingin website ini dibangun **setara standar website publik** sebagai sarana belajar membuat website yang siap rilis. Akun & keamanan dipilih karena merupakan fondasi yang wajib ada di situs publik mana pun dan saat ini masih memiliki celah nyata.

### Kondisi saat ini (hasil pembacaan kode)
- Auth: `POST /auth/register`, `/auth/login`, `/auth/logout`, `GET /auth/me`, `PATCH /profile/me`.
- Token: JWT 24 jam (`internal/auth/jwt.go`, `NewJWTIssuer(cfg.JWTSecret, 24*time.Hour)` di `cmd/api/main.go`), dipasang sebagai cookie `httpOnly` `auth_token` **dan** disimpan di `localStorage` oleh `frontend/lib/api.js` lalu dikirim sebagai `Authorization: Bearer`.
- Logout hanya menghapus cookie; token tetap valid hingga kedaluwarsa. Tidak ada revokasi.
- `frontend/hooks/useAuth.js` memakai `auth.isAuthenticated()` (cek `localStorage`) untuk memutuskan apakah memanggil `/auth/me`.
- Tidak ada: lupa/reset password, ganti password, ganti email, verifikasi email, hapus akun, daftar perangkat.
- Tabel `users`: `id, email, password_hash, display_name, created_at, username, bio`. Semua tabel milik user memakai `ON DELETE CASCADE`.
- Rate limit auth sudah ada: 15 req/menit/IP.

### Goals
1. Sesi login yang bisa dicabut seketika (logout nyata, keluarkan perangkat lain).
2. Token sesi tidak pernah bisa dibaca JavaScript (hapus `localStorage` + Bearer).
3. Alur akun lengkap: verifikasi email (lunak), lupa/reset password, ganti password, ganti email, hapus akun, daftar perangkat.
4. Email sistem berbahasa Indonesia, diuji lokal lewat Mailpit.
5. Halaman `/pengaturan` terpadu.

### Non-goals
- Login sosial (Google, dll), 2FA/TOTP, passkey — bisa jadi proyek lanjutan.
- Pengiriman email sungguhan ke internet (hanya Mailpit; konfigurasi SMTP dibuat agar mudah diganti nanti).
- Panel admin untuk kelola user.
- Perubahan pada auth admin (`X-Admin-Key`) — tetap seperti sekarang.

### Anti-goals (gagal walau "jalan")
- Token sesi atau token email tersimpan **plaintext** di database.
- Respons yang membocorkan apakah sebuah email terdaftar (lupa password, login).
- Ganti/reset password yang tidak mengeluarkan sesi lain.
- Hapus akun yang meninggalkan data milik user.
- Melanggar aturan AGENTS.md (UI 100% Bahasa Indonesia, palet & anti-AI-slop, `email` tidak pernah muncul di endpoint publik).

---

## 2. Approaches yang dipertimbangkan (model sesi)

| | Pendekatan | Trade-off |
|---|---|---|
| A | JWT + kolom `token_version` di `users` | Perubahan paling kecil; bisa "logout semua", tapi tidak bisa daftar perangkat / keluarkan satu perangkat. |
| B | JWT akses 15 menit + refresh token di DB | Standar untuk mobile/API publik; paling kompleks, berlebihan untuk website saja. |
| **C** | **Sesi server-side di tabel `sessions`, cookie berisi ID acak opaque** | **Dipilih.** Dipakai GitHub/Laravel/Rails. Revokasi seketika, daftar perangkat, "ingat saya" 30 hari. Butuh 1 query DB per request terautentikasi (murah dengan index PK). |

**Keputusan pemilik:** C.

Keputusan lain dari pemilik: verifikasi email **lunak**; hapus akun **langsung (hard delete)**.

---

## 3. Desain

### 3.1 Sesi

**Tabel `sessions`** (migrasi `0014_sessions_and_account.up.sql` + `.down.sql`):
- `id` BIGINT PK auto-increment (dipakai di URL "keluarkan perangkat", bukan rahasia)
- `user_id` BIGINT FK → `users(id)` `ON DELETE CASCADE`
- `token_hash` BINARY(32) UNIQUE — SHA-256 dari token mentah
- `user_agent` VARCHAR(255), `ip` VARCHAR(45)
- `created_at`, `last_seen_at`, `expires_at` (DATETIME)
- `persistent` BOOLEAN (dari "Ingat saya")
- Index: `(user_id)`, `(expires_at)`

**Token:** 32 byte dari `crypto/rand`, di-encode base64url → nilai cookie. DB hanya menyimpan SHA-256-nya.

**Cookie** `maru_session`: `HttpOnly`, `SameSite=Lax`, `Path=/`, `Secure` saat produksi (diatur env, mis. `COOKIE_SECURE=true`; dev `false` karena localhost HTTP).
- "Ingat saya" dicentang → `Max-Age` 30 hari, `expires_at` = now + 30 hari.
- Tidak dicentang → cookie sesi browser (tanpa `Max-Age`), `expires_at` di DB = now + 24 jam (batas atas sisi server).

**Sliding expiry:** saat request terautentikasi dan `last_seen_at` lebih tua dari 1 jam (agar tidak menulis DB setiap request), perbarui `last_seen_at` dan perpanjang `expires_at` (persistent: +30 hari & set ulang cookie; non-persistent: +24 jam).

**Pembersihan:** goroutine berkala di `cmd/api` (mis. tiap 6 jam, ikut pola `CatalogSyncer` dan graceful shutdown) menghapus sesi & token email yang kedaluwarsa.

**Penghapusan JWT:** `internal/auth/jwt.go`, dukungan `Authorization: Bearer`, `localStorage` di frontend, dan env `JWT_SECRET` dihapus. Cookie lama `auth_token` diabaikan (pengguna cukup login ulang sekali).

**Port & middleware:**
- `middleware.TokenVerifier` diganti menjadi interface ber-`context`, mis. `SessionVerifier { Verify(ctx, rawToken) (userID, sessionID int64, err error) }`.
- `RequireAuth` / `OptionalAuth` membaca cookie `maru_session`, menyuntikkan `userID` **dan** `sessionID` ke context (sessionID dibutuhkan untuk "sesi saat ini" dan "keluarkan semua kecuali ini").
- `service.TokenIssuer` diganti `SessionStore` (port di `service`, adapter MySQL di `repository`), mengikuti aturan dependency di AGENTS.md.

### 3.2 Perlindungan CSRF
Karena autentikasi kini murni cookie: middleware baru `RequireSameOrigin` pada semua method yang mengubah data (POST/PUT/PATCH/DELETE) menolak `403` jika header `Origin` (atau `Referer` bila `Origin` kosong) tidak termasuk `ALLOWED_ORIGINS`. Request tanpa `Origin` maupun `Referer` (mis. curl/CLI) diizinkan, karena tanpa cookie browser mereka tidak membawa risiko CSRF. Aturan juga berlaku untuk `/admin/*`. Bersama `SameSite=Lax` ini cukup untuk situs ini.

### 3.3 Endpoint

Semua pesan error JSON tetap berbahasa Inggris di API (konsisten dengan kode sekarang); frontend yang menerjemahkan ke Bahasa Indonesia.

| Method & path | Auth | Fungsi |
|---|---|---|
| `POST /auth/register` | — | Buat akun + sesi + kirim email verifikasi. Body tambahan: `remember` (bool). |
| `POST /auth/login` | — | Body: `email, password, remember`. Membuat sesi. |
| `POST /auth/logout` | sesi | Hapus sesi saat ini + hapus cookie. |
| `GET /auth/me` | sesi | Tambahan field `email_verified` (bool). |
| `POST /auth/verify-email` | — | Body: `token`. Tandai `email_verified_at`. |
| `POST /auth/verify-email/resend` | sesi | Kirim ulang; maks 1×/menit/user (cek token terakhir di DB). |
| `POST /auth/forgot-password` | — | Body: `email`. **Selalu** `202` dengan pesan sama. Kirim link hanya jika email terdaftar **dan** terverifikasi. |
| `POST /auth/reset-password` | — | Body: `token, new_password`. Ganti password, hapus **semua** sesi user, set `password_changed_at`. |
| `PUT /account/password` | sesi | Body: `current_password, new_password`. Hapus semua sesi **lain**. |
| `POST /account/email` | sesi | Body: `password, new_email`. Kirim konfirmasi ke email baru + notifikasi ke email lama. Email baru belum berlaku. `409` jika email baru sudah dipakai. |
| `POST /account/email/confirm` | — | Body: `token`. Terapkan email baru, set `email_verified_at`, hapus semua sesi user **lain** (sesi pembuat permintaan, bila ada, tetap). |
| `GET /account/sessions` | sesi | Daftar sesi aktif: id, perangkat (diringkas dari user agent), ip, created_at, last_seen_at, `current` (bool). |
| `DELETE /account/sessions/{id}` | sesi | Hapus satu sesi milik user (bukan milik orang lain → `404`). |
| `DELETE /account/sessions` | sesi | Hapus semua sesi user **kecuali** sesi saat ini. |
| `DELETE /account` | sesi | Body: `password, confirm_username`. Hard delete user (cascade), hapus cookie, `204`. |

Endpoint `/auth/*` publik tetap di grup rate-limit 15/menit/IP. `forgot-password` dan `verify-email/resend` juga dibatasi agar tidak bisa dipakai membanjiri inbox.

**Aturan ganti email (keputusan builder-check, ditetapkan perancang):**
- Akun yang emailnya **belum** terverifikasi boleh mengganti email (cara memperbaiki salah ketik saat daftar).
- Konfirmasi email baru mengeluarkan sesi lain, sama seperti ganti password.
- Notifikasi ke email lama bersifat **informasi saja**, tanpa link "batalkan". Alasan: ganti email sudah mewajibkan password, sehingga penyerang yang bisa melakukannya sudah menguasai password; link pembatalan dicatat sebagai pengembangan lanjutan.

### 3.4 Token email

**Tabel `email_tokens`** (migrasi yang sama):
- `id` PK, `user_id` FK cascade, `purpose` ENUM(`verify_email`, `reset_password`, `change_email`), `token_hash` BINARY(32) UNIQUE, `new_email` VARCHAR(255) NULL (khusus `change_email`), `created_at`, `expires_at`, `used_at` NULL.
- Masa berlaku: verifikasi 24 jam, reset password 1 jam, ganti email 24 jam.
- Sekali pakai (`used_at`). Membuat token baru untuk purpose yang sama membatalkan token lama yang belum terpakai.

**Kolom baru `users`:** `email_verified_at` DATETIME NULL, `password_changed_at` DATETIME NULL. Akun yang sudah ada saat migrasi: `email_verified_at` dibiarkan NULL (akan melihat banner verifikasi).

### 3.5 Pengiriman email
- Port `service.Mailer { Send(ctx, msg) error }`; adapter SMTP di `internal/mail` memakai `net/smtp` standar.
- Env baru: `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `MAIL_FROM`, `APP_BASE_URL` (untuk membangun link, mis. `http://localhost:3000`). Ditambahkan ke `.env.example`.
- Dev: Mailpit via Docker (`docker run -d -p 1025:1025 -p 8025:8025 axllent/mailpit`), inbox di `http://localhost:8025`. Instruksi ditulis di README.
- Template HTML + teks polos, Bahasa Indonesia, palet MARU (latar `#0b0c0f`, panel `#14181c`, tombol `#e11d48`), via `html/template`. Jenis: verifikasi, reset password, konfirmasi ganti email, notifikasi ke email lama, dan notifikasi "password Anda diubah".
- Kegagalan kirim email tidak menggagalkan registrasi (dicatat `slog`, user bisa kirim ulang).

### 3.6 Pengaman tambahan
- **Anti-enumerasi saat login:** jika email tidak ditemukan, tetap jalankan `bcrypt` terhadap hash dummy agar waktu respons setara.
- Pesan `register` untuk email terpakai tetap `409` (dapat diterima; enumerasi via register lazim dan dibatasi rate limit).
- Validasi password baru: minimal 8 karakter (sama dengan aturan register sekarang), tidak boleh sama dengan password lama.
- `email` tetap tidak pernah muncul di endpoint publik.

### 3.7 Frontend
- **Satu origin untuk browser (keputusan builder-check, ditetapkan perancang):** browser tidak lagi memanggil `http://localhost:8080` langsung. Semua panggilan API lewat rewrite Next.js yang sudah ada di `next.config.js` (`/api/...` → Go), sehingga cookie `maru_session` selalu first-party dan login tetap jalan baik dibuka dari `localhost:3000` maupun `127.0.0.1:3000`. Ini juga meniru setup produksi (frontend & API di balik satu domain/reverse proxy). Konsekuensi:
  - Base URL di `api.js` menjadi relatif (`/api`); rute Next sendiri (`/api/featured`, `/api/tmdb`, `/api/tmdb-status`) harus tetap terlayani lebih dulu (rewrite memakai `fallback` atau prefix khusus — builder memilih).
  - `RequireSameOrigin` memeriksa header `Origin` yang diteruskan proxy (origin frontend), jadi `ALLOWED_ORIGINS` tetap berisi origin frontend.
  - `chimiddleware.RealIP` membaca `X-Forwarded-For` dari proxy untuk kolom `ip` di sesi.
- `frontend/lib/api.js`: hapus semua `localStorage` & header `Authorization`; semua request `credentials: 'include'`. Interceptor `401` tetap (kosongkan state user, bukan `localStorage`).
- `useAuth`: selalu memanggil `/auth/me` saat hydrate (tidak bisa cek cookie `httpOnly` dari JS); `401` = anonim. Ekspos `emailVerified`.
- `/login`: checkbox "Ingat saya" (default dicentang), link "Lupa password?".
- Halaman baru (semua Bahasa Indonesia, `useSearchParams` dibungkus `<Suspense>` sesuai AGENTS.md):
  - `/lupa-password` — form email.
  - `/reset-password?token=…` — form password baru.
  - `/verifikasi-email?token=…` — memproses token, tampilkan hasil.
  - `/konfirmasi-email?token=…` — memproses ganti email.
  - `/pengaturan` — tab/seksi: **Profil** (nama, username, bio; memakai `PATCH /profile/me` yang ada), **Akun** (email + status verifikasi, ganti email, ganti password), **Perangkat** (daftar sesi, "Keluarkan", "Keluar dari semua perangkat lain", label "Perangkat ini"), **Zona Bahaya** (hapus akun dengan password + ketik username).
- Banner verifikasi tipis di bawah Navbar untuk user belum terverifikasi, dengan tombol "Kirim ulang" (cooldown 60 detik di UI).
- Navbar: menu user mendapat item "Pengaturan".
- Gaya mengikuti AGENTS.md §5 (panel `#14181c`, CTA `#e11d48`, `rounded-md/lg`, ikon Phosphor, tanpa gradien/glow).

---

## 4. Constraints
- Go: clean layering AGENTS.md (`domain` ← `service` ← `repository`/`handler` ← `router` ← `cmd/api`). Tidak ada `net/http`/`database/sql` di `domain`/`service`.
- Tes: repository diuji dengan sqlmock, service dengan fake, handler dengan `httptest` — mengikuti pola yang ada. `go test -race -count=1 ./...` dan `npm test`, `npx next lint`, `npm run build` harus lulus.
- Migrasi bernomor `0014`, dengan file `.down.sql`.
- Windows PowerShell 5.1 untuk perintah dev.
- CORS (`internal/router/cors.go`) tetap mengizinkan kredensial dan method yang ada.

## 5. Diserahkan ke builder
- Nama persis tipe/fungsi/file Go dan komponen React.
- Peringkasan user agent menjadi label perangkat (mis. "Chrome di Windows") — boleh parsing sederhana tanpa library.
- Tata letak detail `/pengaturan` (tab vs. seksi bergulir) selama mengikuti design system.
- Interval pembersihan dan detail implementasi rate-limit kirim ulang.
- Apakah editor profil yang mungkin sudah ada di `/u/[username]` dipindah atau cukup ditautkan ke `/pengaturan`.
