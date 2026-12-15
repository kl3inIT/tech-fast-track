# Deploying production

Technology Fast Track runs as one container, `fasttrack-production-server`. It holds the Go server and the embedded web app, and sits beside its PostgreSQL, `fasttrack-production-postgres`, on a shared host. Adapted from second-bite's `docs/runbooks/ci-cd.md` (The host, Provision the host once, GitHub configuration, The reverse proxy, Failure and recovery).

- **Releases.** `.github/workflows/release.yml` builds `ghcr.io/kl3init/tech-fast-track-server` on every push to `main` that changes `server/`, `web/` or `infrastructure/deployment/`. It tags the image `sha-<sha>` and `main` and checks that it starts. Its job `Publish release` then uploads the artifact `release-<sha>`: `images.env`, naming the image by digest.
- **Deployment.** `.github/workflows/deploy.yml` runs after every successful Release run on `main`, in the GitHub environment `production`, one at a time (concurrency group `fasttrack-production`, never cancelled). It skips a Release run that a newer one follows. Dispatched by hand with a Release run id, it deploys that release again, or rolls back to it with `allow_older_release`.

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
| `incoming/` | `fasttrack-prod-ci`, `0700` | one directory per uploaded release, `<sha>-<Release run>-<attempt>`; `deploy.sh` keeps the current and previous ones |
| `deployments/` | root, `0700` | `current.env` and `previous.env` (the accepted release and the one before it), `deploy.log`, the deployment lock |
| `backups/` | root, `0700` | the five newest pre-deployment dumps |

### Provision the host once

The DNS A record for `fasttrack.vadan.app` points at the host; the owner adds it.

**The deployment user and the directories.** Run these in a session as an administrator of the host.
- The user has no password and is not in the `docker` group.
- Its one sudo rule runs only an uploaded `deploy.sh`.
- It needs a home directory: `--system` alone gives it `/nonexistent`, and SSH then finds no `authorized_keys`.

```sh
sudo adduser --system --group --home /home/fasttrack-prod-ci --shell /bin/bash fasttrack-prod-ci
sudo chmod 0750 /home/fasttrack-prod-ci
root=/apps/fasttrack-production
sudo install -d -o root -g root -m 0755 "$root"
sudo install -d -o fasttrack-prod-ci -g fasttrack-prod-ci -m 0700 "$root/incoming"
sudo install -d -o root -g root -m 0700 "$root/deployments" "$root/backups" "$root/secrets"
echo 'fasttrack-prod-ci ALL=(root) NOPASSWD: /usr/bin/bash /apps/fasttrack-production/incoming/*/deploy.sh *' |
  sudo tee /etc/sudoers.d/fasttrack-prod-ci >/dev/null
sudo chmod 0440 /etc/sudoers.d/fasttrack-prod-ci && sudo visudo -c
```

**The deployment key.** It can upload a script that sudo then runs, so it carries root on this host. Make a new key pair for this product only, and keep its private half nowhere but the GitHub environment. Make it on the operator's machine, in a private temporary directory:

```sh
ssh-keygen -t ed25519 -N '' -C fasttrack-prod-ci -f "$TMPDIR/fasttrack-prod-ci"
```

On the host, its `authorized_keys` line starts with `restrict`, so it opens no forwarding or terminal:

```sh
sudo install -d -o fasttrack-prod-ci -g fasttrack-prod-ci -m 0700 /home/fasttrack-prod-ci/.ssh
echo 'restrict ssh-ed25519 <public key from fasttrack-prod-ci.pub> fasttrack-prod-ci' |
  sudo tee /home/fasttrack-prod-ci/.ssh/authorized_keys >/dev/null
sudo chown fasttrack-prod-ci:fasttrack-prod-ci /home/fasttrack-prod-ci/.ssh/authorized_keys
sudo chmod 0600 /home/fasttrack-prod-ci/.ssh/authorized_keys
```

**The secrets.** Generate them on the host:

```sh
cd /apps/fasttrack-production/secrets
sudo sh -c 'umask 077; openssl rand -hex 32 > database-password'
sudo sh -c 'umask 077; openssl rand -base64 32 > email-settings-key'
sudo sh -c 'umask 077; openssl rand -base64 32 > sign-in-code-key'
sudo sh -c 'umask 077; openssl rand -base64 32 > guest-key'
sudo sh -c 'umask 077; openssl rand -base64 32 > network-key'
sudo chown 65532:65532 database-password email-settings-key sign-in-code-key guest-key network-key
sudo chmod 0400 database-password email-settings-key sign-in-code-key guest-key network-key

sudo install -o root -g root -m 0600 /dev/null /apps/fasttrack-production/.env.production   # see .env.production.example
```

Rules for the secrets:
- Never print a secret.
- A new `email-settings-key` cannot read the provider key sealed under the old one.
- A new `sign-in-code-key` voids the codes that are waiting.
- A new `guest-key` makes every guest browser a new guest: it loses its nickname and its upvotes count again.
- A new `network-key` only restarts the limits per network.
- `database-password` is read only when PostgreSQL's data volume is created.

### GitHub configuration

The environment `production`, its deployment branches limited to `main`, holds:

| Name | Value |
| --- | --- |
| variable `PRODUCTION_HOST` | the host's address |
| variable `PRODUCTION_USER` | `fasttrack-prod-ci` |
| variable `PRODUCTION_KNOWN_HOSTS` | the host's `ssh-ed25519` key as a `known_hosts` line, read on the host itself |
| secret `PRODUCTION_SSH_KEY` | the private half of the deployment key |

On the host, print its key line: `awk '{print "<host address>", $1, $2}' /etc/ssh/ssh_host_ed25519_key.pub`. Then, on the operator's machine:

```sh
repo=kl3inIT/tech-fast-track
echo '{"deployment_branch_policy":{"protected_branches":false,"custom_branch_policies":true}}' |
  gh api --method PUT "repos/$repo/environments/production" --input -
gh api --method POST "repos/$repo/environments/production/deployment-branch-policies" -f name=main -f type=branch
gh variable set PRODUCTION_HOST --env production --repo "$repo" --body '<host address>'
gh variable set PRODUCTION_USER --env production --repo "$repo" --body fasttrack-prod-ci
gh variable set PRODUCTION_KNOWN_HOSTS --env production --repo "$repo" --body '<host address> ssh-ed25519 <host key>'
gh secret set PRODUCTION_SSH_KEY --env production --repo "$repo" <"$TMPDIR/fasttrack-prod-ci"
rm -f -- "$TMPDIR/fasttrack-prod-ci" "$TMPDIR/fasttrack-prod-ci.pub"
```

### How a release is deployed

1. **The workflow checks the release.** The Release run must be a completed, successful `push` run of `release.yml` on `main` of this repository, and its `Publish release` job must have succeeded.
2. **It uploads the release.** Its shell is `infrastructure/deployment/rollout.sh`. It copies three things over SSH to `incoming/<release>/`:
   - `images.env`, from the Release run's artifact;
   - `compose.base.yaml` and `compose.production.yaml`, from the release's commit;
   - `deploy.sh`, from the workflow's own revision of `main`.
3. **It runs `deploy.sh` on the host**, sending the job's registry token on standard input:

   ```sh
   sudo -n bash /apps/fasttrack-production/incoming/<release>/deploy.sh production <release> <actor> [--allow-older-release]
   ```

   `deploy.sh` checks its arguments and the bundle, then:
   - refuses a release older than the one running, unless `--allow-older-release`;
   - logs in to `ghcr.io` with the token in a temporary Docker configuration, pulls the image by digest, and checks that it was built from the release's commit;
   - stops the server and dumps the database to `backups/` if PostgreSQL already runs;
   - starts PostgreSQL, then the server, which runs its migrations as it starts, and waits until both report healthy;
   - records the release in `deployments/current.env`, and the one before it in `previous.env`;
   - removes the other bundles of `incoming/`, the older dumps, and the images of this repository that neither record names.

   If the new release is not accepted, the script starts the release `current.env` records again. It does the same if it receives SIGHUP, SIGINT or SIGTERM after it stopped the server. Its output also goes to `deployments/deploy.log`, and it goes on to its end when the SSH session drops.
4. **On a failed or cancelled job**, the workflow runs `deploy.sh production --recover`. It waits for a deployment still running, then starts the recorded release if that is not what runs healthy.
5. **It asks `https://fasttrack.vadan.app/readyz`** from the runner and prints the answer. A missing proxy host or DNS record gives a warning, not a failure.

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
- **Read the state** as root:

  ```sh
  cd /apps/fasttrack-production
  cat deployments/current.env deployments/previous.env
  tail -n 100 deployments/deploy.log
  docker compose --project-name fasttrack-production ps
  ```

- **The recorded release is not running**, after a deployment killed outright or a reboot: start it again as the workflow does.

  ```sh
  release=$(sed --quiet 's/^FASTTRACK_RELEASE=//p' deployments/current.env)
  sudo bash "incoming/$release/deploy.sh" production --recover
  ```

- **Roll back.** Dispatch the Deploy workflow with the Release run named in `previous.env` (`FASTTRACK_RELEASE` is `<sha>-<run>-<attempt>`) and `allow_older_release`:

  ```sh
  gh workflow run deploy.yml --repo kl3inIT/tech-fast-track -f ci_run_id=<run> -f allow_older_release=true
  ```

- **Restore the database.** A migration is never undone. A rollback past a migration needs the matching dump from `backups/`, restored with `pg_restore`. Restoring discards every write made after the dump.
