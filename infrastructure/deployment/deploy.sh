#!/usr/bin/env bash
# Rolls a release of the server image out to production on the host (docs/runbooks/deploy.md). Adapted from
# second-bite's infrastructure/deployment/deploy.sh, without its workflow upload and staging environment: an operator
# runs it from a checkout of the revision being deployed.
#
#   sudo bash infrastructure/deployment/deploy.sh ghcr.io/kl3init/tech-fast-track-server@sha256:<digest>
#
# It pulls the image by digest, keeps a dump of the database, starts PostgreSQL and the server and waits until both are
# healthy. If the new release does not become healthy, the one recorded in deployments/current.env starts again.
# A migration is never undone: the pre-deployment dump stays for an operator.
set -euo pipefail
umask 077

fail() {
    echo "deploy: $*" >&2
    exit 1
}

[[ $# -eq 1 ]] || fail "usage: deploy.sh ghcr.io/kl3init/tech-fast-track-server@sha256:<digest>"
image=$1
[[ "$image" =~ ^ghcr\.io/kl3init/tech-fast-track-server@sha256:[0-9a-f]{64}$ ]] || fail "unexpected server image"

readonly project=fasttrack-production
readonly root="/apps/$project"
readonly env_file="$root/.env.production"
readonly deployments="$root/deployments"
readonly backups="$root/backups"
readonly record="$deployments/current.env"
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
readonly here

install -d -m 0700 "$deployments" "$backups"
exec 9>"$deployments/lock"
flock --nonblock 9 || fail "another deployment holds the lock"

[[ -f "$env_file" && ! -L "$env_file" ]] || fail "$env_file is missing or a symlink"
[[ "$(stat --format '%u %a' "$env_file")" == "0 600" ]] || fail "$env_file must be owned by root with mode 0600"
for secret in database-password email-settings-key sign-in-code-key guest-key network-key; do
    [[ -s "$root/secrets/$secret" ]] || fail "secret file $root/secrets/$secret is missing or empty"
done
docker network inspect proxy-network >/dev/null 2>&1 || fail "the external network proxy-network is missing"

compose() {
    FASTTRACK_SERVER_IMAGE=$1 docker compose --project-name "$project" --env-file "$env_file" \
        --file "$here/compose.base.yaml" --file "$here/compose.production.yaml" "${@:2}"
}

docker pull --quiet "$image" >/dev/null
compose "$image" config --quiet

previous=$(sed --quiet 's/^FASTTRACK_SERVER_IMAGE=//p' "$record" 2>/dev/null || true)
restore() {
    local status=$?
    trap - EXIT
    if [[ $status -ne 0 && -n "$previous" && "$previous" != "$image" ]]; then
        echo "deploy: $image was not accepted; starting $previous again" >&2
        compose "$previous" up --detach --wait --wait-timeout 300 --pull never --force-recreate server ||
            echo "deploy: production may be down; follow docs/runbooks/deploy.md" >&2
    fi
    exit "$status"
}
trap restore EXIT

# Before the server migrates a database that holds data, stop the writer and keep a dump that pg_restore can read.
if [[ "$(docker inspect --format '{{.State.Running}}' "$project-postgres" 2>/dev/null || true)" == true ]]; then
    compose "$image" stop server
    dump="$backups/pre-deploy-$(date --utc +%Y%m%dT%H%M%SZ).dump"
    docker exec "$project-postgres" timeout 180 pg_dump --username=fasttrack --dbname=fasttrack --format=custom >"$dump"
    docker exec --interactive "$project-postgres" pg_restore --list <"$dump" >/dev/null
    echo "deploy: database saved to $dump"
fi

# PostgreSQL first, then the server, which migrates as it starts; --wait returns once both are healthy.
compose "$image" up --detach --wait --wait-timeout 300 --remove-orphans

[[ "$(docker inspect --format '{{.Config.Image}}' "$project-server")" == "$image" ]] ||
    fail "$project-server does not run $image"

printf 'FASTTRACK_SERVER_IMAGE=%s\nFASTTRACK_DEPLOYED_AT=%s\n' "$image" "$(date --utc +%Y-%m-%dT%H:%M:%SZ)" >"$record.new"
mv --force -- "$record.new" "$record"

# Keep the five newest pre-deployment dumps.
find "$backups" -maxdepth 1 -name 'pre-deploy-*.dump' -printf '%T@ %p\n' | sort --numeric-sort --reverse |
    tail --lines=+6 | cut --delimiter=' ' --fields=2- | xargs --no-run-if-empty rm -f --

echo "deploy: $image is running on production"
