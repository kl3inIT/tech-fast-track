# Technology Fast Track repository guide

Adapted from second-bite's `AGENTS.md`.

## Where to look

| Need | Read |
| --- | --- |
| System map and module boundaries | [ARCHITECTURE.md](ARCHITECTURE.md) |
| Running it locally | [README.md](README.md) |
| The API contract | [api/openapi.yaml](api/openapi.yaml), generated from the server |
| Deployment | [docs/runbooks/deploy.md](docs/runbooks/deploy.md) |
| What was learned or copied from others | [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) |

## Operating rules

- **Branches and pull requests.**
  - One branch and one pull request per issue. The pull request says `Refs #<n>` or `Closes #<n>`.
  - A change reaches `main` only through its pull request, once CI is green and a reviewer has approved it. Never push to `main` directly.
- **Build from references.**
  - Every screen and backend piece is learned from a reference's real code.
  - The pull request names the file and line it came from in its `## Sources` table.
  - A piece no reference has is left out or asked about, not invented.
  - Something learned or copied from a third party gets a row in `THIRD_PARTY_NOTICES.md`.
  - The repository is AGPL-3.0 (`LICENSE`), so Quackback and Upvora code (AGPL-3.0) may be copied as it is. Prefer the original source over a project that copied it.
  - A copied file starts with `// Copied from <project> <path> @<commit> (<license>); changed: ...`. A copied token block in `web/src/index.css` has a header with the same facts.
- **The repository is public.**
  - No company, partner or fund names. No internal hostnames or links, no real email addresses, no secret, in code, seed data, docs, commits or pull requests.
  - Seed only neutral sample data, with `example.com` addresses.
  - Record only where a secret is kept.
- **UI copy is Vietnamese.** Repository documents and code comments are English.
- **Web components.**
  - UI components come from `shadcn add` (style `base-nova`, on Base UI) and stay as shipped.
  - A component that has to change starts with a `// Changed from shadcn: ...` comment.
- **Generated code is never edited by hand.** Regenerate it instead:
  - `server/internal/*/internal/db` with `go tool sqlc generate`;
  - `api/openapi.yaml` with `go test ./cmd/fasttrack -run TestOpenAPIDocumentIsCurrent -update`;
  - `web/src/api/generated` with `pnpm generate:api`;
  - `web/src/routeTree.gen.ts`, written by the router plugin.
- **Migrations.** A migration on `main` may have run in production: add one, never change, rename or remove one.
- **Comments.** Default to none. Write 1–4 lines only for a non-obvious invariant, an external quirk or a `From:` reference.
- **Checks.** Before pushing, run the checks CI runs:
  - `make verify` in `server/`;
  - `pnpm check && pnpm build && pnpm test:e2e` in `web/`.
