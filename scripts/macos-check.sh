#!/bin/sh
# Runs the checks of CI's macOS job on this Mac, for when GitHub has no
# runner for it: go vet and go test -short, on a fresh clone of a commit
# that's been pushed.
#
#	scripts/macos-check.sh         the commit checked out here
#	scripts/macos-check.sh v0.6.8  another commit, or a tag
#
# The clone comes from GitHub, so that nothing left out of a commit, and no
# go.work, can help it pass. It uses the Go and the macOS that are here, which
# it prints, as they may not be the runner's.
set -eu

[ "$(uname)" = Darwin ] || { echo "this isn't a Mac" >&2; exit 2; }
commit=$(git -C "$(dirname "$0")" rev-parse --verify "${1:-HEAD}^{commit}")
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
git clone -q https://github.com/nukopian/scalar.git "$dir/scalar"
cd "$dir/scalar"
git checkout -q "$commit" || { echo "$commit isn't on GitHub: push it first" >&2; exit 2; }
echo "$commit on macOS $(sw_vers -productVersion), $(go version)"

export GOWORK=off
if go vet ./... && go test -short -count=1 ./...; then
	echo "passed"
else
	echo "FAILED"
	exit 1
fi
