# Backend & Database Full Optimization Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Eliminate database full-table scans, redundant indexes, and N+1 queries, and harden Go backend logic (catalog `licensed` filtering, HTTP/resolver timeouts & context propagation, resolver cache eviction, and error status mapping).

**Architecture:** We add an idempotent MySQL index optimization migration (`0008_optimize_indexes`), upgrade `FilmStore` and `SeriesStore` queries (`FULLTEXT` search, `licensed = 1` consistency, batch episode loading & batch episode saving, batch series genre loading), and harden `idlix.Resolver`, `SeriesHandler`, `CatalogHandler`, and `cmd/api/main.go`.

**Tech Stack:** Go 1.22+ (Chi, `database/sql`, `sqlmock`, `slog`), MySQL 8.0.

**Spec:** `docs/superpowers/specs/2026-12-06-backend-db-full-optimization-audit.md`

---

## Global Constraints

- Preserve Clean Architecture boundaries: `domain` has no external imports; `service` only depends on `domain` and ports in `internal/service/ports.go`.
- MySQL migration `0008_optimize_indexes.up.sql` must be safe on existing databases (check `INFORMATION_SCHEMA.STATISTICS` or use idempotent prepared SQL / `DROP INDEX` safely if an index does not exist on older DBs).
- Do not break existing HTTP response JSON shapes for `/films`, `/search`, `/series`, `/series/{slug}`, `/series/{slug}/seasons/{season}`, or `/playback`.
- All Go tests (`go test -race -count=1 ./...`) and `go vet ./...` must pass with exit code `0`.

## Review Focus

- **Idempotency of `0008_optimize_indexes.up.sql`:** Local MySQL DBs created by older `0001_init.sql` vs `000001_init_schema.up.sql` may not have all 4 redundant indexes (`idx_users_email`, etc.); dropping a missing index directly would fail `cmd/migrate` unless guarded via `INFORMATION_SCHEMA` or stored procedure/prepared statements.
- **Short search queries (1–2 characters like `"ad"`):** MySQL InnoDB `FULLTEXT` default `innodb_ft_min_token_size` is `3`, so queries `< 3` chars MUST use prefix `LIKE` (`title LIKE 'ad%'`) instead of `MATCH ... AGAINST` so autocomplete still returns results.
- **Special characters in `FULLTEXT BOOLEAN MODE` (`+`, `-`, `*`, `@`, `(`, `)`, `"`, `<`, `>`, `~`):** Must be stripped/sanitized before building the `BOOLEAN MODE` query string so MySQL never returns a syntax error `1064`.
- **Empty episode slice in `SaveEpisodesBatch`:** Must return `nil` immediately without executing invalid SQL.
- **Context cancellation in `SeriesHandler.playback`:** Propagating `r.Context()` to `ResolveEpisodeStream` must still respect a 45s upper bound (`context.WithTimeout(ctx, 45*time.Second)`).

---

### Task 1: MySQL Index Optimization Migration (`0008_optimize_indexes`)

**Files:**
- Create: `migrations/0008_optimize_indexes.up.sql`
- Create: `migrations/0008_optimize_indexes.down.sql`

- [ ] **Step 1: Write idempotent `migrations/0008_optimize_indexes.up.sql` and `.down.sql`**

Use safe dynamic SQL (`SELECT COUNT(*) INTO @exists FROM information_schema.statistics WHERE table_schema = DATABASE() ... PREPARE / EXECUTE`) so the migration cleanly:
- Drops redundant indexes if present: `users.idx_users_email`, `genres.idx_genres_slug`, `films.idx_films_slug`, `series.idx_series_slug`.
- Adds if missing:
  - `FULLTEXT INDEX ft_films_search (title, synopsis)` on `films`
  - `FULLTEXT INDEX ft_series_title (title, original_title)` on `series`
  - `INDEX idx_films_catalog (licensed, release_year, published_at)` on `films`
  - `INDEX idx_series_catalog (licensed, first_air_year, published_at)` on `series`
  - `INDEX idx_fg_genre_film (genre_id, film_id)` on `film_genres`
  - `INDEX idx_sg_genre_series (genre_id, series_id)` on `series_genres`
  - `INDEX idx_watchlist_user_added (user_id, added_at)` on `watchlist_items`
- Write matching `0008_optimize_indexes.down.sql`.

- [ ] **Step 2: Apply migration and verify on local MySQL**

Run: `go run ./cmd/migrate`
Expected: `0008_optimize_indexes.up.sql` applied with exit code `0`.

- [ ] **Step 3: Commit**

```bash
git add migrations/0008_optimize_indexes.up.sql migrations/0008_optimize_indexes.down.sql
git commit -m "perf(db): add FULLTEXT, composite catalog, reverse genre indexes and drop redundant indexes"
```

---

### Task 2: `FilmStore` Optimization (`licensed = 1` Filter & `FULLTEXT` Search)

**Files:**
- Modify: `internal/repository/film.go`
- Modify: `internal/repository/film_test.go`

**Interfaces:**
- Preserves `service.FilmRepository` (`BySlug`, `ByID`, `List`, `Count`, `Search`).

- [ ] **Step 1: Update & add failing tests in `internal/repository/film_test.go`**

- Update `TestFilmStore_List` to expect `f.licensed = 1 AND f.published_at <= NOW()` in the `WHERE` clause.
- Add `TestFilmStore_Search` covering:
  1. Short query (`"ad"`, `< 3` chars): uses prefix `LIKE` with `licensed = 1 AND published_at <= NOW()`.
  2. Standard query (`"inception"`, `>= 3` chars): uses `MATCH(title, synopsis) AGAINST(? IN BOOLEAN MODE)` with sanitized boolean token `+inception*` and `licensed = 1 AND published_at <= NOW()`.
  3. Special characters (`"spider-man + (2024)"`): safely sanitized without boolean syntax breakage.

- [ ] **Step 2: Run test to verify failure**

Run: `go test ./internal/repository -run TestFilmStore -v`
Expected: FAIL.

- [ ] **Step 3: Implement changes in `internal/repository/film.go`**

- Add `f.licensed = 1` and `f.published_at <= NOW()` as baseline conditions in `buildFilmFilterClauses`.
- Add helper `buildFulltextBooleanQuery(q string) string` stripping MySQL boolean operators (`+-<>()~*"@`) and forming `+word*` tokens.
- Update `FilmStore.Search` to use `FULLTEXT` (`MATCH(title, synopsis) AGAINST(? IN BOOLEAN MODE)`) when `len(trimmed) >= 3` and boolean tokens are non-empty, falling back to prefix `LIKE` for 1–2 char queries, removing unnecessary `LOWER(...)`.

- [ ] **Step 4: Run tests and verify pass**

Run: `go test ./internal/repository -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/repository/film.go internal/repository/film_test.go
git commit -m "perf(films): enforce licensed filter and use FULLTEXT search in FilmStore"
```

---

### Task 3: `SeriesStore` & `SeriesService` N+1 Elimination, Batch Insert, & Batch Genres

**Files:**
- Modify: `internal/service/ports.go`
- Modify: `internal/service/series.go`
- Modify: `internal/repository/series.go`
- Modify: `internal/repository/series_test.go`
- Modify: `internal/domain/series.go` (add `ErrSeasonNotFound`)

**Interfaces:**
- Produces on `service.SeriesRepository`:
  - `GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error)`
  - `SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, episodes []domain.Episode) error`
- Produces in `internal/domain/series.go`:
  - `var ErrSeasonNotFound = errors.New("season not found")`

- [ ] **Step 1: Add failing tests in `internal/repository/series_test.go`**

- Test `GetEpisodesBySeriesID` returning episodes across seasons in 1 query.
- Test `SaveEpisodesBatch` executing a single multi-row `INSERT ... ON DUPLICATE KEY UPDATE` inside a transaction (and no-op on empty slice).
- Test `SeriesStore.List` batch-loading genres via `loadGenresForSeries` and using `FULLTEXT` for `filter.Query` when `>= 3` chars.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/repository -run TestSeriesStore -v`
Expected: FAIL.

- [ ] **Step 3: Implement `ErrSeasonNotFound`, `SeriesRepository` methods, `SeriesStore`, and `SeriesService`**

- In `internal/service/series.go`:
  - Update `BySlug` to call `GetEpisodesBySeriesID(ctx, ser.ID)` ONCE, group episodes by `SeasonID`, and only call `fetchAndPersistSeasonEpisodes` if season 1 has 0 episodes.
  - Update `SeasonEpisodes` to return `domain.ErrSeasonNotFound` when `targetSeason == nil`.
  - Update `fetchAndPersistSeasonEpisodes` to call `SaveEpisodesBatch` instead of looping `SaveEpisode`.
- In `internal/repository/series.go`:
  - Implement `GetEpisodesBySeriesID`, `SaveEpisodesBatch`, and `loadGenresForSeries` (called in `SeriesStore.List`).
  - Use `MATCH(s.title, s.original_title) AGAINST(? IN BOOLEAN MODE)` in `buildSeriesListQuery` for queries `>= 3` chars (prefix `LIKE` for `< 3` chars).
- Update any mock `SeriesRepository` in `internal/service/*_test.go` or `internal/router/*_test.go` if needed so all packages compile.

- [ ] **Step 4: Run tests across all packages**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/domain/series.go internal/service/ports.go internal/service/series.go internal/repository/series.go internal/repository/series_test.go
git commit -m "perf(series): eliminate N+1 episode queries, batch save episodes, and batch load series genres"
```

---

### Task 4: Backend Logic Hardening (Cache Eviction, Timeouts & Context Propagation, Error Mapping)

**Files:**
- Modify: `internal/idlix/resolver.go`
- Create: `internal/idlix/resolver_test.go`
- Modify: `internal/handler/series.go`
- Modify: `internal/handler/catalog.go`
- Modify: `cmd/api/main.go`
- Modify: `internal/router/router_test.go` (if `SeriesPlaybackResolver` signature changes)

**Interfaces:**
- Updates `handler.SeriesPlaybackResolver`:
  - `ResolveEpisodeStream(ctx context.Context, seriesSlug string, seasonNum, episodeNum int, episodeID string) (domain.PlaybackInfo, error)`

- [ ] **Step 1: Write failing tests**

- In `internal/idlix/resolver_test.go`: test `pruneExpiredCache` evicts expired entries and caps cache size at `maxCacheEntries` (e.g. `1000`).
- In `internal/handler/` (or `admin_test.go` / `series_test.go`): test `SeriesHandler.seasonEpisodes` returns `404` on `domain.ErrSeasonNotFound` / `domain.ErrSeriesNotFound` and `500` with generic message (not raw internal error) on unexpected errors.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/idlix ./internal/handler -v`
Expected: FAIL.

- [ ] **Step 3: Implement hardening changes**

- `internal/idlix/resolver.go`: add `const maxCacheEntries = 1000` and `setCacheLocked(key string, entry idlixStreamEntry)` that prunes expired entries (and evicts oldest if over `maxCacheEntries`), used in both `ResolveIDLIXStream` and `ResolveIDLIXEpisodeStream`.
- `internal/handler/series.go`:
  - Update `SeriesPlaybackResolver` to accept `ctx context.Context`, pass `r.Context()` from `h.playback`.
  - In `seasonEpisodes`, return `404` for `domain.ErrSeriesNotFound` / `domain.ErrSeasonNotFound`; log unexpected errors via `slog.Error` and return generic `"could not load season episodes"` with `500`.
  - In `SeriesHandler.list` and `CatalogHandler.list`, log `slog.Warn` if `Count` fails instead of silently ignoring.
- `cmd/api/main.go`:
  - Increase `srv.WriteTimeout` from `30 * time.Second` to `60 * time.Second`.
  - Update `seriesEpisodeResolver.ResolveEpisodeStream(ctx context.Context, ...)` to derive `context.WithTimeout(ctx, 45*time.Second)` from caller's `ctx`.

- [ ] **Step 4: Run full race-enabled Go test suite & vet**

Run: `go vet ./...; if ($LASTEXITCODE -eq 0) { go test -race -count=1 ./... }`
Expected: PASS across all packages with exit code `0`.

- [ ] **Step 5: Commit**

```bash
git add internal/idlix/resolver.go internal/idlix/resolver_test.go internal/handler/series.go internal/handler/catalog.go cmd/api/main.go
git commit -m "fix(backend): add resolver cache eviction, align WriteTimeout/context, and harden series error responses"
```
