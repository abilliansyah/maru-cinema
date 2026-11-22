# 🌱 Database Seeding Guide

## Prerequisites

✅ MySQL 8.0+ sudah ter-install dan running  
✅ Database `film_api` sudah dibuat (dari migration 0001_init.sql)  
✅ Go 1.22+ ter-install

---

## Step 1: Verify Database Schema

Pastikan schema sudah ada:

```bash
mysql -u root -p
```

```sql
USE film_api;
SHOW TABLES;
```

Anda harus melihat 5 tables:
- `users`
- `films`
- `genres`
- `film_genres`
- `watchlist_items`

Jika belum ada, jalankan:

```bash
mysql -u root -p < migrations/0001_init.sql
```

---

## Step 2: Run Seed Data

Jalankan seed data untuk menambahkan sample films:

```bash
mysql -u root -p film_api < migrations/0002_seed_data.sql
```

Atau jika menggunakan kredensial spesifik:

```bash
mysql -h 127.0.0.1 -P 3306 -u root -p film_api < migrations/0002_seed_data.sql
```

**Output yang diharapkan:**
```
Enter password: ****
[No errors]
```

---

## Step 3: Verify Seeded Data

### Option A: Using MySQL CLI

```sql
USE film_api;

-- Check genres (should be 15)
SELECT COUNT(*) as total_genres FROM genres;

-- Check films (should be 15)
SELECT COUNT(*) as total_films FROM films;

-- Check published films (should be 15)
SELECT COUNT(*) as published_films 
FROM films 
WHERE published_at IS NOT NULL;

-- List all films with genres
SELECT 
  f.title,
  f.release_year,
  GROUP_CONCAT(g.name SEPARATOR ', ') as genres
FROM films f
LEFT JOIN film_genres fg ON f.id = fg.film_id
LEFT JOIN genres g ON fg.genre_id = g.id
GROUP BY f.id
ORDER BY f.release_year DESC;
```

### Option B: Using Go Verification Script

```bash
# Set environment variable
export MYSQL_DSN="root:password@tcp(localhost:3306)/film_api?parseTime=true"

# Windows PowerShell
$env:MYSQL_DSN="root:password@tcp(localhost:3306)/film_api?parseTime=true"

# Run verification
go run ./cmd/seed
```

**Expected Output:**
```
✓ Connected to MySQL
✓ Table users: 0 rows
✓ Table films: 15 rows
✓ Table genres: 15 rows
✓ Table film_genres: 45 rows
✓ Table watchlist_items: 0 rows
✓ Published films: 15

📽️  Films in database:
  - Avengers: Endgame (2019) [Action, Adventure, Sci-Fi] - /avengers-endgame
  - Joker (2019) [Crime, Drama, Thriller] - /joker
  - Parasite (2019) [Comedy, Drama, Thriller] - /parasite
  - Interstellar (2014) [Adventure, Drama, Sci-Fi] - /interstellar
  - Inception (2010) [Action, Sci-Fi, Thriller] - /inception
  - Avatar (2009) [Action, Adventure, Fantasy, Sci-Fi] - /avatar
  - The Lord of the Rings (2003) [Action, Adventure, Fantasy] - /the-lord-of-the-rings
  - Gladiator (2000) [Action, Adventure, Drama] - /gladiator
  - The Matrix (1999) [Action, Sci-Fi] - /the-matrix
  - Fight Club (1999) [Drama, Thriller] - /fight-club
  - Forrest Gump (1994) [Comedy, Drama, Romance] - /forrest-gump
  - Pulp Fiction (1994) [Crime, Drama, Thriller] - /pulp-fiction
  - The Shawshank Redemption (1994) [Crime, Drama] - /the-shawshank-redemption
  - The Godfather (1972) [Crime, Drama] - /the-godfather
  - The Dark Knight (2008) [Action, Crime, Thriller] - /the-dark-knight

✅ Database verification complete!
```

---

## Step 4: Test Backend API

### Start Backend Server

```bash
# Make sure .env is configured
cat .env

# Should contain:
# MYSQL_DSN=root:password@tcp(localhost:3306)/film_api?parseTime=true
# JWT_SECRET=your-secret-key
# ALLOWED_ORIGINS=http://localhost:3000
# ADDR=:8080

# Start server
go run ./cmd/api
```

**Expected output:**
```
2024/11/11 17:00:00 Connected to MySQL
2024/11/11 17:00:00 Server listening on :8080
```

### Test API Endpoints

#### 1. Get All Films

```bash
curl http://localhost:8080/catalog
```

**Expected:** JSON array dengan 15 films

#### 2. Get Film by Slug

```bash
curl http://localhost:8080/catalog/inception
```

**Expected:** JSON object dengan detail film Inception

#### 3. Search Films

```bash
curl "http://localhost:8080/catalog/search?q=dark"
```

**Expected:** JSON array dengan films yang mengandung kata "dark" (e.g., The Dark Knight)

#### 4. Register User

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "display_name": "Test User"
  }'
```

**Expected:** JSON dengan `token` dan `user` data

#### 5. Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

**Expected:** JSON dengan `token`

**Save the token for next steps!**

#### 6. Add to Watchlist (Authenticated)

```bash
curl -X POST http://localhost:8080/watchlist \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{"film_slug": "inception"}'
```

**Expected:** Success response

#### 7. Get Watchlist (Authenticated)

```bash
curl http://localhost:8080/watchlist \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

**Expected:** JSON array dengan films di watchlist user

---

## Step 5: Test Frontend

### Start Frontend Server

```bash
cd frontend

# Make sure .env.local exists
cat .env.local

# Should contain:
# NEXT_PUBLIC_API_URL=http://localhost:8080

# Start dev server
npm run dev
```

**Expected output:**
```
▲ Next.js 14.2.15
- Local:        http://localhost:3000
- Ready in 2.5s
```

### Test User Flow

1. **Open Browser:** `http://localhost:3000`
2. **Verify Homepage:**
   - ✅ Should show 15 films in catalog
   - ✅ Trending section populated
   - ✅ Recent films grid populated

3. **Test Search:**
   - Click search icon in navbar
   - Type "inception"
   - ✅ Should show Inception in results
   - Click result → redirects to detail page

4. **Test Film Detail:**
   - Open any film (e.g., `/film/inception`)
   - ✅ Should show poster, title, synopsis
   - ✅ Should show genres
   - ✅ Should show "Tonton Sekarang" button
   - ✅ Should show "Tambah ke Daftar" button

5. **Test Authentication:**
   - Click "Masuk" in navbar
   - Click "Daftar sekarang"
   - Fill registration form:
     - Name: John Doe
     - Email: john@example.com
     - Password: password123
   - ✅ Should redirect to homepage after successful registration
   - ✅ Navbar should show user menu instead of "Masuk" button

6. **Test Watchlist:**
   - Open any film detail page
   - Click "Tambah ke Daftar"
   - ✅ Button should change to "Hapus dari Daftar"
   - Click user menu in navbar
   - Click "Daftar Tonton"
   - ✅ Should show the film you added

7. **Test Video Player:**
   - Open film detail page
   - Click "Tonton Sekarang"
   - ✅ Should open video player page
   - ✅ Should show video controls (play, pause, mute, fullscreen)
   - Note: Video URL is stub, real video won't play yet

---

## Troubleshooting

### Issue: "Table doesn't exist"

**Solution:**
```bash
mysql -u root -p < migrations/0001_init.sql
```

### Issue: "Duplicate entry" when seeding

**Solution:** Seed script uses `INSERT IGNORE` and `ON DUPLICATE KEY UPDATE`, so it's safe to run multiple times. If you want to reset:

```sql
USE film_api;
TRUNCATE TABLE film_genres;
TRUNCATE TABLE films;
TRUNCATE TABLE genres;
```

Then re-run seed:
```bash
mysql -u root -p film_api < migrations/0002_seed_data.sql
```

### Issue: Backend can't connect to database

**Check:**
1. MySQL service is running
2. Credentials in `.env` are correct
3. Database `film_api` exists

```bash
# Windows
net start MySQL80

# macOS
brew services start mysql

# Linux
sudo systemctl start mysql
```

### Issue: Frontend shows "Failed to fetch"

**Check:**
1. Backend is running on port 8080
2. `frontend/.env.local` has correct API URL
3. CORS is configured in backend `.env`

---

## Data Summary

### Genres (15)
- Action, Adventure, Animation, Comedy, Crime
- Documentary, Drama, Family, Fantasy, Horror
- Mystery, Romance, Sci-Fi, Thriller, War

### Films (15)
| Title | Year | Genres |
|-------|------|--------|
| Inception | 2010 | Action, Sci-Fi, Thriller |
| Interstellar | 2014 | Sci-Fi, Drama, Adventure |
| The Dark Knight | 2008 | Action, Crime, Thriller |
| Pulp Fiction | 1994 | Crime, Drama, Thriller |
| Fight Club | 1999 | Drama, Thriller |
| The Matrix | 1999 | Action, Sci-Fi |
| Parasite | 2019 | Drama, Thriller, Comedy |
| The Shawshank Redemption | 1994 | Drama, Crime |
| The Godfather | 1972 | Crime, Drama |
| Forrest Gump | 1994 | Drama, Romance, Comedy |
| The Lord of the Rings | 2003 | Adventure, Fantasy, Action |
| Gladiator | 2000 | Action, Drama, Adventure |
| Avatar | 2009 | Action, Adventure, Fantasy, Sci-Fi |
| Avengers: Endgame | 2019 | Action, Adventure, Sci-Fi |
| Joker | 2019 | Crime, Drama, Thriller |

---

## Next Steps After Seeding

1. ✅ **Test all features manually**
2. ✅ **Create test user accounts**
3. ✅ **Build watchlists for testing**
4. 📝 **Write automated tests**
5. 🚀 **Deploy to staging environment**

---

## Quick Reference Commands

```bash
# Check database
mysql -u root -p film_api -e "SELECT COUNT(*) FROM films;"

# Verify seed script
go run ./cmd/seed

# Start backend
go run ./cmd/api

# Start frontend
cd frontend && npm run dev

# Test API
curl http://localhost:8080/catalog

# View logs
# Backend logs appear in terminal
# Frontend logs in browser console (F12)
```

---

✅ **Seeding Complete!** Database siap digunakan untuk development dan testing.