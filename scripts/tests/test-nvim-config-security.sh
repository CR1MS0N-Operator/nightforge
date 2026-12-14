#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
INIT="$ROOT/dotfiles/nvim/.config/nvim/init.lua"
LOCK="$ROOT/dotfiles/nvim/.config/nvim/lazy-lock.json"

fail() {
    echo "nvim config security regression: $*" >&2
    exit 1
}

if grep -q -- '--branch=stable' "$INIT"; then
    fail 'lazy.nvim bootstrap tracks a moving stable ref'
fi
if ! grep -Eq 'lazy_commit = "[0-9a-f]{40}"' "$INIT"; then
    fail 'lazy.nvim bootstrap does not pin an exact commit'
fi
if ! grep -F 'rev-parse", "HEAD"' "$INIT" >/dev/null; then
    fail 'existing lazy.nvim checkouts are not verified against the pinned commit'
fi
if ! grep -F 'refusing to load a mutable plugin manager' "$INIT" >/dev/null; then
    fail 'mutable lazy.nvim checkouts are not rejected'
fi
[[ -f "$LOCK" ]] || fail 'lazy-lock.json is missing'
if git -C "$ROOT" check-ignore -q dotfiles/nvim/.config/nvim/lazy-lock.json 2>/dev/null; then
    fail 'lazy-lock.json is gitignored, so fresh clones would lose dependency pins'
fi

python3 - "$LOCK" <<'PY'
import json
import re
import sys

path = sys.argv[1]
with open(path, encoding="utf-8") as handle:
    lock = json.load(handle)
expected = {
    "nvim-lspconfig",
    "telescope.nvim",
    "plenary.nvim",
    "which-key.nvim",
    "nvim-treesitter",
    "render-markdown.nvim",
    "nvim-web-devicons",
    "twilight.nvim",
}
missing = expected - set(lock)
if missing:
    raise SystemExit(f"nvim config security regression: lockfile missing plugins: {sorted(missing)}")
for name, entry in lock.items():
    if not re.fullmatch(r"[0-9a-f]{40}", entry.get("commit", "")):
        raise SystemExit(f"nvim config security regression: {name} is not pinned to a full commit")
    if entry.get("branch") not in {"main", "master"}:
        raise SystemExit(f"nvim config security regression: {name} has an unexpected branch")
PY

echo "nvim config security regression tests passed"
