# Panduan Deploy MARU Cinema di 1 VPS (Docker Compose + Caddy)

Panduan ini menggunakan `docker-compose.yml` + `docker-compose.prod.yml` sehingga:
- Hanya port `80` dan `443` (**Caddy**) yang terbuka ke internet.
- `mysql`, `backend` (Go), dan `frontend` (Next.js) berkomunikasi aman di internal Docker network (`maru-network`).
- **Auto-HTTPS** otomatis aktif saat `SITE_ADDRESS` diisi domain yang sudah diarahkan ke IP VPS.
- **SSE Nobar** (`/api/nobar/rooms/*/events`) berjalan tanpa buffering (`flush_interval -1`).

---

## 1. Persiapan di VPS
1. Gunakan VPS Linux (Ubuntu 22.04/24.04 atau Debian 12; minimal 2 vCPU / 2 GB RAM disarankan untuk build Next.js & Go).
2. Install **Docker** dan **Docker Compose plugin** (`docker compose version`).
3. Buka firewall hanya untuk SSH (`22`), HTTP (`80`), dan HTTPS (`443`):
   ```bash
   sudo ufw allow OpenSSH
   sudo ufw allow 80/tcp
   sudo ufw allow 443/tcp
   sudo ufw allow 443/udp
   sudo ufw enable
   ```
4. *(Jika memakai domain)* Pastikan DNS **A record** domain Anda sudah mengarah ke IP publik VPS.

---

## 2. Clone & Siapkan `.env`
```bash
git clone <url-repo-anda> maru-cinema
cd maru-cinema
cp .env.prod.example .env
nano .env
```
Isi seluruh nilai wajib di `.env`:
- `SITE_ADDRESS`, `ALLOWED_ORIGINS`, `APP_BASE_URL` (samakan domain HTTPS Anda).
- `COOKIE_SECURE=true` (ubah ke `false` **hanya** jika sementara tes memakai IP + `SITE_ADDRESS=:80`).
- `ADMIN_KEY`, `MYSQL_ROOT_PASSWORD`, `MYSQL_PASSWORD`.
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `MAIL_FROM`.
- `TMDB_API_KEYS`.

---

## 3. Build & Jalankan Stack Production
```bash
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```
Pantau status container hingga `maru-mysql` dan `maru-backend` berstatus `healthy` serta `maru-migrate` selesai (`Exited (0)`):
```bash
docker compose -f docker-compose.yml -f docker-compose.prod.yml ps
```
Untuk melihat log jika ada kendala:
```bash
docker compose -f docker-compose.yml -f docker-compose.prod.yml logs -f backend frontend caddy
```

---

## 4. Setup Awal Setelah Live
1. Buka `https://<domain-anda>/admin` (atau `http://<ip-vps>/admin`).
2. Masukkan `ADMIN_KEY` dari `.env`.
3. Tempel cookie IDLIX yang valid lalu klik **Uji Cookie**.
4. Jalankan **Sync Katalog** awal agar daftar film dan serial terisi.

---

## 5. Update Aplikasi di Masa Mendatang
```bash
git pull origin main
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```
