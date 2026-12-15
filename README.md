# Technology Fast Track

An internal place where employees post ideas and say what they need to build them: data, budget, people or tools. They upvote and comment on each other's ideas, answer open challenges, and request perks to try their idea: credits, sandboxes, tools or mentor hours.

`docs/prototype.html` is a clickable HTML prototype that shows the direction only. What is built follows the references' real components and behaviour (see the brief in the first issue).

## What is in it

- **`server/`.** One Go binary, `fasttrack`, holds the API under `/api`, `/healthz`, `/readyz` and the web app, which is embedded.
- **`web/`.** A Vite and React single-page app.
- **`api/openapi.yaml`.** The API contract.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the map and [AGENTS.md](AGENTS.md) for the rules of the repository.

## Run it locally

You need Docker. To work on the code you also need Go (the version in `server/go.mod`), Node 24 and pnpm 12.

The whole thing, as the image runs it:

```sh
docker compose up --build
```

- **What starts.** PostgreSQL, Mailpit (mail at http://127.0.0.1:8025) and the server at http://127.0.0.1:8080.
- **Admins.** Make one with `docker compose exec server fasttrack admin grant admin@example.com`.
- **Sign-in codes.** Until an email provider is set, issue a code yourself:

```sh
docker compose exec server fasttrack auth issue-code -email admin@example.com
```

- **Email through Mailpit.** To have codes sent to Mailpit instead:

```sh
docker compose exec -T server fasttrack email configure -provider smtp -smtp-host mailpit -smtp-port 1025 \
  -smtp-security none -sender-address noreply@example.com
```

### Develop with live reload

```sh
docker compose up -d postgres mailpit
cd server && FASTTRACK_DATABASE_URL='postgres://fasttrack@127.0.0.1:5432/fasttrack?sslmode=disable' \
  FASTTRACK_DATABASE_PASSWORD=fasttrack-local \
  FASTTRACK_EMAIL_SETTINGS_KEY=bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1lbWFpbC1rZXk= \
  FASTTRACK_SIGN_IN_CODE_KEY=bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1jb2RlLWtleSE= \
  FASTTRACK_GUEST_KEY=bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1ndWVzdC1rZXk= \
  FASTTRACK_NETWORK_KEY=bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1uZXQta2V5ISE= \
  FASTTRACK_LOG_FORMAT=text go run ./cmd/fasttrack serve
cd web && pnpm install && pnpm dev   # http://127.0.0.1:5173, /api proxied to :8080
```

For screenshots and local work, `go run ./cmd/fasttrack seed -sample` (same environment) adds neutral sample
challenges and ideas once. Deploy never runs it: production starts with no idea or challenge.

## Checks

| Where | Command | What |
| --- | --- | --- |
| `server/` | `make verify` | tidy, sqlc, golangci-lint, tests on a real PostgreSQL (testcontainers, needs Docker) |
| `web/` | `pnpm check` | oxlint, oxfmt, TypeScript |
| `web/` | `pnpm build` | the production build |
| `web/` | `pnpm test:e2e` | Playwright, desktop and phone, against the built binary; needs PostgreSQL from `compose.yaml` |
| root | `docker build -f server/Dockerfile .` | the image that is deployed |

Deployment is described in [docs/runbooks/deploy.md](docs/runbooks/deploy.md).

## License

AGPL-3.0, see [LICENSE](LICENSE). What was copied or learned from others is listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
