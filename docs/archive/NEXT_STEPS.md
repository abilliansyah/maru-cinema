# 🚀 Next Steps - Film Streaming Platform

**Current Status:** ✅ Backend & Frontend Active, Ingestion Progresif Opsi 2 (500 Film / 21 Halaman) Sedang Berjalan  
**Last Updated:** 2026-11-13  
**Ready For:** Monitoring Progressive Ingestion & Phase 1 Enhancements

---

## 🎯 Progressive IDLIX Ingestion (Opsi 2 Sedikit Demi Sedikit) 🔄
- **Arsitektur Streaming Ingestion:**
  - `cmd/ingest` kini berjalan secara progresif halaman per halaman (`-start-page`, `-pages`, `-limit`, `-delay`).
  - Setiap film yang ditarik langsung di-upsert ke MySQL secara real-time. Jika proses dihentikan atau diulang, data tidak akan hilang atau duplikat (`ON DUPLICATE KEY UPDATE`).
- **Target Opsi 2:**
  - 21 Halaman (~500 film) dengan delay 80ms per film untuk menjaga koneksi tetap stabil.
- **Perintah Eksekusi:**
  ```powershell
  go run ./cmd/ingest -idlix -pages 21 -limit 500 -delay 80
  ```

---

## 🎯 Migrasi Lengkap 100% Film ke Stream IDLIX Pentos ✅
- **Penyesuaian 15 Film Awal (Seed Films):**
  - 15 film legendaris (`inception`, `interstellar`, `the-dark-knight`, `pulp-fiction`, `avatar`, `joker`, dll.) yang sebelumnya menggunakan link trailer YouTube sementara kini telah dipetakan 100% ke slug resmi IDLIX.
  - Script migrasi [migrations/0005_update_seed_stream_urls.sql](file:///c:/semster%205/continue/migrations/0005_update_seed_stream_urls.sql) telah diaplikasikan ke database MySQL.
  - **Hasil Database:** 45 dari 45 film kini menggunakan endpoint streaming resmi: `https://z2.idlixku.com/api/watch/session/media?slug={slug}`.
  - **Sisa Link YouTube:** 0 (Nol).
- **Resolver Slug Query Parsing:**
  - `stubSigner.Sign` di backend Go kini otomatis mengekstrak query parameter `?slug=...` dari `stream_url` sehingga judul seed seperti `/watch/inception` otomatis me-resolve ke stream film IDLIX `inception-2010`.
- **Pre-warming Otomatis:**
  - Background worker langsung me-resolve seluruh 45 film secara berurutan begitu server backend menyala.

---

## 🎯 Status Ingestion Film IDLIX (Opsi 1 Berhasil) ✅
- **Upgrade Ingestion Engine:** `cmd/ingest` kini mendukung pagination otomatis melalui IDLIX Browse API (`https://z2.idlixku.com/api/browse?type=movie&page={n}`).
- **Data Ingestion Terkini:**
  - Total film di database meningkat menjadi **45 film** (25 film baru dari IDLIX batch terbaru).
  - 18 Genre terdaftar dengan 115 relasi film-genre.
  - Setiap film tersimpan lengkap dengan poster TMDB resolusi tinggi, sinopsis, trailer embed YouTube, durasi, tahun rilis, dan URL stream Pentos resmi.
- **Perintah untuk Menambah Film Selanjutnya:**
  ```powershell
  # Tarik batch berikutnya (misal 50 atau 100 film lagi)
  go run ./cmd/ingest -idlix -limit 100
  ```

---

## 🎯 Solusi Tuntas Masalah Link Judol (QQ288 / asia9sports.com) ✅

### 1. Akar Masalah (Mengapa Video Judol Muncul):
- Endpoint `https://z2.idlixku.com/api/watch/session/media?slug=...` **bukanlah** link video film asli, melainkan endpoint **VAST 3.0 Pre-roll Ad XML**.
- File `app/api/proxy/media/route.js` dan backend lama mengekstrak tag `<MediaFile>` dari VAST XML tersebut, yang isinya adalah URL iklan video judi online QQ288: `https://www.asia9sports.com/wp-content/uploads/2016/06/06252.mp4`.
- Akibatnya, video player di frontend justru memutar video iklan judol tersebut alih-alih film yang sebenarnya.

### 2. Protokol Streaming IDLIX Asli (Pentos Stream Protocol):
Aliran negosiasi streaming film IDLIX yang sesungguhnya telah di-reverse engineer dan diimplementasikan secara utuh di `cmd/api/idlix_resolver.go`:
1. **Inisialisasi Sesi (Cookies):** Melakukan GET ke `https://z2.idlixku.com/movie/{slug}?play=1` untuk mendapatkan cookie session (`did`, `NEXT_LOCALE`).
2. **Metadata Film:** Mengambil UUID internal film melalui `GET /api/movies/{slug}` serta memastikan ketersediaan video (`hasVideo: true`).
3. **Play-Info & Gate Token:** Memanggil `GET /api/watch/play-info/movie/{uuid}` untuk mendapatkan `gateToken` dan waktu `unlockAt`.
4. **Gate Countdown (~15 detik):** Server IDLIX memberlakukan jeda waktu server (~15.5 detik) sebelum gate token bisa di-claim.
5. **Claim Sesi:** Melakukan `POST /api/watch/session/claim` membawa `gateToken` dan session cookies.
6. **Redeem HLS Master Playlist:** Melakukan `POST /api/watch/session/redeem` dengan `{"claim": "...", "mode": "browser"}`.
   - Endpoint mengembalikan master playlist HLS resmi: `https://e2e.majorplay.net/v/z*/.../config-*.json?t=...&pm=browser`.
   - Host `e2e.majorplay.net` mengizinkan CORS (`Access-Control-Allow-Origin: *`).

### 3. Implementasi Frontend & Player HLS:
- **Library `hls.js` Terintegrasi:** Frontend di `app/watch/[slug]/page.js` kini memanfaatkan `hls.js`.
- **Token Propagation:** Dibuat custom loader (`class PentosHlsLoader extends Hls.DefaultConfig.loader`) yang otomatis meneruskan query param token (`?t=...&pm=browser`) ke seluruh sub-manifest dan segment chunk video sehingga tidak terjadi error `401 Unauthorized`.
- **Pembersihan Proxy Judol:** Menghapus `app/api/proxy/media/route.js` dan menghilangkan seluruh pemanggilan VAST XML dari frontend.
- **IsEmbed Logic Fix:** URL streaming resmi majorplay tidak lagi salah dikenali sebagai iframe embed, melainkan langsung dimainkan di HTML5 `<video>` via Hls.js.

---

## 🎯 Completed: IDLIX Scraper & Ingestion (`cmd/ingest`) ✅

### Status: SELESAI & TERVERIFIKASI
1. ✅ **Implementasi Scraper di `cmd/ingest/main.go`**:
   - Mendukung flag `-file`, `-url`, `-limit`, dan `-delay`.
   - Otomatis mendeteksi sumber web IDLIX (`https://z2.idlixku.com/movie`).
   - Browser headers lengkap (User-Agent Chrome, Sec-Ch-Ua, Accept-Language) untuk melewati proteksi Cloudflare.
   - Crawl katalog film dan ekstraksi slug film unik.
   - Parsing schema `<script type="application/ld+json">` (`@type: "Movie"`):
     - `name` / `headline` -> Title
     - `description` -> Synopsis
     - `image` -> TMDB High-res Poster
     - `datePublished` -> Release year (4 digit)
     - `duration` -> ISO 8601 duration (`PT123M`) dikonversi ke menit (123 min)
     - `genre` -> Multi-genre array terhubung ke tabel `genres` & `film_genres`
     - `trailer.embedUrl` -> Normalisasi link YouTube ke format embed (`https://www.youtube.com/embed/...`)
     - `potentialAction.target.urlTemplate` -> Stream player URL template
     - `STREAM_API_KEY` / `STREAM_API_URL` -> Endpoint resmi media session (`https://z2.idlixku.com/api/watch/session/media`)
     - Server-side resolver otomatis mengekstrak file video direct MP4 dari VAST XML (bebas CORS).
2. ✅ **Uji Ingestion & Pembaruan Streaming API Key**:
   - Berhasil memperbarui konfigurasi streaming API key / media endpoint ke `https://z2.idlixku.com/api/watch/session/media` di `.env`, `frontend/.env.local`, `internal/config`, `cmd/ingest`, dan database `films`.
   - Backend Go otomatis me-resolve media stream direct MP4 dari session XML (mengatasi CORS browser).
   - Berhasil meng-ingest 5 film baru dari IDLIX:
     1. *Becoming Astrid (2018)* - `/becoming-astrid-2018`
     2. *La Gradiva (2026)* - `/la-gradiva-2026`
     3. *Coward (2026)* - `/coward-2026`
     4. *Dear You (2026)* - `/dear-you-2026`
     5. *Jailer 2 (2026)* - `/jailer-2-2026`
   - Total film dalam database meningkat menjadi **20 film**, 16 genre, 53 relasi film-genre.
3. ✅ **Verifikasi API & Frontend**:
   - Endpoint `GET /films` mengembalikan 20 film secara terurut.
   - Endpoint `GET /films/{slug}/playback` mengembalikan URL stream resmi IDLIX.
   - Halaman detail film dan player `/watch/{slug}` mengembalikan status 200 OK.
   - Automated tests `scripts/test_api.ps1` lulus **10/10 PASS**.

---

## 🔍 Audit Findings & Bug Fixes (2026-11-13)

> [!CAUTION]
> Dua bug kritis ditemukan melalui audit kode lengkap. Bug ini menyebabkan homepage menampilkan sedikit film dan halaman nonton menampilkan "Tidak dapat memutar video". **Harus diperbaiki sebelum melanjutkan Phase 1.**

### Bug 1 — Homepage Menampilkan Sangat Sedikit Film

**Symptoms:** Pengguna hanya melihat beberapa film padahal DB sudah memiliki 20 film.

**Root Causes (3 penyebab berlapis):**

| # | File | Masalah | Dampak |
|---|------|---------|--------|
| A | `frontend/app/page.js` baris 22–26 | `limit: 10, offset: 0` untuk trending; `limit: 10, offset: 10` untuk recent | Hanya 10 film per baris dimuat dari API |
| B | `frontend/app/page.js` baris 72 | `trendingFilms.slice(0, 5)` untuk row "Populer Minggu Ini" | 5 film pertama dipakai ulang — bukan film berbeda |
| C | `frontend/components/FilmGrid.jsx` | `showAll` prop tidak di-pass dari homepage (`FilmGrid` default slice ke 12) | Row "Film Terbaru" (recentFilms) dipotong max 12 meski sudah cukup |

**Fix yang diperlukan — `frontend/app/page.js`:**
```js
// BEFORE (buggy):
const trendingData = await catalog.list({ limit: 10, offset: 0 });
const recentData   = await catalog.list({ limit: 10, offset: 10 });

// AFTER (fix):
const trendingData = await catalog.list({ limit: 20, offset: 0 });
const recentData   = await catalog.list({ limit: 20, offset: 0 }); // atau offset: 20 untuk halaman 2
```

**Fix `FilmGrid` di homepage — tambahkan prop `showAll`:**
```jsx
// BEFORE:
<FilmGrid title="Film Terbaru" films={recentFilms} />

// AFTER:
<FilmGrid title="Film Terbaru" films={recentFilms} showAll />
```

**Konfirmasi:** `frontend/app/films/page.js` (halaman katalog) sudah benar — `limit:100, offset:0` + prop `showAll` ✅

---

### Bug 2 — "Tidak dapat memutar video" di Halaman Watch

**Symptoms:** Klik tonton film → muncul pesan "Tidak dapat memutar video" atau pesan kosong.

**Root Causes (3 penyebab berlapis):**

#### 2A — Seed film lama punya `stream_url = ""` (kosong)

- 15 film seed (`migrations/0002_seed_data.sql`) tidak memiliki `stream_url`
- `stubSigner.Sign()` di `cmd/api/main.go` baris 88–92:
  ```go
  // Jika stream_url kosong → kembalikan URL palsu CDN
  return fmt.Sprintf("https://cdn.example.com/stream/%s?expires=%d", film.Slug, ...)
  ```
- URL `cdn.example.com` **tidak nyata** → 404 → video tidak bisa diputar

#### 2B — `isEmbed` check di watch page salah mengklasifikasikan URL CDN palsu

Logika di `frontend/app/watch/[slug]/page.js` baris 146–156:
```js
const isEmbed = streamURL && (
  streamURL.includes('/embed') ||  // ❌ cdn.example.com tidak match
  streamURL.includes('iframe') ||  // ❌ tidak match  
  streamURL.includes('player') ||  // ❌ tidak match
  streamURL.includes('youtube.com') || // ❌ tidak match
  // ⚠️ FALLBACK: jika bukan .mp4/.m3u8/.webm → isEmbed = TRUE
  (!streamURL.toLowerCase().endsWith('.mp4') && ...)
);
```
URL `cdn.example.com/stream/inception?expires=...` tidak berakhiran `.mp4` → `isEmbed = true` → dirender sebagai `<iframe>` → iframe memuat halaman 404 → pengguna melihat layar kosong/error.

#### 2C — Film IDLIX punya `stream_url` tapi Cloudflare memblokir embed

5 film dari IDLIX memiliki `stream_url = "https://z2.idlixku.com/movie/{slug}?play=1"` yang dikembalikan langsung oleh `stubSigner`. URL ini dirender sebagai `<iframe>` tapi situs IDLIX memiliki Cloudflare Turnstile (anti-bot challenge) → iframe kemungkinan diblokir atau menampilkan halaman challenge.

#### 2D — Halaman watch memerlukan autentikasi (frontend check)

`watch/[slug]/page.js` baris 27–29:
```js
if (!isAuthenticated) {
  router.push(`/login?redirect=/watch/${params.slug}`);
  return; // → langsung redirect, tidak ada pesan error
}
```
Pengguna yang belum login akan diredirect ke `/login` tanpa pesan penjelasan.

**Fix yang diperlukan:**

**Fix A — `cmd/api/main.go` stubSigner (prioritas tertinggi):**
```go
func (stubSigner) Sign(ctx context.Context, film domain.Film, ttl time.Duration) (string, error) {
    if film.StreamURL != "" {
        return film.StreamURL, nil
    }
    // Fallback: gunakan trailer YouTube jika tersedia
    if film.TrailerURL != "" {
        return film.TrailerURL, nil
    }
    // Kembalikan error eksplisit — jangan URL palsu
    return "", fmt.Errorf("stream URL tidak tersedia untuk film ini")
}
```

**Fix B — `frontend/app/watch/[slug]/page.js` (error message lebih jelas):**
```js
// Tambahkan pengecekan stream URL palsu
if (streamData.url && streamData.url.includes('cdn.example.com')) {
    setError('Film belum tersedia untuk ditonton. Silakan coba film lain.');
    return;
}
setStreamURL(streamData.url);
```

**Fix C — Update seed data stream_url (migration baru):**
```sql
-- migrations/0004_fix_stream_urls.sql
-- Update seed films: gunakan trailer URL sebagai stream sementara
UPDATE films
SET stream_url = trailer_url
WHERE stream_url = '' AND trailer_url != '';
```

---

### Bug 3 — Genre Rendering di FilmCard (Konfirmasi: TIDAK ADA BUG)

**Audit Result:** ✅ Tidak ada bug di sini.

- `internal/handler/dto.go` baris 15: `Genres []string \`json:"genres"\`` → API mengembalikan array string ✅
- `frontend/components/FilmCard.jsx` baris 67–74: `genres.slice(0, 2).map((genre) => <span key={genre}>{genre}</span>)` → benar, genre sudah string ✅

---

### 📋 Action Plan — Urutan Prioritas Fix

```
[ ] 1. Fix stubSigner (cmd/api/main.go)         → Film IDLIX: stream URL dikembalikan ✅
                                                  → Seed film: return error bukan URL palsu
[ ] 2. Fix homepage limit (app/page.js)          → Naikkan limit ke 20, tambah showAll prop
[ ] 3. Tambah migration fix stream_url           → migrations/0004_fix_stream_urls.sql
[ ] 4. Improve watch page error message          → Deteksi URL palsu, tampilkan pesan friendly
[ ] 5. Restart backend + frontend & verifikasi
```

**Verifikasi setelah fix:**
```powershell
# 1. Start backend
go run ./cmd/api  # (BypassSandbox: true)

# 2. Start frontend  
npm --prefix ./frontend run dev  # (BypassSandbox: true, IsDaemon: true)

# 3. Cek homepage → harus tampil 20 film
# 4. Login → buka /watch/becoming-astrid-2018 → iframe IDLIX
# 5. Login → buka /watch/inception → trailer YouTube (setelah fix)
# 6. Run API tests
powershell -ExecutionPolicy Bypass -File .\scripts\test_api.ps1
```

---

## 🎯 Immediate Priority for Next Agent

### Next Task: Fix Bugs dari Audit (WAJIB DIKERJAKAN LEBIH DULU)
Sebelum lanjut ke Phase 1, perbaiki dulu bug-bug kritis di atas:
1. **[CRITICAL] Fix stubSigner** → `cmd/api/main.go`
2. **[CRITICAL] Fix homepage limit** → `frontend/app/page.js`
3. **[HIGH] Fix stream URL seed films** → migration `0004_fix_stream_urls.sql`
4. **[HIGH] Improve error messages** → `frontend/app/watch/[slug]/page.js`

### After Bugs Fixed — Phase 1 Enhancements
Sesuai roadmap di bawah, fokus selanjutnya adalah:
1. **Genre Filtering**: Filter film berdasarkan genre di backend (`GET /films?genre=action`) dan UI kategori.
2. **Infinite Scroll / Pagination**: Tampilan grid film dengan scrolling berkelanjutan.

---

## ⚡ Current System State & Environment

- **Backend:** Running on `http://localhost:8080` (Go Chi v5).
- **Frontend:** Running on `http://localhost:3000` (Next.js 14 App Router).
- **Database:** MySQL 8.4 on `127.0.0.1:3306` (Laragon, db: `film_api`, user: `root`, no password).
- **Migrations Applied:**
  1. `0001_init.sql` (schema dasar)
  2. `0002_seed_data.sql` (15 film, 15 genre, 42 film_genres)
  3. `0003_add_stream_url.sql` (`stream_url` column pada tabel `films`)
- **API Tests:** `scripts/test_api.ps1` -> 10/10 PASS ✅
- **Actual Endpoints (Route Map):**
  - `GET /films` (list catalog)
  - `GET /films/{slug}` (detail film)
  - `GET /search?q={query}` (search)
  - `GET /films/{slug}/playback` (stream URL)
  - `POST /auth/register`, `POST /auth/login`
  - `GET /watchlist`, `POST /watchlist/{slug}`, `DELETE /watchlist/{slug}`

---

## 📋 Development Roadmap

### Phase 1: Core Enhancements (1-2 weeks)

#### 1.1 Genre Filtering
**Priority:** High  
**Effort:** 2-3 days

**Backend:**
```go
// internal/service/catalog.go
func (s *CatalogService) ListByGenre(ctx context.Context, genreSlug string, limit, offset int) ([]domain.Film, error)

// internal/handler/catalog.go
func (h *CatalogHandler) HandleListByGenre(w http.ResponseWriter, r *http.Request)
```

**Frontend:**
```javascript
// app/genre/[slug]/page.js
// components/GenreFilter.jsx
```

**API Endpoint:**
```
GET /catalog?genre=action&limit=20&offset=0
```

---

#### 1.2 Pagination & Infinite Scroll
**Priority:** High  
**Effort:** 2-3 days

**Implementation:**
- Backend: Already supports `limit` & `offset`
- Frontend: Add infinite scroll using `IntersectionObserver`
- Library: Consider `react-infinite-scroll-component`

**Files to modify:**
```
frontend/app/page.js
frontend/components/FilmGrid.jsx
frontend/hooks/useInfiniteFilms.js (new)
```

---

#### 1.3 User Profile Management
**Priority:** Medium  
**Effort:** 3-4 days

**Features:**
- View profile
- Edit display name
- Change password
- Upload avatar

**New Files:**
```
frontend/app/profile/page.js
internal/handler/profile.go
internal/service/profile.go
migrations/0003_add_avatar.sql
```

**API Endpoints:**
```
GET    /profile
PUT    /profile
PUT    /profile/password
POST   /profile/avatar
```

---

#### 1.4 Film Rating System
**Priority:** Medium  
**Effort:** 4-5 days

**Database Schema:**
```sql
CREATE TABLE film_ratings (
  user_id BIGINT NOT NULL,
  film_id BIGINT NOT NULL,
  rating TINYINT NOT NULL, -- 1-10
  created_at DATETIME NOT NULL,
  PRIMARY KEY (user_id, film_id)
);
```

**Features:**
- Rate films (1-10 stars)
- View average rating
- View user's rating history

---

### Phase 2: Advanced Features (2-3 weeks)

#### 2.1 Continue Watching
**Priority:** High  
**Effort:** 5-6 days

**Database Schema:**
```sql
CREATE TABLE watch_progress (
  user_id BIGINT NOT NULL,
  film_id BIGINT NOT NULL,
  progress_seconds INT NOT NULL,
  total_seconds INT NOT NULL,
  last_watched DATETIME NOT NULL,
  PRIMARY KEY (user_id, film_id)
);
```

**Features:**
- Save playback position
- Resume from last position
- "Continue Watching" section on homepage

---

#### 2.2 Watch History
**Priority:** Medium  
**Effort:** 3-4 days

**Database Schema:**
```sql
CREATE TABLE watch_history (
  id BIGINT AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  film_id BIGINT NOT NULL,
  watched_at DATETIME NOT NULL,
  PRIMARY KEY (id),
  KEY idx_user_watched (user_id, watched_at)
);
```

**Features:**
- Track what user watched
- View watch history page
- Clear history

---

#### 2.3 Film Recommendations
**Priority:** Medium  
**Effort:** 5-7 days

**Algorithm Options:**
- Content-based: Same genre/director
- Collaborative: Users who liked this also liked...
- Hybrid approach

**Implementation:**
```go
// internal/service/recommendation.go
type RecommendationService struct {
    films FilmRepository
    ratings RatingRepository
}

func (s *RecommendationService) GetRecommendations(ctx context.Context, userID int64, limit int) ([]domain.Film, error)
```

---

#### 2.4 Multiple Video Qualities
**Priority:** Low  
**Effort:** 3-4 days

**Database Schema:**
```sql
ALTER TABLE films ADD COLUMN video_720p VARCHAR(500);
ALTER TABLE films ADD COLUMN video_1080p VARCHAR(500);
ALTER TABLE films ADD COLUMN video_4k VARCHAR(500);
```

**Frontend:**
- Quality selector in video player
- Auto quality based on bandwidth

---

#### 2.5 Subtitle Support
**Priority:** Medium  
**Effort:** 4-5 days

**Database Schema:**
```sql
CREATE TABLE subtitles (
  id BIGINT AUTO_INCREMENT,
  film_id BIGINT NOT NULL,
  language VARCHAR(10) NOT NULL,
  url VARCHAR(500) NOT NULL,
  PRIMARY KEY (id)
);
```

**Format:** WebVTT (.vtt)  
**Implementation:** HTML5 `<track>` element

---

### Phase 3: Production Ready (2-4 weeks)

#### 3.1 CDN Integration
**Priority:** High  
**Effort:** 3-5 days

**Options:**
- Cloudflare Stream
- AWS CloudFront + S3
- Mux Video

**Benefits:**
- Global distribution
- Reduced server load
- Adaptive streaming
- DRM support

---

#### 3.2 Redis Caching
**Priority:** High  
**Effort:** 3-4 days

**What to cache:**
- Film catalog (TTL: 5 minutes)
- Genre list (TTL: 1 hour)
- Film details (TTL: 10 minutes)
- Search results (TTL: 5 minutes)

**Implementation:**
```go
// internal/repository/cached_film.go
type CachedFilmRepository struct {
    repo  FilmRepository
    cache *redis.Client
}
```

---

#### 3.3 Rate Limiting
**Priority:** High  
**Effort:** 2-3 days

**Strategy:**
- API: 100 requests/minute per IP
- Auth: 5 login attempts/minute per IP
- Search: 10 requests/minute per user

**Library:** `golang.org/x/time/rate`

---

#### 3.4 Monitoring & Logging
**Priority:** Critical  
**Effort:** 5-7 days

**Tools:**
- Prometheus + Grafana (metrics)
- ELK Stack (logs)
- Sentry (error tracking)

**Metrics to track:**
- Request latency (p50, p95, p99)
- Error rate
- Active users
- Database query time
- Cache hit rate

---

#### 3.5 Automated Testing
**Priority:** Critical  
**Effort:** 1-2 weeks

**Backend Tests:**
```bash
go test ./... -cover
# Target: 80%+ coverage
```

**Frontend Tests:**
- Unit: Jest + React Testing Library
- Integration: Testing Library
- E2E: Playwright

**Files:**
```
internal/service/catalog_test.go
internal/repository/film_test.go
frontend/__tests__/components/FilmCard.test.js
frontend/e2e/user-flow.spec.ts
```

---

#### 3.6 CI/CD Pipeline
**Priority:** High  
**Effort:** 3-5 days

**GitHub Actions Workflow:**
```yaml
# .github/workflows/ci.yml
name: CI
on: [push, pull_request]

jobs:
  test-backend:
    - go test ./...
    - go vet ./...
    - golangci-lint run
  
  test-frontend:
    - npm run lint
    - npm run test
  
  build:
    - go build ./cmd/api
    - npm run build
  
  deploy:
    - Deploy to staging/production
```

---

#### 3.7 Docker Deployment
**Priority:** High  
**Effort:** 2-3 days

**Files to create:**
```
Dockerfile (backend)
frontend/Dockerfile
docker-compose.yml
.dockerignore
```

**Docker Compose:**
```yaml
services:
  backend:
    build: .
    ports:
      - "8080:8080"
  
  frontend:
    build: ./frontend
    ports:
      - "3000:3000"
  
  mysql:
    image: mysql:8.0
    volumes:
      - mysql_data:/var/lib/mysql
  
  redis:
    image: redis:7-alpine
```

---

### Phase 4: Optional Enhancements

#### 4.1 Social Features
- Share films to social media
- User reviews & comments
- Follow other users
- Activity feed

#### 4.2 Admin Dashboard
- Manage films (CRUD)
- Manage users
- View analytics
- Content moderation

#### 4.3 Mobile App
- React Native
- Share code with web frontend
- Native video player
- Offline downloads

#### 4.4 Smart TV Support
- Android TV app
- Apple TV app
- Web-based TV interface

---

## 🔧 Technical Debt & Improvements

### Code Quality

1. **Add missing tests**
   - Target: 80%+ coverage
   - Priority: High

2. **Improve error handling**
   - Structured logging
   - Error codes
   - User-friendly messages

3. **Code documentation**
   - GoDoc comments
   - API documentation (OpenAPI/Swagger)
   - Architecture decision records (ADRs)

### Performance

1. **Database optimization**
   - Query profiling
   - Index optimization
   - Connection pooling tuning

2. **Frontend optimization**
   - Code splitting
   - Image lazy loading (already done)
   - React.memo for heavy components
   - Virtual scrolling for long lists

3. **Caching strategy**
   - API response caching
   - Static asset caching
   - Service worker for PWA

### Security

1. **Implement rate limiting**
2. **Add refresh token mechanism**
3. **HTTPS enforcement in production**
4. **Input sanitization**
5. **SQL injection prevention audit**
6. **XSS protection audit**
7. **CSRF protection**

---

## 📊 Success Metrics

### Development Phase
- [ ] All tests passing
- [ ] Code coverage >80%
- [ ] No critical security vulnerabilities
- [ ] Performance benchmarks met

### Staging Phase
- [ ] Load testing passed (1000 concurrent users)
- [ ] All user flows working
- [ ] Mobile responsive tested
- [ ] Cross-browser compatible

### Production Phase
- [ ] Uptime >99.9%
- [ ] Response time <200ms (p95)
- [ ] Error rate <0.1%
- [ ] Positive user feedback

---

## 🛠️ Development Best Practices

### Git Workflow

```bash
# Create feature branch
git checkout -b feature/genre-filtering

# Make changes
git add .
git commit -m "feat: add genre filtering to catalog"

# Push and create PR
git push origin feature/genre-filtering
```

### Commit Message Convention

```
feat: add new feature
fix: bug fix
refactor: code refactoring
docs: documentation update
test: add tests
chore: maintenance tasks
```

### Code Review Checklist

- [ ] Code follows project conventions
- [ ] Tests are included
- [ ] Documentation updated
- [ ] No hardcoded secrets
- [ ] Error handling proper
- [ ] Performance considered

---

## 📚 Learning Resources

### Go Backend
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Clean Architecture in Go](https://github.com/bxcodec/go-clean-arch)

### Next.js Frontend
- [Next.js Documentation](https://nextjs.org/docs)
- [React Documentation](https://react.dev/)
- [Tailwind CSS](https://tailwindcss.com/docs)

### Database
- [MySQL Performance Tuning](https://dev.mysql.com/doc/refman/8.0/en/optimization.html)
- [Database Indexing Strategies](https://use-the-index-luke.com/)

### DevOps
- [Docker Best Practices](https://docs.docker.com/develop/dev-best-practices/)
- [Kubernetes Basics](https://kubernetes.io/docs/tutorials/kubernetes-basics/)

---

## 🎯 Quick Commands Reference

```bash
# Database
mysql -u root -p film_api < migrations/0002_seed_data.sql
go run ./cmd/seed

# Backend
go run ./cmd/api
go test ./...
go build -o bin/server ./cmd/api

# Frontend
cd frontend
npm run dev
npm run build
npm run lint

# Testing
./scripts/test_api.ps1          # Windows
bash scripts/test_api.sh         # Linux/Mac

# Git
git status
git add .
git commit -m "message"
git push
```

---

## 📞 Need Help?

1. Check documentation: `README.md`, `QUICK_START.md`, `SEEDING_GUIDE.md`
2. Review code comments and function signatures
3. Check project issues on GitHub
4. Refer to IMPLEMENTATION_SUMMARY.md for technical details

---

**🎉 You're ready to build!** Start with immediate actions, then progress through the roadmap phases. Happy coding!