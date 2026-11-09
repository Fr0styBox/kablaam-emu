#!/usr/bin/env bash
# check.sh is the repo's one check command: formatting, vet, staticcheck, tests.
#
#   scripts/check.sh          full suite; SingleStepTests data must be cached
#   scripts/check.sh -short   the loop's quick suite (what the pre-commit hook runs)
#
# Exits non-zero at the first failing step. CI runs the full form.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

short=""
if [[ "${1:-}" == "-short" ]]; then
	short="-short"
fi

echo "check: gofmt"
unformatted=$(gofmt -l $(git ls-files '*.go'))
if [[ -n "$unformatted" ]]; then
	echo "gofmt needed on:" >&2
	echo "$unformatted" >&2
	exit 1
fi

echo "check: go vet"
go vet ./...

echo "check: staticcheck"
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...

echo "check: go test ${short:-(full)}"
if [[ -z "$short" ]]; then
	# A missing test-data cache fails the run instead of skipping.
	export KABLAAM_TESTDATA=require
fi
go test -count=1 $short ./...

echo "check: ok"
