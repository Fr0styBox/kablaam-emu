#!/usr/bin/env bash
# check.sh is the repo's one check command: formatting, banned calls (errors.As),
# vet, staticcheck, tests.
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
	crlf=$(grep -l $'\r' $unformatted || true)
	if [[ -n "$crlf" ]]; then
		echo "CRLF line endings on disk (re-save as LF, or run gofmt -w):" >&2
		echo "$crlf" >&2
	fi
	exit 1
fi

echo "check: errors.As"
# The literal paren keeps errors.AsType from matching. git grep exits 1 for
# no match; anything above 1 is a git error and fails the check.
grep_status=0
hits=$(git grep -n 'errors\.As(' -- '*.go') || grep_status=$?
if [[ $grep_status -eq 0 ]]; then
	echo "use errors.AsType[T](err); see docs/idiomatic-go.md, Errors:" >&2
	echo "$hits" >&2
	exit 1
elif [[ $grep_status -ne 1 ]]; then
	exit "$grep_status"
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
