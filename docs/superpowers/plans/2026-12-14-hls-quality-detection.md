# HLS Quality Detection & Resolution Label Sync Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Accurately detect widescreen/cinemascope Full HD (`1920×800`) streams, select the true highest-quality HLS level regardless of playlist ordering, and keep top-left and bottom-right quality labels synchronized across film and series players.

**Architecture:** Extract pure resolution classification, highest-level selection, and menu formatting into `frontend/lib/hlsQuality.js` (unit-tested with `node --test`), then wire it into `frontend/app/watch/[slug]/page.js` and `frontend/app/series/[slug]/page.js` using `{ width, height }` state.

**Tech Stack:** Next.js 14 App Router, React, `hls.js`, Node test runner (`node --test`).

**Spec:** `docs/superpowers/specs/2026-12-14-hls-quality-detection-design.md`

## Global Constraints

- **100% Indonesian UI copy** for all quality labels and menu items.
- **No false 1080p guesses:** Never label a level `"1080p"` merely because it is the last item in `levels`; use actual dimensions or bitrate fallback.
- **Zero duplicate quality logic:** Both `/watch/[slug]` and `/series/[slug]` must share `frontend/lib/hlsQuality.js`.
- **Windows PowerShell 5.1:** Chain commands with `;` (never `&&`).

## Review Focus

1. **Cinemascope Full HD (`1920×800`) and 720p (`1280×534`):** Both must classify by width (`>= 1900` → `1080p FHD`, `>= 1260` → `720p HD`), not height alone. Pinned in Task 1.
2. **Reversed HLS level order (`[1080p, 720p, 480p]`):** `pickHighestQualityLevelIndex` must return `0`, not `levels.length - 1`. Pinned in Task 1.
3. **Missing dimensions (`width=0, height=0`):** `formatLevelMenuLabel` must fall back to bitrate or `"Otomatis (Server)"` without claiming `"1080p"`. Pinned in Task 1.
4. **Resetting `activeResolution` on stream/episode change:** Switching episodes in `/series/[slug]` or retrying in `/watch/[slug]` must clear stale `activeResolution` (`null`) before loading the new stream. Pinned in Task 2.
5. **`onResize` & `onLoadedMetadata` sync:** Both players must update `activeResolution` with `{ width: videoWidth, height: videoHeight }` on metadata load and video resize. Pinned in Task 2.

---

### Task 1: Pure `frontend/lib/hlsQuality.js` Helper & Unit Tests

**Files:**
- Create: `frontend/lib/hlsQuality.js`
- Create: `frontend/lib/__tests__/hlsQuality.test.mjs`

**Interfaces:**
- Produces in `frontend/lib/hlsQuality.js`:
  - `export function classifyResolution(width, height)` → `{ tier, badgeLabel, menuLabel } | null`
  - `export function pickHighestQualityLevelIndex(levels)` → `number`
  - `export function getSortedQualityLevels(levels)` → `Array<{ index: number, level: object, score: number }>`
  - `export function formatLevelMenuLabel(level, index, levels)` → `string`

- [ ] **Step 1: Write failing unit tests in `frontend/lib/__tests__/hlsQuality.test.mjs`**

Test cases:
- `classifyResolution`:
  - `(1920, 1080)` and `(1920, 800)` (cinemascope 2.39:1) → `badgeLabel === '1080p FHD'`, `menuLabel === '1080p Full HD'`
  - `(1280, 720)` and `(1280, 534)` → `badgeLabel === '720p HD'`
  - `(854, 480)` and `(640, 360)` → `480p SD` and `360p`
  - `(3840, 1600)` → `2160p 4K`
  - `(0, 0)` / `(null, undefined)` → `null`
- `pickHighestQualityLevelIndex`:
  - returns `0` for descending levels `[{width:1920,height:800,bitrate:4000000}, {width:1280,height:534,bitrate:2000000}]`
  - returns `2` for ascending levels
  - breaks pixel ties by `bitrate` and handles missing dimensions by `bitrate`
  - returns `-1` for empty/non-array input
- `getSortedQualityLevels`:
  - returns entries sorted descending by resolution score then bitrate, preserving original `index`
- `formatLevelMenuLabel`:
  - marks highest known-resolution level with `(Tertinggi)`
  - does NOT falsely label `{ width: 0, height: 0, bitrate: 0 }` at `levels.length - 1` as `1080p` (returns `'Otomatis (Server)'` or bitrate kbps)

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend; node --test lib/__tests__/hlsQuality.test.mjs`
Expected: FAIL (`Cannot find module '../hlsQuality.js'`).

- [ ] **Step 3: Implement `frontend/lib/hlsQuality.js`**

Implement the 4 pure exported functions matching the spec.

- [ ] **Step 4: Run frontend unit tests**

Run: `cd frontend; npm test`
Expected: PASS across all suites including `hlsQuality.test.mjs`.

- [ ] **Step 5: Commit**

```powershell
git add frontend/lib/hlsQuality.js frontend/lib/__tests__/hlsQuality.test.mjs
git commit -m "feat(player): add width-aware HLS quality classification and selection helpers"
```

---

### Task 2: Integrate `hlsQuality` into `/watch/[slug]` & `/series/[slug]` + Full Verification

**Files:**
- Modify: `frontend/app/watch/[slug]/page.js`
- Modify: `frontend/app/series/[slug]/page.js`

**Interfaces:**
- Consumes: `classifyResolution`, `pickHighestQualityLevelIndex`, `getSortedQualityLevels`, `formatLevelMenuLabel` from `@/lib/hlsQuality`

- [ ] **Step 1: Update `frontend/app/watch/[slug]/page.js`**

- Import `{ classifyResolution, pickHighestQualityLevelIndex, getSortedQualityLevels, formatLevelMenuLabel }` from `@/lib/hlsQuality`.
- Replace `activeHeight` state with `const [activeResolution, setActiveResolution] = useState(null);` (`{ width, height } | null`), resetting to `null` when retrying or starting a new stream load.
- In `MANIFEST_PARSED`:
  - `const maxLevelIdx = pickHighestQualityLevelIndex(foundLevels);`
  - If `maxLevelIdx >= 0`, set `hls.currentLevel = maxLevelIdx`, `hls.loadLevel = maxLevelIdx`, `setCurrentLevel(maxLevelIdx)`, and if `foundLevels[maxLevelIdx]?.width > 0 || foundLevels[maxLevelIdx]?.height > 0`, set `activeResolution` from that level (otherwise wait for actual `<video>` dimensions instead of faking `1080`).
- In `LEVEL_SWITCHED`: update `activeResolution` when `lvl?.width > 0 || lvl?.height > 0`.
- In `handleLoadedMetadata` & `handleVideoResize`: update `activeResolution` with `{ width: videoRef.current.videoWidth, height: videoRef.current.videoHeight }` when `videoHeight > 0 || videoWidth > 0`.
- Remove the inline `getLevelLabel` function; compute `const activeQualityInfo = classifyResolution(activeResolution?.width, activeResolution?.height);` and render `activeQualityInfo?.badgeLabel` in the top-left badge and `Otomatis (...)` in Settings, and use `getSortedQualityLevels(levels)` + `formatLevelMenuLabel(...)` in the Quality submenu.

- [ ] **Step 2: Update `frontend/app/series/[slug]/page.js`**

- Import `{ classifyResolution, pickHighestQualityLevelIndex }` from `@/lib/hlsQuality`.
- Replace `activeHeight` state with `const [activeResolution, setActiveResolution] = useState(null);` (resetting to `null` in `handlePlayEpisode`).
- Update `MANIFEST_PARSED` to use `pickHighestQualityLevelIndex(foundLevels)`, `LEVEL_SWITCHED` to update `activeResolution` from `hls.levels[data.level]`, and `handleLoadedMetadata` + `<video onResize={...}>` to update `activeResolution` from `videoWidth` / `videoHeight`.
- Render `classifyResolution(activeResolution?.width, activeResolution?.height)?.badgeLabel` in the episode player header bar.

- [ ] **Step 3: Full Verification**

Run:
```powershell
cd frontend; npm test
cd frontend; npx next lint
cd frontend; npm run build
```
Expected: All tests PASS, 0 lint warnings/errors, all 22 routes build cleanly.

- [ ] **Step 4: Commit**

```powershell
git add "frontend/app/watch/[slug]/page.js" "frontend/app/series/[slug]/page.js"
git commit -m "fix(player): detect widescreen 1080p and sync quality labels across film and series"
```
