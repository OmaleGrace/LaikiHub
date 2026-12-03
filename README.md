# LaikiHub

A food marketplace for Nigeria, built with Go and PostgreSQL. Customers order from local vendors for pickup or delivery; vendors run their own shop; admins supervise everything.

## Features

**Customers**
- Sign up with email and password (bcrypt), Google Sign-In, or order as a guest (signed tracking links).
- Browse shops and menus, search and filter, favourites, reviews with an optional food photo.
- Cart, scheduled orders, group orders, promo codes, loyalty points, referrals and a wallet.
- Paystack payments with server-side amount checks and webhook signature verification.
- Live order tracking, order emails, in-app notifications, web push, and customer-to-vendor chat.
- Installable PWA with an offline page; light and dark themes.

**Vendors**
- Shop profile, menu management with customisations, availability and bulk edits.
- Delivery pricing by State / LGA, coupons, analytics, statements with CSV export.
- Payout account verified against Paystack's bank list; rider assignment with one-time GPS tracking links.
- AI writing studio (OpenAI or Gemini) for descriptions, social posts and replies.

**Admin**
- Dashboard, users, vendors, applications, orders (live rider map), support tickets and feedback.
- Owner-only earnings, payouts and settlements (with CSV export).

## Tech stack

Go (`net/http`, `database/sql`, embedded HTML templates) · PostgreSQL · plain HTML/CSS/JS · Paystack · Brevo (email) · Termii / Firebase (phone verification) · Cloudinary (images) · OpenAI / Gemini.

## Project layout

```
main.go          router and server bootstrap
config.go        startup configuration warnings
handlers/        feature controllers, one file per domain
middleware/      sessions, auth, rate limits, security headers, legacy-host redirect
database/        connection, baseline schema bootstrap, numbered migrations
db/              schema.sql used to create a brand-new database
render/          template engine        templates/  HTML pages and partials
static/          css, js, images        push/ alerts/ email/ sms/ imagestore/ ...  integrations
cmd/             one-off tools (vapid-keys, move-images, testdb)
```

## Run locally

```bash
cp .env.example .env        # fill in DATABASE_URL, APP_BASE_URL, PAYSTACK_SECRET_KEY at minimum
go run .                    # http://localhost:8080
TEMPLATES_DIR=templates go run .   # reload templates from disk while editing
```

An empty database is created automatically from `db/schema.sql`; later changes are applied by the numbered migrations. If you see `unnamed prepared statement does not exist` (PgBouncer), add `?binary_parameters=yes` to `DATABASE_URL`.

## Configuration

Every setting is documented in [`.env.example`](.env.example). Required: `DATABASE_URL`, `APP_BASE_URL`, `PAYSTACK_SECRET_KEY`. Everything else is optional and the related feature turns itself off when unset. On start the app logs a `config:` line for each missing or test-mode setting, so check the logs after deploying.

Before going live, make sure:
- `PAYSTACK_SECRET_KEY` is a live key (`sk_live_…`), and the Paystack dashboard callback and webhook (`/payment/webhook`) point at your public address.
- `APP_BASE_URL`, `MAIN_ADMIN_EMAIL`, `BREVO_API_KEY`/`BREVO_SENDER_EMAIL` and `TRUSTED_PROXY_COUNT=1` (behind Render) are set.
- `GOOGLE_REDIRECT_URL` is an authorised redirect URI in Google Cloud.
- `/healthz` is the health-check path of your host and uptime monitor.

## Deploy

**Render:** `render.yaml` is a ready Blueprint (Docker web service plus Postgres). Create a Blueprint from the repo, then fill the secret variables in the dashboard.

**Docker anywhere:**

```bash
docker build -t laikihub .
docker run -p 8080:8080 --env-file .env laikihub
```

The image is a small multi-stage build that runs as a non-root user and has a built-in health check. Templates, the schema and migrations are embedded in the binary; `static/` ships beside it.

## Testing

```bash
go test -p 1 ./...    # sequential: tests share one database
go vet ./...
```

Database tests use `TEST_DATABASE_URL` (default `postgresql://testuser:testpass@localhost:5433/food_ordering_test`). The name must end in `_test`, only local hosts are allowed, and the Postgres needs `max_connections` of at least 200. CI (`.github/workflows/ci.yml`) runs gofmt, vet, build and the full suite.

## Database migrations

Migration 1 is the baseline. Every later change is a file `database/migrations/NNNN_name.sql` (**next number: 0007**). Each file runs once, in a transaction, in order, and is recorded in `schema_migrations`. Never edit a released file; add a new one.

## Operations notes

- **Monitoring:** `GET /healthz` returns 200 `{"status":"ok"}` or 503 when the database does not answer. Set `ALERT_EMAIL` (falls back to `MAIN_ADMIN_EMAIL`) to be emailed about crashes, 5xx errors and database outages, limited to one email per problem every 15 minutes and 10 an hour.
- **Pictures:** with the three `CLOUDINARY_*` settings, new uploads go to Cloudinary (max 1200 px); otherwise they are kept in the database. To move older pictures: `go run ./cmd/move-images` (add `-free` to empty the database copy, then `VACUUM FULL uploaded_images;`). Old `/media/<id>` links keep working.
- **Push notifications:** generate keys with `go run ./cmd/vapid-keys` and set the `VAPID_*` variables.
- **Riders:** each assignment gets a one-time, high-entropy tracking link (stored as a SHA-256 hash, revoked when the rider is deactivated or unassigned). Riders share location from their phone browser and can stop at any time. Admins see the rider on a Leaflet map, refreshed every 5 seconds.
- **Active status:** members active in the last two minutes show a dot in Messages; each member can turn it off under Account → Privacy & messaging.
- **Old address redirect:** visitors on `LEGACY_HOSTS` see a "we have rebranded" page that forwards to `CANONICAL_BASE_URL`. Payment callbacks and the webhook keep working on the old address. Set `LEGACY_HOSTS=off` to disable.
- **Secrets:** never commit `.env` or Firebase service-account files (both are git-ignored). Build release archives with `git archive -o release.zip HEAD`.

## Not built yet

Reminders and win-back messages, recurring orders, WhatsApp alerts, daily summaries and paid insight reports need a scheduler and a messaging provider (for example WhatsApp Business).
