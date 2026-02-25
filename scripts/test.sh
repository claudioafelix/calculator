#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

(cd "$ROOT_DIR/backend" && make test)
(cd "$ROOT_DIR/frontend" && npm run test:coverage)
