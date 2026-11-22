# CONTINUE.md — Project Guide

> **Status: IMPLEMENTED.** The Go streaming application is fully scaffolded and integrated with
> Next.js frontend. Backend APIs are complete, frontend has auth, catalog, search, watchlist,
> and video player features. Database schema is defined. Ready for data seeding and testing.

---

## 1. Project Overview

**Purpose.** A self-hosted movie/streaming web application ("film app") built in Go, offering a
catalog of movies with detail pages, search, a video player, and user accounts (watchlist /
favorites). Content is assumed to be **licensed, public-domain, or self-produced** — this
project is not intended to distribute copyrighted material without rights.

**Key technologies (planned).**

| Layer | Choice |
| --- | --- |
| Language | Go 1.22+ (module layout, `internal/`) |
| HTTP | `net/http` + `chi`, or **Gin** 1.12.x (both supported by the clean-code packs) |
| Database | PostgreSQL via `pgx`/`sqlc`, or SQLite for local dev |
| Templates | `html/template` (server-rendered) |
| Video | External hosting (Cloudflare Stream / Mux / S3 + CDN) — never serve large video from the app server |
| Auth | JWT (`golang-jwt/jwt`) + `bcrypt` |
| Deploy | Single Go binary behind Caddy/Nginx, or Docker |

**High-level architecture.** Clean architecture with the Dependency Rule: domain at the center,
application services next, then adapters (HTTP handlers, repositories), composed in `cmd/`.

```
cmd/app/main.go        → composition root (read config, build deps, start server)
internal/domain/       → entities + domain rules (no net/http, no DB)
internal/service/      → application use cases, declares ports (small interfaces)
internal/repository/   → data-access adapters (SQL lives here)
internal/handler/      → HTTP adapters (Gin/chi handlers); framework types stop here
internal/middleware/   → cross-cutting request concerns
web/templates/         → HTML templates
web/static/            → CSS/JS/images
migrations/            → SQL migrations
```

---

## 2. Getting Started

**Prerequisites.**
- Go 1.22 or newer (`go version`)
- `golangci-lint` v2 (`golangci-lint version`)
- A database: PostgreSQL (prod) or SQLite (dev)
- Optional: Docker, Caddy/Nginx for production

**Installation [needs verification — no code yet].**
```shell
git clone <repo-url> film-app
cd film-app
go mod download
cp .env.example .env        # set DB URL, JWT secret, etc.
go run ./cmd/app            # starts server on :8080
```

**Basic usage.** Open `http://localhost:8080` for the catalog, `/film/{slug}` for a detail page,
`/watch/{slug}` for the player, `/search?q=...` for search.

**Running tests.**
```shell
go test ./...
go test -race ./...         # required whenever concurrency/shared state is involved
gofmt -l . ; goimports -l .  # CI gates: a file these would change is a failing check
go vet ./...
golangci-lint run
```

---

## 3. Project Structure

| Path | Purpose |
| --- | --- |
| `cmd/app/main.go` | Composition root. Reads config, constructs adapters, injects them, starts the server. **No business rules.** |
| `internal/domain/` | Entities (`Film`, `User`, `Genre`, `Watchlist`) and pure domain rules. Imports nothing framework/DB. |
| `internal/service/` | Use cases. Consumes small interfaces (ports) declared next to the consumer. |
| `internal/repository/` | Data access (SQL). Implements the service-declared ports. |
| `internal/handler/` | HTTP handlers. One file per resource. `*gin.Context`/`*http.Request` never crosses inward. |
| `internal/middleware/` | Auth, logging, CORS, recovery — as middleware factories. |
| `web/templates/`, `web/static/` | Server-rendered templates and static assets. |
| `migrations/` | Versioned SQL migrations. |
| `.continue/` | Continue configuration, instructions, and this guide (`.continue/rules/`). |
| `skills/` | Vendored Continue skill packs (do not edit; installer-owned). |

**Key config files.**
- `go.mod` / `go.sum` — module and dependency pinning **[needs verification]**
- `.golangci.yml` (`version: "2"`) — linter config: `gocyclo`/`gocognit`, `funlen`, `errcheck`, `revive`, `depguard`
- `.go-arch-lint.yml` — enforces declared layer boundaries by import path
- `.env` — secrets (DB URL, JWT secret); never committed

---

## 4. Development Workflow

**Coding standards.** The governing rules are the installed clean-code instruction block
(`.continue/instructions/clean-code.instructions.md`) plus the language/framework packs:
- Go: `skills/clean-code/references/languages/go.md`
- Gin/Beego: `skills/clean-code/references/frameworks/gin-beego.md`

Highlights:
- MixedCaps naming; no `util`/`common`/`base` packages; no stutter (`user.New`, not `user.NewUser`).
- Return early; wrap errors with `%w`; compare with `errors.Is`/`errors.As`; never swallow errors.
- Accept interfaces, return concrete types; declare interfaces at the consumer.
- Table-driven tests with `t.Run`; `t.Helper()` in helpers; `-race` for concurrent code.
- Framework objects (`*gin.Context`, `net/http` types) stop at the handler layer.

**Testing approach.** Unit tests beside the file under test (`<name>_test.go`). Handlers tested via
`net/http/httptest`. Service/repository tests import no framework. Never weaken/skip/delete failing
tests.

**Build & deploy.**
```shell
go build -o bin/server ./cmd/app
# Docker
docker build -t film-app .
docker run -p 8080:8080 --env-file .env film-app
```
Production: run the binary under systemd or Docker behind Caddy (auto-TLS) or Nginx. Store video in
object storage/CDN, not on the app host.

**Contribution guidelines.** Follow the Operating Loop: frame → read → place → surgical edit →
verify → review diff. Record lasting decisions in `.clean/decisions.md` (if present). Report
verification honestly — commands run, results, and what was *not* run.

---

## 5. Key Concepts

- **Domain vs. adapters.** Domain/application code is framework- and database-agnostic; adapters
  (HTTP, SQL) depend inward, never the reverse.
- **Ports & adapters.** A port is a small interface declared by its consumer (e.g. a
  `FilmRepository` interface in the service package); the repository package implements it.
- **Composition root.** `cmd/app/main.go` is the only place concrete adapters are constructed and
  wired.
- **Slug.** URL-stable identifier for a film (`/film/{slug}`), distinct from the numeric ID.
- **Watchlist.** Per-user list of saved films.
- **Streaming vs. serving.** The app serves HTML/API; video bytes are delivered by a streaming
  provider/CDN via signed URLs.

**Design patterns in use.** Dependency Injection (manual, in `main`), Repository, and Ports &
Adapters (hexagonal). Keep the component graph acyclic.

---

## 6. Common Tasks

**Add a new entity/feature (e.g. "collections").**
1. Define the domain type + rules in `internal/domain/`.
2. Add the use case in `internal/service/`, declaring any port (small interface) it needs.
3. Implement the port in `internal/repository/` (SQL stays here).
4. Add an HTTP handler in `internal/handler/` and register the route.
5. Wire dependencies in `cmd/app/main.go`.
6. Add tests; run `go test ./...`, `go vet ./...`, `golangci-lint run`.

**Add a route.**
Register it on the router (`r.GET`, `r.Group`, etc.) — never a hand-written switch on the path.

**Add a migration.**
Add a new versioned file under `migrations/`; never edit an applied migration. Run the migration
tool **[needs verification]**.

**Handle a request body.**
Bind and validate (`c.ShouldBindJSON` / `ShouldBind`), check the error *before* using any field, and
propagate `c.Request.Context()` downstream.

---

## 7. Troubleshooting

- **`gofmt`/`goimports` failing in CI.** Run them locally; a file either would change is a failing
  check, not a style nit.
- **Layer boundary violated.** Run `go-arch-lint` / the clean-code `check_boundaries.py`; ensure
  framework/DB types don't travel inward.
- **Flaky test touching goroutines.** Run with `-race`; treat a race as a bug, not noise.
- **Video won't play.** Verify the signed URL / CDN CORS; the app server should not stream large
  media itself.
- **Port already in use.** Change the listen port via config, or stop the conflicting process.

---

## 8. References

- Go language pack: `skills/clean-code/references/languages/go.md`
- Gin/Beego framework pack: `skills/clean-code/references/frameworks/gin-beego.md`
- Clean-code skill entry: `skills/clean-code/SKILL.md`
- Clean-code instructions (this workspace): `.continue/instructions/clean-code.instructions.md`
- Go docs: https://go.dev/doc/ ; Gin: https://gin-gonic.com/docs/ ; chi: https://github.com/go-chi/chi
- `golangci-lint` v2: https://golangci-lint.run/ ; `go-arch-lint`: https://github.com/fe3dback/go-arch-lint

---

> **Reminder.** Edit this file as the project takes shape, then commit it so your team shares the
> same context. Continue loads `.continue/rules/CONTINUE.md` automatically when working in this
> repository. For component-specific guidance, add additional `rules.md` files in subdirectories
> (e.g. `internal/service/rules.md`).