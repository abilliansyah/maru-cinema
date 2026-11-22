# Database Migrations

Versioned SQL migrations for the film streaming API (MySQL 8).

## Naming

`NNNN_description.sql`, zero-padded, applied in ascending order. Never edit a migration
that has already been applied to a shared database — add a new one instead.

## Applying

Local development (credentials used in this project):

```shell
mysql -h 127.0.0.1 -P 3306 -u root < migrations/0001_init.sql
```

The script creates the `film_api` database if it does not exist, then the tables.

## Connection string

The Go application reads `MYSQL_DSN`. For the local database above:

```
MYSQL_DSN=root:@tcp(127.0.0.1:3306)/film_api?parseTime=true&charset=utf8mb4&loc=Local
```

Note the empty password between `root:` and `@`. `parseTime=true` is required so
`DATETIME` columns scan into Go `time.Time`.

## Tables

| Table | Purpose |
| --- | --- |
| `users` | Registered accounts. `email` is unique. |
| `films` | Catalog entries. `licensed` marks content cleared for distribution; FULLTEXT index on `(title, synopsis)` backs search. |
| `genres` | Film categories. |
| `film_genres` | Film ↔ genre join. |
| `watchlist_items` | One row per (user, film); the composite primary key enforces uniqueness. |

## Rolling back (development only)

```sql
DROP DATABASE film_api;
```

There is no production data yet; dropping is safe locally and must never be run against a
shared or production database.
