# Polish Interaksi Harian (Toast Global, Quick Search, & Bagikan) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a global Indonesian Toast notification system, consistent Share/Copy feedback across Film and Series detail pages, and Navbar Quick Search (`/` & `Ctrl+K`, Recent Searches, `↑`/`↓`/`Enter` keyboard navigation) with zero backend or DB changes.

**Architecture:** Build pure tested utilities (`searchHistory.js`, `shareLink.js`), a lightweight React context toast system (`useToast.js` + `ToastViewport.jsx`) mounted once in `app/layout.js`, wire feedback toasts into key daily actions (Share, Watchlist, MediaActionBar, LogReviewModal, AddToListModal, EditFavoritesModal, ContinueWatchingRow), and upgrade `Navbar.jsx` search with global shortcuts, `localStorage` recent searches, and keyboard list navigation.

**Tech Stack:** Next.js 14 App Router, React 18, Tailwind CSS, `@phosphor-icons/react`, `node:test`.

**Spec:** `docs/superpowers/specs/2026-12-14-daily-ux-polish-design.md` (read alongside this plan).

## Global Constraints

- Zero backend/DB changes: all work lives in `frontend/` and `AGENTS.md`.
- Client bundle safety (AGENTS.md Gotcha #2): NEVER import `frontend/lib/tmdb.js` from any `'use client'` component.
- Frontend Design System (AGENTS.md §5): 100% Indonesian copy & ARIA labels, ground `#0b0c0f`, card surface `#14181c`, border `rgba(255,255,255,0.08)` / `rgba(255,255,255,0.12)`, semantic accents `#00e054` (success), `#e11d48` (error / primary CTA), `#f59e0b` (info / star), `rounded-md`/`rounded-lg`, `@phosphor-icons/react` icons. Zero `indigo-*`, rainbow gradients, neon glows, `blur-3xl`, `hover:scale-*`, or raw emojis.
- Verification commands (Windows PowerShell 5.1; use `;` not `&&`): `cd frontend; npm test; npx next lint; npm run build`.

## Review Focus

1. **Pressing `/` while typing inside an `<input>`, `<textarea>`, `<select>`, or `contentEditable` element.** `shouldIgnoreGlobalShortcut` MUST return `true` so `/` never hijacks typing in forms, review modals, or search inputs, whereas `Ctrl+K` / `Cmd+K` still focuses search cleanly. (Pinned in Task 1 tests + wired in Task 4.)
2. **User dismissing native `navigator.share` dialog (`AbortError`) vs `navigator.share` throwing another error.** `shareOrCopyLink` MUST return `'cancelled'` on `AbortError` (no error toast!) and fall back to `navigator.clipboard.writeText` on non-abort errors. (Pinned in Task 1 tests + wired in Task 3.)
3. **Toast timer leaks or stale dismissals when hovering, manually closing, or evicting > 4 toasts.** `ToastProvider` MUST track per-toast timers in a `Map`, clear timers on manual dismiss / FIFO eviction / unmount, and cleanly pause/resume remaining duration on pointer hover. (Built & reviewed in Task 2.)
4. **Corrupted `localStorage` JSON or SSR (`window` undefined) for `maru_recent_searches`.** `loadRecentSearches` / `saveRecentSearches` MUST never throw and MUST filter non-string/invalid entries cleanly. (Pinned in Task 1 tests.)
5. **Keyboard `ArrowDown`/`ArrowUp`/`Enter` in `Navbar` when switching between empty-query Recent Searches and `>= 2` char live results.** `activeIndex` MUST reset to `-1` whenever `searchQuery` changes or the dropdown closes so pressing `Enter` never opens a stale item from the previous list. (Wired & reviewed in Task 4.)

---

### Task 1: Pure UX Helpers & Unit Tests (`searchHistory.js`, `shareLink.js`)

**Files:**
- Create: `frontend/lib/searchHistory.js`, `frontend/lib/__tests__/searchHistory.test.mjs`
- Create: `frontend/lib/shareLink.js`, `frontend/lib/__tests__/shareLink.test.mjs`

**Interfaces:**
- Produces (`frontend/lib/searchHistory.js`):
  ```js
  export const RECENT_SEARCHES_KEY = 'maru_recent_searches';
  export const MAX_RECENT_SEARCHES = 8;

  export function normalizeSearchTerm(term)                         // trim + collapse spaces; returns '' if length < 2 or > 100
  export function addRecentSearch(list, term, max = MAX_RECENT_SEARCHES) // pure; prepends normalized term, case-insensitive dedupe, slices to max
  export function removeRecentSearch(list, term)                    // pure; removes case-insensitive matches
  export function loadRecentSearches(storage)                       // safe try/catch JSON parse + string normalization; defaults to globalThis.localStorage if available
  export function saveRecentSearches(list, storage)                 // safe try/catch JSON stringify; no-op when storage unavailable
  export function shouldIgnoreGlobalShortcut(target)                // true for INPUT, TEXTAREA, SELECT, isContentEditable, or closest('[contenteditable="true"]')
  ```
- Produces (`frontend/lib/shareLink.js`):
  ```js
  export async function shareOrCopyLink({ title = '', text = '', url = '' } = {}, env = globalThis)
  // Returns 'shared' | 'copied' | 'cancelled' | 'error'
  // 1. If !url return 'error'.
  // 2. If env?.navigator?.share: await share({ title, text, url }) → 'shared'. On err.name === 'AbortError' return 'cancelled'; on other error fall through to clipboard.
  // 3. If env?.navigator?.clipboard?.writeText: await writeText(url) → 'copied'.
  // 4. Otherwise return 'error'.
  ```

- [ ] **Step 1: Write failing unit tests** in `frontend/lib/__tests__/searchHistory.test.mjs` and `frontend/lib/__tests__/shareLink.test.mjs` covering normalization, case-insensitive dedupe, max cap, removal, corrupt storage JSON, `shouldIgnoreGlobalShortcut` (Review Focus 1 & 4), and all 4 `shareOrCopyLink` outcomes including `AbortError` & clipboard fallback (Review Focus 2).
- [ ] **Step 2: Run tests to verify they fail.** Run: `cd frontend; npm test`. Expected: FAIL.
- [ ] **Step 3: Implement** `frontend/lib/searchHistory.js` and `frontend/lib/shareLink.js`.
- [ ] **Step 4: Run tests to verify they pass.** Run: `cd frontend; npm test; npx next lint`. Expected: PASS.
- [ ] **Step 5: Commit.** `git add frontend/lib/searchHistory.js frontend/lib/shareLink.js frontend/lib/__tests__/; git commit -m "feat(frontend): add tested searchHistory and shareLink UX helpers"`

---

### Task 2: Global Toast System (`ToastProvider`, `useToast`, `ToastViewport`, & `layout.js`)

**Files:**
- Create: `frontend/hooks/useToast.js`
- Create: `frontend/components/ToastViewport.jsx`
- Modify: `frontend/app/layout.js`

**Interfaces:**
- Produces (`frontend/hooks/useToast.js`):
  ```jsx
  'use client';
  export function ToastProvider({ children })
  export function useToast() // → { toast, success, error, info, dismiss } (safe no-op fallback outside provider)
  ```
  - `toast({ message, variant = 'info', duration })` — defaults: `3500` ms (`4500` ms for `'error'`); max `4` active toasts (FIFO evicts oldest and clears its timer); tracks `timersRef` (`Map`) + remaining duration on `pause(id)` / `resume(id)` so hover cleanly pauses auto-dismiss; clears all timers on unmount. (Review Focus 3)
  - Convenience methods: `success(message, duration)`, `error(message, duration)`, `info(message, duration)`.
- Produces (`frontend/components/ToastViewport.jsx`):
  - Fixed `bottom-4 right-4 z-[100] flex flex-col gap-2.5 w-[calc(100vw-2rem)] max-w-sm pointer-events-none`, `aria-live="polite"`.
  - Renders MARU obsidian cards (`#14181c`, `border border-white/[0.12]`, `border-l-4` using `#00e054` / `#e11d48` / `#f59e0b`), Phosphor icons (`CheckCircle`, `WarningCircle`, `Info`, `X`), `onMouseEnter`/`onMouseLeave` calling `onPause`/`onResume`, and close button `aria-label="Tutup notifikasi"`.

- [ ] **Step 1: Implement** `frontend/hooks/useToast.js` and `frontend/components/ToastViewport.jsx` strictly following AGENTS.md §5.
- [ ] **Step 2: Mount `<ToastProvider>`** inside `<AuthProvider>` in `frontend/app/layout.js`.
- [ ] **Step 3: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: 100% PASS, 0 warnings/errors, production build green.
- [ ] **Step 4: Commit.** `git add frontend/hooks/useToast.js frontend/components/ToastViewport.jsx frontend/app/layout.js; git commit -m "feat(frontend): add global ToastProvider, useToast hook, and ToastViewport"`

---

### Task 3: Wire Toasts & Consistent `Bagikan` Button Across Daily Actions

**Files:**
- Modify: `frontend/app/film/[slug]/page.js`
- Modify: `frontend/app/series/[slug]/page.js`
- Modify: `frontend/components/community/MediaActionBar.jsx`
- Modify: `frontend/components/community/LogReviewModal.jsx`
- Modify: `frontend/components/community/AddToListModal.jsx`
- Modify: `frontend/components/profile/EditFavoritesModal.jsx`
- Modify: `frontend/app/page.js`

**Interfaces:**
- Consumes: `useToast` from `@/hooks/useToast`; `shareOrCopyLink` from `@/lib/shareLink`.

- [ ] **Step 1: Update `/film/[slug]/page.js` & `/series/[slug]/page.js`**
  - Replace inline `Bagikan` handler in `/film/[slug]` with `shareOrCopyLink` + toast (`'Tautan film berhasil disalin.'` on `'copied'`, `'Gagal menyalin tautan.'` on `'error'`, silent on `'shared'` / `'cancelled'`).
  - Add matching `Bagikan` button (`ShareNetwork` icon) beside `Daftar` (`grid-cols-2 gap-2`) in `/series/[slug]` using `shareOrCopyLink` + toast (`'Tautan serial berhasil disalin.'`).
  - Add watchlist toggle toasts in both pages (`'Ditambahkan ke Daftar.'`, `'Dihapus dari Daftar.'`, or error toast `'Gagal memperbarui Daftar.'`).
- [ ] **Step 2: Wire toasts into community, profile, & homepage actions**
  - `MediaActionBar.jsx`: toast on watched toggle (`'Ditandai sudah ditonton.'` / `'Status ditonton dihapus.'`), like toggle (`'Ditambahkan ke disukai.'` / `'Dihapus dari disukai.'`), and rating update (`Rating ${nextRating}★ disimpan.` / `'Rating dihapus.'`), plus error toast when an action fails.
  - `LogReviewModal.jsx`: toast `'Log & review berhasil disimpan.'` on submit and `'Log berhasil dihapus.'` on delete.
  - `AddToListModal.jsx`: toast `Ditambahkan ke list "${list.title}".` on successful add.
  - `EditFavoritesModal.jsx`: toast `'4 Favorit berhasil diperbarui.'` on successful save.
  - `frontend/app/page.js`: toast `'Dihapus dari Lanjutkan Menonton.'` on `history.remove` success, and error toast `'Gagal menghapus dari riwayat.'` on rollback.
- [ ] **Step 3: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: 100% PASS, 0 warnings/errors, build green.
- [ ] **Step 4: Commit.** `git add "frontend/app/film/[slug]/page.js" "frontend/app/series/[slug]/page.js" frontend/components/community/ frontend/components/profile/EditFavoritesModal.jsx frontend/app/page.js; git commit -m "feat(frontend): add toast feedback across daily actions and Share button on series detail"`

---

### Task 4: Navbar Quick Search (`/` & `Ctrl+K`), Recent Searches, Keyboard Nav, & Anti-AI-Slop Cleanup

**Files:**
- Modify: `frontend/components/Navbar.jsx`

**Interfaces:**
- Consumes: `addRecentSearch`, `loadRecentSearches`, `removeRecentSearch`, `saveRecentSearches`, `shouldIgnoreGlobalShortcut` from `@/lib/searchHistory`.

- [ ] **Step 1: Global shortcuts & desktop `<kbd>/</kbd>` search trigger**
  - Add `searchInputRef` on the search `<input>` and focus it whenever `isSearchOpen` opens.
  - Add global `keydown` listener:
    - `/` (no Ctrl/Meta/Alt) when `!shouldIgnoreGlobalShortcut(e.target)` → `e.preventDefault(); setIsSearchOpen(true);`. (Review Focus 1)
    - `(e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k'` → `e.preventDefault(); setIsSearchOpen(true);` (and focus/select input if already open).
  - Upgrade the closed search button on desktop (`sm:inline-flex`) to a clean pill showing `MagnifyingGlass` + `Cari...` + `<kbd>/</kbd>` (`bg-white/[0.06] hover:bg-white/[0.1] border border-white/[0.08] rounded-full px-3 py-1.5`), keeping compact icon-only button on mobile.
- [ ] **Step 2: Recent Searches (`Pencarian Terakhir`) & `↑`/`↓`/`Enter` keyboard navigation**
  - Load `recentSearches` via `loadRecentSearches()` in a mount `useEffect`.
  - Helper `recordRecentSearch(term)` updates state & calls `saveRecentSearches` on `handleSearchSubmit`, `handleApplyPrediction`, and clicking a live search result.
  - When `isSearchOpen && searchQuery.trim().length < 2 && recentSearches.length > 0`, render the `Pencarian Terakhir` panel (`ClockCounterClockwise` icon, `Hapus semua` button, each item clickable + individual `×` delete button).
  - Track `activeIndex` (reset to `-1` whenever `searchQuery` or `isSearchOpen` changes — Review Focus 5). Handle `ArrowDown` / `ArrowUp` cycling across the active list (`recentSearches` when query `< 2`, or `searchResults.slice(0, 6)` when query `>= 2`), highlight the active row (`bg-white/[0.08]`), and on `Enter` with `activeIndex >= 0` navigate directly to the highlighted item.
  - Remove legacy `group-hover:scale-105` on search thumbnails and replace the gradient `from-rose-950/40 via-zinc-900/60 to-transparent` on the prediction header with crisp flat `#14181c` / `bg-white/[0.03]` surface per AGENTS.md §5.
- [ ] **Step 3: Verify.** Run: `cd frontend; npm test; npx next lint; npm run build`. Expected: 100% PASS, 0 warnings/errors, build green.
- [ ] **Step 4: Commit.** `git add frontend/components/Navbar.jsx; git commit -m "feat(navbar): add / and Ctrl+K quick search, recent searches, and keyboard navigation"`

---

### Task 5: Update `AGENTS.md` & Final Automated Verification

**Files:**
- Modify: `AGENTS.md` (`ToastProvider`/`useToast`, `ToastViewport`, `lib/searchHistory.js`, `lib/shareLink.js`)

- [ ] **Step 1: Update `AGENTS.md`** §2 repository map concisely with `ToastViewport`, `hooks/useToast`, `lib/searchHistory.js`, and `lib/shareLink.js`.
- [ ] **Step 2: Run full automated verification suite:**
  - `cd frontend; npm test; npx next lint; npm run build`
  - `go test -race -count=1 ./...`
  - Expected: 100% PASS, 0 lint warnings/errors, production Next.js build green.
- [ ] **Step 3: Commit.** `git add AGENTS.md; git commit -m "docs: document toast system and quick search helpers in AGENTS.md"`
