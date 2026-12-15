#!/usr/bin/env bash
# Build (if needed) and launch the simulator. Extra args are passed through.
set -euo pipefail
cd "$(dirname "$0")"
if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed. Install it with:  brew install go" >&2
  exit 1
fi
go build -o tmsim .
exec ./tmsim "$@"
