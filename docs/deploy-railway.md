# Panduan Deploy MARU Cinema di Railway (Full Stack: MySQL + Go + Next.js)

Panduan ini menaruh **3 service** (`MySQL`, `backend`, `frontend`) dalam **1 Project Railway** sehingga:
- `frontend` terhubung ke `backend` lewat **Railway Private Network** (lebih cepat, hemat egress, dan **SSE Nobar** stabil tanpa timeout).
- Hanya `frontend` yang perlu Public Domain.
- `backend` otomatis menjalankan migrasi database setiap deploy.

---

## 1. Buat Project & Database MySQL
1. Login ke [railway.com](https://railway.com) → **New Project → Deploy MySQL**.
2. Biarkan service database bernama `MySQL` (default Railway).

---

## 2. Tambah Service `backend` (Go API)
1. Di project yang sama, klik **+ Create → GitHub Repo** → pilih `maru-cinema`.
2. Ubah nama service menjadi **`backend`** (agar referensi private domain konsisten).
3. Masuk ke **Settings**:
   - **Builder:** Dockerfile (`/Dockerfile`)
   - **Custom Start Command:**
     ```sh
     sh -c "/home/maru/maru-migrate && /home/maru/maru-api"
     ```
   - *(Opsional)* Tidak perlu generate Public Domain untuk `backend` karena semua request browser masuk lewat `frontend` (`/api/*`).
4. Masuk ke **Variables** → tambahkan:
   ```env
   ADDR=:8080
   MYSQL_DSN=${{MySQL.MYSQLUSER}}:${{MySQL.MYSQLPASSWORD}}@tcp(${{MySQL.MYSQLHOST}}:${{MySQL.MYSQLPORT}})/${{MySQL.MYSQLDATABASE}}?parseTime=true&charset=utf8mb4
   ADMIN_KEY=ganti-dengan-admin-key-acak-minimal-32-karakter
   COOKIE_SECURE=true
   ALLOWED_ORIGINS=https://DOMAIN-FRONTEND-ANDA.up.railway.app
   APP_BASE_URL=https://DOMAIN-FRONTEND-ANDA.up.railway.app
   SMTP_HOST=smtp.resend.com
   SMTP_PORT=587
   SMTP_USER=resend
   SMTP_PASS=re_ganti_dengan_api_key_smtp
   MAIL_FROM="MARU Cinema <no-reply@domainanda.com>"
   ```
   *(Nilai `ALLOWED_ORIGINS` dan `APP_BASE_URL` diupdate setelah domain `frontend` dibuat pada langkah 3).*

---

## 3. Tambah Service `frontend` (Next.js)
1. Klik **+ Create → GitHub Repo** → pilih `maru-cinema` lagi.
2. Ubah nama service menjadi **`frontend`**.
3. Masuk ke **Settings**:
   - **Root Directory:** `frontend` (Railway otomatis memakai `frontend/Dockerfile`)
   - **Networking → Generate Domain** → Target Port: **`3000`**
4. Masuk ke **Variables** → tambahkan:
   ```env
   API_BASE_URL=http://${{backend.RAILWAY_PRIVATE_DOMAIN}}:8080
   TMDB_API_KEYS=ganti_dengan_tmdb_api_key_anda
   ```
5. Salin domain publik `frontend` yang dihasilkan (mis. `https://maru-frontend.up.railway.app`), lalu kembali ke **Variables** service **`backend`** untuk mengisi `ALLOWED_ORIGINS` dan `APP_BASE_URL` dengan URL tersebut (dan redeploy `backend`).

---

## 4. Setup Awal Setelah Deploy Hijau
1. Buka `https://<domain-frontend-anda>/admin`.
2. Login dengan `ADMIN_KEY`.
3. Tempel cookie IDLIX → klik **Uji Cookie** → jalankan **Sync Katalog** awal.
4. *(Disarankan)* Masuk ke **Project Settings → Usage Limits** di Railway untuk memasang batas tagihan bulanan (mis. `$8` atau `$10`) agar tetap terkontrol.
