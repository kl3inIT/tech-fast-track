# Technology Fast Track architecture

System map and ownership boundaries for what is implemented today. The product and its approved design are in the
first issue of this repository; how to run and deploy it is in [README.md](README.md) and
[docs/runbooks/deploy.md](docs/runbooks/deploy.md).

## Deployables and runtime topology

- **One binary (`server/cmd/fasttrack`):** a Go service that runs the PostgreSQL migrations on start, serves the
  HTTP API under `/api`, the probes `/healthz` and `/readyz`, and the web app for every other path, from its own
  embedded build (`server/internal/webui`, an SPA fallback to `index.html`). River runs its scheduled jobs in the
  same process.
- **Database:** PostgreSQL 18 holds the module tables (`identity_*`, `notification_*`, `audit_events`, `guest_*`,
  `challenge_*`, `idea_*`, `moderation_*`, `site_*`, `perk_*`) and River's.
- **Web app (`web/`):** a Vite SPA (React 19, TanStack Router and Query, Tailwind 4, shadcn style `base-nova` on
  Base UI). It calls the API at the same origin through the client generated from `api/openapi.yaml`. `pnpm build`
  writes `web/dist`, which the image copies into `server/internal/webui/dist` before `go build`: no Node runs in
  production.
- **Deployment:** one image (`server/Dockerfile`) pushed to GHCR on every push to `main`, deployed to production by
  the Deploy workflow after each successful release, and run with Docker Compose beside PostgreSQL on one host behind
  its reverse proxy ([deploy runbook](docs/runbooks/deploy.md)).

## Code and capability boundaries

Modules live under `server/internal/`; each root package is that module's published API.

| Module | Owns | Published API |
| --- | --- | --- |
| `identity` | Accounts and roles (`member`, `admin`), display name and team, sign-in codes (emailed or issued by the command line), sessions in a cookie or as a Bearer token (`identity_*`) | `Service`, `Authenticate` middleware |
| `notification` | Email delivery chosen by admins or the command line (SMTP or Brevo), sealed with a key, and the log of emails sent (`notification_*`) | `Service` (email, settings) |
| `audit` | The transactional log of admin and operator actions (`audit_events`), listed to admins | `Service` (record in the change's transaction, list) |
| `guest` | The identity of a browser that writes without signing in, or writes at all: a signed, httpOnly cookie and its animal or chosen nickname, plus per-account anonymous nicknames for signed-in members (`guest_*`) | `Service` (`Identify` middleware, `Ensure`, `CurrentNickname`, `EnsureNickname`, `Reroll`, `SetNickname`) |
| `challenge` | Challenges admins set, with their cover images in PostgreSQL (`challenge_*`) | `Service` |
| `idea` | Ideas with their needs and statuses, upvotes, comments with one level of replies, joins, hiding and revealing the author of an anonymous post; the content filter; the admins' download of every visible idea as XLSX or CSV (`idea_*`) | `Service` |
| `moderation` | Reports of ideas and comments, listed to admins, who may dismiss them (`moderation_*`) | `Service` |
| `perk` | Perks admins offer, with their logos in PostgreSQL, a page each and the questions a request answers, and the requests signed-in people make for them, approved or declined by admins, who email the requester through `notification` and download a perk's requests as CSV or XLSX; and the perks members submit, which admins approve into a coming-soon perk crediting the submitter or decline with a reason, emailing the submitter (`perk_*`) | `Service` |
| `site` | The site's own words admins edit: product name and hero (`site_settings`) | `Service` |
| `webui` | The embedded web build and its SPA fallback | `Dist`, `Handler`, `IsAPIPath` |

`internal/platform` is shared technical infrastructure, not a domain module: configuration from the environment and
`/run/secrets` files, logging, the database pool and migrations, River, the HTTP server, the mapping of failures to
RFC 9457 problems, and the caller helpers (`platform.CallerFrom`, `RequireCaller`, `RequireAdmin`), so modules
authorize without depending on `identity`. `internal/platform/spreadsheet` writes the CSV and XLSX downloads of the
perk requests and the ideas; the idea download links each idea under `FASTTRACK_PUBLIC_URL`, or the request's own
address when it is not set.

### Allowed module dependencies

One line per module, naming the modules whose published API it may use, such as "- `identity` → `audit`". A module
not listed may use none. `internal/platform` depends on no module, and every module may use it. The boundary test
(`server/internal/boundaries_test.go`) reads this list.

- `identity` → `audit`, `notification`
- `notification` → `audit`
- `challenge` → `audit`
- `idea` → `audit`, `challenge`, `guest`, `identity`
- `moderation` → `audit`, `guest`, `idea`
- `site` → `audit`
- `perk` → `audit`, `idea`, `identity`, `notification`

The challenge module counts each challenge's ideas through a function the idea module gives it at assembly
(`challenge.Service.CountIdeasWith`), so the dependency runs one way. In the same way a sign-in merges the browser's guest
upvotes into the account, in the sign-in's transaction, through a function the idea module gives identity
(`identity.Service.MergeGuestWith`).

Writes per network are limited in each instance's memory, keyed by the HMAC-SHA256 of the client address under
`FASTTRACK_NETWORK_KEY`: the address is read from `X-Forwarded-For` only when the connection comes from a trusted proxy
network (`FASTTRACK_TRUSTED_PROXIES`, loopback and the private ranges by default) and is never stored.

## Repository contents

| Path | Holds today |
| --- | --- |
| `server/` | Go service (`cmd/fasttrack`, `internal/`, `migrations/`) — [backend guideline](docs/guidelines/backend.md) |
| `web/` | Vite SPA (`src/routes`, `src/components/ui` from shadcn, generated API client, Playwright tests in `web/tests`) |
| `api/` | `openapi.yaml`, generated from the backend's operations and checked by a test |
| `infrastructure/` | Release Compose files, `deploy.sh`, `rollout.sh`, `.env.production.example`, the deployment test in `test/` |
| `compose.yaml` | Local PostgreSQL, Mailpit and the server image |
| `.github/workflows/` | Backend, web, deployment-test, release and deploy workflows |
| `docs/` | Guidelines, runbooks and the clickable prototype |
