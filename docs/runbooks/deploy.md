# Deploying production

Technology Fast Track runs as one container, `fasttrack-production-server`. It holds the Go server and the embedded web app, and sits beside its PostgreSQL, `fasttrack-production-postgres`, on a shared host. Adapted from second-bite's `docs/runbooks/ci-cd.md` (The host, The reverse proxy).

- **Releases.** `.github/workflows/release.yml` builds `ghcr.io/kl3init/tech-fast-track-server` on every push to `main`. It tags the image `sha-<sha>` and `main`.
- **Deployment.** There is no deploy workflow. An operator runs `infrastructure/deployment/deploy.sh` on the host with the image's digest.

## The host

- The host shares its Nginx Proxy Manager with other products:
  - container `proxy-manager`, image `jc21/nginx-proxy-manager:2.13.1`;
  - it publishes 80 and 443, and its admin UI listens on loopback only.
- The proxy reaches the server by container name over the existing external network `proxy-network`. Nothing of this product publishes a host port.
- Never change a container, file or setting of another product from here.
- Docker logs are rotated per service, at most 3 files of 20 MB (`compose.base.yaml`).

| Path | Owner, mode | Holds |
| --- | --- | --- |
| `/apps/fasttrack-production` | root, `0755` | the root |
| `.env.production` | root, `0600` | the variables of `infrastructure/deployment/.env.production.example` |
| `secrets/` | root, `0700` | `database-password`, `email-settings-key`, `sign-in-code-key`, `guest-key`, `network-key`, each owned by uid 65532 (the server's distroless `nonroot` user) with mode `0400` |
| `deployments/` | root, `0700` | `current.env`, the deployed image, and the deployment lock |
| `backups/` | root, `0700` | the five newest pre-deployment dumps |

### Provision the host once

The DNS A record for `fasttrack.vadan.app` points at the host; the owner adds it.

```sh
root=/apps/fasttrack-production
sudo install -d -o root -g root -m 0755 "$root"
sudo install -d -o root -g root -m 0700 "$root/deployments" "$root/backups" "$root/secrets"

cd "$root/secrets"
sudo sh -c 'umask 077; openssl rand -hex 32 > database-password'
sudo sh -c 'umask 077; openssl rand -base64 32 > email-settings-key'
sudo sh -c 'umask 077; openssl rand -base64 32 > sign-in-code-key'
sudo sh -c 'umask 077; openssl rand -base64 32 > guest-key'
sudo sh -c 'umask 077; openssl rand -base64 32 > network-key'
sudo chown 65532:65532 database-password email-settings-key sign-in-code-key guest-key network-key
sudo chmod 0400 database-password email-settings-key sign-in-code-key guest-key network-key

sudo install -o root -g root -m 0600 /dev/null "$root/.env.production"   # empty for now, see .env.production.example
```

Rules for the secrets:
- Never print a secret.
- A new `email-settings-key` cannot read the provider key sealed under the old one.
- A new `sign-in-code-key` voids the codes that are waiting.
- A new `guest-key` makes every guest browser a new guest: it loses its nickname and its upvotes count again.
- A new `network-key` only restarts the limits per network.
- `database-password` is read only when PostgreSQL's data volume is created.

### Deploy a release

From a checkout of the revision being released:

```sh
digest=$(docker buildx imagetools inspect ghcr.io/kl3init/tech-fast-track-server:sha-<sha> --format '{{json .Manifest.Digest}}' | tr -d '"')
sudo bash infrastructure/deployment/deploy.sh "ghcr.io/kl3init/tech-fast-track-server@$digest"
```

The script does the following:
1. Pulls the image by digest.
2. Dumps the database to `backups/` if it already runs.
3. Starts PostgreSQL, then the server, which runs its migrations as it starts.
4. Waits until both report healthy.
5. Records the image in `deployments/current.env`.

If the new server does not become healthy, the script starts the recorded image again. A migration is never undone: the dump stays for an operator.

### Configure email and the first admin

- **Email.** Sign-in codes are sent by email once a provider is set. Set it with the binary inside the container; the key is read from standard input:

  ```sh
  docker exec -i fasttrack-production-server fasttrack email configure -provider brevo -sender-address <address> -secret-stdin
  ```

- **Before email is configured, or for a test,** an operator issues a one-time code to stdout:

  ```sh
  docker exec fasttrack-production-server fasttrack auth issue-code -email <address>
  ```

- **The first admin.** After the first deploy, an operator grants it on the server. The address is the person's own and never goes in the repository. `admin revoke` makes an admin a member again, but never the last admin. Ported from second-bite `server/cmd/secondbite/admin.go`.

  ```sh
  docker exec fasttrack-production-server fasttrack admin grant <address>
  ```

### The reverse proxy

In Nginx Proxy Manager, create a proxy host:
- domain `fasttrack.vadan.app`;
- forwards to `http://fasttrack-production-server:8080`;
- a Let's Encrypt certificate, Force SSL, HTTP/2 and Block Common Exploits.

Then add the advanced configuration below. Nginx Proxy Manager leaves out its own `location /` when the advanced configuration has one.
- **Upstream as a variable.** nginx resolves the upstream per request, so the host keeps working while the container is replaced.
- **Client address.** The proxy is the edge, so it sets `X-Forwarded-For` itself, and the server's rate limits read the real client.

```nginx
location / {
    set $fasttrack_server fasttrack-production-server;
    proxy_pass http://$fasttrack_server:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-Host $host;
    proxy_set_header X-Forwarded-For $remote_addr;
    proxy_set_header Forwarded "";
    proxy_set_header X-Real-IP $remote_addr;
}
```

Check it from outside: `curl -fsS https://fasttrack.vadan.app/readyz` answers `204`, and `/` serves the web app.

## Failure and recovery

- **Logs.** Read them with `docker logs fasttrack-production-server`. The server writes JSON logs.
- **Roll back.** Run `deploy.sh` with the earlier digest. To find it:
  - `deployments/current.env` names the running image;
  - GHCR keeps every `sha-<sha>` tag.
- **Restore the database.** A rollback past a migration needs the matching dump from `backups/`, restored with `pg_restore`.
