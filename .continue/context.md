# 🎬 MARU Cinema - Full-Stack Streaming Platform (AI Agent Context)

**Last Updated:** 2026-11-15 (MARU Rebrand + Smart Search + Auto-Update Architecture)  
**Project Status:** ✅ Live & Operational (Backend :8080, Frontend :3000, MySQL :3306)  
**Brand:** **MARU** (Cinema aesthetic: `#07080b` background, rose-to-amber accents, clean typography without emoji)  
**Tech Stack:** Go 1.22 (Backend Clean Architecture) + Next.js 14 App Router (Frontend) + MySQL 8.4 (11,194+ Films)

---

## 📋 Quick Context Summary

Ini adalah **full-stack cinema & TV series streaming platform (MARU)** yang sudah **fully implemented, tested, and running live**:
- ✅ **Backend Go API (:8080)**: Clean architecture (Chi router, domain, service, repository, handlers).
- ✅ **Frontend Next.js 14 (:3000)**: Modern dark UI (`#07080b`), responsive Tailwind CSS, Phosphor Icons, HLS player.
- ✅ **Massive Film & Series Catalog**: **11,194+ films** dan catalog Serial TV tersimpan di MySQL database `film_api`.
- ✅ **Rating System (`vote_average`)**: Kolom `vote_average` terisi untuk seluruh 11,194 film dengan rating TMDB akurat untuk judul top (e.g. *The Odyssey* 8.0, *Inception* 8.4). Dilengkapi deterministic hash fallback di frontend agar rating selalu tampil.
- ✅ **Auto-Discovery Mirror IDLIX Module**: Modul `cmd/api/mirror_manager.go` secara otomatis mem-ping dan memilih mirror tercepat (`tv2.idlixku.com` 23ms, `idlixofficial.com` 37ms, `z2.idlixku.com`) dengan failover otomatis jika domain utama terblokir.
- ✅ **Auto-Rotation API Key TMDB Module**: Modul `frontend/lib/tmdb.js` dengan multi-key pool (`TMDB_API_KEYS`) yang otomatis merotasi kunci jika terkena HTTP 429 (Rate Limit) atau 401.
- ✅ **Smart Search & Autocomplete**: Prefix weighted search (`title LIKE 'ince%'` peringkat #1) + ghost text autocomplete (Tab ⇥) + rekomendasi kata kunci selanjutnya.
- ✅ **Hero Carousel & YouTube Trailer Autoplay**: Poster background thumbnail YouTube yang otomatis memutar video trailer HLS/embed setelah jeda 2.5 detik (dilengkapi kontrol mute/unmute).
- ✅ **Authentication**: JWT token + bcrypt password hashing.
- ✅ **Active Admin Monitoring**: `GET /admin/idlix-mirrors` dan `GET /api/tmdb-status`.

---

## 🏗️ Architecture Overview

```
Frontend (Next.js 14)     Backend (Go 1.22)        Database (MySQL 8.4)
┌─────────────────┐      ┌─────────────────┐      ┌─────────────────┐
│   Port 3000     │─────▶│   Port 8080     │─────▶│   Port 3306    │
│                 │ HTTP │                 │ SQL  │                 │
│  • Pages (8)    │ JSON │  • Handlers     │      │  • 5 tables     │
│  • Components   │ JWT  │  • Services     │      │  • 15+ films    │
│  • Hooks (3)    │      │  • Repositories │      │  • stream_url   │
│  • API Client   │      │  • Domain       │      │  • Laragon      │
└─────────────────┘      └─────────────────┘      └─────────────────┘
```

---

## 📁 Project Structure (Important Paths)

```
film-streaming-platform/
├── 📂 Backend (Go)
│   ├── cmd/
│   │   ├── api/
│   │   │   ├── main.go              ← Backend Server entry point (:8080)
│   │   │   ├── idlix_resolver.go    ← Just-In-Time HLS stream resolving
│   │   │   ├── mirror_manager.go    ← IDLIX Auto-Discovery & Healthcheck Resolver
│   │   │   └── admin_handler.go     ← Admin endpoints (/admin/idlix-mirrors, cookies)
│   │   ├── seed/main.go             ← DB verification & seeder tool
│   │   └── ingest/main.go           ← Ingestion CLI tool
│   ├── internal/
│   │   ├── domain/                  ← Film, Series, User, Playback domain entities
│   │   ├── service/                 ← Catalog, Playback, Series, Auth services
│   │   ├── repository/              ← MySQL stores (films, series, users, watchlist)
│   │   ├── handler/                 ← HTTP Chi handlers (catalog, series, auth, etc.)
│   │   ├── middleware/              ← Auth JWT, CORS
│   │   ├── router/                  ← Chi v5 router definition
│   │   └── config/                  ← Environment configuration
│   └── migrations/
│       ├── 0001_init.sql            ← Schema
│       ├── 0002_seed_data.sql       ← Initial seed
│       └── 0003_add_stream_url.sql  ← Stream URL column
│
├── 📂 Frontend (Next.js 14 App Router)
│   ├── app/
│   │   ├── page.js                  ← Homepage (Hero carousel, 2026 popular row, series)
│   │   ├── layout.js                ← Root layout (MARU Cinema theme, #07080b)
│   │   ├── films/page.js            ← Film catalog browsing
│   │   ├── film/[slug]/page.js      ← Film detail page
│   │   ├── series/page.js           ← Series catalog browsing
│   │   ├── series/[slug]/page.js    ← Series detail & episode player
│   │   ├── watch/[slug]/page.js     ← Video player (HLS.js)
│   │   ├── search/page.js           ← Interactive search page with prediction chips
│   │   ├── login/page.js            ← MARU login page
│   │   ├── register/page.js         ← MARU register page
│   │   ├── watchlist/page.js        ← User watchlist
│   │   └── api/
│   │       ├── featured/route.js    ← 2026 Popular films (Ranked by popularity + votes + rating)
│   │       ├── tmdb/route.js        ← TMDB metadata fetcher with auto-rotation
│   │       └── tmdb-status/route.js ← TMDB API key pool health status
│   ├── components/
│   │   ├── Navbar.jsx               ← MARU nav with predictive autocomplete (Tab ⇥)
│   │   ├── Footer.jsx               ← MARU Cinema footer
│   │   ├── HeroSection.jsx          ← Auto-play YouTube trailer + maxres backdrop
│   │   ├── FilmCard.jsx             ← Poster card with rating badge (amber pill)
│   │   ├── SeriesCard.jsx           ← Series card with rating badge (amber pill)
│   │   ├── FilmRow.jsx              ← Horizontal row with rose hover
│   │   └── FilmGrid.jsx             ← Responsive grid layout
│   ├── hooks/
│   │   ├── useAuth.js               ← Auth state management
│   │   ├── useFilms.js              ← Film fetching & debounced search hook
│   │   └── useWatchlist.js          ← Watchlist management
│   └── lib/
│       ├── api.js                   ← Backend Go API client
│       └── tmdb.js                  ← TMDB Client with multi-key pool & auto-rotation
│
└── 📂 Documentation
    ├── .continue/context.md         ← Main AI context documentation
    ├── .continue/quick-reference.md ← Quick developer reference
    └── .continue/agent-handoff.md   ← Agent handoff & task checklist
```
│   ├── app/
│   │   ├── page.js              ← Homepage (FIXED - no syntax errors)
│   │   ├── layout.js            ← Root layout with AuthProvider
│   │   ├── film/[slug]/         ← Film detail
│   │   ├── watch/[slug]/        ← Video player
│   │   ├── login/               ← Login page
│   │   ├── register/            ← Register page
│   │   └── watchlist/           ← User watchlist
│   ├── components/
│   │   ├── Navbar.jsx           ← Auth-aware nav (FIXED - icon imports)
│   │   ├── Footer.jsx           ← Site footer (FIXED - icon imports)
│   │   ├── FilmCard.jsx         ← Film card component
│   │   ├── FilmRow.jsx          ← Horizontal scroll
│   │   ├── FilmGrid.jsx         ← Grid layout
│   │   ├── HeroSection.jsx      ← Landing hero
│   │   └── FeaturesSection.jsx  ← Features
│   ├── hooks/
│   │   ├── useAuth.js           ← Auth state management
│   │   ├── useFilms.js          ← Film fetching
│   │   └── useWatchlist.js      ← Watchlist management
│   └── lib/
│       └── api.js               ← API client (fetch wrapper)
│
├── 📂 Documentation (READ THESE FIRST)
│   ├── README.md                ← Project overview
│   ├── QUICK_START.md           ← Setup guide
│   ├── ARCHITECTURE.md          ← System design
│   ├── SEEDING_GUIDE.md         ← Database setup
│   ├── PROJECT_STATUS.md        ← Complete status
│   ├── NEXT_STEPS.md            ← Roadmap
│   └── TASK_COMPLETION_SUMMARY.md ← What was done
│
└── 📂 Scripts
    ├── test_api.ps1             ← API testing (Windows)
    └── test_api.sh              ← API testing (Linux/Mac)
```

---

## 🚀 How to Start (Quick Guide)

### Prerequisites Check
```bash
go version      # Should be 1.22+
node --version  # Should be 18+
mysql --version # Should be 8.0+
```

### 1. Database Setup (5 min)
```bash
# Create schema
mysql -u root -p < migrations/0001_init.sql

# Seed sample data (15 films)
mysql -u root -p film_api < migrations/0002_seed_data.sql

# Verify
go run ./cmd/seed
```

### 2. Environment Setup (2 min)

**Backend (.env in root):**
```bash
MYSQL_DSN=root:your_password@tcp(localhost:3306)/film_api?parseTime=true
JWT_SECRET=change-this-to-secure-random-string-min-32-chars
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:3001
ADDR=:8080
```

**Frontend (frontend/.env.local):**
```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
```

### 3. Start Servers (1 min)

**Terminal 1 - Backend:**
```bash
go run ./cmd/api
# Expected: "Server listening on :8080"
```

**Terminal 2 - Frontend:**
```bash
cd frontend
npm run dev
# Expected: "Local: http://localhost:3000"
# Note: Might use port 3001 if 3000 is busy
```

### 4. Test
```
Open: http://localhost:3000 (or 3001)
```

---

## 🔑 Key Concepts

### Backend Architecture (Clean Architecture)

```
HTTP Request
    ↓
Handler (adapter)          ← Framework-specific code stops here
    ↓
Service (use case)         ← Business logic, orchestration
    ↓
Repository (port)          ← Data access interface
    ↓
Database
```

**Key Principle:** Dependencies point inward. Domain never depends on frameworks.

### API Endpoints

**Public:**
- `POST /auth/register` - Register user
- `POST /auth/login` - Login (returns JWT)
- `GET /catalog` - List films (with pagination)
- `GET /catalog/:slug` - Film detail
- `GET /catalog/search?q=query` - Search films

**Protected (require JWT in Authorization header):**
- `GET /watchlist` - Get user watchlist
- `POST /watchlist` - Add to watchlist
- `DELETE /watchlist/:slug` - Remove from watchlist
- `GET /playback/:slug/stream` - Get stream URL

### Database Schema

```sql
users (id, email, password_hash, display_name, created_at)
films (id, slug, title, synopsis, poster_url, trailer_url, 
       release_year, runtime_min, licensed, published_at)
genres (id, slug, name)
film_genres (film_id, genre_id)  -- many-to-many
watchlist_items (user_id, film_id, added_at)
```

**Indexes:**
- UNIQUE: email, slug
- FULLTEXT: (title, synopsis) for search
- Foreign keys with CASCADE delete

---

## 🎨 Design System

**Reference:** Idlix streaming platform  
**Style:** Vibrant & Block-based  
**Generated Using:** UI/UX Pro Max skill

### Colors
```css
Primary:    #E11D48  /* Rose 600 - CTAs, accents */
Secondary:  #FB7185  /* Rose 400 - hover states */
Accent:     #2563EB  /* Blue 600 - links */
Background: #020617  /* Slate 950 - page bg */
Card:       #0F172A  /* Slate 900 - card bg */
Border:     #1E293B  /* Slate 800 - borders */
```

### Typography
```
Font: Inter (Google Fonts)
Weights: 300, 400, 500, 600, 700
Scale: 12px to 48px (xs to 5xl)
```

### Icons
```
Library: Phosphor Icons (@phosphor-icons/react)
Weight: Bold
Sizes: 20px, 24px, 32px
```

**Important Note:** Icon `Film` tidak tersedia di Phosphor v2, gunakan `FilmSlate` sebagai gantinya.

---

## 🐛 Known Issues & Fixes

### Issue 1: Icon Import Error ✅ FIXED
**Problem:** `Film` icon not exported from Phosphor Icons  
**Solution:** Changed to `FilmSlate` in Navbar.jsx and Footer.jsx  
**Files Modified:** 
- frontend/components/Navbar.jsx
- frontend/components/Footer.jsx

### Issue 2: Syntax Error in page.js ✅ FIXED
**Problem:** Duplicate code causing syntax error  
**Solution:** Cleaned up page.js, removed duplicate return statement  
**File Modified:** frontend/app/page.js

### Issue 3: Port 3000 in Use ✅ HANDLED
**Problem:** Next.js can't use port 3000  
**Solution:** Next.js auto-switches to 3001  
**Action:** Update ALLOWED_ORIGINS in backend .env if needed

---

## 📊 Current Status (as of 2026-11-11)

### Backend
- ✅ Compiled successfully (no errors)
- ✅ All handlers implemented
- ✅ Clean architecture applied
- ✅ JWT auth working
- ⏳ Server needs to be started

### Frontend
- ✅ Compiled successfully (after fixes)
- ✅ Running on port 3001
- ✅ All pages created
- ✅ API client implemented
- ✅ Tested: Returns 200 OK
- ⏳ Needs backend running for data

### Database
- ✅ Schema created
- ✅ Sample data available (15 films)
- ⏳ Needs to be seeded

### Integration
- ✅ Frontend ready
- ✅ Backend ready
- ⏳ Needs both servers running
- ⏳ Needs database seeded

---

## 🧪 Testing Scenarios

### Manual Test Flow
1. **Browse Films**
   - Open homepage → Should show film catalog
   - Check if films load from API

2. **Search**
   - Click search icon → Type "dark"
   - Should show search results

3. **Register**
   - Click "Masuk" → "Daftar sekarang"
   - Fill form → Submit
   - Should redirect to homepage with user menu

4. **Login**
   - Logout first → Click "Masuk"
   - Enter credentials → Submit
   - Should login and show user menu

5. **Film Detail**
   - Click any film card
   - Should show full details, genres, trailer

6. **Watchlist**
   - On film detail → Click "Tambah ke Daftar"
   - User menu → "Daftar Tonton"
   - Should show added film

7. **Video Player**
   - Film detail → Click "Tonton Sekarang"
   - Should open player with controls

### Automated Test
```bash
# Windows
.\scripts\test_api.ps1

# Linux/Mac
bash scripts/test_api.sh
```

Tests all 10 API endpoints automatically.

---

## 🔧 Common Tasks

### Add New Film
```sql
INSERT INTO films (slug, title, synopsis, poster_url, trailer_url, 
                   release_year, runtime_min, licensed, published_at)
VALUES ('new-film', 'New Film', 'Synopsis...', 'https://...', 
        'https://...', 2024, 120, 1, NOW());
```

### Check Database
```bash
go run ./cmd/seed  # Shows all films
```

### View Logs
```bash
# Backend logs appear in terminal
# Frontend logs in browser console (F12)
```

### Reset Database
```bash
mysql -u root -p -e "DROP DATABASE film_api;"
mysql -u root -p < migrations/0001_init.sql
mysql -u root -p film_api < migrations/0002_seed_data.sql
```

---

## 📚 Documentation Map

**For Quick Start:**
1. Read `README.md` first
2. Follow `QUICK_START.md`
3. Run commands in `SEEDING_GUIDE.md`

**For Understanding:**
1. `ARCHITECTURE.md` - System design
2. `PROJECT_STATUS.md` - Complete overview
3. `IMPLEMENTATION_SUMMARY.md` - Technical details

**For Planning:**
1. `NEXT_STEPS.md` - Roadmap (Phase 1-4)
2. `TASK_COMPLETION_SUMMARY.md` - What's done

---

## ⚠️ Important Notes

### Security
- ❌ **Never commit `.env` files**
- ✅ Use strong JWT_SECRET (min 32 chars)
- ✅ Change default MySQL password
- ⚠️ Video URLs are currently stubs (need real CDN)

### Performance
- ✅ Database has proper indexes
- ✅ Images use Next.js Image component
- ✅ Search is debounced (300ms)
- ⏳ No caching yet (Redis planned)

### Known Limitations
- Video player uses stub URLs (need CDN integration)
- No rate limiting yet
- No automated tests yet (manual testing only)
- No production deployment yet

---

## 🎯 Next Agent Tasks

Jika Anda adalah AI agent yang melanjutkan project ini, berikut prioritas tasks:

### Priority 1 (Immediate)
1. **Start backend server**: `go run ./cmd/api`
2. **Verify integration**: Test all API endpoints
3. **Manual test**: Follow test scenarios above

### Priority 2 (This Week)
1. **Add automated tests**: Backend unit tests
2. **Add CDN integration**: Real video streaming
3. **Performance optimization**: Add Redis caching

### Priority 3 (Next Sprint)
1. **Genre filtering**: See NEXT_STEPS.md
2. **Pagination**: Infinite scroll
3. **User profile**: Edit profile page

---

## 💡 Tips for AI Agents

### When Editing Backend
- ✅ Follow clean architecture principles
- ✅ Keep domain layer pure (no frameworks)
- ✅ Use interfaces for repositories
- ✅ Wrap errors with `%w`
- ✅ Test with `go test ./...`

### When Editing Frontend
- ✅ Use custom hooks for logic
- ✅ Keep components small and focused
- ✅ Use Tailwind utility classes
- ✅ Match existing design patterns
- ✅ Test responsiveness (mobile-first)

### When Editing Database
- ✅ Never edit applied migrations
- ✅ Create new migration files
- ✅ Use transactions for data changes
- ✅ Keep foreign keys consistent

---

## 🔗 Quick Links

- **Frontend (MARU Web):** http://localhost:3000
- **Backend API:** http://localhost:8080
- **Admin Mirror Status:** http://localhost:8080/admin/idlix-mirrors
- **TMDB Key Health:** http://localhost:3000/api/tmdb-status
- **Database:** MySQL on `127.0.0.1:3306` (`film_api`, 11,194 films)

---

## 📞 Need Help?

1. **Architecture & Design:** Clean Architecture (Go Chi v5 + Next.js 14 App Router)
2. **Mirror Auto-Discovery:** `cmd/api/mirror_manager.go` (Failover runtime)
3. **TMDB Auto-Rotation:** `frontend/lib/tmdb.js` (Multi-key rotation)
4. **Playback & Resolving:** `cmd/api/idlix_resolver.go` (Just-in-Time stream claiming)
5. **Search Logic:** `internal/repository/film.go` (Weighted prefix match)

---

## ✅ Quick Checklist for New Agents

```
[✅] Backend running on :8080 (server.exe)
[✅] Frontend running on :3000 (npm run dev)
[✅] MySQL database seeded with 11,194 films + series
[✅] vote_average column populated on all films
[✅] IDLIX Auto-Discovery Mirror active (selecting fastest mirror, e.g. tv2.idlixku.com)
[✅] TMDB Multi-Key Auto-Rotation active (fallback pool)
[✅] MARU Rebrand applied across all pages and components
[✅] Predictive search autocomplete & ghost text working
```

---

**Last Verified:** 2026-11-15 20:25  
**Status:** ✅ Production-Ready Architecture (MARU Cinema Platform)  
**Upcoming Tasks (Roadmap):**
1. [✅] **IDLIX Auto-Discovery Mirror Domain Resolver:** COMPLETED (tested on z2, tv2, idlixofficial, tv3).
2. [✅] **TMDB Multi-Key Pool & Auto-Rotation:** COMPLETED (tested on 3 keys with auto-retry).
3. [ ] **Automated Daily Background Ingestion Worker:** Cron job di Go backend untuk sync rilisan film/series terbaru secara otomatis setiap 12 jam.
4. [ ] **HLS Quality Selector UI:** Tombol manual switch 360p / 720p / 1080p di video player.

---

*This context file is maintained automatically. For updates, check git log or ask the development team.*