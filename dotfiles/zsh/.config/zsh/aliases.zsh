# shellcheck disable=SC2148
# NightForge repo root is linked by install.sh; override with NIGHTFORGE_ROOT.
: ${NIGHTFORGE_ROOT:=$HOME/.local/share/nightforge}

# === MODERN COMMAND REPLACEMENTS ===
alias ls='eza --icons --group-directories-first'
alias ll='eza -l --icons --group-directories-first'
alias la='eza -la --icons --group-directories-first'
alias lt='eza --tree --level=2 --icons'
alias lta='eza --tree -a --level=2 --icons'

alias cat='bat --paging=never'
alias catp='bat'

alias top='htop'

# === SAFETY ALIASES ===
# Choose one: interactive rm or trash
alias rm='rm -i'                     # interactive deletion
# alias rm='trash-put'                # uncomment if you install trash-cli

alias cp='cp -i'
alias mv='mv -i'

# === OFFENSIVE SECURITY & ENGAGEMENT ===
alias engage='cd ~/engage/current'
alias loot='cd ~/engage/current/loot'
alias recon='cd ~/engage/current/recon'
alias notes='cd ~/engage/current/notes'

# Container management
ctb() { "$NIGHTFORGE_ROOT/modules/container/scripts/container.sh" "$@"; }
alias cad='ctb run ad'
alias cre='ctb run re'
alias cweb='ctb run web'
alias ctool='ctb run toolbox'
alias cls='podman ps'
alias clsa='podman ps -a'
alias cstop='podman stop $(podman ps -q) 2>/dev/null || true'
alias crm='podman rm $(podman ps -aq) 2>/dev/null || true'

# MITRE log viewer (from current directory)
alias mitre='cat mitre.log 2>/dev/null | column -t -s " "'

# Network tools
alias myip='curl -s ifconfig.me'
alias ports='sudo ss -tulpn'
alias scan='nmap -T4 -sV'                     # your standard scan
alias scan-quick='nmap -T4 -F -sV'             # fast scan (top 100 ports)
alias scan-full='nmap -T4 -p- -sV'              # all ports
alias scan-deep='nmap -T4 -A -p-'                # aggressive all ports

# Git shortcuts
alias g='git'
alias gs='git status'
alias ga='git add'
alias gc='git commit'
alias gp='git push'
alias gl='git log --oneline --graph'

# === WIREGUARD ===
alias wgup='sudo resolvconf -u && sudo wg-quick up wg0'
alias wgdown='sudo wg-quick down wg0'
alias wgstat='sudo wg show'
mesh() {
  sudo wg show || return
  if [[ -n "${NIGHTFORGE_MESH_IPS:-}" ]]; then
    echo "---"
    for ip in ${=NIGHTFORGE_MESH_IPS}; do
      ping -c 1 -W 1 -- "$ip" || return
    done
  fi
}

# === NFTABLES ===
alias nftstat='sudo nft list ruleset'
alias nftreload='sudo nft -f /etc/nftables.conf'

# === AUR (paru) ===
alias aur='paru -S'
alias aurupdate='paru -Sua'
alias aurinfo='paru -Si'
alias aurupgrade='paru'

# === VAULT AND OPS NAVIGATION ===
alias vault='cd "${AZRAEL_VAULT_DIR:-$HOME/Documents/azrael-vault}"'
alias ops='cd "${AZRAEL_OPS_DIR:-$HOME/Documents/azrael-ops}"'
alias research='cd "${SECURITY_RESEARCH_DIR:-$HOME/security-research}"'

# === STOW ===
stow() { command stow --dir "$NIGHTFORGE_ROOT/dotfiles" --target "$HOME" "$@"; }

# Tmux shortcuts
ts() {
  if [[ $# -eq 0 ]]; then
    "$NIGHTFORGE_ROOT/scripts/tmux-layout.sh"
  else
    "$NIGHTFORGE_ROOT/scripts/tmux-session.sh" "$@"
  fi
}
alias ta='tmux attach -t'
alias tl='tmux list-sessions'
alias tn='tmux new-session -s'

# Engagement initialization
new-engagement() { "$NIGHTFORGE_ROOT/scripts/engagement/init-engagement.sh" "$@"; }

# System update
alias update='sudo reflector --latest 10 --protocol https --sort rate --save /etc/pacman.d/mirrorlist && sudo pacman -Syu && paru -Sua'

# === NAVIGATION SHORTCUTS ===
alias ..='cd ..'
alias ...='cd ../..'
alias ....='cd ../../..'
alias ~='cd ~'
alias -- -='cd -'

# === LOCAL LLM ===
alias llm-serve='"${LLM_SERVE_SCRIPT:-$HOME/.local/bin/llm-serve}"'
alias llm-status='ss -tlpn | grep 49200'
alias llm-stop='pkill -x llama-server'

# === VENV TOOL ACTIVATION ===
# Usage: use <venv-name> — adds venv bin to PATH without full activation
# # Available: impacket, pwn, yt-dlp, huggingface-tools (use 'hf' CLI)
use() {
    case "$1" in
        ""|.|..|*[!A-Za-z0-9._-]*)
            echo "invalid venv name: $1"
            return 2
            ;;
    esac
    local venv_root="${NIGHTFORGE_VENV_DIR:-$HOME/.venvs}"
    local venv="$venv_root/$1"
    if [[ -d "$venv" ]]; then
        export PATH="$venv/bin:$PATH"
        echo "activated $1"
    else
        echo "no venv: $1 (available: $(ls "$venv_root" 2>/dev/null))"
    fi
}
