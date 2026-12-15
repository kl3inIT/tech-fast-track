#!/usr/bin/env bash
# Rolls a verified release out to production on the shared host (docs/runbooks/deploy.md). The Deploy workflow
# (rollout.sh) uploads this script from its own revision, with the release's compositions and images.env, to
# <root>/incoming/<release>/ and runs it under the sudo rule of the deployment user:
#
#   sudo -n bash <root>/incoming/<release>/deploy.sh production <release> <actor> [--allow-older-release]
#       (registry token on standard input)
#   sudo -n bash <root>/incoming/<release>/deploy.sh production --recover
#
# <release> is <source SHA>-<Release run>-<attempt>. Adapted from second-bite's infrastructure/deployment/deploy.sh,
# with one environment and one application container.
#
# Production ends with a release running, whatever happens to the deployment:
# - a release older than the one running is refused before anything stops, unless --allow-older-release rolls back on
#   purpose;
# - once the server is stopped or replaced, a deployment that fails or receives SIGHUP, SIGINT or SIGTERM before its
#   release is accepted starts the release deployments/current.env records again, under the lock;
# - its output also goes to deployments/deploy.log through a tee that outlives the SSH session, so a cancelled job or a
#   lost connection does not kill it halfway;
# - --recover, which the workflow runs when its job fails or is cancelled, waits for the lock and starts the recorded
#   release when it is not what runs healthy, or when deployments/unaccepted says a deployment ended without accepting
#   its release.
# A migration is never undone: the pre-deployment dump stays for an operator.
set -euo pipefail
umask 077

fail() {
    echo "deploy: $*" >&2
    exit 1
}

usage="usage: deploy.sh production <release> <actor> [--allow-older-release] | deploy.sh production --recover"
[[ $# -ge 2 ]] || fail "$usage"
environment=$1
[[ "$environment" == production ]] || fail "environment must be production"
readonly environment project=fasttrack-production
readonly root="/apps/$project"
readonly env_file="$root/.env.production"
readonly deployments="$root/deployments"
readonly backups="$root/backups"
readonly record="$deployments/current.env"
# "<release> stop" or "<release> up" from the moment a deployment stops or replaces the server until its release is
# accepted or the recorded one runs again. It outlives a deployment killed outright, for --recover.
readonly unaccepted="$deployments/unaccepted"
readonly release_pattern='^([0-9a-f]{40})-([1-9][0-9]*)-[1-9][0-9]*$'
readonly image_pattern='^ghcr\.io/kl3init/tech-fast-track-server@sha256:[0-9a-f]{64}$'

mode=deploy
allow_older=false
if [[ $# -eq 2 && "$2" == --recover ]]; then
    mode=recover
else
    if [[ $# -eq 4 && "$4" == --allow-older-release ]]; then
        allow_older=true
    elif [[ $# -ne 3 ]]; then
        fail "$usage"
    fi
    release=$2
    actor=$3
    [[ "$release" =~ $release_pattern ]] || fail "release must be <sha>-<run>-<attempt>"
    sha=${BASH_REMATCH[1]}
    run=${BASH_REMATCH[2]}
    [[ "$actor" =~ ^[A-Za-z0-9][A-Za-z0-9-]*(\[bot\])?$ ]] || fail "actor is not a GitHub login"
    incoming="$root/incoming/$release"
fi
readonly mode allow_older

install -d -m 0700 "$deployments" "$backups"

# tee goes on writing the log when the SSH session that reads it closes, so a later write never kills this script
# with SIGPIPE while the server is stopped.
log="$deployments/deploy.log"
if [[ -f "$log" && "$(stat --format '%s' "$log")" -gt 1048576 ]]; then
    mv --force -- "$log" "$log.1"
fi
exec > >(trap '' HUP INT TERM PIPE; exec tee --append --output-error=warn-nopipe "$log") 2>&1
trap '' PIPE
echo "deploy: $(date --utc +%Y-%m-%dT%H:%M:%SZ) $mode $environment ${release:-}"

# One deployment at a time. Recovery waits for a deployment that still runs, since that one restores on its own if it
# fails, within the five minutes GitHub gives a cancelled job's last steps.
exec 9>"$deployments/lock"
if [[ "$mode" == recover ]]; then
    flock --timeout 240 9 ||
        fail "deploy.sh still runs and holds the lock; it restores the recorded release itself if it fails"
else
    flock --nonblock 9 || fail "another deployment holds the lock"
fi

[[ -f "$env_file" && ! -L "$env_file" ]] || fail "$env_file is missing or a symlink"
[[ "$(stat --format '%u %a' "$env_file")" == "0 600" ]] || fail "$env_file must be owned by root with mode 0600"
for secret in database-password email-settings-key sign-in-code-key guest-key network-key; do
    [[ -s "$root/secrets/$secret" ]] || fail "secret file $root/secrets/$secret is missing or empty"
done

# Every docker command runs without the lock and is killed when this script dies, so a pg_dump or an up left behind by
# a killed deployment never keeps the lock and races the recovery.
docker() {
    setpriv --pdeathsig KILL -- docker "$@" 9>&-
}

# Whether Release run id $1 is older than $2. Ids have no leading zero, so they compare by length, then as text.
older_run() {
    ((${#1} < ${#2})) || [[ ${#1} -eq ${#2} && "$1" < "$2" ]]
}

# A value of the accepted release, read as data from deployments/current.env; empty before the first deployment.
recorded() {
    local value
    value=$(grep --max-count=1 "^$1=" "$record" 2>/dev/null | cut --delimiter='=' --fields=2-) || true
    printf '%s' "$value"
}

recorded_release_running() {
    local state expected
    state=$(docker inspect --format \
        '{{.State.Running}} {{.Config.Image}} {{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' \
        "$project-server" 2>/dev/null) || return 1
    expected="true $(recorded FASTTRACK_SERVER_IMAGE)"
    [[ "$state" == "$expected healthy" || "$state" == "$expected none" ]]
}

mark_unaccepted() {
    printf '%s %s\n' "$release" "$1" >"$unaccepted.new"
    mv --force -- "$unaccepted.new" "$unaccepted"
}

# A stop the Engine has received goes on after the docker CLI that sent it is killed: wait for it to end before the
# server starts again.
wait_for_a_stop_in_flight() {
    local deadline=$((SECONDS + 30))
    [[ -f "$unaccepted" && "$(cut --delimiter=' ' --fields=2 "$unaccepted")" == stop ]] || return 0
    while ((SECONDS < deadline)) &&
        [[ "$(docker inspect --format '{{.State.Running}}' "$project-server" 2>/dev/null)" == true ]]; do
        sleep 1
    done
}

# Starts the accepted release again with the compositions it was deployed with, which the bundle cleanup keeps. Its
# image is on the host, so nothing is pulled; the server is recreated, since Compose keeps a running container of the
# same image even when it is unhealthy.
restore_recorded_release() {
    local accepted bundle file
    accepted=$(recorded FASTTRACK_RELEASE)
    if [[ ! "$accepted" =~ $release_pattern ]]; then
        echo "deploy: no accepted release is recorded in $record; nothing to restore" >&2
        return 1
    fi
    bundle="$root/incoming/$accepted"
    for file in compose.base.yaml compose.production.yaml; do
        if [[ ! -f "$bundle/$file" || -L "$bundle/$file" ]]; then
            echo "deploy: $bundle/$file is missing; cannot restore $accepted" >&2
            return 1
        fi
    done
    echo "deploy: restoring $accepted on $environment" >&2
    wait_for_a_stop_in_flight
    local recorded_compose=(docker compose --project-name "$project" --env-file "$env_file" --env-file "$record"
        --file "$bundle/compose.base.yaml" --file "$bundle/compose.production.yaml")
    "${recorded_compose[@]}" up --detach --remove-orphans --pull never || return 1
    "${recorded_compose[@]}" up --detach --wait --wait-timeout 300 --pull never --force-recreate --no-deps server ||
        return 1
    recorded_release_running || return 1
    rm -f -- "$unaccepted"
    echo "deploy: $accepted is running on $environment again" >&2
}

if [[ "$mode" == recover ]]; then
    trap '' HUP INT TERM
    if [[ ! -f "$record" ]]; then
        fail "no release has been accepted on $environment; there is nothing to bring back"
    elif [[ ! -f "$unaccepted" ]] && recorded_release_running; then
        echo "deploy: $(recorded FASTTRACK_RELEASE) is running on $environment; nothing to recover"
    else
        restore_recorded_release || fail "the accepted release did not start again; follow docs/runbooks/deploy.md"
    fi
    exit 0
fi

# Once the server is stopped or replaced, the release is either accepted or the recorded one runs again. The traps run
# between commands, so the lock is still held while the release is restored.
touched=false
accepted=false
finish() {
    local status=$?
    trap '' HUP INT TERM
    set +e
    if [[ "$touched" == true && "$accepted" == false ]]; then
        echo "deploy: $release was not accepted (exit status $status)" >&2
        restore_recorded_release || echo "deploy: $environment may be down; follow docs/runbooks/deploy.md" >&2
    fi
    [[ -z "${DOCKER_CONFIG:-}" ]] || rm -rf -- "$DOCKER_CONFIG"
    exit "$status"
}
trap finish EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

running=$(recorded FASTTRACK_RELEASE)
if [[ "$allow_older" == false && "$running" =~ $release_pattern ]] && older_run "$run" "${BASH_REMATCH[2]}"; then
    fail "$release is older than $running, which runs on $environment; pass --allow-older-release to roll back"
fi

for file in images.env compose.base.yaml compose.production.yaml; do
    [[ -f "$incoming/$file" && ! -L "$incoming/$file" ]] || fail "$incoming/$file is missing"
done

# images.env is read as data, never sourced.
release_value() {
    local value
    value=$(grep --max-count=1 "^$1=" "$incoming/images.env" | cut --delimiter='=' --fields=2-) || true
    printf '%s' "$value"
}
image=$(release_value FASTTRACK_SERVER_IMAGE)
[[ "$(release_value FASTTRACK_SOURCE_SHA)" == "$sha" ]] || fail "images.env names another revision"
[[ "$image" =~ $image_pattern ]] || fail "unexpected server image"

# The workflow's short-lived token pulls the private image; its credential file goes when this script exits (finish).
registry_token=$(cat)
[[ -n "$registry_token" ]] || fail "no registry token on standard input"
DOCKER_CONFIG=$(mktemp --directory)
export DOCKER_CONFIG
printf '%s' "$registry_token" | docker login ghcr.io --username "$actor" --password-stdin >/dev/null
unset registry_token
docker pull --quiet "$image" >/dev/null
revision=$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$image")
[[ "$revision" == "$sha" ]] || fail "$image was built from $revision, not $sha"
docker logout ghcr.io >/dev/null

compose=(docker compose --project-name "$project"
    --env-file "$env_file" --env-file "$incoming/images.env"
    --file "$incoming/compose.base.yaml" --file "$incoming/compose.production.yaml")
"${compose[@]}" config --quiet

# Before the server migrates a database that holds data, stop the writer and keep a dump that pg_restore can read.
if [[ "$(docker inspect --format '{{.State.Running}}' "$project-postgres" 2>/dev/null || true)" == true ]]; then
    touched=true
    mark_unaccepted stop
    "${compose[@]}" stop server
    dump="$backups/pre-deploy-$release.dump"
    docker exec "$project-postgres" timeout 180 pg_dump --username=fasttrack --dbname=fasttrack --format=custom >"$dump"
    docker exec --interactive "$project-postgres" pg_restore --list <"$dump" >/dev/null
    echo "deploy: database saved to $dump"
fi

# PostgreSQL first, then the server, which migrates as it starts; --wait returns once both are healthy.
touched=true
mark_unaccepted up
"${compose[@]}" up --detach --wait --wait-timeout 300 --remove-orphans

revision=$(docker inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$project-server")
[[ "$revision" == "$sha" ]] || fail "$project-server runs $revision, not $sha"

# The accepted release, and the one before it as the target of a manual rollback. current.env is replaced in one
# rename, so an interruption leaves either record whole.
{
    cat "$incoming/images.env"
    printf 'FASTTRACK_RELEASE=%s\nFASTTRACK_DEPLOYED_BY=%s\nFASTTRACK_DEPLOYED_AT=%s\n' \
        "$release" "$actor" "$(date --utc +%Y-%m-%dT%H:%M:%SZ)"
} >"$record.new"
if [[ -f "$record" && "$(recorded FASTTRACK_RELEASE)" != "$release" ]]; then
    cp "$record" "$deployments/previous.env"
fi
mv --force -- "$record.new" "$record"
accepted=true
rm -f -- "$unaccepted"

# Keep the bundles of the current and previous releases and the five newest pre-deployment dumps.
keep=""
for kept in "$record" "$deployments/previous.env"; do
    if [[ -f "$kept" ]]; then
        keep+="$(sed --quiet 's/^FASTTRACK_RELEASE=//p' "$kept")"$'\n'
    fi
done
for directory in "$root"/incoming/*/; do
    name=$(basename "$directory")
    grep --quiet --fixed-strings --line-regexp "$name" <<<"$keep" || rm -rf -- "$directory"
done
find "$backups" -maxdepth 1 -name 'pre-deploy-*.dump' -printf '%T@ %p\n' | sort --numeric-sort --reverse |
    tail --lines=+6 | cut --delimiter=' ' --fields=2- | xargs --no-run-if-empty rm -f --

# Keep the images of the current and previous releases and remove older images of this repository only: never prune,
# which would act on the other products of the host.
keep_images=$(sed --quiet 's/^FASTTRACK_SERVER_IMAGE=//p' "$record" "$deployments/previous.env" 2>/dev/null || true)
docker image ls --digests --format '{{.Repository}}@{{.Digest}} {{.ID}}' |
    grep --extended-regexp '^ghcr\.io/kl3init/tech-fast-track-server@sha256:' |
    while read -r reference id; do
        grep --quiet --fixed-strings --line-regexp "$reference" <<<"$keep_images" ||
            docker image rm "$id" >/dev/null 2>&1 || true
    done || true

echo "deploy: $release is running on $environment"
