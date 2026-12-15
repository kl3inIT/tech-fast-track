# Third-party notices

What this repository learned or copied from others. The dependencies are listed in `server/go.mod` and `web/package.json`, each under its own license.

## Copied or adapted

| Source | License | Where it is used |
| --- | --- | --- |
| [second-bite](https://github.com/kl3inIT/second-bite), same owner, commit `bc645da9` (and `bc645da` for the modules below) | the owner's own code | `server/` platform, `identity`, `notification`, `audit`, migrations setup and tests. Images kept in PostgreSQL and served with cache headers (`internal/file`, to `server/internal/challenge`), hiding with `hidden_at`/`hidden_by` (`0035_order_add_review_hiding.sql`, to `server/internal/idea`), reasons as codes (`0036_order_create_problems.sql`, to `server/internal/moderation`), one row of settings (`internal/notification/settings.go`, to `server/internal/site`). Also `server/Dockerfile`, `server/Makefile`, `.golangci.yml`, `infrastructure/deployment/`, `.github/workflows/`, `docs/runbooks/deploy.md`, `AGENTS.md` |
| [shadcn/ui](https://github.com/shadcn-ui/ui), registry style `base-nova` | MIT | `web/src/components/ui/*` as shipped by `shadcn add`. Blocks `login-03` (`web/src/routes/sign-in.tsx`, `web/src/components/login-form.tsx`) and `sidebar-07` (`web/src/routes/admin.tsx`, `app-sidebar.tsx`, `nav-main.tsx`, `nav-user.tsx`); a changed file says so in its first line |
| [Magic UI](https://github.com/magicuidesign/magicui) | MIT | the `@magicui` registry entry in `web/components.json`; no component added yet |
| [PocketBase](https://github.com/pocketbase/pocketbase), `apis/base.go` Static with `indexFallback`, commit `7f2773e` | MIT | the SPA fallback of `server/internal/webui/webui.go` (learned, rewritten) |

## Learned from, no code copied

| Source | License | What was learned |
| --- | --- | --- |
| [Quackback](https://github.com/quackbackio/quackback) `apps/web/src/components/public/portal-header.tsx`, commit `6ca7a1f` | AGPL-3.0 | The layout of the portal's top bar: brand, tabs, admin button, and a user menu or sign-in button (`web/src/features/shell/site-header.tsx`). Read only. |
| [Quackback](https://github.com/quackbackio/quackback), commit `6ca7a1f`: `apps/web/src/lib/server/domains/posts/post.public.ts` (trending order), `post.search.ts` (similar titles by `pg_trgm`), `packages/db/src/schema/statuses.ts` (status colours), `packages/db/src/schema/posts.ts` (one vote per voter), `apps/web/src/lib/shared/anonymous-names.ts` ("Adjective Animal" names), `apps/web/src/lib/server/domains/comments/comment.service.ts` (a reply's parent on the same post), the anonymous plugin in `apps/web/src/lib/server/auth/index.ts` (voting without an account) | AGPL-3.0 | The feed's trending formula (upvotes over age in days), similar ideas by trigram, the default status colours, one upvote per voter, animal nicknames for guests, and reply validation, rebuilt in Go and SQL in `server/internal/idea` and `server/internal/guest`. Read only. |
| [Upvora](https://github.com/hodylabs/Upvora), commit `cf85aef`, `app/services/sqlstore/postgres/common.go` | AGPL-3.0 | Compared for the trending order (HN-style gravity); Quackback's simpler formula was chosen. Read only. |
| [realclientip-go](https://github.com/realclientip/realclientip-go), commit `01c166a`, `realclientip.go:536-560` (RightmostTrustedRangeStrategy) | 0BSD | Reading the client address from `X-Forwarded-For` only through trusted proxies (`server/internal/platform/network.go`), rewritten. |
| internal CDP web reference | n/a | Embedding a Vite build in a Go binary, and the shadcn `base-nova` setup (`server/internal/webui`, `web/components.json`, `web/pnpm-workspace.yaml`) |

## Main dependencies

| Package | License |
| --- | --- |
| huma v2, pgx v5, goose v3, sqlc, testcontainers-go | MIT |
| River | MPL-2.0 |
| React, TanStack Router, Query and Form, Base UI, input-otp, lucide-react, sonner, Tailwind CSS, Vite, hey-api openapi-ts, Playwright | MIT (Playwright: Apache-2.0) |
| Geist (`@fontsource-variable/geist`) | OFL-1.1 |
