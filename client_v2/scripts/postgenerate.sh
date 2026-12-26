#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
prettier --write "src/api/generated.ts" "src/api/model/**/*.ts"
eslint --quiet --fix "src/api/generated.ts" "src/api/model/**/*.ts" || true
