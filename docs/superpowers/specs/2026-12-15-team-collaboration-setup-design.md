# Design Spec: Fondasi Kolaborasi Tim & CI/CD (Poin 1–3)

**Tanggal:** 2026-12-15  
**Status:** Menunggu Persetujuan  
**Lingkup:** `.gitignore`, `docker-compose.yml`, `.github/workflows/ci.yml`, `.github/pull_request_template.md`, `CONTRIBUTING.md`. Tanpa perubahan logika aplikasi Go/Next.js maupun skema database.

---

## 1. Kebersihan Git & Branching
1. **Update `.gitignore`:**
   - Tambahkan `scratch/` dan `.superpowers/` agar script eksperimen lokal dan scratch kolaborator tidak pernah mencemari PR.
2. **Panduan Branching & PR (`CONTRIBUTING.md`):**
   - Branch utama (`master` / `main`) dilindungi — perubahan selalu masuk lewat **Pull Request** dari branch singkat (`feat/<nama>`, `fix/<nama>`, `docs/<nama>`).
   - Format commit mengikuti Conventional Commits (`feat:`, `fix:`, `docs:`, `test:`, `chore:`).
   - *(Catatan operasional untuk pemilik repo saat ini: sebelum push ke GitHub, rapikan file staged lama di index dan sinkronkan `master` dengan `feat/hero-hd-tmdb-logo`.)*

---

## 2. CI Otomatis (`.github/workflows/ci.yml`)
Berjalan otomatis pada `push` (branch `main`, `master`, `feat/hero-hd-tmdb-logo`) dan `pull_request` ke `main` / `master`:
1. **Job `backend` (`ubuntu-latest`, Go `1.22`):**
   - `go test -race -count=1 ./...`
   - `go build ./cmd/api` (plus `go vet ./...`)
2. **Job `frontend` (`ubuntu-latest`, Node `20`, cache `npm`):**
   - Working directory `frontend`:
   - `npm ci`
   - `npm test`
   - `npm run lint` (`next lint`)
   - `npm run build` (dengan env dummy aman `API_BASE_URL=http://localhost:8080` agar rewrite `next.config.js` valid saat build CI)

---

## 3. Onboarding "15 Menit Jalan" untuk Rekan
1. **Tambah service `mailpit` di `docker-compose.yml`:**
   - Image `axllent/mailpit:latest`, port `1025` (SMTP) dan `8025` (Web UI inbox lokal), terhubung ke `maru-network`.
   - Service `backend` di `docker-compose.yml` memakai `SMTP_HOST: ${SMTP_HOST:-mailpit}` dan `SMTP_PORT: ${SMTP_PORT:-1025}` (hanya di `docker-compose.yml`; `.env.example` tetap `localhost:1025` untuk dev non-Docker).
2. **Buat `CONTRIBUTING.md`:**
   - Prasyarat (`Go 1.22+`, `Node 20+` / `18+`, `MySQL 8.0+`, atau Docker Compose).
   - Langkah setup lokal step-by-step (copy `.env.example` & `frontend/.env.example`, migrasi, jalankan backend & frontend).
   - Aturan main teknis MARU (clean dependency rule Go, `useSearchParams()` wajib `<Suspense>`, `tmdb.js` server-only, UI 100% Bahasa Indonesia & desain MARU, aturan migrasi SQL `.up.sql`/`.down.sql`, dan **larangan commit `.env`/cookie**).
   - Perintah verifikasi wajib sebelum buka PR.
3. **Buat `.github/pull_request_template.md`:**
   - Ringkasan perubahan, jenis perubahan (`feat`/`fix`/`docs`), dan checklist verifikasi (`go test -race`, `npm test`, `next lint`, `npm run build`, migrasi up/down jika ada, serta bebas secret/cookie).

---

## 4. Verifikasi
- Validasi sintaks YAML `.github/workflows/ci.yml` dan `docker-compose.yml` (`docker compose config` jika Docker tersedia).
- Jalankan ulang verifikasi lokal penuh: `go test -race -count=1 ./...`, `cd frontend; npm test; npx next lint; npm run build`.
