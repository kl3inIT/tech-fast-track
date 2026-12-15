# Third-party notices

This repository is licensed AGPL-3.0 (`LICENSE`). Below is what it learned or copied from others. Each copied token block in `web/src/index.css` and each copied file names its source, path, commit and license in a header comment. The dependencies are listed in `server/go.mod` and `web/package.json`, each under its own license.

## Copied or adapted

| Source | License | Where it is used |
| --- | --- | --- |
| [second-bite](https://github.com/kl3inIT/second-bite), same owner, commit `bc645da9` (and `bc645da` for the modules below) | the owner's own code | `server/` platform, `identity`, `notification`, `audit`, migrations setup and tests. Images kept in PostgreSQL and served with cache headers (`internal/file`, to `server/internal/challenge`), hiding with `hidden_at`/`hidden_by` (`0035_order_add_review_hiding.sql`, to `server/internal/idea`), reasons as codes (`0036_order_create_problems.sql`, to `server/internal/moderation`), one row of settings (`internal/notification/settings.go`, to `server/internal/site`). Also `server/Dockerfile`, `server/Makefile`, `.golangci.yml`, `infrastructure/deployment/`, `infrastructure/test/`, `.github/workflows/`, `docs/runbooks/deploy.md`, `AGENTS.md` |
| [shadcn/ui](https://github.com/shadcn-ui/ui), registry style `base-nova` | MIT | `web/src/components/ui/*` as shipped by `shadcn add`. Blocks `login-03` (`web/src/routes/sign-in.tsx`, `web/src/components/login-form.tsx`) and `sidebar-07` (`web/src/routes/admin.tsx`, `app-sidebar.tsx`, `nav-main.tsx`, `nav-user.tsx`); a changed file says so in its first line |
| [shadcn/ui](https://github.com/shadcn-ui/ui) `packages/shadcn/src/tailwind.css:1-95`, commit `e6e247e` | MIT | the accordion keyframes, `data-*` variants and `no-scrollbar` at the top of `web/src/index.css`, copied unchanged |
| [shadcn/ui](https://github.com/shadcn-ui/ui) `apps/v4/registry/bases/base/blocks/login-03/page.tsx:8-23`, commit `e6e247e` | MIT | the sign-in page layout (`web/src/routes/sign-in.tsx`) |
| [t3code](https://github.com/pingdotgg/t3code) `apps/web/src/index.css:237`, `:1258-1327`, `:1357`, `:1366-1367`, commit `fad2859` | MIT | the neutral light colours and the feedback colours in `web/src/index.css` |
| [Rakazo](https://github.com/elie222/rakazo) `packages/ui-tokens/src/tokens.css:4-57`, commit `7d51835` | Apache-2.0 | the dark canvas and surfaces in `web/src/index.css` |
| [Upvora](https://github.com/hodylabs/Upvora) `public/assets/styles/variables/_colors.scss:63-67`, `public/pages/Home/components/ShareFeedback.scss:39-47`, `public/components/Header.scss:3-11`, commit `cf85aef` | AGPL-3.0 | the brand orange (`web/src/index.css`); the small uppercase brand eyebrow (`web/src/routes/_portal/index.tsx`); the glass top bar (`web/src/features/shell/site-header.tsx`) |
| [Quackback](https://github.com/QuackbackIO/quackback) `apps/web/src/globals.css:89`, `:95-102`, `:125`, `:131-133`, `:202-209`, `:1097-1099`, `:1101-1108`, commit `6ca7a1f` | AGPL-3.0 | Inter as the sans font, the ring, raised and floating shadows, `--radius: 0.75rem` (its `--radius-panel`), focus outlines in the ring colour and the reduced-motion rule (`web/src/index.css`) |
| [Quackback](https://github.com/QuackbackIO/quackback) `packages/db/src/schema/statuses.ts:48-87`, commit `6ca7a1f` | AGPL-3.0 | the five idea status colours (`--status-*` in `web/src/index.css`) |
| [Quackback](https://github.com/QuackbackIO/quackback) `apps/web/src/components/public/similar-posts-card.tsx:52-58`, commit `6ca7a1f` | AGPL-3.0 | the 0.15 s easeOut of the sign-in steps' cross-fade (`web/src/components/login-form.tsx`) |
| [Quackback](https://github.com/QuackbackIO/quackback) `apps/web/src/components/onboarding/left-home.ts:11-25`, commit `6ca7a1f` | AGPL-3.0 | a per-person flag kept in `localStorage`, used to offer the profile step once (`web/src/features/auth/session.ts`) |
| [shadcn/ui](https://github.com/shadcn-ui/ui) `apps/v4/public/r/styles/base-nova/otp-03.json`, commit `b9f62a8` | MIT | the code slots of the sign-in code step (`web/src/components/login-form.tsx`) |
| [second-bite](https://github.com/kl3inIT/second-bite) `DESIGN.md:29-32`, `:102-106`, `:350` and `web/scripts/generate-tokens.mjs:48-118`, commit `bc645da9` | the owner's own code | the avatar colours and how they are chosen (`web/src/index.css`, `web/src/features/auth/session.ts`); the contrast check (`web/scripts/check-tokens.mjs`) |
| [shadcn/ui](https://github.com/shadcn-ui/ui) `apps/v4/app/(app)/examples/tasks/components/data-table.tsx`, `data-table-features.ts`, `data-table-pagination.tsx`, commit `e6e247e` | MIT | the admin data table on TanStack Table v9 (`web/src/components/data-table/`), changed as each file's header says |
| [Quackback](https://github.com/QuackbackIO/quackback) `apps/web/src/components/ui/status-badge.tsx`, commit `6ca7a1f` | AGPL-3.0 | the idea status dot and name (`web/src/components/status-badge.tsx`) |
| [Upvora](https://github.com/hodylabs/Upvora) `public/pages/Home/Home.page.scss:44-60`, `:141-180`, `public/pages/Home/Home.page.tsx:180-187`, `public/pages/Home/components/PostsContainer.scss:124-145`, commit `cf85aef` | AGPL-3.0 | ported to Tailwind classes with the same values: the rail panel and its uppercase labels (`web/src/routes/_portal/challenges.$id.tsx`, `web/src/features/challenges/challenge-facts.tsx`) and the card hover (`web/src/features/challenges/challenge-card.tsx`, `challenge-ideas.tsx`) |
| [Magic UI](https://github.com/magicuidesign/magicui) | MIT | the `@magicui` registry entry in `web/components.json`; no component added yet |
| [PocketBase](https://github.com/pocketbase/pocketbase), `apis/base.go` Static with `indexFallback`, commit `7f2773e` | MIT | the SPA fallback of `server/internal/webui/webui.go` (learned, rewritten) |

## Learned from

| Source | License | What was learned |
| --- | --- | --- |
| [Quackback](https://github.com/quackbackio/quackback) `apps/web/src/components/public/portal-header.tsx`, commit `6ca7a1f` | AGPL-3.0 | The layout of the portal's top bar: brand, tabs, admin button, and a user menu or sign-in button (`web/src/features/shell/site-header.tsx`), rebuilt with shadcn. |
| [Quackback](https://github.com/quackbackio/quackback), commit `6ca7a1f`: `apps/web/src/lib/server/domains/posts/post.public.ts` (trending order), `post.search.ts` (similar titles by `pg_trgm`), `packages/db/src/schema/statuses.ts` (status colours), `packages/db/src/schema/posts.ts` (one vote per voter), `apps/web/src/lib/shared/anonymous-names.ts` ("Adjective Animal" names), `apps/web/src/lib/server/domains/comments/comment.service.ts` (a reply's parent on the same post), the anonymous plugin in `apps/web/src/lib/server/auth/index.ts` (voting without an account) | AGPL-3.0 | The feed's trending formula (upvotes over age in days), similar ideas by trigram, the default status colours, one upvote per voter, animal nicknames for guests, and reply validation, rebuilt in Go and SQL in `server/internal/idea` and `server/internal/guest`. Read only. |
| [Upvora](https://github.com/hodylabs/Upvora), commit `cf85aef`, `app/services/sqlstore/postgres/common.go` | AGPL-3.0 | Compared for the trending order (HN-style gravity); Quackback's simpler formula was chosen. Read only. |
| [realclientip-go](https://github.com/realclientip/realclientip-go), commit `01c166a`, `realclientip.go:536-560` (RightmostTrustedRangeStrategy) | 0BSD | Reading the client address from `X-Forwarded-For` only through trusted proxies (`server/internal/platform/network.go`), rewritten. |
| [Quackback](https://github.com/quackbackio/quackback), commit `6ca7a1f`: `apps/web/src/components/admin/settings/security/audit-log-page.tsx:1391-1420` (the audit table's columns), `apps/web/src/routes/admin/feedback.moderation.tsx` (a queue of reported items, each with its decision buttons), `packages/db/src/schema/merge-suggestions.ts:19-32` (a dismissed item kept with when and by whom), `apps/web/src/components/public/post-card.tsx` (the order of a post's vote count, title, status and meta) | AGPL-3.0 | The admin "Nhật ký" and "Báo cáo" pages, report dismissal (`server/migrations/0009_moderation_add_report_dismissals.sql`), and the small idea list of a challenge page, rebuilt with shadcn. Read only. |
| Contra's challenge cards (Mobbin web screen `fa21806d-c269-455a-b301-dc52a87293ad`, named in issue #1) | n/a | A challenge card with the cover first and the prize and time left under it (`web/src/features/challenges/challenge-card.tsx`). Looked at, nothing copied. |
| internal CDP web reference | n/a | Embedding a Vite build in a Go binary, and the shadcn `base-nova` setup (`server/internal/webui`, `web/components.json`, `web/pnpm-workspace.yaml`) |

## Main dependencies

| Package | License |
| --- | --- |
| huma v2, pgx v5, goose v3, sqlc, testcontainers-go | MIT |
| River | MPL-2.0 |
| React, TanStack Router, Query, Form and Table, Base UI, input-otp, lucide-react, sonner, framer-motion, tw-animate-css, Tailwind CSS, Vite, hey-api openapi-ts, Playwright | MIT (Playwright: Apache-2.0) |
| Inter (`@fontsource-variable/inter`) | OFL-1.1 |
