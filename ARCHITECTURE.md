# 🏗️ Architecture Documentation

## System Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                           CLIENT LAYER                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │
│  │   Browser    │  │    Mobile    │  │   Tablet     │             │
│  │  (Desktop)   │  │   (Phone)    │  │   (iPad)     │             │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘             │
│         │                  │                  │                      │
│         └──────────────────┴──────────────────┘                      │
│                            │                                         │
│                     HTTP/HTTPS (Port 3000)                           │
└────────────────────────────┼─────────────────────────────────────────┘
                             │
┌────────────────────────────▼─────────────────────────────────────────┐
│                      FRONTEND LAYER (Next.js 14)                     │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                         App Router                            │   │
│  │  ┌──────┐ ┌────────┐ ┌───────┐ ┌──────┐ ┌─────────┐        │   │
│  │  │ Home │ │ Detail │ │ Watch │ │ Auth │ │Watchlist│        │   │
│  │  └──────┘ └────────┘ └───────┘ └──────┘ └─────────┘        │   │
│  └─────────────────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                       Components                              │   │
│  │  Navbar, FilmCard, FilmRow, FilmGrid, Footer, Player        │   │
│  └─────────────────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                      Custom Hooks                             │   │
│  │  useAuth, useFilms, useFilmSearch, useWatchlist             │   │
│  └─────────────────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                       API Client                              │   │
│  │  auth, catalog, playback, watchlist APIs                     │   │
│  └───────────────────────┬─────────────────────────────────────┘   │
└────────────────────────────┼─────────────────────────────────────────┘
                             │
                      HTTP/JSON + JWT
                             │
┌────────────────────────────▼─────────────────────────────────────────┐
│                     BACKEND LAYER (Go 1.22+)                         │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                     HTTP Handlers                             │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │   │
│  │  │   Auth   │ │ Catalog  │ │ Playback │ │Watchlist │       │   │
│  │  │ Handler  │ │ Handler  │ │ Handler  │ │ Handler  │       │   │
│  │  └────┬─────┘ └────┬─────┘ └────┬─────┘ └────┬─────┘       │   │
│  └───────┼────────────┼────────────┼────────────┼─────────────┘   │
│  ┌───────▼────────────▼────────────▼────────────▼─────────────┐   │
│  │                    Middleware Layer                           │   │
│  │  JWT Auth, CORS, Logging, Recovery                          │   │
│  └─────────────────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                   Application Services                        │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │   │
│  │  │   Auth   │ │ Catalog  │ │ Playback │ │Watchlist │       │   │
│  │  │ Service  │ │ Service  │ │ Service  │ │ Service  │       │   │
│  │  └────┬─────┘ └────┬─────┘ └────┬─────┘ └────┬─────┘       │   │
│  └───────┼────────────┼────────────┼────────────┼─────────────┘   │
│  ┌───────▼────────────▼────────────▼────────────▼─────────────┐   │
│  │                    Repository Layer                           │   │
│  │  UserStore, FilmStore, WatchlistStore                       │   │
│  └───────────────────────┬─────────────────────────────────────┘   │
│  ┌───────────────────────▼─────────────────────────────────────┐   │
│  │                     Domain Layer                              │   │
│  │  Film, User, Genre, Watchlist (Pure Business Logic)         │   │
│  └─────────────────────────────────────────────────────────────┘   │
└────────────────────────────┬─────────────────────────────────────────┘
                             │
                          SQL/TCP
                             │
┌────────────────────────────▼─────────────────────────────────────────┐
│                      DATABASE LAYER (MySQL 8.0)                      │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐           │
│  │  users   │ │  films   │ │  genres  │ │ film_genres  │           │
│  └──────────┘ └──────────┘ └──────────┘ └──────────────┘           │
│  ┌──────────────────┐                                                │
│  │ watchlist_items  │                                                │
│  └──────────────────┘                                                │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Data Flow Examples

### 1. User Registration Flow

```
User fills form → Frontend validates → POST /auth/register
                                            ↓
                                      AuthHandler
                                            ↓
                                      AuthService
                                      - Validate email
                                      - Hash password (bcrypt)
                                            ↓
                                      UserStore
                                      - INSERT user
                                            ↓
                                      MySQL (users table)
                                            ↓
                                      Generate JWT
                                            ↓
                                      Return token + user
                                            ↓
                                      Frontend stores token
                                            ↓
                                      Redirect to home
```

### 2. Browse Films Flow

```
User visits homepage → useFilms hook → GET /catalog?limit=20&offset=0
                                            ↓
                                      CatalogHandler
                                            ↓
                                      CatalogService
                                            ↓
                                      FilmStore
                                      - SELECT films with genres
                                      - WHERE published_at IS NOT NULL
                                            ↓
                                      MySQL (films + genres JOIN)
                                            ↓
                                      Return films array
                                            ↓
                                      Frontend renders FilmCards
```

### 3. Add to Watchlist Flow

```
User clicks "Tambah ke Daftar" → POST /watchlist + JWT token
                                            ↓
                                      Auth Middleware
                                      - Validate JWT
                                      - Extract user_id
                                            ↓
                                      WatchlistHandler
                                            ↓
                                      WatchlistService
                                      - Check if already exists
                                            ↓
                                      WatchlistStore
                                      - INSERT watchlist_item
                                            ↓
                                      MySQL (watchlist_items table)
                                            ↓
                                      Return success
                                            ↓
                                      Frontend updates button state
                                      "Tambah" → "Hapus"
```

### 4. Search Films Flow

```
User types in search → Debounce 300ms → GET /catalog/search?q=query
                                            ↓
                                      CatalogHandler
                                            ↓
                                      CatalogService
                                            ↓
                                      FilmStore
                                      - FULLTEXT search on title + synopsis
                                            ↓
                                      MySQL (MATCH AGAINST query)
                                            ↓
                                      Return matching films
                                            ↓
                                      Frontend shows live results
```

### 5. Watch Film Flow

```
User clicks "Tonton" → Check auth → GET /playback/:slug/stream + JWT
                                            ↓
                                      Auth Middleware
                                      - Validate JWT
                                            ↓
                                      PlaybackHandler
                                            ↓
                                      PlaybackService
                                      - Verify film is licensed
                                      - Generate stream URL
                                            ↓
                                      Return signed URL
                                            ↓
                                      Frontend video player
                                      - Load stream URL
                                      - Show custom controls
```

---

## Component Interaction Diagram

### Frontend Components

```
App Layout (AuthProvider)
    │
    ├─── Navbar (auth-aware)
    │     ├─── Search Overlay
    │     └─── User Menu
    │
    ├─── Pages
    │     ├─── Home
    │     │     ├─── HeroSection
    │     │     ├─── FilmRow (Trending)
    │     │     ├─── FilmGrid (Recent)
    │     │     └─── FeaturesSection
    │     │
    │     ├─── Film Detail
    │     │     ├─── Poster Image
    │     │     ├─── Film Info
    │     │     ├─── Watchlist Button
    │     │     └─── Trailer Embed
    │     │
    │     ├─── Watch (Video Player)
    │     │     ├─── Video Element
    │     │     └─── Custom Controls
    │     │
    │     ├─── Auth (Login/Register)
    │     └─── Watchlist
    │
    └─── Footer
```

### Backend Layers

```
HTTP Request
    ↓
Router (chi)
    ↓
Middleware
    ├─── CORS
    ├─── JWT Auth
    ├─── Logging
    └─── Recovery
    ↓
Handler
    ├─── Parse request
    ├─── Validate input
    └─── Call service
    ↓
Service (Business Logic)
    ├─── Apply domain rules
    ├─── Orchestrate operations
    └─── Call repository
    ↓
Repository
    ├─── Build SQL query
    ├─── Execute query
    └─── Map to domain
    ↓
Database
    ↓
Response (JSON)
```

---

## Security Architecture

```
┌─────────────────────────────────────────────┐
│            Security Layers                   │
├─────────────────────────────────────────────┤
│ 1. HTTPS (TLS 1.3)                          │
│    - Encrypt all traffic                     │
│    - Prevent MITM attacks                    │
├─────────────────────────────────────────────┤
│ 2. CORS                                      │
│    - Allowed origins only                    │
│    - Prevent unauthorized domains            │
├─────────────────────────────────────────────┤
│ 3. JWT Authentication                        │
│    - Stateless tokens                        │
│    - 24h expiry                              │
│    - HMAC-SHA256 signature                   │
├─────────────────────────────────────────────┤
│ 4. Password Security                         │
│    - bcrypt hashing (cost 10)                │
│    - Never store plaintext                   │
│    - Salted automatically                    │
├─────────────────────────────────────────────┤
│ 5. SQL Injection Prevention                  │
│    - Parameterized queries only              │
│    - No string concatenation                 │
├─────────────────────────────────────────────┤
│ 6. Input Validation                          │
│    - Server-side validation                  │
│    - Domain rules enforcement                │
│    - Type safety (Go + TypeScript)           │
├─────────────────────────────────────────────┤
│ 7. Error Handling                            │
│    - Never expose stack traces               │
│    - Generic error messages to client        │
│    - Detailed logging server-side            │
└─────────────────────────────────────────────┘
```

---

## Deployment Architecture

### Development Environment

```
┌──────────────────────────────────────────┐
│        Developer Machine                  │
│  ┌────────────┐      ┌────────────┐     │
│  │  Backend   │      │  Frontend  │     │
│  │ :8080      │      │  :3000     │     │
│  └─────┬──────┘      └─────┬──────┘     │
│        │                   │             │
│        └───────┬───────────┘             │
│                │                         │
│        ┌───────▼──────┐                  │
│        │    MySQL     │                  │
│        │   :3306      │                  │
│        └──────────────┘                  │
└──────────────────────────────────────────┘
```

### Production Environment (Recommended)

```
                Internet
                   │
           ┌───────▼────────┐
           │  Load Balancer │
           │  (Cloudflare)  │
           └───────┬────────┘
                   │
       ┌───────────┴───────────┐
       │                       │
┌──────▼──────┐        ┌──────▼──────┐
│   Frontend  │        │   Backend   │
│  (Vercel)   │        │ (Cloud Run) │
│  Next.js    │        │    Go       │
└─────────────┘        └──────┬──────┘
                              │
                    ┌─────────┴─────────┐
                    │                   │
             ┌──────▼──────┐    ┌──────▼──────┐
             │   MySQL     │    │   Redis     │
             │ (Cloud SQL) │    │  (Cache)    │
             └─────────────┘    └─────────────┘
                    │
             ┌──────▼──────┐
             │   CDN       │
             │ (Cloudflare)│
             │  Stream)    │
             └─────────────┘
```

---

## Technology Stack Details

### Backend Stack

| Component | Technology | Version | Purpose |
|-----------|-----------|---------|----------|
| Language | Go | 1.22+ | Performance, concurrency |
| Router | chi | v5.1.0 | HTTP routing |
| Database Driver | go-sql-driver/mysql | v1.8.1 | MySQL connectivity |
| Auth | golang-jwt/jwt | v5.3.1 | JWT token generation |
| Password | bcrypt | (built-in) | Password hashing |
| Config | Environment | - | 12-factor app |

### Frontend Stack

| Component | Technology | Version | Purpose |
|-----------|-----------|---------|----------|
| Framework | Next.js | 14.2.15 | React framework, SSR |
| UI Library | React | 18.3.1 | Component library |
| Styling | Tailwind CSS | 3.4.14 | Utility-first CSS |
| Icons | Phosphor Icons | 2.1.7 | Icon library |
| HTTP | Fetch API | (built-in) | API requests |
| State | React Hooks | (built-in) | State management |

### Database Stack

| Component | Technology | Version | Purpose |
|-----------|-----------|---------|----------|
| RDBMS | MySQL | 8.0+ | Primary data store |
| Engine | InnoDB | - | Transaction support |
| Charset | utf8mb4 | - | Full Unicode support |
| Search | FULLTEXT | - | Fast text search |

---

## Performance Considerations

### Backend Optimizations

1. **Database Indexing**
   - Primary keys on all tables
   - Unique indexes on slug, email
   - Composite index on (user_id, film_id)
   - FULLTEXT index on (title, synopsis)

2. **Connection Pooling**
   - Max open connections: 25
   - Max idle connections: 10
   - Connection lifetime: 5 minutes

3. **Query Optimization**
   - SELECT specific columns (not *)
   - JOIN only when needed
   - Use prepared statements
   - Pagination with LIMIT/OFFSET

### Frontend Optimizations

1. **Code Splitting**
   - Route-based splitting (Next.js automatic)
   - Dynamic imports for heavy components

2. **Image Optimization**
   - Next.js Image component
   - Lazy loading
   - WebP format support

3. **Caching**
   - Browser cache for static assets
   - API response caching
   - Service worker (future)

4. **Performance Budgets**
   - First Contentful Paint: <1.5s
   - Time to Interactive: <3s
   - Bundle size: <200KB (gzipped)

---

## Monitoring & Observability

### Metrics to Track

**Backend:**
- Request rate (req/sec)
- Response time (p50, p95, p99)
- Error rate (%)
- Database query time
- Active connections

**Frontend:**
- Page load time
- Time to First Byte (TTFB)
- First Contentful Paint (FCP)
- Largest Contentful Paint (LCP)
- Cumulative Layout Shift (CLS)

**Database:**
- Query execution time
- Connection pool usage
- Table sizes
- Index efficiency

---

## Scalability Considerations

### Horizontal Scaling

```
Load Balancer
    │
    ├─── Backend Instance 1
    ├─── Backend Instance 2
    └─── Backend Instance N
         │
         └─── Shared Database (Read Replicas)
```

### Caching Strategy

```
Request
    ↓
Check Redis
    ├─── Hit → Return cached response
    └─── Miss → Query Database → Cache → Return
```

### CDN Strategy

```
User Request
    ↓
CDN Edge Location (nearest)
    ├─── Static Assets → Serve from edge
    └─── Video Content → Serve from CDN
```

---

## Conclusion

Architektur ini dirancang untuk:
- ✅ **Maintainability** - Clean architecture, separation of concerns
- ✅ **Scalability** - Stateless backend, horizontal scaling ready
- ✅ **Performance** - Optimized queries, caching strategy
- ✅ **Security** - Multiple security layers
- ✅ **Developer Experience** - Clear structure, good documentation

**Next:** See NEXT_STEPS.md untuk enhancement dan scaling strategies.