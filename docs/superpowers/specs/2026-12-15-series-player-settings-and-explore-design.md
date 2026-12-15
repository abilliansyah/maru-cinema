# Design Spec: Pengaturan Player Series & Eksplorasi Cast / Sutradara / Franchise (Pendekatan A)

**Tanggal:** 2026-12-15  
**Status:** Menunggu Persetujuan  
**Lingkup:** Frontend (`frontend/app/series/[slug]/page.js`, `frontend/app/film/[slug]/page.js`, `frontend/components/detail/CastCarousel.jsx`, `frontend/components/detail/RelatedMediaRow.jsx`, `frontend/lib/tmdb.js`, `frontend/lib/exploreHelpers.js`, `frontend/app/api/tmdb-explore/route.js`, `frontend/app/explore/page.js`). Tanpa perubahan backend Go atau migrasi MySQL.

---

## Bagian 1 — Penyetaraan Pengaturan Player Series (`/series/[slug]`)

Saat ini `frontend/app/series/[slug]/page.js` sudah memiliki state `levels`, `currentLevel`, `playbackRate`, `showSettings`, dan `settingsTab`, serta helper `hlsQuality.js`, namun belum memiliki tombol Pengaturan (Gear) & popover menu seperti `frontend/app/watch/[slug]/page.js`.

### Desain UI & Kontrol
1. **Handler baru di `series/[slug]/page.js`:**
   - `handleQualityChange(levelIdx)`: atur `hlsRef.current.currentLevel = levelIdx`, `setCurrentLevel(levelIdx)`, tutup popover.
   - `handleSpeedChange(rate)`: atur `videoRef.current.playbackRate = rate`, `setPlaybackRate(rate)`, tutup popover.
   - `togglePiP()`: dukung Picture-in-Picture bila tersedia di browser.
   - Saat menutup popover/menu lain: buka Gear menutup `showSubtitleMenu` dan sebaliknya agar tidak tumpang tindih.
2. **Popover Pengaturan di Bar Kontrol Episode** (sebelah kanan tombol `CC` dan sebelum kontrol suara/fullscreen, memakai desain MARU `#14181c` + `border-white/[0.08]` + `#e11d48`):
   - **Tab `main`:**
     - `Kualitas Resolusi`: menampilkan label aktif (`Otomatis (1080p FHD)` atau `formatLevelMenuLabel(...)`), klik masuk ke tab `quality`.
     - `Subtitle`: menampilkan status aktif (`Indonesia` / `Mati` / bahasa lain), klik masuk ke tab `subtitles`.
     - `Kecepatan Putar`: menampilkan kecepatan aktif (`Normal` / `1.25x`), klik masuk ke tab `speed`.
   - **Tab `quality`:** daftar `getSortedQualityLevels(levels)` + opsi `Otomatis (Adaptif)` (`-1`).
   - **Tab `subtitles`:** sinkron penuh dengan menu `CC` (`Nonaktifkan`, `Bahasa Indonesia`, dan subtitle lain yang tersedia).
   - **Tab `speed`:** `[0.5, 0.75, 1, 1.25, 1.5, 2]`.
   - **Tombol PiP:** ikon `PictureInPicture` (desktop/tablet `hidden sm:inline-flex`).

---

## Bagian 2 — Eksplorasi Cast, Sutradara/Kreator, & Franchise (`/explore`)

Data cast, sutradara/kreator, dan `collection` diambil dari TMDB (belum disimpan di MySQL). Pendekatan A menghubungkannya ke katalog MARU melalui server route Next.js + pencocokan ke API katalog lokal.

### 2.1 Server Helper & Route (`/api/tmdb-explore`)
1. **Helper murni di `frontend/lib/exploreHelpers.js`** (+ unit test `exploreHelpers.test.mjs`):
   - `normalizeTitleForMatch(title)`: lowercase, normalisasi tanda baca/spasi agar `"Spider-Man: Brand New Day"` cocok dengan slug/judul lokal.
   - `extractPersonCredits(personData, roleFilter)` → mengurutkan kredit film/TV berdasarkan `popularity` / tanggal rilis terbaru, deduplikasi berdasarkan `mediaType + id` (dan menggabungkan `character` / `job` bila muncul ganda), memetakan `{ tmdbId, mediaType: 'film'|'series', title, year, posterUrl, voteAverage, roleLabel }`.
   - `extractCollectionParts(collectionData)` → mengurutkan bagian franchise secara kronologis (`release_date` ascending), memetakan `{ tmdbId, mediaType: 'film', title, year, posterUrl, voteAverage, overview }`.
   - `matchExploreItemToCatalog(tmdbItem, localCandidates)`: mencocokkan item TMDB dengan kandidat hasil `catalog.search` / `series.list` (prioritas kecocokan judul ternormalisasi + toleransi tahun `±1`), mengembalikan `{ ...tmdbItem, availableInCatalog: boolean, localItem: object | null }`.
2. **Server-only TMDB fetchers di `frontend/lib/tmdb.js`** (memakai `fetchTMDB` dengan rotasi key):
   - `getPersonExploreData(personId, queryName)`: jika `personId` ada, fetch `/person/{id}?append_to_response=combined_credits`; jika hanya ada nama (untuk sutradara/kreator dari array string), cari dulu via `/search/person` lalu fetch `/person/{id}?append_to_response=combined_credits`.
   - `getCollectionExploreData(collectionId)`: fetch `/collection/{id}` (judul, overview, backdrop, dan daftar `parts`).
3. **Next.js Route `frontend/app/api/tmdb-explore/route.js`** (cache in-memory berkapasitas 300 entri):
   - `GET /api/tmdb-explore?kind=person&id={id}&name={name}&role=cast|crew`
   - `GET /api/tmdb-explore?kind=collection&id={id}&name={name}`
   - Mengembalikan `{ kind, title, subtitle, biographyOrOverview, imageUrl, backdropUrl, items: [...] }` dengan status `200` (atau `400` bila parameter wajib kosong).

### 2.2 Tautan Klik dari Halaman Detail Film & Series
1. **`frontend/components/detail/CastCarousel.jsx`:**
   - Setiap kartu pemeran dibungkus `<Link href={`/explore?kind=person&id=${person.id}&name=${encodeURIComponent(person.name)}&role=cast`}>` (dengan hover border `#e11d48/50` halus tanpa bounce scale).
   - Setiap nama di daftar `Sutradara:` / `Kreator:` menjadi `<Link href={`/explore?kind=person&name=${encodeURIComponent(name)}&role=crew`}>`.
2. **`frontend/app/film/[slug]/page.js` & `frontend/app/series/[slug]/page.js`:**
   - Baris kredit `Disutradarai oleh` / `Kreator:` di hero detail menjadikan tiap nama sutradara/kreator sebagai `<Link>` ke `/explore?kind=person&name=...&role=crew`.
3. **`frontend/components/detail/RelatedMediaRow.jsx`:**
   - Badge `Bagian dari koleksi: {collection.name}` menjadi `<Link href={`/explore?kind=collection&id=${collection.id}&name=${encodeURIComponent(collection.name)}`}>` dengan indikator interaktif halus.

### 2.3 Halaman `/explore` (`frontend/app/explore/page.js`)
- Dibungkus `<Suspense>` (wajib Next.js 14 `useSearchParams`).
- **Header Hero ringkas MARU (`#0b0c0f` / `#14181c`):** foto profil (untuk aktor/sutradara) atau poster/backdrop (untuk koleksi), judul, subjudul peran (`Pemeran`, `Sutradara / Kreator`, atau `Koleksi Franchise`), ringkasan singkat, dan jumlah judul yang tersedia di MARU.
- **Pencocokan Katalog Lokal (client-side ter-batch paralel dengan batas aman):**
  - Mengambil kandidat katalog lokal untuk item TMDB (maks. 24 item teratas untuk person; semua bagian untuk collection) via `catalog.search` & `series.list`, lalu mencocokkan via `matchExploreItemToCatalog`.
  - **Seksi 1 — "Tersedia di MARU":** menampilkan kartu `FilmCard` / `SeriesCard` yang langsung bisa diklik & ditonton.
  - **Seksi 2 — "Judul Lainnya di TMDB"** (opsional/sekunder di bawahnya): menampilkan judul yang belum masuk katalog MARU dalam tampilan redup bertag `"Belum di katalog"` agar pengguna tetap melihat urutan lengkap franchise atau filmografi.

---

## 3. Verifikasi
- Unit test baru `frontend/lib/__tests__/exploreHelpers.test.mjs` (normalisasi judul, deduplikasi kredit, pengurutan kronologis koleksi, pencocokan ke katalog lokal).
- `cd frontend; npm test`, `npx next lint`, dan `npm run build` (memastikan `/explore` & `/api/tmdb-explore` ter-build tanpa error `useSearchParams`).
