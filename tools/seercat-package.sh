#!/usr/bin/env bash
# SEERCAT-CUSTOM(fork-update) — package the current release after the frontend build.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(tr -d '\r\n' < backend/cmd/server/VERSION)
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+-seerCat\.[1-9][0-9]*$ ]] || { echo "Invalid fork version" >&2; exit 1; }
test -s backend/internal/web/dist/index.html
git diff --quiet HEAD -- || { echo "Commit changes before building" >&2; exit 1; }
commit=$(git rev-parse HEAD)
date_utc=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
work=$(mktemp -d)
trap 'rm -r -- "$work"' EXIT
out="$PWD/dist/v$version"
mkdir -p "$out"
archive="sub2api_${version}_linux_amd64.tar.gz"
# Bundle only tracked notices and installer files, never local config or credentials.
git archive HEAD LICENSE LICENSE-GPL-3.0 FORK-NOTICE.md AGENTS.md README.md README_CN.md deploy/install.sh | tar -xf - -C "$work"
(
  cd backend
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly -trimpath -buildvcs=false -tags=embed \
    -ldflags="-s -w -X main.Commit=$commit -X main.Date=$date_utc -X main.BuildType=release" \
    -o "$work/sub2api" ./cmd/server
)
export COPYFILE_DISABLE=1
tar -czf "$out/$archive" -C "$work" sub2api LICENSE LICENSE-GPL-3.0 FORK-NOTICE.md AGENTS.md README.md README_CN.md deploy/install.sh
(
  cd "$out"
  if command -v sha256sum >/dev/null; then
    sha256sum "$archive" > checksums.txt
    sha256sum -c checksums.txt
  else
    shasum -a 256 "$archive" > checksums.txt
    shasum -a 256 -c checksums.txt
  fi
)
