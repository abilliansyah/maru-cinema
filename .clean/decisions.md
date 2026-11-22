# Decisions

## 2026-06-22 - Project purpose and legal scope

**Decision**: Build a self-hosted REST API for a film-streaming web app whose content is licensed,
public-domain, or self-produced only.

**Context**: The user referenced a streaming site as inspiration. Distributing copyrighted films
without rights is illegal and the project would be unhostable. Documented here so no later session
"optimizes" it back toward infringement.

**Alternatives**: An unlicensed clone (rejected: illegal, unhostable). A general media library
(rejected: scope creep).

**Consequences**: Metadata and playback URLs are first-class; content ingestion must support a
license/source field. Video is served by a CDN, not this server.

**Revisit if**: The project pivots to a private, rights-cleared catalog.

---

## 2026-06-22 - Stack: Go + MySQL + Tailwind

**Decision**: Go (net/http, REST) backend, MySQL 8 for storage, Tailwind CSS frontend built and
deployed separately.

**Context**: User's chosen stack.

**Alternatives**: Postgres (rejected: user chose MySQL); server-rendered html/template vs SPA
(resolved: REST API + separate frontend, per the request for a REST API).

**Consequences**: The backend exposes JSON only and sets no templates. CORS middleware is required.
MySQL specifics (utf8mb4, `AUTO_INCREMENT`, `TINYINT(1)` booleans) are confined to the repository
layer.

**Revisit if**: Read scale demands a document store or search engine.

---

## 2026-06-22 - Declared layers (clean architecture)

**Decision**: Declare four layers — domain, application, adapter, infrastructure — enforced by
`.clean/architecture.md` and `check_boundaries.py`.

**Context**: Real business rules exist (watchlist uniqueness, auth, playback authorization), so the
Dependency Rule is worth enforcing.

**Alternatives**: Undeclared/layered-by-framework (rejected: the domain would leak HTTP and SQL
types).

**Consequences**: Ports are declared in the application layer, implemented in infrastructure; wiring
lives only in `cmd/api/main.go`.

**Revisit if**: The project shrinks to a prototype where the ceremony costs more than it saves.

---

## 2026-06-22 - HTTP framework: chi

**Decision**: Use `github.com/go-chi/chi/v5` over Gin.

**Context**: chi is `net/http`-native, so handlers take plain `http.ResponseWriter`/`*http.Request`,
keeping framework leakage minimal and mirroring standard middleware. The Go and Gin packs both
apply cleanly.

**Alternatives**: Gin (viable, but its `*gin.Context` is a larger surface to keep out of inner
layers); stdlib only (workable, but chi adds routing groups param handling for free).

**Consequences**: Middleware are standard `func(http.Handler) http.Handler`. If the team strongly
prefers Gin later, only the adapter layer changes.

**Revisit if**: The team standardizes on Gin across projects.

---

## 2026-11-11 - JWT authentication: stateless, 24-hour TTL

**Decision**: JWT tokens are stateless (no refresh mechanism yet), signed with HS256, carrying user ID in the sub claim, valid for 24 hours.

**Context**: Open question #2 from the plan — user asked to implement registration/login first; refresh tokens deferred.

**Alternatives**: Refresh tokens with revocation (rejected: adds complexity, table, and extra endpoints). Session-based auth (rejected: doesn't scale horizontally).

**Consequences**: Tokens cannot be revoked before expiry. A stolen token is valid until it expires. Suitable for MVP; revisit when multi-device or logout is required.

**Revisit if**: Users report logout not working, or security audit requires revocation.

---

## 2026-11-11 - File corruption incidents during implementation

**Decision**: Record that auth.go, catalog.go, and watchlist.go were corrupted (string literals not terminated, wrong content) during the implementation session, and were repaired before final verification.

**Context**: Tool issues caused several files to be created with stray quote/backtick characters or wrong content. All were detected during go build and fixed.

**Consequences**: No lasting impact — all files verified clean via go build, go vet, gofmt. Noted here so future sessions know these files were once unstable.

**Revisit if**: n/a (incidents resolved).

---

## 2026-11-23 - Domain entity JSON tags pragmatic acceptance (M4)

**Decision**: Accept `json:"..."` struct tags directly on domain entities (`Film`, `Series`, `Genre`, `User`, `WatchlistItem`) as a pragmatic convention.

**Context**: Finding M4 from Audit 2. In strict Clean Architecture, domain entities should be free of external serialization concerns. However, in Go, embedding struct tags avoids maintaining duplicate DTO representations for purely read-heavy models when internal representation matches the API contract.

**Alternatives**: 
- Create separate DTO models for every domain entity read (rejected: excessive boilerplate for 1:1 data mappings).
- Implement custom `MarshalJSON` on every entity (rejected: harder to maintain, runtime reflection overhead).

**Consequences**: Domain definitions contain struct tags. Handlers and services can directly serialize domain models when appropriate. Where read models diverge, dedicated DTOs (e.g. `FilmView`, `dto.RegisterRequest`) are already used.

**Revisit if**: API response formats diverge substantially from core domain state or serialization leaks private domain invariants.

---

## 2026-11-23 - Repository layer imports application filter types (M2)

**Decision**: Allow `internal/repository` adapters to import query filter structs defined in `internal/service` (`service.FilmFilter`, `service.SeriesFilter`).

**Context**: Finding M2 from Audit 2. The repository implements the `FilmRepository` port defined in `internal/service/ports.go`. In Clean Architecture, the adapter (outer layer) implements the application port (inner layer); depending on the port's input parameter types adheres to the Dependency Rule (dependencies point inward).

**Alternatives**:
- Move filter structs to `internal/domain` (rejected: query filtering and pagination are application use-case parameters, not core domain enterprise logic).
- Create a separate `internal/types` or `internal/filter` package (rejected: unnecessary package proliferation).

**Consequences**: `internal/repository` depends on `internal/service` for port argument types. The dependency arrow remains strictly inward (Adapter -> Application).

**Revisit if**: Distinct application ports require contradictory filter structures or cyclic imports occur.

---

## 2026-11-23 - Authentication required for playback endpoints (C3)

**Decision**: All film and series playback endpoints (`/films/{slug}/playback`, `/series/{slug}/seasons/{season}/episodes/{episode}/playback`) must require authentication via the `RequireAuth` middleware.

**Context**: Finding C3 from Audit 2. Playback routes were previously grouped under the public catalog routes, allowing anonymous access to CDN streaming URLs and bypassing business authorization (`IsPlayable` checks).

**Alternatives**:
- Keep public and apply strict rate limiting (rejected: fails business and licensing requirements).
- Require API key header (rejected: inconsistent with platform user JWT authentication).

**Consequences**: Frontend must send a valid `Authorization: Bearer <token>` header to request stream playback URLs. Unauthenticated users receive HTTP 401 Unauthorized.

**Revisit if**: Platform introduces public trailer or free preview playback features.

---

## 2026-11-23 - Standardizing structured logging with log/slog (H3)

**Decision**: Adopt Go standard library `log/slog` across the backend, replacing standard `log.Printf` and `log.Println`.

**Context**: Finding H3 from Audit 2. Current logging uses unstructured print calls without severity levels, structured attributes, or request correlation IDs, impeding production incident diagnosis.

**Alternatives**:
- Third-party loggers such as `uber-go/zap` or `rs/zerolog` (rejected: `log/slog` is standard library in Go 1.21+, avoiding external dependencies while providing high performance).

**Consequences**: Logs output JSON format in production environments and text format in local development. HTTP requests can carry contextual trace attributes.

**Revisit if**: Performance profiling shows logging is an active allocation bottleneck.

---

## 2026-11-23 - Session security: transition to httpOnly cookies (C2)

**Decision**: Plan migration of client authentication from `localStorage` bearer token to `httpOnly`, `SameSite=Strict` cookies in a dedicated auth refactor.

**Context**: Finding C2 from Audit 2. Storing JWTs in browser `localStorage` exposes tokens to theft via any Cross-Site Scripting (XSS) flaw.

**Alternatives**:
- In-memory token storage with refresh token rotation (viable, but complex SSR synchronization in Next.js).
- Remain on `localStorage` with CSP hardening (rejected: insufficient defense against token exfiltration).

**Consequences**: Backend will issue `Set-Cookie` with `HttpOnly; Secure; SameSite=Strict; Path=/`. CORS middleware must set `Access-Control-Allow-Credentials: true`. Frontend API client will rely on browser-managed cookies for credentials.

**Revisit if**: Starting the dedicated frontend/backend session security refactor.
