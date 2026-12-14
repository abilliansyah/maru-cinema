# Desain: Polish Interaksi Harian — Toast Global, Quick Search, & Tombol Bagikan (MARU Cinema)

**Tanggal:** 2026-12-14
**Status:** Disetujui (Pendekatan A — Frontend-Only UX Polish)
**Bagian dari Roadmap Pengalaman Pengguna:**
1. *(Selesai)* Binge-Watching Serial TV & Manajemen Riwayat Tontonan (`0015`).
2. *(Selesai)* Fitur Personal ala Letterboxd di Profil `/u/[username]` (`0016`).
3. **[Cakupan proyek ini]** Polish Interaksi Harian (Sistem Toast Global, Pintasan Keyboard `/` & `Ctrl+K` + Riwayat Pencarian + Navigasi Keyboard di Navbar, serta Tombol Bagikan seragam di Film & Serial).

---

## 1. Tujuan & Alasan

Setelah pondasi fitur utama selesai, kualitas sebuah website terasa sangat nyata dari umpan balik kecil saat dipakai sehari-hari:
- Aksi harian seperti menyalin tautan **Bagikan**, menambah/menghapus **Daftar (Watchlist)**, menandai **Ditonton/Suka/Rating**, menyimpan **4 Favorit**, menambah ke **List**, atau menghapus item dari **Lanjutkan Menonton** saat ini berjalan tanpa konfirmasi toast yang konsisten (dan di `/series/[slug]` tombol **Bagikan** belum tersedia).
- Pencarian di **Navbar** belum bisa dibuka cepat dari keyboard (`/` atau `Ctrl+K`), belum mengingat **Pencarian Terakhir**, dan daftar hasil/riwayat di dropdown belum bisa dinavigasi memakai tombol panah **`↑` / `↓` / `Enter`**.

### Goals
1. **Sistem Toast Notifikasi Global (`ToastProvider` + `useToast`)** yang terpasang di `frontend/app/layout.js`: maksimal 4 toast aktif bersamaan, auto-dismiss 3,5 detik (bisa di-pause saat hover dan ditutup manual), 3 varian semantik (`success` `#00e054`, `error` `#e11d48`, `info` `#f59e0b`), aksesibel (`role="status"` / `aria-live="polite"`), 100% Bahasa Indonesia.
2. **Integrasi Toast & Tombol Bagikan Seragam** di titik interaksi harian utama:
   - Helper `shareOrCopyLink({ title, text, url })` (pakai `navigator.share` bila tersedia dan abaikan `AbortError`, fallback `navigator.clipboard.writeText`, mengembalikan status `'shared' | 'copied' | 'cancelled' | 'error'`) dipasang di `/film/[slug]` dan ditambahkan juga di `/series/[slug]` agar seimbang dengan film.
   - Umpan balik toast di: Watchlist toggle (`/film/[slug]` & `/series/[slug]`), `MediaActionBar` (Ditonton, Suka, Rating, Simpan/Hapus Review), `AddToListModal` (berhasil tambah ke list), `EditFavoritesModal` (berhasil simpan 4 favorit), dan `ContinueWatchingRow` di `page.js` (berhasil/gagal hapus riwayat).
3. **Navbar Quick Search & Riwayat Pencarian Terakhir**:
   - Pintasan keyboard global **`/`** dan **`Ctrl+K` / `Cmd+K`** membuka & memfokuskan kolom pencarian dari halaman mana saja, dan **otomatis diabaikan** bila fokus berada di `<input>`, `<textarea>`, `<select>`, atau elemen `contentEditable`.
   - Tombol pencarian desktop menampilkan petunjuk halus `<kbd>/</kbd>` yang rapi.
   - **Pencarian Terakhir** (maks 8 query unik case-insensitive, tersimpan di `localStorage` kunci `maru_recent_searches`) tampil saat kolom pencarian terbuka dengan query `< 2` karakter; pengguna bisa klik item untuk langsung menuju `/search?q=...`, hapus per item (`×`), atau `Hapus semua`.
   - **Navigasi keyboard `↑` / `↓` / `Enter` / `Escape`** di dropdown pencarian (berlaku untuk daftar hasil live maupun daftar Pencarian Terakhir) sehingga pengguna bisa memilih & membuka judul tanpa menyentuh mouse.

### Non-goals
- Mengubah backend Go atau menambah migrasi database (100% frontend).
- Menambah halaman/modal filmografi aktor & sutradara (ditunda jika suatu saat diperlukan).
- Mengganti dialog `window.confirm` pada aksi destruktif (seperti hapus akun/review); toast khusus untuk umpan balik non-blocking.

### Anti-goals
- Membajak tombol `/` saat pengguna sedang mengetik di form login, review, filter, atau kotak pencarian modal.
- Menumpuk puluhan toast memenuhi layar atau memicu memory leak timer saat toast ditutup manual / unmount.
- Melanggar AGENTS.md §5 (tetap 100% Bahasa Indonesia, `#0b0c0f` / `#14181c` / `#e11d48` / `#00e054` / `#f59e0b`, `@phosphor-icons/react`, zero AI slop; sekalian hapus `group-hover:scale-105` & gradien header prediksi lama di `Navbar.jsx`).

---

## 2. Approaches yang Dipertimbangkan

| | Pendekatan | Trade-off |
|---|---|---|
| **A** | **Frontend-Only UX Polish (Zero backend/DB change)** | **Dipilih.** Ringan, tanpa dependency eksternal baru, zero migrasi, langsung terasa di seluruh halaman, dan seluruh helper murni (`recentSearches`, `shareLink`, keyboard guard) mudah diuji dengan `node:test`. |
| B | Pendekatan A + Klik Aktor via TMDB `/person/{id}/combined_credits` | Ditolak untuk tahap ini: menambah panggilan TMDB tambahan dan pencocokan judul katalog lokal berbasis string kurang akurat. |
| C | Pendekatan A + Skema MySQL `people` & `media_credits` | Ditolak untuk tahap ini: butuh migrasi & backfill besar yang lebih tepat jadi proyek tersendiri. |

---

## 3. Desain Teknis

### 3.1 Helper Murni & Unit Test (`frontend/lib/`)
1. **`frontend/lib/searchHistory.js`** + **`frontend/lib/__tests__/searchHistory.test.mjs`**:
   - Konstanta: `RECENT_SEARCHES_KEY = 'maru_recent_searches'`, `MAX_RECENT_SEARCHES = 8`.
   - `normalizeSearchTerm(term)`: trim + collapse spasi berlebih; abaikan jika panjang `< 2` atau `> 100`.
   - `addRecentSearch(list, term, max = MAX_RECENT_SEARCHES)`: fungsi murni — menaruh `term` terbaru di index `0`, menghapus duplikat case-insensitive, memotong hingga `max`.
   - `removeRecentSearch(list, term)`: fungsi murni — menghapus item yang cocok secara case-insensitive.
   - `loadRecentSearches(storage)` / `saveRecentSearches(list, storage)`: wrapper aman `try/catch` (aman di SSR & private mode) yang memvalidasi array string.
   - `shouldIgnoreGlobalShortcut(target)`: mengembalikan `true` bila `target` adalah `INPUT`, `TEXTAREA`, `SELECT`, memiliki `isContentEditable`, atau berada di dalam `[contenteditable="true"]`.
2. **`frontend/lib/shareLink.js`** + **`frontend/lib/__tests__/shareLink.test.mjs`**:
   - `shareOrCopyLink({ title, text, url }, env = globalThis)`:
     - Jika `env.navigator?.share` tersedia: panggil `await env.navigator.share({ title, text, url })` → return `'shared'` (bila `err?.name === 'AbortError'` return `'cancelled'`, selain itu lanjut coba clipboard).
     - Jika `env.navigator?.clipboard?.writeText` tersedia: panggil `await env.navigator.clipboard.writeText(url)` → return `'copied'`.
     - Jika keduanya gagal/tidak tersedia → return `'error'`.

### 3.2 Sistem Toast Global
- **`frontend/hooks/useToast.js`** (`'use client'`):
  - `ToastProvider({ children })`: menyimpan array `toasts` (maks `4`, FIFO evict tertua saat penuh), mengelola `Map` timer per `id` agar timer dibersihkan rapi saat dismiss manual maupun unmount, serta mendukung `pauseTimer(id)` / `resumeTimer(id)` saat hover.
  - Ekspos `useToast()` yang mengembalikan `{ toast, success, error, info, dismiss }` (dengan fallback no-op aman jika terpanggil di luar provider).
  - Default durasi: `3500` ms (`4500` ms untuk `error`).
- **`frontend/components/ToastViewport.jsx`** (`'use client'`):
  - Fixed container di `bottom-4 right-4 z-[100] flex flex-col gap-2.5 w-[calc(100vw-2rem)] max-w-sm pointer-events-none`, `aria-live="polite"`.
  - Tiap toast (`pointer-events-auto rounded-lg bg-[#14181c] border border-white/[0.12] border-l-4 shadow-2xl shadow-black/70 px-3.5 py-3 flex items-start gap-2.5`):
    - `success`: `border-l-[#00e054]` + ikon `CheckCircle` (`text-[#00e054]`)
    - `error`: `border-l-[#e11d48]` + ikon `WarningCircle` (`text-[#e11d48]`)
    - `info`: `border-l-[#f59e0b]` + ikon `Info` (`text-[#f59e0b]`)
    - Tombol tutup `X` (`aria-label="Tutup notifikasi"`).
- **`frontend/app/layout.js`**: bungkus `{children}` dengan `<ToastProvider>` di dalam `<AuthProvider>`.

### 3.3 Integrasi Toast & Tombol Bagikan
- **`frontend/app/film/[slug]/page.js`**:
  - Ganti handler `Bagikan` dengan `shareOrCopyLink` + toast (`'Tautan film berhasil disalin.'` saat `'copied'`, `'Gagal menyalin tautan.'` saat `'error'`).
  - Watchlist toggle: toast `'Ditambahkan ke Daftar.'` / `'Dihapus dari Daftar.'` / error toast jika gagal.
- **`frontend/app/series/[slug]/page.js`**:
  - Tambah tombol **`Bagikan`** berdampingan dengan tombol **Daftar** (`grid-cols-2 gap-2`, simetris dengan `/film/[slug]`) memakai `shareOrCopyLink` + toast (`'Tautan serial berhasil disalin.'`).
  - Watchlist toggle: toast `'Ditambahkan ke Daftar.'` / `'Dihapus dari Daftar.'` / error toast jika gagal.
- **`frontend/components/community/MediaActionBar.jsx`**:
  - Toast singkat saat aksi berhasil: tandai/hapus Ditonton, tandai/hapus Suka, simpan/hapus Rating (`Rating 4.5★ disimpan.`), dan saat simpan/hapus di `LogReviewModal` (`onSaved` menerima/menampilkan pesan atau di `LogReviewModal.jsx` langsung: `'Log & review berhasil disimpan.'` / `'Log dihapus.'`).
- **`frontend/components/community/AddToListModal.jsx`**: toast `'Ditambahkan ke list "{list.title}".'` saat berhasil menambah judul.
- **`frontend/components/profile/EditFavoritesModal.jsx`**: toast `'4 Favorit berhasil diperbarui.'` saat simpan berhasil.
- **`frontend/app/page.js`**: toast `'Dihapus dari Lanjutkan Menonton.'` saat hapus riwayat berhasil, dan error toast `'Gagal menghapus dari riwayat.'` saat rollback.

### 3.4 Navbar Quick Search (`/` & `Ctrl+K`), Riwayat Pencarian, & Navigasi Keyboard
- **`frontend/components/Navbar.jsx`**:
  - Listener global `keydown`:
    - `e.key === '/'` (tanpa Ctrl/Meta/Alt) atau `(e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k'`: jika `!shouldIgnoreGlobalShortcut(e.target)` (untuk `/`; untuk `Ctrl+K` boleh aktif kapan saja kecuali input fokus? Untuk keamanan form, ikuti `shouldIgnoreGlobalShortcut(e.target)` untuk `/` dan untuk `Ctrl+K` selalu buka/fokus search!), `e.preventDefault()`, buka pencarian (`setIsSearchOpen(true)`), dan fokuskan `<input ref={searchInputRef}>`.
  - Tombol cari saat tertutup: di layar `sm:` tampilkan pil tombol rapi (`bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08] rounded-full px-3 py-1.5`) berisi ikon `MagnifyingGlass` + teks `Cari...` + `<kbd className="...">/</kbd>`, sementara di layar mobile tetap ikon `MagnifyingGlass` ringkas.
  - State `recentSearches` dimuat dari `loadRecentSearches()` saat mount; setiap submit pencarian (`handleSearchSubmit`), klik prediksi (`handleApplyPrediction`), atau klik hasil film/serial menyimpan query/judul lewat `addRecentSearch` + `saveRecentSearches`.
  - Dropdown saat `isSearchOpen` dan `searchQuery.trim().length < 2` dan `recentSearches.length > 0`: tampilkan panel **Pencarian Terakhir** (ikon `ClockCounterClockwise`, tombol `Hapus semua`, tiap item punya tombol klik + tombol `×` hapus satuan).
  - Navigasi keyboard `activeIndex` (`-1` = tidak ada sorotan):
    - `ArrowDown` / `ArrowUp` memindahkan sorotan secara melingkar pada daftar yang sedang tampil (baik `recentSearches` saat query `< 2`, maupun `searchResults.slice(0, 6)` saat query `>= 2`). Reset `activeIndex` ke `-1` saat `searchQuery` berubah atau dropdown ditutup.
    - `Enter`: bila `activeIndex >= 0`, langsung navigasi ke item yang disorot (buka `/film/{slug}` atau `/series/{slug}` untuk live result, atau `/search?q=...` untuk riwayat); bila `activeIndex === -1`, jalankan submit form biasa.
  - Bersihkan `group-hover:scale-105` dan gradien `from-rose-950/40 via-zinc-900/60 to-transparent` pada dropdown pencarian agar 100% selaras dengan AGENTS.md §5.

---

## 4. Constraints & Keputusan Desain
- **Zero backend/DB changes**: seluruh proyek ini murni frontend Next.js.
- **Aturan AGENTS.md**: 100% Bahasa Indonesia, palet `#0b0c0f` / `#14181c` / `#e11d48` / `#00e054` / `#f59e0b`, `@phosphor-icons/react`, zero `tmdb.js` di client, zero AI slop.
- **Keputusan desain yang ditetapkan**:
  - Maksimal **4 toast** tampil bersamaan (FIFO), durasi default **3,5 detik** (`4,5 detik` untuk error), pause saat hover.
  - Riwayat pencarian disimpan di `localStorage` (maks **8 item** unik case-insensitive) agar instan tanpa perlu login.
  - Pintasan `/` diabaikan saat fokus di elemen input/form; `Ctrl+K` / `Cmd+K` selalu membuka & memfokuskan pencarian.
- **Diserahkan ke builder**: struktur internal ID unik toast, transisi halus kemunculan toast, dan penempatan label `<kbd>` agar tetap simetris di navbar scrolled maupun top.
