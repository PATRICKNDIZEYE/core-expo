# Expo Hub

Server-rendered management + research platform for **Expo Rwanda 2026** at the
Gikondo Expo Grounds. Manages exhibitors, sponsors, booth assignments, and a
site-wide analytics pipeline.

- **Backend**: Go 1.23, chi router, pgx v5, argon2id, SSE.
- **Frontend**: `html/template` server-rendered pages, HTMX for partials,
  Alpine.js for local reactivity, Tailwind CSS (precompiled).
- **DB**: PostgreSQL 16 (uses `citext`, `pgcrypto`, JSONB, prepared statements).
- **Deploy**: single `go build` binary + `web/static/` tree.

## Product documentation

- [RITF feature and workflow guide](docs/SYSTEM_FEATURES.md) — visitor,
  exhibitor and administrator capabilities plus the complete operating flow.

## Why this stack

- Server-rendered HTML → **first paint before the browser fetches any JS**.
- HTMX partial swaps → SPA-feel navigation without a JS framework.
- Go + pgx → sub-millisecond DB round trips; connection pooling out of the box.
- Buffered analytics ingest → the hot request path never blocks on a DB write;
  a burst becomes one batched INSERT via `UNNEST(...)`.
- SSE (one connection) instead of polling for the admin live feed.
- Argon2id password hashing with sensible parameters.
- Session cookies store an opaque token; the server keeps only its SHA-256.
- Anonymous visitor analytics ID is HMAC'd server-side before persistence.

## Quick start

```bash
# 1. Postgres
docker compose up -d db
cp .env.example .env

# 2. Migrations (needs `goose`)
make tools
make migrate

# 3. Seed baseline data
make seed
# Optionally with a demo admin:
ADMIN_EMAIL=info@yoguide.africa ADMIN_PASSWORD=changeme-8chars make seed

# 4. Tailwind (optional; a fallback stylesheet ships in the repo)
make tailwind

# 5. Run
make run
# open http://localhost:8080
```

## Routes

- **Public**: `/`, `/stands`, `/stands/{code}`, `/search`, `/sponsors`, `/live`
- **Auth**: `GET/POST /login`, `GET/POST /register`, `POST /logout`
- **Offer publishing**: `GET/POST /deal`, saved draft and promotion checkout
- **Exhibitor** (auth required): `/my`, `/my/profile`, `/my/products`,
  `/my/offers`, `/my/images`, `/my/analytics`
- **Kigali Today** (KT role): `/kt` promotion-delivery workspace and
  `/kt/account` security
- **Admin** (admin role): `/admin`, `/admin/exhibitors`, `/admin/booths`,
  `/admin/analytics`
- **Analytics**: `POST /a/e` (ingest, JSON body), `GET /a/live` (SSE, admin only)
- `GET /healthz` → `ok`

## Layout

```
cmd/
  server/main.go       # entry: config → pool → templates → HTTP → graceful shutdown
  seed/main.go         # populate zones/categories/booths (idempotent)
  ktuser/main.go       # create or rotate the restricted KT operator
internal/
  config/              # env loader (+ .env)
  db/                  # pgx pool + hand-written repositories
  domain/              # persistent types
  auth/                # argon2id, sessions, CSRF, visitor cookie
  analytics/           # buffered ingestor, live SSE bus
  http/                # server, middleware, handlers, templates
web/static/            # css, js placeholders, uploads/ (user content)
db/migrations/         # goose SQL migrations
```

## Performance notes

- HTMX partial responses reuse the same handlers as full-page renders (see
  `stands_partial.html`), so there's exactly one code path per query.
- Public pages ship `Cache-Control: public, max-age=15, stale-while-revalidate=60`
  → cheap CDN reuse without stale content.
- Static assets get a longer cache; upload paths get a week.
- gzip middleware compresses text responses; SSE is excluded so events stream
  immediately.
- Analytics events are pushed into a bounded channel (`4096` deep) and flushed
  every 500 ms or 200 rows, whichever comes first. Overflow drops rather than
  blocks; a warning is logged when this happens so ops can size accordingly.
- Sessions table is garbage-collected in-process every 15 minutes.

## Security

- Cookies: HttpOnly, SameSite=Lax, Secure in prod (auto).
- CSRF: every authenticated POST/DELETE requires the session's CSRF token
  (form field `csrf` or header `X-CSRF-Token`).
- Passwords: argon2id with 2 iterations, 64 MiB memory, 2 threads (tunable in
  `internal/auth/password.go`). Constant-time comparison.
- Session tokens: 32 random bytes, base64-encoded to the client;
  SHA-256(token) is what the DB stores.
- Visitor analytics: cookie is opaque and HMAC'd with `SESSION_KEY` before
  hitting the `events` table — the raw cookie value is never persisted.

## Configuration (env vars)

| Var             | Default                                            | Notes                             |
| --------------- | -------------------------------------------------- | --------------------------------- |
| `HTTP_ADDR`     | `:8080`                                            |                                   |
| `DATABASE_URL`  | (required)                                         | `postgres://…`                    |
| `SESSION_KEY`   | dev default (unsafe)                               | ≥ 32 bytes in prod                |
| `UPLOAD_DIR`    | `./web/static/uploads`                             | Served under `/static/uploads/…`  |
| `UPLOAD_MAX_MB` | `6`                                                | Per-image cap                     |
| `ENV`           | `dev`                                              | Set to `prod` for secure cookies  |

Create or rotate the restricted Kigali Today operator after migrations:

```bash
KT_EMAIL=info@kigalitoday.com KT_PASSWORD='use-a-strong-password' go run ./cmd/ktuser
```

## Roadmap

- `PATCH`-style HTMX inline editing on admin tables (approve/revoke without page reload).
- Materialised `event_hourly` refresh job (already has the table + unique index).
- Signed image upload URLs when moving to object storage.
- QR-code page for physical stand signage (`/qr/{code}`).
