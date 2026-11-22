# ⚡ Quick Reference - MARU Cinema Streaming Platform

**For AI Agents: Read this first for instant context**

---

## 🎯 TL;DR

**What:** MARU Cinema - Full-stack movie & TV series streaming platform  
**Status:** ✅ **LIVE & OPERATIONAL** (Backend :8080, Frontend :3000, MySQL :3306)  
**Database:** **11,194+ films** & TV series catalog with `vote_average` rating system  
**Stack:** Go 1.22 (Chi v5 + Clean Architecture) + Next.js 14 App Router + MySQL 8.4  
**Last Update:** 2026-11-15 (MARU Rebrand, Smart Search, Mirror Auto-Discovery, TMDB Auto-Rotation)

---

## 🚀 Status & Access

- **Frontend (MARU Web):** http://localhost:3000 (Running)
- **Backend API:** http://localhost:8080 (Running)
- **Database:** MySQL on `127.0.0.1:3306` (Laragon, db: `film_api`, 11,194 films)
- **IDLIX Mirrors Health:** http://localhost:8080/admin/idlix-mirrors (Active: `tv2.idlixku.com` 23ms)
- **TMDB Key Health:** http://localhost:3000/api/tmdb-status (Active: 3-key pool with auto-rotation)

---

## 📋 Critical Info

### What Works ✅
- **MARU Design System:** Dark `#07080b` theme, rose-to-amber gradients, clean typography without emoji.
- **Hero Carousel & Trailer Autoplay:** Auto-plays YouTube trailer embed after 2.5s with audio mute/unmute control.
- **Smart Weighted Search:** Weighted prefix search (`title LIKE 'ince%'` ranks #1) + ghost text autocomplete (Tab ⇥) + suggestion chips.
- **Auto-Discovery Mirror IDLIX:** Auto-pings mirrors (`z2`, `tv2`, `idlixofficial`, `tv3`) and auto-switches to the fastest responsive mirror.
- **Auto-Rotation API Key TMDB:** 3-key pool in `frontend/lib/tmdb.js` that rotates upon 429 rate limit with 5-minute cooldown.
- **Backend API:** Chi router, Just-In-Time HLS stream resolving, 10+ endpoints verified.
- **Authentication:** JWT + bcrypt password hashing.

### Immediate Next Task 🎯
- **Automated Daily Background Ingestion Worker**: Cron job di Go backend untuk sync rilisan film/series terbaru secara otomatis setiap 12 jam.

### Recent Fixes & Changes (Nov 13, 2026)
- ✅ **Streaming API Key / Endpoint**: Configured `https://z2.idlixku.com/api/watch/session/media` in `.env`, `frontend/.env.local`, `internal/config`, `cmd/ingest`, and updated database via `0005_update_stream_api_key.sql`.
- ✅ `cmd/ingest/main.go`: Fully implemented IDLIX movie scraper & JSON-LD parser; tested with live ingestion (20 films total).
- ✅ `cmd/ingest/main.go`: Fixed `limit` parameter compile error and added `-delay` flag.
- ✅ `internal/repository/watchlist.go`: Added `f.stream_url` to SELECT query to fix 500 error on watchlist list.
- ✅ `frontend/next.config.js`: Added TMDB `remotePatterns` wildcard for poster images.
- ✅ `scripts/test_api.ps1`: Fixed route paths and function syntax (10/10 PASS).

---

## 📁 Key Files

```
Ingest Tool:      cmd/ingest/main.go       ← Next task: add IDLIX scraper
Backend Entry:    cmd/api/main.go
Frontend Entry:   frontend/app/page.js
API Client:       frontend/lib/api.js
Database Schema:  migrations/0001_init.sql, 0002_seed_data.sql, 0003_add_stream_url.sql
Environment:      .env (backend), frontend/.env.local
Test Script:      scripts/test_api.ps1
```
Sample Data:      migrations/0002_seed_data.sql
Environment:      .env (backend), frontend/.env.local
```

---

## 🔑 Environment Variables

**.env (backend root):**
```
MYSQL_DSN=root:password@tcp(localhost:3306)/film_api?parseTime=true
JWT_SECRET=min-32-chars-secure-random-string
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:3001
ADDR=:8080
```

**frontend/.env.local:**
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

---

## 🔧 Common Commands

### Backend
```bash
go run ./cmd/api              # Start server
go test ./...                 # Run tests
go run ./cmd/seed             # Verify database
go build -o bin/server ./cmd/api  # Build binary
```

### Frontend
```bash
npm run dev                   # Dev server
npm run build                 # Production build
npm run lint                  # Lint check
```

### Database
```bash
mysql -u root -p film_api                    # Connect
mysql -u root -p < migrations/0001_init.sql  # Create schema
mysql -u root -p film_api < migrations/0002_seed_data.sql  # Seed
```

---

## 📊 API Endpoints

### Public
```
POST   /auth/register        Register user
POST   /auth/login           Login (get JWT)
GET    /catalog              List films
GET    /catalog/:slug        Film detail
GET    /catalog/search?q=    Search films
```

### Protected (need JWT token)
```
GET    /watchlist            Get user watchlist
POST   /watchlist            Add to watchlist
DELETE /watchlist/:slug      Remove from watchlist
GET    /playback/:slug/stream Get stream URL
```

---

## 🎨 Design Tokens

```css
Primary:    #E11D48  (Rose)
Accent:     #2563EB  (Blue)
Background: #020617  (Slate 950)
Font:       Inter
Icons:      Phosphor Icons (use FilmSlate, not Film)
```

---

## 🐛 Troubleshooting

### Backend won't start
```bash
# Check MySQL running
net start MySQL80  # Windows
# or
sudo systemctl start mysql  # Linux

# Verify .env file exists and correct
cat .env
```

### Frontend errors
```bash
# Clear Next.js cache
rm -rf frontend/.next
cd frontend && npm run dev
```

### Database errors
```bash
# Verify database exists
mysql -u root -p -e "SHOW DATABASES LIKE 'film_api';"

# Re-run migrations if needed
mysql -u root -p < migrations/0001_init.sql
```

### "Film icon not found"
**Fixed!** Use `FilmSlate` instead of `Film` in Phosphor Icons.

---

## 📚 Documentation

| File | Purpose | When to Read |
|------|---------|-------------|
| `.continue/context.md` | Full context | First time |
| `README.md` | Overview | Getting started |
| `QUICK_START.md` | Setup | Installation |
| `ARCHITECTURE.md` | Design | Understanding system |
| `NEXT_STEPS.md` | Roadmap | Planning features |

---

## ✅ Pre-flight Checklist

```bash
# Check versions
go version      # 1.22+
node --version  # 18+
mysql --version # 8.0+

# Check database
mysql -u root -p film_api -e "SELECT COUNT(*) FROM films;"
# Should return 15 (or 0 if not seeded)

# Check backend
curl http://localhost:8080/catalog
# Should return JSON

# Check frontend
curl http://localhost:3001
# Should return HTML (200 OK)
```

---

## 🎯 Next Tasks (Priority Order)

1. **NOW**: Test full user flow (register → browse → watchlist)
2. **Today**: Add automated tests
3. **This Week**: CDN integration for real videos
4. **Next Sprint**: See `NEXT_STEPS.md` Phase 1

---

## 💡 Code Style Guidelines

### Backend (Go)
- Clean architecture (domain → service → repository → handler)
- Interfaces declared by consumer
- Return early, wrap errors with `%w`
- No global state

### Frontend (Next.js)
- Custom hooks for logic
- Client components use `'use client'`
- Tailwind for styling
- API calls in hooks, not components

---

## 🔗 Quick Links

- Frontend: http://localhost:3001
- Backend: http://localhost:8080
- Backend health: http://localhost:8080/catalog
- Full context: `.continue/context.md`
- Architecture: `ARCHITECTURE.md`

---

## ⚠️ Known Issues

1. ✅ **Icon import** - Fixed, use `FilmSlate`
2. ✅ **Syntax error** - Fixed in `page.js`
3. ⚠️ **Video URLs** - Stubbed, need CDN
4. ⚠️ **No tests** - Manual only, automation planned

---

## 📞 Quick Help

**Setup problem?** → Read `QUICK_START.md`  
**Architecture question?** → Read `ARCHITECTURE.md`  
**API question?** → Check `internal/handler/`  
**UI question?** → Check `frontend/components/`  
**Database question?** → Read `SEEDING_GUIDE.md`

---

**Last Verified:** 2024-11-11 17:37  
**Current State:** ✅ Ready for integration testing  
**Port Status:** Backend :8080 (ready), Frontend :3001 (running)

---

*For detailed context, read `.continue/context.md`*