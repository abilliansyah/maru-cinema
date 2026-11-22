# Film Streaming - Frontend

Next.js 14 frontend untuk aplikasi film streaming.

## Tech Stack

- **Next.js 14** (App Router)
- **React 18**
- **Tailwind CSS**
- **Phosphor Icons**

## Getting Started

### 1. Install Dependencies

```bash
npm install
```

### 2. Run Development Server

```bash
npm run dev
```

Buka [http://localhost:3000](http://localhost:3000) di browser.

### 3. Build untuk Production

```bash
npm run build
npm start
```

## Struktur Folder

```
frontend/
├── app/
│   ├── layout.js          # Root layout + font Inter
│   ├── page.js            # Homepage (Hero + Features)
│   └── globals.css        # Tailwind + animations
├── components/
│   ├── HeroSection.jsx    # Hero section dengan CTA
│   └── FeaturesSection.jsx # Features grid
├── public/
│   └── grid.svg           # Background pattern SVG
├── tailwind.config.js     # Design tokens
└── next.config.js         # Next.js config + API proxy
```

## Design System

Design tokens sudah diatur sesuai **ui-ux-pro-max** skill:

- **Primary Color:** Rose (#E11D48)
- **Accent Color:** Blue (#2563EB)
- **Typography:** Inter (Google Fonts)
- **Style:** Vibrant & Block-based dengan dark mode

## API Integration

Frontend ini sudah dikonfigurasi untuk proxy API requests ke Go backend:

- Frontend: `http://localhost:3000`
- Backend: `http://localhost:8080`
- API Proxy: `/api/*` → `http://localhost:8080/*`

Contoh:
```js
// Di frontend, panggil:
fetch('/api/films')
// Akan di-proxy ke: http://localhost:8080/films
```

## Komponen yang Sudah Tersedia

### HeroSection
- Headline dengan gradient text
- CTA buttons (primary + secondary)
- Stats counter
- Animated background effects

### FeaturesSection
- 6 feature cards dengan icons
- Hover animations
- Staggered fade-in effect
- Bottom CTA

## Accessibility

✅ Keyboard navigation support
✅ Focus states visible
✅ ARIA labels untuk icon-only buttons
✅ `prefers-reduced-motion` support
✅ Text contrast 4.5:1 minimum

## Checklist Sebelum Deploy

- [ ] Test responsive di 375px, 768px, 1024px, 1440px
- [ ] Verifikasi dark mode contrast
- [ ] Test keyboard navigation
- [ ] Run `npm run build` tanpa error
- [ ] Test loading speed (Lighthouse)
- [ ] Verifikasi API proxy berfungsi

## Next Steps

Komponen yang bisa ditambahkan:
- Navbar dengan search
- Film cards / catalog grid
- Film detail page
- Footer
- Login/Register modal
- Video player component
