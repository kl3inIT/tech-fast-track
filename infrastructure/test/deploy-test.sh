#!/usr/bin/env bash
# Runs infrastructure/deployment/deploy.sh against fake-docker, directly and through rollout.sh, the Deploy workflow's
# own shell, with stand-ins for ssh, scp and sudo, and checks its argument and bundle checks and what the host is left
# running after a deployment that succeeds, fails, is interrupted, is killed or is refused. Adapted from second-bite's
# infrastructure/test/deploy-test.sh.
#
#   bash infrastructure/test/deploy-test.sh          as a user allowed to create user namespaces
#   sudo bash infrastructure/test/deploy-test.sh     elsewhere, as CI does
#
# deploy.sh works in /apps/fasttrack-production, so the test mounts an empty tmpfs on /apps in a mount namespace of its
# own; /apps must exist (sudo install -d /apps) and is left untouched.
set -euo pipefail

here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
if [[ "${DEPLOY_TEST_NAMESPACE:-}" != 1 ]]; then
    [[ -d /apps ]] || { echo "deploy-test: /apps must exist; create it with sudo install -d /apps" >&2; exit 1; }
    if [[ "$(id -u)" -eq 0 ]]; then
        exec env DEPLOY_TEST_NAMESPACE=1 unshare --mount --fork bash "${BASH_SOURCE[0]}" "$@"
    fi
    exec env DEPLOY_TEST_NAMESPACE=1 unshare --user --map-root-user --mount --fork bash "${BASH_SOURCE[0]}" "$@"
fi

mount -t tmpfs -o mode=0755 tmpfs /apps
work=$(mktemp --directory)
trap 'rm -rf -- "$work"' EXIT
mkdir "$work/bin"
install -m 0755 "$here/fake-docker" "$work/bin/docker"
# The runner's ssh and scp reach the host as the test's own shell; sudo -n runs the command as it is.
cat >"$work/bin/ssh" <<'EOF_SSH'
#!/usr/bin/env bash
echo "ssh ${*: -1}" >>"$FAKE_DOCKER_STATE/remote-calls"
exec bash -c "${*: -1}"
EOF_SSH
cat >"$work/bin/scp" <<'EOF_SCP'
#!/usr/bin/env bash
echo "scp $*" >>"$FAKE_DOCKER_STATE/remote-calls"
shift 2
destination=${*: -1}
cp -- "${@:1:$#-1}" "${destination#deploy-target:}"
EOF_SCP
cat >"$work/bin/sudo" <<'EOF_SUDO'
#!/usr/bin/env bash
[[ "$1" == -n ]] && shift
exec "$@"
EOF_SUDO
chmod 0755 "$work/bin/ssh" "$work/bin/scp" "$work/bin/sudo"
export PATH="$work/bin:$PATH" FAKE_DOCKER_STATE="$work/state"

readonly root=/apps/fasttrack-production
sha_old=$(printf 'a%.0s' {1..40})
sha_new=$(printf 'b%.0s' {1..40})
sha_older=$(printf 'c%.0s' {1..40})
old="$sha_old-100-1"     # running before each test
new="$sha_new-200-1"     # the release being deployed
older="$sha_older-50-1"  # a release older than the running one

sha_of() { printf '%s' "${1%%-*}"; }
image_of() { printf 'ghcr.io/kl3init/tech-fast-track-server@sha256:%s%s' "$1" "${1:0:24}"; }

# The files the Deploy workflow uploads for a release.
upload() {
    local release=$1 sha directory
    sha=$(sha_of "$release")
    directory="$root/incoming/$release"
    install -d -m 0700 "$directory"
    printf 'FASTTRACK_SOURCE_SHA=%s\nFASTTRACK_SERVER_IMAGE=%s\n' "$sha" "$(image_of "$sha")" >"$directory/images.env"
    cp "$here/../deployment/deploy.sh" "$here/../deployment/compose.base.yaml" \
        "$here/../deployment/compose.production.yaml" "$directory/"
    printf '%s %s\n' "$(image_of "$sha")" "$sha" >>"$FAKE_DOCKER_STATE/revisions"
}

# A provisioned host that runs $old, as deploy.sh recorded it, with its database up.
provision() {
    rm -rf -- "$FAKE_DOCKER_STATE" "$root"
    mkdir -p "$FAKE_DOCKER_STATE/containers"
    touch "$FAKE_DOCKER_STATE/revisions"
    install -d -m 0755 "$root"
    install -d -m 0700 "$root/incoming" "$root/deployments" "$root/backups" "$root/secrets"
    install -m 0600 /dev/null "$root/.env.production"
    local secret
    for secret in database-password email-settings-key sign-in-code-key guest-key network-key; do
        echo secret >"$root/secrets/$secret"
    done
    upload "$old"
    upload "$new"
    upload "$older"
    {
        cat "$root/incoming/$old/images.env"
        printf 'FASTTRACK_RELEASE=%s\nFASTTRACK_DEPLOYED_BY=tester\nFASTTRACK_DEPLOYED_AT=2026-12-01T00:00:00Z\n' "$old"
    } >"$root/deployments/current.env"
    echo "postgres running" >"$FAKE_DOCKER_STATE/containers/fasttrack-production-postgres"
    echo "$(image_of "$sha_old") running" >"$FAKE_DOCKER_STATE/containers/fasttrack-production-server"
    : >"$FAKE_DOCKER_STATE/calls"
    : >"$FAKE_DOCKER_STATE/remote-calls"
    rm -rf -- "$work/runner"
}

# deploy <release> [argument...]: runs deploy.sh as the workflow does; sets $status and $output.
deploy() {
    local release=$1
    shift
    status=0
    output=$(env --default-signal bash "$root/incoming/$release/deploy.sh" production "$release" tester "$@" \
        <<<"registry-token" 2>&1) || status=$?
}

# run_deploy <argument...>: runs the deploy.sh of $new with exactly these arguments and the registry token.
run_deploy() {
    status=0
    output=$(env --default-signal bash "$root/incoming/$new/deploy.sh" "$@" <<<"registry-token" 2>&1) || status=$?
}

recover() {
    status=0
    output=$(env --default-signal bash "$root/incoming/$new/deploy.sh" production --recover </dev/null 2>&1) ||
        status=$?
}

# workflow <upload|recover> <release> [allow older]: the steps of the Deploy workflow; sets $status and $output.
workflow() {
    local step=$1 release=$2 allow=${3:-false} arguments=("$1")
    if [[ "$step" == upload ]]; then
        rm -rf -- "$work/release" "$work/release-source"
        mkdir -p "$work/release" "$work/release-source/infrastructure/deployment"
        cp "$root/incoming/$release/images.env" "$work/release/"
        cp "$here/../deployment/compose.base.yaml" "$here/../deployment/compose.production.yaml" \
            "$work/release-source/infrastructure/deployment/"
        rm -rf -- "${root:?}/incoming/$release"
        arguments+=(release release-source)
    fi
    mkdir -p "$work/runner/deploy-ssh"
    touch "$work/runner/deploy-ssh/config" "$work/summary"
    status=0
    output=$(cd "$work" && RELEASE=$release ALLOW_OLDER_RELEASE=$allow REGISTRY_TOKEN=registry-token \
        GITHUB_ACTOR=tester RUNNER_TEMP="$work/runner" GITHUB_STEP_SUMMARY="$work/summary" \
        env --default-signal bash "$here/../deployment/rollout.sh" "${arguments[@]}" 2>&1) || status=$?
}

problem() {
    echo "    $*"
    printf '%s\n' "$output" | sed 's/^/    | /'
    exit 1
}
expect_status() { [[ "$status" == "$1" ]] || problem "exit status $status, expected $1"; }
expect_running() {
    local release=$1 actual
    actual=$(cat "$FAKE_DOCKER_STATE/containers/fasttrack-production-server")
    [[ "$actual" == "$(image_of "$(sha_of "$release")") running" ]] ||
        problem "fasttrack-production-server is '$actual', expected $release running"
}
expect_recorded() {
    local record=$1 release=$2 actual
    actual=$(sed --quiet 's/^FASTTRACK_RELEASE=//p' "$root/deployments/$record.env" 2>/dev/null || true)
    [[ "$actual" == "$release" ]] || problem "$record.env records '$actual', expected $release"
}
expect_calls() {
    local count
    count=$(grep --count --fixed-strings -- "$1" "$FAKE_DOCKER_STATE/calls" || true)
    [[ "$count" == "$2" ]] || problem "docker was called $count times with '$1', expected $2"
}
expect_output() { grep --quiet --fixed-strings -- "$1" <<<"$output" || problem "the output does not say '$1'"; }

test_success_records_the_release_and_prunes_old_bundles() {
    provision
    deploy "$new"
    expect_status 0
    expect_running "$new"
    expect_recorded current "$new"
    expect_recorded previous "$old"
    expect_calls "stop server" 1
    expect_calls " up " 1
    [[ "$(cat "$FAKE_DOCKER_STATE/login")" == registry-token ]] || problem "docker login did not read the token"
    [[ -s "$root/backups/pre-deploy-$new.dump" ]] || problem "no pre-deployment dump"
    [[ -d "$root/incoming/$old" && ! -e "$root/incoming/$older" ]] ||
        problem "the bundles of the current and previous releases are not the only ones kept"
    grep --quiet --fixed-strings "$new is running on production" "$root/deployments/deploy.log" ||
        problem "deployments/deploy.log does not hold the deployment's output"
}

test_arguments_are_checked_before_anything_runs() {
    local arguments
    for arguments in "staging $new tester" "production not-a-release tester" "production $new bad;actor" \
        "production $new" "production $new tester --force" "production --recover now"; do
        provision
        # shellcheck disable=SC2086 # each case is a list of words
        run_deploy $arguments
        expect_status 1
        expect_calls "" 0
        [[ ! -e "$root/deployments/deploy.log" ]] || problem "'$arguments' got past the argument checks"
    done
}

test_a_missing_bundle_file_is_refused_before_anything_stops() {
    local file
    for file in images.env compose.base.yaml compose.production.yaml; do
        provision
        rm "$root/incoming/$new/$file"
        deploy "$new"
        expect_status 1
        expect_output "$root/incoming/$new/$file is missing"
        expect_calls "compose" 0
        expect_running "$old"
    done
}

test_images_env_of_another_revision_is_refused() {
    provision
    cp "$root/incoming/$old/images.env" "$root/incoming/$new/images.env"
    deploy "$new"
    expect_status 1
    expect_output "images.env names another revision"
    expect_calls "compose" 0
}

test_an_image_not_named_by_digest_is_refused() {
    provision
    printf 'FASTTRACK_SOURCE_SHA=%s\nFASTTRACK_SERVER_IMAGE=ghcr.io/kl3init/tech-fast-track-server:main\n' "$sha_new" \
        >"$root/incoming/$new/images.env"
    deploy "$new"
    expect_status 1
    expect_output "unexpected server image"
    expect_calls "compose" 0
}

test_a_missing_registry_token_is_refused() {
    provision
    status=0
    output=$(env --default-signal bash "$root/incoming/$new/deploy.sh" production "$new" tester </dev/null 2>&1) ||
        status=$?
    expect_status 1
    expect_output "no registry token on standard input"
    expect_calls "compose" 0
}

test_a_loose_environment_file_is_refused() {
    provision
    chmod 0644 "$root/.env.production"
    deploy "$new"
    expect_status 1
    expect_output "must be owned by root with mode 0600"
    expect_calls "" 0
}

test_pg_dump_failing_restarts_the_previous_server() {
    provision
    touch "$FAKE_DOCKER_STATE/fail-pg_dump"
    deploy "$new"
    expect_status 1
    expect_running "$old"
    expect_recorded current "$old"
}

test_up_failing_restores_the_previous_release() {
    provision
    image_of "$sha_new" >"$FAKE_DOCKER_STATE/broken-images"
    deploy "$new"
    expect_status 1
    expect_running "$old"
    expect_recorded current "$old"
    expect_output "restoring $old"
}

test_sigterm_after_stop_restarts_the_previous_server() {
    provision
    echo TERM >"$FAKE_DOCKER_STATE/signal-after-stop"
    deploy "$new"
    expect_status 143
    expect_running "$old"
    expect_recorded current "$old"
}

test_an_older_release_is_refused_before_anything_stops() {
    provision
    deploy "$older"
    expect_status 1
    expect_output "older than $old"
    expect_calls "stop server" 0
    expect_calls " up " 0
    expect_running "$old"
}

test_an_explicit_rollback_deploys_an_older_release() {
    provision
    deploy "$older" --allow-older-release
    expect_status 0
    expect_running "$older"
    expect_recorded current "$older"
    expect_recorded previous "$old"
}

test_recover_does_nothing_when_the_recorded_release_runs() {
    provision
    recover
    expect_status 0
    expect_output "nothing to recover"
    expect_calls "compose" 0
}

test_recover_fails_before_the_first_deployment() {
    provision
    rm "$root/deployments/current.env"
    recover
    expect_status 1
    expect_output "no release has been accepted on production"
    expect_calls "compose" 0
}

test_recover_restarts_the_recorded_release_when_it_is_unhealthy() {
    provision
    echo "$(image_of "$sha_old") running unhealthy" >"$FAKE_DOCKER_STATE/containers/fasttrack-production-server"
    recover
    expect_status 0
    expect_running "$old"
}

test_recover_starts_at_once_after_a_kill_during_up() {
    provision
    touch "$FAKE_DOCKER_STATE/kill-during-up"
    local start=$SECONDS
    deploy "$new"
    expect_status 137
    recover
    expect_status 0
    expect_running "$old"
    ((SECONDS - start < 15)) || problem "recovery ended $((SECONDS - start)) seconds after the kill"
}

test_image_cleanup_keeps_the_recorded_images() {
    provision
    local sha stray
    stray=$(printf 'd%.0s' {1..40})
    for sha in "$sha_old" "$sha_new" "$stray"; do
        echo "$(image_of "$sha") id-$sha" >>"$FAKE_DOCKER_STATE/images"
    done
    echo "ghcr.io/other/product@sha256:$stray id-other" >>"$FAKE_DOCKER_STATE/images"
    deploy "$new"
    expect_status 0
    grep --quiet "id-$sha_old" "$FAKE_DOCKER_STATE/images" || problem "the previous image was removed"
    grep --quiet "id-$sha_new" "$FAKE_DOCKER_STATE/images" || problem "the current image was removed"
    grep --quiet "id-other" "$FAKE_DOCKER_STATE/images" || problem "another product's image was removed"
    ! grep --quiet "id-$stray" "$FAKE_DOCKER_STATE/images" || problem "an image no record names was kept"
}

test_workflow_uploads_the_bundle_and_deploys() {
    provision
    workflow upload "$new"
    expect_status 0
    expect_running "$new"
    expect_recorded current "$new"
    local file
    for file in images.env compose.base.yaml compose.production.yaml deploy.sh; do
        [[ -f "$root/incoming/$new/$file" ]] || problem "the bundle has no $file"
    done
    grep --quiet --fixed-strings "sudo -n bash '$root/incoming/$new/deploy.sh' production '$new' 'tester'" \
        "$FAKE_DOCKER_STATE/remote-calls" || problem "the host did not run the uploaded deploy.sh"
}

test_workflow_rolls_back_only_on_purpose() {
    provision
    workflow upload "$older"
    expect_status 1
    expect_running "$old"
    workflow upload "$older" true
    expect_status 0
    expect_running "$older"
}

test_workflow_recover_does_nothing_when_deploy_sh_never_ran() {
    provision
    workflow recover "$new"
    expect_status 0
    [[ ! -s "$FAKE_DOCKER_STATE/remote-calls" ]] || problem "recovery reached the host"
}

failed=0
for test in $(declare -F | awk '$3 ~ /^test_/ { print $3 }'); do
    if ("$test"); then
        echo "ok - ${test#test_}"
    else
        echo "not ok - ${test#test_}"
        failed=$((failed + 1))
    fi
done
[[ "$failed" -eq 0 ]] || { echo "$failed deploy.sh test(s) failed" >&2; exit 1; }
