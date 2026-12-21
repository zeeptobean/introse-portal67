#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
if [[ ! -x src/frontend/node_modules/.bin/vp ]]; then
  pnpm --dir src/frontend install --frozen-lockfile
fi
if [[ "${1:-}" != "--quick" ]]; then
  tools=$(mktemp -d)
  npm install --prefix "$tools" --no-save playwright-core@1.66.1 axe-core@4 lighthouse@13
  export NODE_PATH="$tools/node_modules"
  export PA5_CHANNEL="${PA5_CHANNEL:-chrome}"
  if [[ -z "${PA5_PASSWORD:-}" ]]; then
    read -rs -p 'Local seed password: ' PA5_PASSWORD
    echo
    export PA5_PASSWORD
  fi
fi
node tests/pa5/run-all.mjs "$@"
