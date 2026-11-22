# MARU Film & TV Series Streaming API Documentation

Base URL: `http://localhost:8080` (or configured `ADDR`)

---

## 1. Authentication

All protected endpoints require an `Authorization` header formatted as:
```http
Authorization: Bearer <jwt_token>
```

### 1.1 Register Account
- **Endpoint**: `POST /auth/register`
- **Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "secretpassword123",
    "display_name": "Cinema Fan"
  }
  ```
- **Response (201 Created)**:
  ```json
  {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
  ```
- **Error Codes**: `400 Bad Request`, `409 Conflict` (Email already taken).

### 1.2 Login
- **Endpoint**: `POST /auth/login`
- **Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "secretpassword123"
  }
  ```
- **Response (200 OK)**:
  ```json
  {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
  ```
- **Error Codes**: `401 Unauthorized` (Invalid credentials).

---

## 2. Films Catalog

### 2.1 List Films
- **Endpoint**: `GET /films`
- **Query Parameters**:
  - `limit` (int, default: 20)
  - `offset` (int, default: 0)
  - `genre` (string, genre slug)
  - `year` / `year_from` / `year_to` (int)
- **Response Header**: `X-Total-Count: <total_matching_films>`
- **Response (200 OK)**:
  ```json
  [
    {
      "slug": "inception-2010",
      "title": "Inception",
      "synopsis": "A thief who steals corporate secrets...",
      "poster_url": "https://image.tmdb.org/t/p/w500/...",
      "trailer_url": "https://www.youtube.com/watch?v=...",
      "release_year": 2010,
      "runtime_min": 148,
      "vote_average": 8.8,
      "genres": ["Action", "Sci-Fi"],
      "licensed": true
    }
  ]
  ```

### 2.2 Film Details
- **Endpoint**: `GET /films/{slug}`
- **Response (200 OK)**: Returns film object matching shape above.
- **Error Codes**: `404 Not Found`.

### 2.3 Search Films
- **Endpoint**: `GET /search?q={query}&limit=20`
- **Response (200 OK)**: List of matching films ranked by title relevance.

### 2.4 Film Playback
- **Endpoint**: `GET /films/{slug}/playback`
- **Response (200 OK)**:
  ```json
  {
    "url": "https://direct-stream-url.m3u8",
    "subtitles": [
      {
        "label": "Indonesian",
        "lang": "id",
        "src": "https://.../sub-id.vtt",
        "default": true
      }
    ]
  }
  ```

---

## 3. TV Series

### 3.1 List TV Series
- **Endpoint**: `GET /series`
- **Query Parameters**: `limit`, `offset`, `page`, `genre`, `q`, `year`
- **Response Header**: `X-Total-Count: <total_count>`
- **Response (200 OK)**: Array of series with seasons count and air year.

### 3.2 Series Details
- **Endpoint**: `GET /series/{slug}`
- **Response (200 OK)**: Detailed series entity including all seasons and episodes.

### 3.3 Season Episodes
- **Endpoint**: `GET /series/{slug}/seasons/{season_number}`
- **Response (200 OK)**: Array of episodes for the requested season.

### 3.4 Episode Playback
- **Endpoint**: `GET /series/{slug}/seasons/{season_number}/episodes/{episode_number}/playback`
- **Response (200 OK)**: Playback info with stream URL and subtitles for that episode.

---

## 4. User Watchlist (Protected)

Requires `Authorization: Bearer <token>`.

### 4.1 Get Watchlist
- **Endpoint**: `GET /watchlist`
- **Response (200 OK)**: List of films in the authenticated user's watchlist.

### 4.2 Add to Watchlist
- **Endpoint**: `POST /watchlist/{film_slug}`
- **Response (201 Created)**: `{"success": true}`

### 4.3 Remove from Watchlist
- **Endpoint**: `DELETE /watchlist/{film_slug}`
- **Response (200 OK)**: `{"success": true}`

---

## 5. Administration (Protected)

Requires `X-Admin-Key: <ADMIN_KEY>` or `Authorization: Bearer <ADMIN_KEY>`.

### 5.1 Set Premium IDLIX Cookies
- **Endpoint**: `POST /admin/idlix-cookies`
- **Body**: `{"cookies": "session=abc; token=xyz"}`
- **Response (200 OK)**: `{"success": true, "message": "IDLIX Premium cookies configured."}`

### 5.2 Get Mirrors Health
- **Endpoint**: `GET /admin/idlix-mirrors`
- **Response (200 OK)**: Health status and latency for all IDLIX mirror candidates.

### 5.3 Discover Mirrors
- **Endpoint**: `POST /admin/idlix-mirrors/discover`
- **Response (200 OK)**: Forces healthcheck cycle and selects fastest mirror.

### 5.4 Set Active Mirror
- **Endpoint**: `POST /admin/idlix-mirrors/set`
- **Body**: `{"mirror": "https://tv2.idlixku.com"}`
- **Response (200 OK)**: `{"success": true, "active_mirror": "https://tv2.idlixku.com"}`

---

## 6. Health & Monitoring

### 6.1 Health Check
- **Endpoint**: `GET /healthz`
- **Response (200 OK)**:
  ```json
  {
    "status": "healthy",
    "database": "connected"
  }
  ```
- **Response (503 Service Unavailable)**:
  ```json
  {
    "status": "degraded",
    "database": "unreachable"
  }
  ```
