#!/usr/bin/env bash
# The Deploy workflow's side of a deployment (docs/runbooks/deploy.md), run on the runner from the workflow's own
# revision. Adapted from second-bite's infrastructure/deployment/rollout.sh, with production only:
#
#   rollout.sh upload <release> <release checkout>   uploads the release and runs deploy.sh on the host
#   rollout.sh recover                                after a failed or cancelled job, has deploy.sh --recover bring
#                                                     back the release the host records
#   rollout.sh check                                  asks https://fasttrack.vadan.app/readyz and prints the answer
#
# <release> holds the Release run's artifact (images.env); <release checkout> is the release's commit, whose
# compositions describe its containers. deploy.sh comes from beside this script. The workflow provides RELEASE,
# RUNNER_TEMP and GITHUB_STEP_SUMMARY, and for an upload REGISTRY_TOKEN, GITHUB_ACTOR and ALLOW_OLDER_RELEASE.
set -euo pipefail

here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
readonly root=/apps/fasttrack-production url=https://fasttrack.vadan.app

if [[ "${1:-}" == check ]]; then
    # The proxy host is set by hand (docs/runbooks/deploy.md), so a missing one warns rather than fails the deployment.
    if answer=$(curl --silent --show-error --max-time 15 --output /dev/null --write-out '%{http_code}' "$url/readyz"); then
        echo "$url/readyz answered $answer"
        echo "$url/readyz answered $answer." >>"$GITHUB_STEP_SUMMARY"
        [[ "$answer" == 204 ]] || echo "::warning::$url/readyz answered $answer, not 204; check the proxy host"
    else
        echo "::warning::$url/readyz did not answer; check the proxy host and DNS"
    fi
    exit 0
fi

[[ "$RELEASE" =~ ^[0-9a-f]{40}-[1-9][0-9]*-[1-9][0-9]*$ ]] || { echo "malformed release $RELEASE" >&2; exit 1; }
ssh_config="$RUNNER_TEMP/deploy-ssh/config"
remote="$root/incoming/$RELEASE"
started="$RUNNER_TEMP/deploy-started"

case "${1:-}" in
    upload)
        [[ $# -eq 3 ]] || { echo "usage: rollout.sh upload <release> <release checkout>" >&2; exit 1; }
        bundle="$RUNNER_TEMP/bundle"
        rm -rf -- "$bundle"
        mkdir -- "$bundle"
        cp -- "$2"/* "$bundle/"
        cp -- "$3/infrastructure/deployment/compose.base.yaml" \
            "$3/infrastructure/deployment/compose.production.yaml" "$here/deploy.sh" "$bundle/"
        ssh -F "$ssh_config" deploy-target "mkdir -p -m 0700 '$remote'"
        scp -F "$ssh_config" "$bundle"/* "deploy-target:$remote/"
        rollback=''
        if [[ "${ALLOW_OLDER_RELEASE:-false}" == true ]]; then
            rollback=' --allow-older-release'
        fi
        # From here the host may stop the server; recover then has something to check.
        touch -- "$started"
        printf '%s' "$REGISTRY_TOKEN" | ssh -F "$ssh_config" deploy-target \
            "sudo -n bash '$remote/deploy.sh' production '$RELEASE' '$GITHUB_ACTOR'$rollback"
        echo "Release $RELEASE is running on $url." >>"$GITHUB_STEP_SUMMARY"
        ;;
    recover)
        if [[ ! -f "$started" ]]; then
            echo 'The deployment stopped before deploy.sh ran; nothing on the host changed.' >>"$GITHUB_STEP_SUMMARY"
            exit 0
        fi
        if ssh -F "$ssh_config" deploy-target "sudo -n bash '$remote/deploy.sh' production --recover"; then
            echo 'The deployment did not finish; the host runs the release deployments/current.env records.' \
                >>"$GITHUB_STEP_SUMMARY"
        else
            echo 'The deployment did not finish and no recorded release could be confirmed running; follow' \
                'docs/runbooks/deploy.md.' >>"$GITHUB_STEP_SUMMARY"
            exit 1
        fi
        ;;
    *) echo "usage: rollout.sh upload <release> <release checkout> | rollout.sh recover | rollout.sh check" >&2; exit 1 ;;
esac
