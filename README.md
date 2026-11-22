# Film Streaming Platform

Aplikasi streaming film self-hosted dengan arsitektur clean, dibangun menggunakan Go (backend) dan Next.js (frontend).

## 🎯 Fitur

- 🎬 Katalog film dengan detail lengkap
- 🔍 Pencarian film real-time
- 📺 Video player dengan kontrol lengkap
- 👤 Autentikasi user (register/login)
- 📚 Watchlist personal
- 🎨 UI modern dengan design system Vibrant & Block-based
- 📱 Responsive design (mobile, tablet, desktop)
- 🌙 Dark mode by default

## 🏗️ Arsitektur

### Backend (Go)
```
cmd/api/main.go        → Composition root
internal/domain/       → Domain entities & rules
internal/service/      → Use cases & business logic
internal/repository/   → Data access layer (MySQL)
internal/handler/      → HTTP handlers
internal/middleware/   → Auth, CORS, logging, security, rate limit
internal/config/       → Configuration
migrations/            → Database migrations
```

### Frontend (Next.js)
```
app/                   → Next.js pages & routes
components/            → Reusable UI components
lib/                   → API client
hooks/                 → Custom React hooks
public/                → Static assets
```

## 🚀 Getting Started

### Prerequisites

- Go 1.22+
- Node.js 18+
- MySQL 8.0+
- Git

### Backend Setup

1. **Clone repository**
```bash
git clone <repository-url>
cd film-api
```

2. **Setup database**
```bash
# Buat database
mysql -u root -p < migrations/0001_init.sql
```

3. **Configure environment**
```bash
# Buat file .env di root project
cp .env.example .env

# Edit .env dengan kredensial Anda:
MYSQL_DSN=user:password@tcp(localhost:3306)/film_api?parseTime=true
JWT_SECRET=your-secret-key-change-this
ALLOWED_ORIGINS=http://localhost:3000
ADDR=:8080
```

4. **Install dependencies & run**
```bash
go mod download
go run ./cmd/app
```

Backend akan berjalan di `http://localhost:8080`

### Frontend Setup

1. **Navigate to frontend**
```bash
cd frontend
```

2. **Install dependencies**
```bash
npm install
```

3. **Configure environment**
```bash
# Buat file .env.local
echo "NEXT_PUBLIC_API_URL=http://localhost:8080" > .env.local
```

4. **Run development server**
```bash
npm run dev
```

Frontend akan berjalan di `http://localhost:3000`

## 📝 API Endpoints

### Authentication
- `POST /auth/register` - Register user baru
- `POST /auth/login` - Login user

### Catalog
- `GET /catalog` - List semua film
- `GET /catalog/:slug` - Detail film
- `GET /catalog/search?q=query` - Search film

### Playback
- `GET /playback/:slug/stream` - Get stream URL (requires auth)

### Watchlist
- `GET /watchlist` - Get user's watchlist (requires auth)
- `POST /watchlist` - Add film to watchlist (requires auth)
- `DELETE /watchlist/:slug` - Remove from watchlist (requires auth)

## 🎨 Design System

### Colors
- **Primary**: Rose (#E11D48)
- **Secondary**: Pink (#FB7185)
- **Accent**: Blue (#2563EB)
- **Background**: Slate 950
- **Card**: Slate 900

### Typography
- **Font**: Inter (Google Fonts)
- **Weights**: 300, 400, 500, 600, 700

### Icons
- **Library**: Phosphor Icons
- **Style**: Bold weight untuk UI utama

## 🔐 Authentication Flow

1. User register dengan email & password
2. Password di-hash menggunakan bcrypt
3. Login menghasilkan JWT token
4. Token disimpan di localStorage
5. Token dikirim di header `Authorization: Bearer <token>`
6. Backend memvalidasi token untuk protected endpoints

## 📦 Database Schema

### Tables
- `users` - User accounts
- `films` - Film catalog
- `genres` - Genre list
- `film_genres` - Many-to-many relation
- `watchlist_items` - User's saved films

## 🧪 Testing

### Backend
```bash
go test ./...
go test -race ./...  # Test untuk concurrency
go vet ./...
```

### Frontend
```bash
npm run lint
```

## 🚢 Production Deployment

### Backend
```bash
# Build binary
go build -o bin/server ./cmd/app

# Run with systemd atau Docker
./bin/server
```

### Frontend
```bash
# Build production
npm run build

# Start production server
npm start
```

## 📚 Tech Stack

### Backend
- **Language**: Go 1.22+
- **Router**: chi v5
- **Database**: MySQL 8.0 dengan driver `go-sql-driver/mysql`
- **Auth**: JWT (`golang-jwt/jwt/v5`) + bcrypt
- **Architecture**: Clean Architecture (Hexagonal)

### Frontend
- **Framework**: Next.js 14
- **UI**: Tailwind CSS
- **Icons**: Phosphor Icons
- **State**: React Hooks (useState, useEffect, useContext)
- **HTTP Client**: Fetch API

## 🎯 Roadmap

- [ ] Genre filtering
- [ ] Film recommendations
- [ ] User ratings & reviews
- [ ] Multiple video qualities
- [ ] Subtitle support
- [ ] Continue watching
- [ ] Admin dashboard
- [ ] Analytics & metrics

## 📄 License

MIT License - Lihat file LICENSE untuk detail

## 👥 Contributing

Contributions welcome! Please read CONTRIBUTING.md first.

## 🐛 Bug Reports

Laporkan bug di Issues dengan template yang tersedia.

## 📧 Contact

Untuk pertanyaan atau diskusi, buka Discussion di repository ini.

---

**Note**: Aplikasi ini untuk tujuan edukasi. Pastikan Anda memiliki hak untuk mendistribusikan konten video yang Anda host.