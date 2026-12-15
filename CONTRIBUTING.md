# Panduan Kontribusi — MARU Cinema

Dokumen ini menjelaskan cara menyiapkan environment lokal, alur kerja Git/PR, dan aturan teknis untuk berkolaborasi di **MARU Cinema**. Untuk arsitektur detail, baca juga [AGENTS.md](AGENTS.md).

---

## 1. Setup Lokal Cepat (15 Menit)

### Prasyarat
- **Go** 1.22+
- **Node.js** 18+ (disarankan Node 20 LTS)
- **MySQL** 8.0+ (atau **Docker & Docker Compose**)
- **TMDB API Key (v3)** pribadi (daftar gratis di themoviedb.org)

### Langkah Setup
1. **Salin file konfigurasi environment** (jangan pernah commit `.env` atau `.env.local`):
   ```powershell
   Copy-Item .env.example .env
   Copy-Item frontend\.env.example frontend\.env.local
   ```
   Lalu isi `MYSQL_DSN`, `ADMIN_KEY` lokal, dan `TMDB_API_KEYS` (di `frontend/.env.local`).

2. **Jalankan database & Mailpit (opsi Docker Compose):**
   ```powershell
   docker compose up -d mysql mailpit
   ```
   - MySQL tersedia di `localhost:3306`
   - Mailpit SMTP di `localhost:1025` dan Web UI inbox lokal di `http://localhost:8025` (untuk menguji email verifikasi & reset password).

3. **Jalankan migrasi database:**
   ```powershell
   go run ./cmd/migrate
   ```

4. **Jalankan Backend (Go `:8080`) & Frontend (Next.js `:3000`):**
   ```powershell
   # Terminal 1 (Backend)
   go run ./cmd/api

   # Terminal 2 (Frontend)
   cd frontend; npm ci; npm run dev
   ```

---

## 2. Alur Git & Pull Request

- **Branch utama (`main` / `master`) dilindungi:** Jangan push langsung ke branch utama.
- Selalu buat branch baru per fitur atau perbaikan:
  - `feat/<nama-fitur>` (contoh: `feat/follow-user`)
  - `fix/<nama-bug>` (contoh: `fix/series-autoplay`)
  - `docs/<topik>` (contoh: `docs/api-update`)
- Gunakan format commit **Conventional Commits** (`feat:`, `fix:`, `docs:`, `test:`, `chore:`).
- Pastikan seluruh cek CI lulus di lokal sebelum membuka Pull Request.

---

## 3. Aturan Teknis Penting

1. **Arsitektur Go (`domain` ← `service` ← `repository` / `handler` ← `router`):**
   - `internal/domain` dan `internal/service` tidak boleh mengimpor `net/http` atau `database/sql`.
2. **Keamanan & Privasi:**
   - Autentikasi browser hanya memakai cookie HttpOnly `maru_session` (tidak ada `localStorage` token atau `Authorization: Bearer`).
   - Endpoint publik tidak boleh membocorkan `email`, `password_hash`, atau list privat (`is_public = 0`).
   - Dilarang keras mengotomatiskan atau mem-bypass CAPTCHA/gate verifikasi upstream.
3. **Frontend Next.js 14:**
   - Jangan impor `frontend/lib/tmdb.js` di komponen `'use client'` (khusus server/Route Handler).
   - Setiap halaman yang memakai `useSearchParams()` wajib membungkus komponen dalamnya dengan `<Suspense>`.
   - Gunakan Bahasa Indonesia untuk semua copy UI dan ikon `@phosphor-icons/react` (ikuti palet MARU di `AGENTS.md`).
4. **Migrasi Database:**
   - Setiap perubahan skema wajib menambah file pasangan `migrations/<nomor>_<nama>.up.sql` dan `.down.sql` yang berurutan. Jangan mengubah file migrasi lama yang sudah terpasang.

---

## 4. Verifikasi Wajib Sebelum PR

```powershell
# Backend
go test -race -count=1 ./...
go vet ./...
go build ./cmd/api

# Frontend
cd frontend; npm test; npm run lint; npm run build
```
