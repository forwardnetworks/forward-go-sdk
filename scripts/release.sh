#!/usr/bin/env bash
# Tag and publish a release: gate, annotated tag, push main and the tag to the github remote, then confirm
# the module proxy resolves it. It never commits: write the commit yourself (commit style in CLAUDE.md).
#
#   scripts/release.sh vX.Y.Z "tag message"
#   scripts/release.sh vX.Y.Z-rc.N "tag message"   # a release candidate (Craig approved, 2026-11-21)
#
# Calendar versions (vYY.M.N, like Forward's own release line): YY is the year and is the module path's /vYY suffix, so a tag whose
# major differs from the path is refused here, before anything is fetched or tagged. A release candidate runs the same gate, from main, and
# pushes the same way; Go never selects a pre-release for @latest, so consumers get it only by naming it.
set -euo pipefail

# CI mode (SKIP_IDENTITY_CHECK, see release-check.sh) is for a pod's gate run only. Refuse it before anything else runs:
# any value counts, even empty, so a release can never be cut with the identity check skipped.
if [[ -n "${SKIP_IDENTITY_CHECK+set}" ]]; then
  echo "release.sh refuses to run with SKIP_IDENTITY_CHECK set: that mode is for CI gate runs, not releases" >&2
  exit 1
fi

cd "$(dirname "${BASH_SOURCE[0]}")/.."
tag="${1:-}"
message="${2:-}"
module="github.com/forwardnetworks/forward-go-sdk/v26"
remotes=(github)

[[ "${tag}" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[1-9][0-9]*)?$ ]] || { echo "usage: $0 vX.Y.Z[-rc.N] \"tag message\"" >&2; exit 2; }
if [[ -f go.mod ]] && [[ "$(sed -n '1s/^module //p' go.mod)" =~ /v([0-9]+)$ ]] && [[ "${tag}" != "v${BASH_REMATCH[1]}."* ]]; then
  echo "tag ${tag} does not match the module path of go.mod (it ends in /v${BASH_REMATCH[1]}): the tag's major must be ${BASH_REMATCH[1]}" >&2
  exit 2
fi
[[ -n "${message}" ]] || { echo "a tag message is required" >&2; exit 2; }
[[ "$(git rev-parse --abbrev-ref HEAD)" == "main" ]] || { echo "release from main (on $(git rev-parse --abbrev-ref HEAD))" >&2; exit 1; }

for remote in "${remotes[@]}"; do
  git remote get-url "${remote}" >/dev/null || { echo "remote ${remote} is not configured" >&2; exit 1; }
  git fetch --quiet "${remote}" main --tags || { echo "cannot fetch ${remote}" >&2; exit 1; }
  git merge-base --is-ancestor "${remote}/main" HEAD || { echo "HEAD does not contain ${remote}/main: rebase or merge first" >&2; exit 1; }
  if [[ -n "$(git ls-remote --tags "${remote}" "refs/tags/${tag}")" ]]; then
    echo "tag ${tag} already exists on ${remote}; tags are immutable on the module proxy, pick the next version" >&2
    exit 1
  fi
done
if git rev-parse -q --verify "refs/tags/${tag}" >/dev/null; then echo "tag ${tag} already exists locally" >&2; exit 1; fi

ROUTECHECK=1 scripts/release-check.sh

# A push that would be refused must fail here, before a local tag exists.
for remote in "${remotes[@]}"; do
  git push --dry-run "${remote}" main
done

git tag -a "${tag}" -m "${message}"
for remote in "${remotes[@]}"; do
  git push "${remote}" main
  git push "${remote}" "${tag}"
done

tmpmod="$(mktemp -d)"
trap 'rm -rf "${tmpmod}"' EXIT
(
  cd "${tmpmod}"
  go mod init x >/dev/null 2>&1
  for attempt in 1 2 3 4 5 6; do
    if go list -m "${module}@${tag}"; then exit 0; fi
    echo "proxy does not resolve ${tag} yet (attempt ${attempt}/6)" >&2
    sleep 10
  done
  exit 1
) || { echo "pushed ${tag}, but the proxy never resolved ${module}@${tag}" >&2; exit 1; }
echo "released ${tag}"
