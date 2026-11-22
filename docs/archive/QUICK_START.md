# 🚀 Quick Start Guide - Film Streaming Platform

## Persiapan Awal

### 1. Setup Database MySQL

```bash
# Login ke MySQL
mysql -u root -p

# Jalankan migration
source migrations/0001_init.sql

# Verifikasi database
USE film_api;
SHOW TABLES;
```

Anda harus melihat 5 tables: `users`, `films`, `genres`, `film_genres`, `watchlist_items`

### 2. Seed Sample Data (Optional)

```sql
USE film_api;

-- Insert sample genres
INSERT INTO genres (slug, name) VALUES 
  ('action', 'Action'),
  ('sci-fi', 'Sci-Fi'),
  ('drama', 'Drama'),
  ('thriller', 'Thriller'),
  ('comedy', 'Comedy');

-- Insert sample films
INSERT INTO films (slug, title, synopsis, poster_url, trailer_url, release_year, runtime_min, licensed, published_at) VALUES 
(
  'inception',
  'Inception',
  'A thief who steals corporate secrets through the use of dream-sharing technology is given the inverse task of planting an idea into the mind of a C.E.O.',
  'https://image.tmdb.org/t/p/w500/oYuLEt3zVCKq57qu2F8dT7NIa6f.jpg',
  'https://www.youtube.com/embed/YoHD9XEInc0',
  2010,
  148,
  1,
  NOW()
),
(
  'interstellar',
  'Interstellar',
  'A team of explorers travel through a wormhole in space in an attempt to ensure humanity\'s survival.',
  'https://image.tmdb.org/t/p/w500/gEU2QniE6E77NI6lCU6MxlNBvIx.jpg',
  'https://www.youtube.com/embed/zSWdZVtXT7E',
  2014,
  169,
  1,
  NOW()
),
(
  'the-dark-knight',
  'The Dark Knight',
  'When the menace known as the Joker wreaks havoc and chaos on the people of Gotham, Batman must accept one of the greatest psychological and physical tests of his ability to fight injustice.',
  'https://image.tmdb.org/t/p/w500/qJ2tW6WMUDux911r6m7haRef0WH.jpg',
  'https://www.youtube.com/embed/EXeTwQWrcwY',
  2008,
  152,
  1,
  NOW()
),
(
  'pulp-fiction',
  'Pulp Fiction',
  'The lives of two mob hitmen, a boxer, a gangster and his wife, and a pair of diner bandits intertwine in four tales of violence and redemption.',
  'https://image.tmdb.org/t/p/w500/d5iIlFn5s0ImszYzBPb8JPIfbXD.jpg',
  'https://www.youtube.com/embed/s7EdQ4FqbhY',
  1994,
  154,
  1,
  NOW()
),
(
  'fight-club',
  'Fight Club',
  'An insomniac office worker and a devil-may-care soap maker form an underground fight club that evolves into much more.',
  'https://image.tmdb.org/t/p/w500/pB8BM7pdSp6B6Ih7QZ4DrQ3PmJK.jpg',
  'https://www.youtube.com/embed/qtRKdVHc-cE',
  1999,
  139,
  1,
  NOW()
);

-- Link films dengan genres
INSERT INTO film_genres (film_id, genre_id) VALUES 
  (1, 1), (1, 2), (1, 4),  -- Inception: Action, Sci-Fi, Thriller
  (2, 2), (2, 3),          -- Interstellar: Sci-Fi, Drama
  (3, 1), (3, 4),          -- The Dark Knight: Action, Thriller
  (4, 4), (4, 3),          -- Pulp Fiction: Thriller, Drama
  (5, 3), (5, 4);          -- Fight Club: Drama, Thriller
```

### 3. Konfigurasi Environment

Buat file `.env` di root project:

```bash
# Database
MYSQL_DSN=root:password@tcp(localhost:3306)/film_api?parseTime=true

# JWT Secret (ganti dengan string random yang aman)
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production-min-32-chars

# Server
ADDR=:8080

# CORS
ALLOWED_ORIGINS=http://localhost:3000
```

**⚠️ Penting:** Ganti `root:password` dengan kredensial MySQL Anda!

### 4. Konfigurasi Frontend

Buat file `frontend/.env.local`:

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
```

---

## 🎬 Menjalankan Aplikasi

### Terminal 1: Backend (Go)

```bash
# Dari root project
go run ./cmd/api
```

Anda akan melihat:
```
2024/11/11 16:52:00 Connected to MySQL
2024/11/11 16:52:00 Server listening on :8080
```

### Terminal 2: Frontend (Next.js)

```bash
cd frontend
npm run dev
```

Anda akan melihat:
```
▲ Next.js 14.2.15
- Local:        http://localhost:3000
```

---

## ✅ Testing Manual

### 1. Buka Browser
```
http://localhost:3000
```

### 2. Test Flow Lengkap

#### a. Register User Baru
1. Klik tombol "Masuk" di navbar
2. Klik link "Daftar sekarang"
3. Isi form:
   - Nama Lengkap: John Doe
   - Email: john@example.com
   - Password: password123
   - Konfirmasi Password: password123
4. Klik "Daftar"
5. Anda akan otomatis login dan redirect ke homepage

#### b. Browse Films
1. Scroll homepage untuk melihat film-film
2. Klik salah satu film card
3. Lihat detail lengkap film

#### c. Search Films
1. Klik icon search di navbar
2. Ketik "inception"
3. Lihat hasil real-time muncul
4. Klik salah satu hasil

#### d. Add to Watchlist
1. Di halaman detail film
2. Klik tombol "Tambah ke Daftar"
3. Button berubah menjadi "Hapus dari Daftar"

#### e. View Watchlist
1. Klik avatar/akun di navbar
2. Pilih "Daftar Tonton"
3. Lihat semua film yang sudah ditambahkan

#### f. Watch Film
1. Di halaman detail film
2. Klik tombol "Tonton Sekarang"
3. Video player akan terbuka
4. Test play/pause, mute, fullscreen

#### g. Logout
1. Klik avatar di navbar
2. Klik "Keluar"
3. Anda akan logout dan kembali ke homepage

---

## 🔧 Troubleshooting

### Backend tidak bisa connect ke MySQL

**Error:** `Error opening database: Error 1045: Access denied`

**Solusi:**
1. Cek kredensial di `.env`
2. Pastikan MySQL service running:
   ```bash
   # Windows
   net start MySQL80
   
   # macOS
   brew services start mysql
   
   # Linux
   sudo systemctl start mysql
   ```

### Frontend tidak bisa fetch data

**Error di console:** `Failed to fetch` atau `Network error`

**Solusi:**
1. Pastikan backend running di port 8080
2. Cek file `frontend/.env.local` ada dan benar
3. Cek CORS di backend `.env`:
   ```
   ALLOWED_ORIGINS=http://localhost:3000
   ```

### Film tidak muncul di homepage

**Solusi:**
1. Cek apakah ada data di database:
   ```sql
   SELECT COUNT(*) FROM films WHERE published_at IS NOT NULL;
   ```
2. Jika kosong, jalankan seed data di atas
3. Refresh browser

### JWT Token invalid

**Error:** `401 Unauthorized`

**Solusi:**
1. Logout dan login kembali
2. Clear localStorage:
   ```javascript
   // Di browser console
   localStorage.clear();
   location.reload();
   ```

### Port sudah digunakan

**Error:** `bind: address already in use`

**Solusi:**
```bash
# Windows - kill proses di port 8080
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# macOS/Linux
lsof -ti:8080 | xargs kill -9
```

---

## 📊 Verify Database

```sql
-- Cek jumlah users
SELECT COUNT(*) as total_users FROM users;

-- Cek jumlah films
SELECT COUNT(*) as total_films FROM films WHERE published_at IS NOT NULL;

-- Cek genres
SELECT * FROM genres;

-- Cek film dengan genres
SELECT 
  f.title,
  GROUP_CONCAT(g.name SEPARATOR ', ') as genres
FROM films f
LEFT JOIN film_genres fg ON f.id = fg.film_id
LEFT JOIN genres g ON fg.genre_id = g.id
GROUP BY f.id;

-- Cek watchlist
SELECT 
  u.email,
  f.title,
  w.added_at
FROM watchlist_items w
JOIN users u ON w.user_id = u.id
JOIN films f ON w.film_id = f.id
ORDER BY w.added_at DESC;
```

---

## 🎯 Next Development Steps

1. **Genre Filtering**
   - Add genre filter di homepage
   - `/catalog?genre=action`

2. **Pagination**
   - Implement infinite scroll atau pagination
   - Load more button

3. **User Profile**
   - Edit profile page
   - Change password
   - Avatar upload

4. **Admin Panel**
   - Manage films
   - Manage users
   - Analytics dashboard

5. **Enhanced Search**
   - Search by genre, year, actor
   - Advanced filters

6. **Video Features**
   - Multiple quality options
   - Subtitle support
   - Resume watching
   - Watch history

---

## 📝 API Testing dengan cURL

### Register
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "display_name": "Test User"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

Simpan `token` dari response!

### Get Catalog
```bash
curl http://localhost:8080/catalog
```

### Get Film Detail
```bash
curl http://localhost:8080/catalog/inception
```

### Search
```bash
curl "http://localhost:8080/catalog/search?q=dark"
```

### Get Watchlist (authenticated)
```bash
curl http://localhost:8080/watchlist \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Add to Watchlist (authenticated)
```bash
curl -X POST http://localhost:8080/watchlist \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{"film_slug": "inception"}'
```

---

## 🎉 Success!

Jika semua langkah di atas berhasil, aplikasi film streaming Anda sudah berjalan dengan sempurna!

**Happy Coding! 🚀**