# Design Spec: Deteksi Kualitas HLS & Sinkronisasi Label Resolusi (Pendekatan A)

**Tanggal:** 2026-12-14  
**Status:** Menunggu Persetujuan  
**Lingkup:** Frontend (`frontend/lib/hlsQuality.js`, `frontend/lib/__tests__/hlsQuality.test.mjs`, `frontend/app/watch/[slug]/page.js`, `frontend/app/series/[slug]/page.js`). Tanpa perubahan backend atau database.

---

## 1. Masalah
1. Film/series layar lebar (*cinemascope* 2.39:1, resolusi **`1920×800`**) terdeteksi sebagai `720p HD` karena badge hanya memeriksa `videoHeight >= 1080` tanpa memeriksa `videoWidth >= 1900`.
2. `getLevelLabel` menebak indeks level terakhir sebagai `"1080p Full HD (Maksimal)"` saat `lvl.height` di manifest HLS kosong, sehingga label Pengaturan kanan bawah (`1080p`) bisa bertentangan dengan badge resolusi aktual di kiri atas (`720p`).
3. Inisialisasi HLS memilih `foundLevels.length - 1` secara membabi-buta, padahal urutan level pada playlist HLS bisa menurun (`[1080p, 720p, 480p]`) sehingga player malah terkunci di kualitas terendah.

---

## 2. Desain Helper Murni (`frontend/lib/hlsQuality.js`)
1. **`classifyResolution(width, height)`** → `{ tier, badgeLabel, menuLabel }` | `null`:
   - `width >= 3800 || height >= 2160` → `2160p 4K` / `4K Ultra HD`
   - `width >= 1900 || height >= 1080` → `1080p FHD` / `1080p Full HD`
   - `width >= 1260 || height >= 720` → `720p HD` / `720p HD`
   - `width >= 850 || height >= 480` → `480p SD` / `480p SD`
   - `height > 0` → `${height}p` / `${height}p`
   - `width > 0` → `${width}w` / `${width}w`
   - Selain itu → `null`
2. **`pickHighestQualityLevelIndex(levels)`** → `number` (`-1` jika kosong):
   - Memilih indeks dengan skor tertinggi berdasarkan:
     1. Luas piksel (`(width || 0) * (height || 0)`, atau `height * height` jika `width` kosong),
     2. Lalu `bitrate` tertinggi sebagai pemecah seri.
3. **`getSortedQualityLevels(levels)`** → array `[{ index, level, score }]` terurut dari resolusi/bitrate tertinggi ke terendah untuk menu Pengaturan.
4. **`formatLevelMenuLabel(level, index, levels)`**:
   - Gunakan `classifyResolution(level.width, level.height)` jika tersedia; tandai `(Tertinggi)` jika `index === pickHighestQualityLevelIndex(levels)`.
   - Jika dimensi kosong: fallback ke estimasi `bitrate` (`>= 2_500_000` → `1080p FHD`, `>= 1_000_000` → `720p HD`, atau `Math.round(bitrate/1000) kbps`), atau `Otomatis (Server)` jika keduanya kosong — **tanpa pernah menebak `"1080p"` secara palsu**.

---

## 3. Integrasi Player (`/watch/[slug]` & `/series/[slug]`)
- Ganti state `activeHeight` (angka tunggal) menjadi `activeResolution` (`{ width, height }` atau `null`).
- Pada `MANIFEST_PARSED`: pilih `maxIdx = pickHighestQualityLevelIndex(foundLevels)`, set `hls.currentLevel = maxIdx` dan `hls.loadLevel = maxIdx`, lalu set `activeResolution` dari `{ width: foundLevels[maxIdx].width, height: foundLevels[maxIdx].height }` jika > 0.
- Pada `LEVEL_SWITCHED`, `onLoadedMetadata`, dan `onResize`: perbarui `activeResolution` dengan `{ width, height }` aktual dari level HLS atau `<video>` (`videoWidth`, `videoHeight`).
- Badge kiri atas & tampilan kanan bawah menggunakan `classifyResolution(activeResolution?.width, activeResolution?.height)?.badgeLabel`, sehingga keduanya **selalu konsisten** dan akurat untuk film *widescreen* `1920×800`.
- Menu daftar kualitas di Pengaturan menggunakan `getSortedQualityLevels(levels)` dan `formatLevelMenuLabel(...)`.

---

## 4. Verifikasi
- Unit test `frontend/lib/__tests__/hlsQuality.test.mjs` mencakup:
  - `1920×800` (*cinemascope*) → `1080p FHD`
  - `1280×534` (*cinemascope* 720p) → `720p HD`
  - Playlist terbalik `[1080p, 720p, 480p]` memilih indeks `0`, bukan `2`
  - Level tanpa `width`/`height` tidak dilabeli palsu `1080p`
- `cd frontend; npm test`, `npx next lint`, dan `npm run build`.
