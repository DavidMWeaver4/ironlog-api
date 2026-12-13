# IronLog API
![Status](https://github.com/DavidMWeaver4/ironlog-api/actions/workflows/ci.yml/badge.svg)

Backend REST API with 55 routes, PostgreSQL persistence, JWT authentication, Dockerized development, offset and cursor pagination, and structured request logging.

## Features
- 55 routes (53 under `/api/v1`, plus `/healthz` and `/readyz`)
- JWT authentication with refresh tokens and revocation
- Admin-only user listing via `ADMIN_USER_IDS`
- Per-user ownership checks on workout data
- Offset pagination and keyset (cursor) pagination
- SQLC generated type-safe database access
- PostgreSQL database with Goose migrations
- Request IDs and structured JSON logs via `log/slog`
- Panic recovery middleware
- Graceful shutdown on `SIGTERM`/`SIGINT`
- Health and readiness probes
- Per-IP rate limiting on authentication routes
- 1 MiB request body limit
- Non-root Docker image
- GitHub Actions CI with gosec, staticcheck, gofmt, tests, and `-race`
- Workout session, exercise, weight, and cardio tracking
- Workout statistics (volume, duration, distance)

This application allows users to:
- Create secure accounts using JWT authentication
- Create and manage workout sessions
- Track exercises, sets, and reps for both cardio and weight exercises
- Create custom exercises and use a common pool of exercises
- Keep their personal workout data private from other users

The backend is built with Go and PostgreSQL. SQLC is used to generate type-safe database queries. Goose manages database migrations. Docker provides a reproducible local development environment.

Technologies:
- Go
- PostgreSQL
- SQLC
- Goose migrations
- JWT Authentication
- Docker

## Data Model

```mermaid
erDiagram
    users ||--o{ workout_sessions : owns
    users |o--o{ exercises : creates
    workout_sessions ||--o{ workout_exercises : contains
    exercises ||--o{ workout_exercises : "used in"
    workout_exercises ||--o{ weights_and_sets : "weight sets"
    workout_exercises ||--o{ cardio_and_sets : "cardio sets"

    users {
        uuid id PK
        text email UK
        text password_hash
    }

    exercises {
        uuid id PK
        uuid user_id FK
        varchar exercise_name UK
        text target_muscles
        varchar equipment
        varchar difficulty_level
    }

    workout_sessions {
        uuid id PK
        uuid user_id FK
        timestamptz workout_date
        text description
        text notes
    }

    workout_exercises {
        uuid id PK
        uuid workout_session_id FK
        uuid exercise_id FK
        int order_index
        text notes
    }

    weights_and_sets {
        uuid id PK
        uuid workout_exercises_id FK
        numeric weight
        boolean is_kilograms
        int set_number
        int reps_target
        int reps_actual
        int duration_seconds
        int rest_time_seconds
    }

    cardio_and_sets {
        uuid id PK
        uuid workout_exercises_id FK
        int set_number
        numeric distance
        boolean is_kilometers
        int duration_seconds
    }
```

## Motivation
While pursuing my personal fitness goals, I found that many commercial workout applications lock custom training routines behind steep subscription paywalls and prioritize bloated features like AI calorie detectors or generic generated workout plans over basic utility. 

I built IronLog to provide a clean, reliable, and privacy-focused backend engine. It gives users complete ownership over their training data, supporting flexible weight and cardio tracking routines without artificial limits or unnecessary complexity.

## Getting Started

### Docker

Requires Docker with Compose v2.

1. Clone the repo and create your environment file:
   ```bash
   cp .env.example .env
   # then set JWT_SECRET to a random 32+ character 
   # POSTGRES_PASSWORD has a local-only default; change it if you like
   ```
2. Build, migrate, and start:
   ```bash
   make up
   ```
   Compose waits for Postgres, runs Goose migrations, then starts the API.
3. Verify:
   ```bash
   curl http://localhost:8080/healthz
   curl http://localhost:8080/readyz
   ```
4. Shut down:
   ```bash
   make down
   ```

### Local development

Requires Go 1.26.0, Goose, and Docker (for PostgreSQL).

1. Create the environment file:
   ```bash
   cp .env.example .env
   ```
2. Start PostgreSQL:
   ```bash
   make up-db
   ```
3. Apply migrations:
   ```bash
   make migrate-up
   ```
4. Start the API:
   ```bash
   make run
   ```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PLATFORM` | `dev` | `dev` or `docker`. `docker` requires `DB_URL` and `JWT_SECRET`. |
| `DB_URL` | dev fallback | PostgreSQL connection string. A local fallback is used when unset in `dev`. |
| `JWT_SECRET` | dev fallback in `dev` | At least 32 characters. Required outside `dev`. |
| `ADMIN_USER_IDS` | empty | Comma-separated user UUIDs allowed to call the admin routes. |
| `TRUST_PROXY` | `false` | Trust `X-Forwarded-For` / `X-Real-IP` for rate limiting. Enable only behind a trusted proxy. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error`. Invalid values fail startup. |
| `TEST_DB_URL` | localhost fallback | Test database connection string. It must contain `test`; `make test` recreates it from scratch. |

## Deployment Notes

The checked-in database credentials and JWT fallback exist so the project runs
immediately after cloning. They are development conveniences, not a deployment
configuration.

### Configuration
- Set `PLATFORM=docker` so the development fallbacks are disabled.
- Set `DB_URL`, `JWT_SECRET`, and `POSTGRES_PASSWORD` explicitly. Generate the
  JWT secret with `openssl rand -base64 32`.
- Set `ADMIN_USER_IDS` to the UUIDs that should reach the admin routes. Leaving
  it empty disables admin access, including `GET /api/v1/users`.
- Set `TRUST_PROXY=true` only behind a proxy you control. Rate limiting keys on
  client IP, and an untrusted `X-Forwarded-For` lets callers choose their own
  bucket.
- Set `LOG_LEVEL` to `info` or `warn`.

### Transport
- Terminate TLS at a reverse proxy or load balancer. The service speaks plain
  HTTP; it sets `Strict-Transport-Security`, which browsers honor only over
  HTTPS.
- Compose binds `127.0.0.1` for the API and database. Publish the API only
  through your proxy and never expose PostgreSQL.
- CORS is intentionally not enabled. A browser client needs an explicit
  allowlist, not `*`.

### Data
- Use a least-privilege database role instead of the `postgres` superuser.
- Require TLS to the database (`sslmode=verify-full`) and manage the CA.
- Run migrations as a separate deploy step, the way the compose `migrate`
  service does, rather than on application startup.
- Back up the database and test restores. Deleting a user cascades to all of
  their workout data.

### Runtime
- The image runs as the non-root `app` user. The compose API service is
  read-only, drops all capabilities, and enables `no-new-privileges`; preserve
  those settings in any other orchestrator.
- Keep the image `HEALTHCHECK` and `/readyz` wired to your orchestrator.
- Keep `stop_grace_period` longer than the 9-second shutdown timeout so
  in-flight requests drain.
- Restart policies, memory/CPU limits, and `json-file` log rotation are declared
  in `docker-compose.yml`; reproduce equivalent limits elsewhere.

### Known limitations
- Rate limiting is in-memory and per process. Multiple replicas each allow their
  own 10 requests/minute per IP; move to a shared store before scaling out.
- Metrics are not exposed. Logs are JSON on stdout; scrape those until a metrics
  endpoint is added.
- No OpenAPI UI is bundled. The contract is `docs/openapi.yaml`, and
  `TestOpenAPIRouteParity` fails CI if it drifts from `routes.go`.
- The service does not terminate TLS, serve CORS, or validate fields beyond what
  the handlers enforce.

```bash
# register
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"email": "test@test.com", "password": "password123"}'

# login (returns an access token and a refresh token)
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"email": "test@test.com", "password": "password123"}'

# authenticated request
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <access_token>"

# refresh
curl -X POST http://localhost:8080/api/v1/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "<refresh_token>"}'

# revoke
curl -X POST http://localhost:8080/api/v1/revoke \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "<refresh_token>"}'
```

Errors use a consistent shape:

```json
{"error": "message"}
```

All endpoints except `POST /register`, `POST /login`, `POST /refresh`, `POST /revoke`, `/healthz`, and `/readyz` require a `Bearer` token. Authentication routes are rate limited per client IP, and request bodies are capped at 1 MiB.

## Pagination

All list endpoints accept `limit` (default 50, maximum 200). Invalid values return `400`.

Two response envelopes are used. **Offset** endpoints also accept `offset` (zero or greater):

```json
{"items": [], "limit": 50, "offset": 0}
```

Offset pagination is used by:
- `GET /admin/users`, `GET /admin/users/emails`
- `GET /workout_exercises/{id}/weight_sets`, `GET /workout_sessions/{id}/weight_sets`
- `GET /workout_exercises/{id}/cardio_sets`, `GET /workout_sessions/{id}/cardio_sets`
- `GET /exercises/search`
- `GET /workout_sessions/{id}/exercises`

**Cursor** endpoints use `cursor` instead of `offset`:

```json
{"items": [], "next_cursor": "…", "has_more": true}
```

Cursor pagination is used by:
- `GET /workout_sessions/me`
- `GET /workout_sessions/search/desc`
- `GET /workout_sessions/search/date`

Omit `cursor` for the first page. Pass `next_cursor` to fetch the next page; it is omitted when `has_more` is false. Cursors are opaque — do not construct or parse them. Cursor endpoints ignore `offset`.

Session results are newest-first, with `id` as the tiebreaker when timestamps are equal. There is intentionally no total count, which avoids an extra `COUNT(*)` on every request.

## API Endpoints

The canonical description of every route is [`docs/openapi.yaml`](docs/openapi.yaml)
— OpenAPI 3.1, 55 operations — and it is enforced rather than merely published:
[`cmd/api/openapi_test.go`](cmd/api/openapi_test.go) fails CI when the spec and
[`cmd/api/routes.go`](cmd/api/routes.go) disagree about the set of method-and-path
operations or about whether an operation requires a bearer token.

[Rendered API reference](https://davidmweaver4.github.io/ironlog-api/)

```bash
npx --yes @redocly/cli@2.87.0 lint docs/openapi.yaml
The table below is a human-readable index of the same surface.
Base URL: /api/v1
```

### Health

These routes are outside `/api/v1`.

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/healthz` | Liveness probe |
| GET | `/readyz` | Readiness probe (pings PostgreSQL) |

### Auth

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/register` | Register a new user |
| POST | `/login` | Log in and receive an access token and refresh token |
| POST | `/refresh` | Exchange a refresh token for a new access token |
| POST | `/revoke` | Revoke a refresh token |

### Users

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/users` | Get a user by `?userId=` (admin only) |
| GET | `/users/me` | Get the current user |
| PUT | `/users/me/email` | Update the current user's email |
| PUT | `/users/me/password` | Update the current user's password |
| DELETE | `/users/me` | Delete the current account |
| GET | `/admin/users` | List users (admin only, offset paginated) |
| GET | `/admin/users/emails` | List user emails (admin only, offset paginated) |

### Workout Sessions

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/workout_sessions` | Create a workout session |
| GET | `/workout_sessions/me` | List the current user's sessions (cursor paginated) |
| GET | `/workout_sessions/{id}` | Get a session by ID |
| PUT | `/workout_sessions/{id}` | Update a session |
| DELETE | `/workout_sessions/{id}` | Delete a session |
| GET | `/workout_sessions/last/me` | Get the current user's most recent session |
| GET | `/workout_sessions/last/count/{lastX}` | Get the last X sessions |
| GET | `/workout_sessions/count/me` | Count the current user's sessions |
| GET | `/workout_sessions/search/desc?query=` | Search sessions by description (cursor paginated) |
| GET | `/workout_sessions/search/date?start=&end=` | Search sessions by RFC 3339 date range (cursor paginated) |

### Workout Exercises

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/workout_exercises` | Add an exercise to a workout session |
| GET | `/workout_exercises/{id}` | Get a workout exercise |
| PUT | `/workout_exercises/{id}` | Update a workout exercise |
| DELETE | `/workout_exercises/{id}` | Remove an exercise from a session |
| GET | `/workout_sessions/{id}/exercises` | List exercises in a session (offset paginated) |
| GET | `/workout_sessions/{id}/exercises/count` | Count exercises in a session |

### Weights & Sets

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/weight_sets` | Create a weight set |
| GET | `/workout_exercises/{id}/weight_sets` | List weight sets for an exercise (offset paginated) |
| PUT | `/weight_sets/{id}` | Update a weight set |
| DELETE | `/weight_sets/{id}` | Delete a weight set |
| GET | `/weight_sets/{id}/volume` | Get volume for a weight set |
| GET | `/weight_sets/{id}/duration` | Get duration for a weight set |
| GET | `/workout_exercises/{id}/volume` | Get total volume across an exercise's weight sets |
| GET | `/workout_exercises/{id}/weight_duration` | Get total duration across an exercise's weight sets |
| GET | `/workout_sessions/{id}/weight_sets` | List weight sets in a session (offset paginated) |
| GET | `/workout_sessions/{id}/volume` | Get total volume for a session |

### Cardio & Sets

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/cardio_sets` | Create a cardio set |
| GET | `/workout_exercises/{id}/cardio_sets` | List cardio sets for an exercise (offset paginated) |
| PUT | `/cardio_sets/{id}` | Update a cardio set |
| DELETE | `/cardio_sets/{id}` | Delete a cardio set |
| GET | `/cardio_sets/{id}/distance` | Get distance for a cardio set |
| GET | `/cardio_sets/{id}/duration` | Get duration for a cardio set |
| GET | `/workout_exercises/{id}/distance` | Get total distance across an exercise's cardio sets |
| GET | `/workout_exercises/{id}/cardio_duration` | Get total duration across an exercise's cardio sets |
| GET | `/workout_sessions/{id}/cardio_sets` | List cardio sets in a session (offset paginated) |
| GET | `/workout_sessions/{id}/distance` | Get total distance for a session |
| GET | `/workout_sessions/{id}/duration` | Get total cardio duration for a session |

### Exercises

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/exercises` | Create a custom exercise |
| DELETE | `/exercises/{id}` | Delete a custom exercise (creator only; returns 409 if in use) |
| GET | `/exercises/search?muscle=&equipment=&difficulty=` | Search the shared exercise pool (offset paginated) |
| GET | `/exercises/{id}` | Get an exercise by ID |
| PUT | `/exercises/{id}` | Update a custom exercise |

## Observability and Operations

### Health probes
- `GET /healthz` — liveness; returns `200` while the process is running.
- `GET /readyz` — readiness; pings PostgreSQL and returns `503` when the database is unreachable.

Both are outside `/api/v1`. The Docker image healthcheck uses `/healthz`.

### Request IDs
Every response includes an `X-Request-ID` header. A client-supplied value is preserved when it is printable ASCII and at most 128 characters; otherwise the server generates a UUID. The ID is stored in the request context and included in that request's log line.

### Structured logs
Logs are JSON written to stdout via `log/slog`. Each request produces one line:

```json
{"time":"2026-01-01T12:00:00Z","level":"INFO","msg":"request","request_id":"...","method":"GET","path":"/api/v1/workout_sessions/me","status":200,"bytes":842,"duration_ms":4,"remote_ip":"127.0.0.1"}
```

Panics are recovered, logged with a stack trace at `ERROR`, and returned as `500` when the response has not already been committed.

### Graceful shutdown
On `SIGTERM` or `SIGINT`, the server stops accepting new connections and waits up to 9 seconds for in-flight requests, then closes the database pool. Nine seconds leaves a one-second buffer under Docker's default 10-second stop grace period; if you raise one, raise the other.

### Log level
`LOG_LEVEL` accepts `debug`, `info`, `warn`, or `error` (case-insensitive,
default `info`). An invalid value fails startup instead of silently defaulting.

### Security headers
Every response sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`,
`Referrer-Policy: no-referrer`, a JSON-only `Content-Security-Policy`,
`Cache-Control: no-store`, and `Strict-Transport-Security`. The headers are
applied before routing, so they are present on success, error, rate-limited, and
panic-recovered responses.

## Running Tests

The tests run against a real PostgreSQL database, not mocks, so the database container must be running.

Requirements:
- Docker (the `ironlog-db` container)
- Goose
- `TEST_DB_URL` set in `.env`; the compose database uses:

```bash
TEST_DB_URL=postgres://postgres:12345@localhost:5432/ironlog_test?sslmode=disable
```

Then:

```bash
make up-db
make test        # recreates ironlog_test, migrates it, then runs go test ./...
make test-race   # same with the race detector
make test-cover  # coverage report
```

`make test` drops and recreates `ironlog_test` on every run, so never point `TEST_DB_URL` at a database you care about. The test config refuses any URL that does not contain `test`.

`make check-all` runs gosec, `go test`, `go test -race`, staticcheck, and gofmt. It expects `gosec` and `staticcheck` to be installed locally.

## TODO
- [x] Initial unit test suite
- [x] Increase test coverage (81% `cmd/api`, 87% `internal/auth`)
- [ ] CD pipeline
- [ ] Basic frontend

## Contributing

### Clone the repo

```bash
git clone https://github.com/DavidMWeaver4/ironlog-api
cd ironlog-api
```

### Build the compiled binary

```bash
make build
```

See [Running Tests](#running-tests) for the database prerequisites.

## Copyright

Copyright (c) 2026 David Weaver. All rights reserved.
