#!/usr/bin/env bash
# The gate every release must pass. Each step is judged by its own exit code; nothing is piped into
# something that could swallow a failure (v0.3.41 was tagged with a failing race test because
# `go test ... | head` returned head's status).
#
#   scripts/release-check.sh
#
# Environment:
#   ALLOW_DIRTY=1   skip the clean-tree check (for a gate run mid-work; never for a release)
#   SKIP_IDENTITY_CHECK=1   CI mode: skip only the git user.email check (release.sh refuses this variable)
#   RACE_RUNS=3     how many times to run `go test -race -count=2 ./...`
#   FWD_SRC=...     Forward source git dir for the route check and the published API check (default ~/src/fwd)
#   ROUTECHECK=1    fail instead of skipping when either check against Forward cannot run (release.sh sets it)
set -euo pipefail

# Read the CI-mode flag once and remove it from the environment before any child process starts. release.sh refuses the
# variable, so it must not reach the go test steps below (the tests that run release.sh would otherwise fail in CI mode).
skip_identity="${SKIP_IDENTITY_CHECK:-}"
unset SKIP_IDENTITY_CHECK

cd "$(dirname "${BASH_SOURCE[0]}")/.."
RACE_RUNS="${RACE_RUNS:-3}"
FWD_SRC="${FWD_SRC:-$HOME/src/fwd}"
# Absolute once, so a relative FWD_SRC means the same to every step (the nested module runs from its own directory).
[[ -d "${FWD_SRC}" ]] && FWD_SRC="$(cd "${FWD_SRC}" && pwd)"
EXPECTED_EMAIL="craigjohnson@forwardnetworks.com"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

step() { printf '\n== %s\n' "$*"; }
fail() { printf '\nrelease-check FAILED: %s\n' "$*" >&2; exit 1; }

step "identity and tree"
# CI mode: a Forgejo Actions pod is not the release owner, so it skips only this email comparison. The clean-tree check
# below still runs. release.sh refuses to run whenever SKIP_IDENTITY_CHECK is set, so a release never uses the mode.
if [[ "${skip_identity}" == "1" ]]; then
  echo "identity check skipped: SKIP_IDENTITY_CHECK=1 (CI mode; git user.email is not compared)"
else
  email="$(git config user.email || true)"
  [[ "${email}" == "${EXPECTED_EMAIL}" ]] || fail "git user.email is '${email}', want ${EXPECTED_EMAIL} (see commit-identity memory)"
fi
if [[ "${ALLOW_DIRTY:-}" != "1" ]]; then
  [[ -z "$(git status --porcelain)" ]] || { git status --short >&2; fail "working tree is not clean (ALLOW_DIRTY=1 to override for a mid-work run)"; }
fi

step "gofmt"
unformatted="$(gofmt -l .)"
[[ -z "${unformatted}" ]] || { printf '%s\n' "${unformatted}" >&2; fail "gofmt -l lists the files above"; }

step "go vet and go build"
go vet ./... || fail "go vet"
go build ./... || fail "go build"

step "generated files are current"
generated=(COVERAGE.md coverage_catalog_gen_test.go testdata/published_labels.txt)
before="$(sha256sum "${generated[@]}")"
go generate ./... || fail "go generate"
after="$(sha256sum "${generated[@]}")"
[[ "${before}" == "${after}" ]] || fail "go generate changed ${generated[*]}: commit the regenerated files"

step "go test (plain)"
if ! go test -count=1 ./... >"${tmp}/plain.txt" 2>&1; then
  grep -E '^(--- FAIL|FAIL|panic)|_test.go:[0-9]+:' "${tmp}/plain.txt" | head -40 >&2 || true
  fail "go test ./... failed"
fi
tail -n 3 "${tmp}/plain.txt"

step "go test -race (${RACE_RUNS} runs of -count=2)"
for ((i = 1; i <= RACE_RUNS; i++)); do
  if ! go test -race -count=2 ./... >"${tmp}/race-${i}.txt" 2>&1; then
    grep -E '^(--- FAIL|FAIL|panic)|_test.go:[0-9]+:|DATA RACE' "${tmp}/race-${i}.txt" | head -40 >&2 || true
    fail "go test -race failed on run ${i} of ${RACE_RUNS}"
  fi
  printf 'race run %d/%d ok\n' "${i}" "${RACE_RUNS}"
done

step "tools/publishedapi (nested module): vet, build, plain and -race tests"
go -C tools/publishedapi vet ./... || fail "go vet in tools/publishedapi"
# -o /dev/null: the module is one main package, so a plain build would leave its binary in the tree.
go -C tools/publishedapi build -o /dev/null ./... || fail "go build in tools/publishedapi"
if ! go -C tools/publishedapi test -count=1 ./... >"${tmp}/pub-plain.txt" 2>&1; then
  grep -E '^(--- FAIL|FAIL|panic)|_test.go:[0-9]+:' "${tmp}/pub-plain.txt" | head -40 >&2 || true
  fail "go test in tools/publishedapi failed"
fi
for ((i = 1; i <= RACE_RUNS; i++)); do
  if ! go -C tools/publishedapi test -race -count=2 ./... >"${tmp}/pub-race-${i}.txt" 2>&1; then
    grep -E '^(--- FAIL|FAIL|panic)|_test.go:[0-9]+:|DATA RACE' "${tmp}/pub-race-${i}.txt" | head -40 >&2 || true
    fail "go test -race in tools/publishedapi failed on run ${i} of ${RACE_RUNS}"
  fi
  printf 'tools/publishedapi race run %d/%d ok\n' "${i}" "${RACE_RUNS}"
done

step "published API files match Forward's source at the pins"
# The tool resolves relative paths from its own directory (go -C), so -pins and -out are absolute.
if [[ ! -e "${FWD_SRC}/.git" && ! -f "${FWD_SRC}/HEAD" ]]; then
  if [[ "${ROUTECHECK:-}" == "1" ]]; then fail "ROUTECHECK=1 but ${FWD_SRC} is not a git repo (set FWD_SRC)"; fi
  printf 'SKIPPED: %s is not a git repo; testdata/published_*.txt were NOT compared with Forward (set FWD_SRC, or ROUTECHECK=1 to require it)\n' "${FWD_SRC}"
else
  rc=0
  go -C tools/publishedapi run . -fwd "${FWD_SRC}" -pins "${PWD}/scripts/forward-pins" -out "${PWD}/testdata" -check || rc=$?
  case "${rc}" in
    0) ;;
    1) fail "published API files differ from Forward's source (run the generator without -check, review, commit)" ;;
    2) fail "published API generator: bad usage or pins file (exit 2)" ;;
    *) fail "published API generator could not read Forward's source or its YAML (exit ${rc})" ;;
  esac
fi

step "route check against Forward's source"
if [[ ! -e "${FWD_SRC}/.git" && ! -f "${FWD_SRC}/HEAD" ]]; then
  if [[ "${ROUTECHECK:-}" == "1" ]]; then fail "ROUTECHECK=1 but ${FWD_SRC} is not a git repo (set FWD_SRC)"; fi
  printf 'SKIPPED: %s is not a git repo; routes were NOT checked against Forward (set FWD_SRC, or ROUTECHECK=1 to require it)\n' "${FWD_SRC}"
elif [[ ! -d cmd/routecheck ]]; then
  printf 'SKIPPED: cmd/routecheck does not exist yet\n'
else
  go run ./cmd/routecheck -fwd "${FWD_SRC}" -pins scripts/forward-pins -manifest coverage_manifest.json -allow scripts/routecheck-allow.txt || fail "route check"
  go run ./cmd/coveragegen -fwd "${FWD_SRC}" -pins scripts/forward-pins -check || fail "api labels differ from Forward's published files at the pins"
fi

printf '\nrelease-check OK\n'
