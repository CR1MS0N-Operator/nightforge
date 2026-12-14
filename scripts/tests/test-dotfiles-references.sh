#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
fail() {
    echo "dotfiles reference regression: $*" >&2
    exit 1
}

if grep -F 'ghostty-fastfetch' "$ROOT/dotfiles/hypr/.config/hypr/bindings.lua" >/dev/null; then
    [[ -x "$ROOT/dotfiles/scripts/.local/bin/ghostty-fastfetch" ]] || fail 'keybinding references missing or non-executable ghostty-fastfetch'
fi


for hook in \
    "$ROOT/dotfiles/omarchy-user/.config/omarchy/hooks/post-boot.d/reapply-nightforge.hook" \
    "$ROOT/dotfiles/omarchy-user/.config/omarchy/hooks/post-update.d/reapply-nightforge.hook"; do
    if grep -F '$HOME/Projects/nightforge' "$hook" >/dev/null || grep -F '$HOME/Github/nightforge' "$hook" >/dev/null; then
        fail "hook hardcodes a machine-specific checkout path: $hook"
    fi
    grep -F '$HOME/.local/share/nightforge' "$hook" >/dev/null || fail "hook does not use the canonical NIGHTFORGE_ROOT link: $hook"
done


fish_config="$ROOT/dotfiles/fish/.config/fish/config.fish"
if grep -Ex 'fish_add_path ~/?\.local/bin|fish_add_path ~/?\.local/share/nightforge/scripts' "$fish_config" >/dev/null; then
    fail 'fish prepends user-writable tool directories ahead of system commands'
fi
grep -F 'fish_add_path --append ~/.local/bin' "$fish_config" >/dev/null || fail 'fish user bin path is not append-only'


# Machine-specific scratch locations must not be active dotfile behavior. They
# can be supplied explicitly through the documented environment overrides.
zsh_aliases="$ROOT/dotfiles/zsh/.config/zsh/aliases.zsh"
tilde_home="~"
if grep -F "${tilde_home}/Github/" "$zsh_aliases" >/dev/null || grep -F "${tilde_home}/Tools/" "$zsh_aliases" >/dev/null; then
    fail 'zsh aliases hardcode machine-specific Github/Tools locations'
fi
for override in SECURITY_RESEARCH_DIR AZRAEL_VAULT_DIR AZRAEL_OPS_DIR LLM_SERVE_SCRIPT NIGHTFORGE_VENV_DIR; do
    grep -F "$override" "$zsh_aliases" >/dev/null || fail "zsh aliases lack configurable override $override"
done
grep -F '""|.|..|*[!A-Za-z0-9._-]*)' "$zsh_aliases" >/dev/null || \
    fail 'zsh venv selector does not reject dot traversal names'

tmux_config="$ROOT/dotfiles/tmux/.config/tmux/tmux.conf"
if grep -F 'tmux-plugins/tpm' "$tmux_config" >/dev/null || grep -F 'omerxx/' "$tmux_config" >/dev/null; then
    fail 'tmux config resolves mutable or unavailable plugin branches at startup'
fi
if grep -F "${tilde_home}/Github" "$tmux_config" >/dev/null; then
    fail 'tmux config hardcodes a machine-specific project root'
fi
grep -F 'scripts/setup/install-tmux-plugins.sh' "$tmux_config" >/dev/null || fail 'tmux config does not document immutable plugin installation'

tmux_installer="$ROOT/scripts/setup/install-tmux-plugins.sh"
[[ -x "$tmux_installer" ]] || fail 'tmux plugin installer is missing or not executable'
grep -F '"$REPO_ROOT/scripts/setup/install-tmux-plugins.sh"' "$ROOT/scripts/apply-dotfiles.sh" >/dev/null || \
    fail 'dotfile deployment does not install the pinned tmux plugin set'
grep -F 'NIGHTFORGE_SKIP_TMUX_PLUGINS' "$ROOT/scripts/apply-dotfiles.sh" >/dev/null || \
    fail 'tmux plugin installation lacks an explicit offline opt-out'
grep -F 'git -C "$dest" status --porcelain' "$tmux_installer" >/dev/null || \
    fail 'tmux plugin installer does not reject dirty or untracked plugin directories'

while IFS='|' read -r _name _repo commit _entrypoint; do
    [[ "$commit" =~ ^[0-9a-f]{40}$ ]] || fail "tmux plugin pin is not an exact commit: $commit"
done < <(grep -E "^  '[^']+\|[^']+\|[0-9a-f]{40}\|[^']+'" "$tmux_installer" | tr -d " '" | sed 's/,$//')


zprofile="$ROOT/dotfiles/zsh/.zprofile"
post_line=$(grep -nF 'POST-LLMTRIM OVERRIDES' "$zprofile" | cut -d: -f1)
llm_end_line=$(grep -nF '# <<< llmtrim <<<' "$zprofile" | cut -d: -f1)
[[ -n "$post_line" && -n "$llm_end_line" && "$post_line" -gt "$llm_end_line" ]] || \
    fail 'llmtrim proxy overrides are ordered before the llmtrim block and are overwritten'

echo "dotfiles reference regression tests passed"
