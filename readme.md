# golang-base

A starter REST API in Go with authentication, role-based permissions, migrations and Docker already wired up, so a new project can start from working building blocks instead of an empty `main.go`.

## Features

- **HTTP:** [Gin](https://gin-gonic.com/) with a consistent JSON response envelope, request IDs, request logging, security headers, CORS and per-route rate limiting
- **Database:** [GORM](https://gorm.io/) on **PostgreSQL or MySQL** (pick one per deployment), connection pool settings and a `/health` endpoint that pings the database
- **Auth:** JWT access + refresh tokens in `HttpOnly` cookies, refresh-token rotation, and token revocation on logout or password change
- **RBAC:** users have a role, roles have permissions, and every protected route checks its permission (`RequirePermission`)
- **Migrations:** [goose](https://github.com/pressly/goose) SQL migrations, embedded in the binary, with a separate folder per database
- **Seeder:** creates the permission catalog, the `Admin` role (always holds every permission) and the first admin user
- **Docker:** multi-stage image (one image with `server`, `migrations` and `seeder`) and a Compose stack that runs db → migrate → seed → api in order
- **Tests:** table-driven handler tests with fake services, plus unit tests for the helpers

## Quick start (Docker)

Requirements: Docker with Compose.

1. Clone the repository:

   ```bash
   git clone https://github.com/Justcallmesu/golang-base.git
   cd golang-base
   ```

2. Create your `.env` and fill in the empty values:

   ```bash
   cp .env.example .env
   ```

   | Variable | What to put |
   |---|---|
   | `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET` | Two different long random strings, e.g. the output of `openssl rand -hex 32` |
   | `COOKIE_ACCESS_TOKEN`, `COOKIE_REFRESH_TOKEN` | Cookie names, e.g. `access_token` and `refresh_token` |
   | `SEED_ADMIN_PASSWORD` | The password of the first admin user. Required unless `APP_ENV=development` |
   | `DB_USER`, `DB_PASSWORD` | Only needed when running **without** Docker. Compose sets them for you |

3. Start everything:

   ```bash
   docker compose up --build
   ```

   Compose starts Postgres, runs the migrations, runs the seeder, and then starts the API. Once `migrate` and `seed` have exited with code 0, the API is up:

   ```bash
   curl localhost:8080/health
   ```

4. Log in as the seeded admin (username `admin`, password from `SEED_ADMIN_PASSWORD`):

   ```bash
   curl -i -c cookies.txt -X POST localhost:8080/api/v1/auth/login \
     -H 'Content-Type: application/json' \
     -d '{"username":"admin","password":"<SEED_ADMIN_PASSWORD>"}'
   curl -b cookies.txt localhost:8080/api/v1/auth/me
   ```

To stop: `docker compose down`. Add `-v` only if you also want to **delete the database volume**.

## Local development (without Docker)

Requirements: Go (see the `go` line in `go.mod`), a running PostgreSQL or MySQL, and optionally [air](https://github.com/air-verse/air), [goose](https://github.com/pressly/goose) and [golangci-lint](https://golangci-lint.run/).

1. In `.env`, point `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` and `DB_TYPE` (`postgres` or `mysql`) at your database.
2. Create the tables and the admin user:

   ```bash
   make migrate
   make seed
   ```

3. Run the server:

   ```bash
   make dev   # with live reload (air)
   make run   # build to ./bin/server and run it
   ```

| Command | What it does |
|---|---|
| `make test` | Run all tests |
| `make cover` | Run the tests and open the coverage report |
| `make lint` | Run golangci-lint |
| `make build` | Build `./bin/server` |

## Migrations

Migrations are plain SQL files in `internal/database/migrations/<postgres|mysql>/`. They are embedded in the binary, so the production image needs no extra files.

```bash
make migrate                                  # apply all pending migrations (same as cmd=up)
make migrate cmd=status                       # show which migrations are applied
make migrate cmd=down                         # roll back the last migration
make migrate cmd=redo                         # roll back the last migration and apply it again
make migrate cmd=up-to args=20261203080917    # apply up to and including a version
make migrate cmd=down-to args=20261203080917  # roll back down to a version
```

To add a migration:

```bash
make create name=add_phone_to_users db=postgres
```

This creates a timestamped file in that database's folder. Write the `-- +goose Up` and `-- +goose Down` sections by hand; `Down` must undo exactly what `Up` did. If your project supports both databases, create the matching file for the other one as well.

⚠️ `down` and `redo` on the first migration drop every table and all data. Use them on development databases only.

## Configuration

All configuration comes from environment variables, read once at startup into a typed config. See `.env.example` for the full list.

- **`APP_ENV`:** only the exact value `development` enables development mode (readable logs, request bodies in the log, localhost CORS defaults, non-`Secure` cookies). **Anything else is treated as production:** JSON logs, `Secure` cookies, and `CORS_ALLOWED_ORIGINS` and `SEED_ADMIN_PASSWORD` become required.
- **`.env` format:** one `KEY=value` per line, **no quotes and no comments after the value**. Put comments on their own line. `go run` tolerates inline comments, but `docker --env-file` and Compose pass the value through literally, so `20 # minutes` becomes an invalid number.
- **`CORS_ALLOWED_ORIGINS`:** a comma-separated list of full origins, e.g. `https://app.example.com,https://admin.example.com`. A scheme is required; a trailing `/` and `*` are rejected at startup.

## API overview

All API routes are under `/api/v1`. Protected routes need the login cookies and the listed permission.

| Method & path | Permission |
|---|---|
| `GET /health` (outside `/api/v1`) | public |
| `POST /auth/login` | public, rate limited to 10 per minute |
| `GET /auth/me`, `PATCH /auth/change-password`, `POST /auth/logout` | logged in |
| `GET /users`, `GET /users/:id` | `VIEW_USER` |
| `POST /users` / `PATCH /users/:id` / `DELETE /users/:id` | `CREATE_USER` / `UPDATE_USER` / `DELETE_USER` |
| `GET /roles`, `GET /roles/:id`, `GET /permissions` | `VIEW_ROLE` |
| `POST /roles` / `PATCH /roles/:id` / `DELETE /roles/:id` | `CREATE_ROLE` / `UPDATE_ROLE` / `DELETE_ROLE` |
| `PUT /roles/:id/permissions` | `UPDATE_ROLE` (replaces the role's whole permission set) |

List endpoints accept `page`, `pageSize`, `search`, `sortBy`, `sortDir`, plus `includeIds[]` (pins those rows at the top of page 1) and `excludeIds[]`. `GET /users` also accepts `roleId`.

Business rules: you cannot delete yourself, change your own role, or change the permissions of (or delete) your own role. Those return 400; a missing permission is the only case that returns 403.

## Project structure

```
cmd/
  server/         HTTP server entry point
  migrations/     goose migration runner (make migrate)
  seeder/         permissions, Admin role and admin user (make seed)
internal/
  api/            HTTP layer: routes, middleware, request binding, responses, cookies
  app/
    handlers/     read the request, call a service, write the response
    services/     business rules (no Gin, only context.Context)
    repositories/ database access with GORM
    dtos/         request/response shapes and validation tags
    models/       GORM models
  config/         typed config loaded from the environment
  database/       connection, pool settings, embedded migrations, seeds
  common/         app errors, logger, shared types and helpers
```

A request flows **route → middleware → handler → service → repository → database**. Handlers depend on small interfaces of the services they use, which is what lets the handler tests swap in fakes.
