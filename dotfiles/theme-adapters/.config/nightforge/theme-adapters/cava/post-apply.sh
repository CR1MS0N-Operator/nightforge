#!/bin/bash
# Reload colors in running cava instances without interrupting audio capture.
# cava documents SIGUSR2 for color-only reload (/usr/share/doc/cava/README.md).
set -euo pipefail

if command -v pkill >/dev/null 2>&1; then
  pkill -USR2 -x cava >/dev/null 2>&1 || true
fi
