#!/usr/bin/env bash
# Convenience wrapper: ./v <args...> == (cd src-dev && go run . <args...>)
set -euo pipefail
root="$(cd "$(dirname "$0")" && pwd)"
cd "$root/src-dev"
exec go run . "$@"
