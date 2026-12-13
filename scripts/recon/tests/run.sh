#!/usr/bin/env bash
set -euo pipefail
TEST_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
bash "$TEST_DIR/test-scope-filter.sh"
bash "$TEST_DIR/test-pipeline-scope.sh"
