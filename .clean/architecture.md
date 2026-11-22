# Architecture

## What this system is for

A REST API for streaming films. It serves a catalog of films (with genres and metadata) and their
streaming locations, lets users search and browse, keeps per-user watchlists, and issues signed
playback URLs so video bytes are delivered by a CDN — never by this server. It also handles user
accounts: registration, login, and authentication. The server speaks JSON over HTTP to a
Tailwind-based frontend that is built and deployed separately.

## Layers

Declared innermost first. Default rule: a layer may depend on itself and any layer declared
**before** it, and on nothing declared after it.

- **domain** — Critical business rules and data, true even on paper. Entities: `Film`, `Genre`,
  `User`, `Watchlist`, `Session`. Rules such as "a slug is unique and URL-stable", "a watchlist holds
  at most one entry per film per user", "playback requires an authenticated owner". Depends on
  nothing: no HTTP, no SQL, no framework, no ORM types.
- **application** — Use cases. Orchestrates domain to satisfy one job: `RegisterUser`, `LoginUser`,
  `BrowseFilms`, `SearchFilms`, `GetFilm`, `AddToWatchlist`, `RemoveFromWatchlist`, `ListWatchlist`,
  `CreatePlaybackURL`. Owns the interfaces (ports) it needs from outside: `FilmRepository`,
  `UserRepository`, `WatchlistRepository`, `PasswordHasher`, `TokenIssuer`, `PlaybackSigner`, `Clock`.
- **adapter** — HTTP layer: handlers, request/response DTOs, JSON serialization, routing, middleware
  (auth, logging, CORS, recovery). Converts between HTTP shapes and the shapes the use cases need.
  Framework objects (`*gin.Context`, `http.Request`) stop here.
- **infrastructure** — MySQL repositories (all SQL lives here), bcrypt hasher, JWT issuer, CDN signed
  URL signer. Implements the ports declared inward.

```clean-architecture
layer domain         = internal/domain/**
layer application    = internal/service/**
layer adapter        = internal/handler/**, internal/middleware/**, internal/router/**
layer infrastructure = internal/repository/**, internal/auth/**, internal/stream/**, internal/config/**

namespace domain         = domain
namespace application    = service
namespace adapter        = handler, middleware, router
namespace infrastructure = repository, auth, stream, config
```

## Dependency rules in words

- Source dependencies point inward only. Nothing inner names anything outer — not a class, function,
  variable, annotation, or data format.
- The application layer declares the ports it needs; infrastructure implements them.
- Data crossing a boundary is a simple structure shaped for the inner side. MySQL rows, `sql.Rows`,
  and `*gin.Context` never travel inward.
- The component graph has no cycles.

## Decoupling mode

**Source level** — a single Go module, one address space, function calls. Shaped so a piece (e.g. the
streaming signer) *could* be extracted to a service later, not extracted until forced. Reversible.

## Deliberate exceptions

None yet.

## How to check

From the project root (skill installed under `skills/`):

```sh
python skills/clean-code/scripts/check_boundaries.py
python skills/clean-code/scripts/scan_repo.py
```

The rules above hold whether or not anything runs them.