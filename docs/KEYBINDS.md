# Hyprland Keybindings

This is a current-state summary of the Omarchy/Hyprland keybinding setup,
rechecked against `~/.config/hypr/bindings.lua` and `hyprctl -j binds` on 2026-12-06. It replaces the
old Niri-generated cheatsheet.

The authoritative live sources are:

```bash
~/.config/hypr/bindings.lua
hyprctl -j binds
/usr/share/omarchy/default/hypr/bindings/
```

Omarchy supplies many defaults. This document mainly lists NightForge-specific
overrides plus important defaults that remain active.

## NightForge application bindings

| Key | Action |
|-----|--------|
| `Super+Return` | Plain Ghostty terminal |
| `Super+Shift+Return` | Ghostty running `~/.local/bin/ghostty-fastfetch` |
| `Super+Alt+Return` | Ghostty running `herdr` |
| `Super+E` | Omarchy browser |
| `Super+Ctrl+F` | Ghostty running `yazi` |
| `Super+Shift+F` | Ghostty running `yazi` |
| `Super+Ctrl+N` | Ghostty running `nvim` |
| `Super+O` | Obsidian `azrael-vault` |
| `Super+Ctrl+M` | Local AI menu |
| `Super+Alt+T` | `omarchy-theme-sync` |

## Workspaces and focus

| Key | Action |
|-----|--------|
| `Alt+Tab` | Next workspace |
| `Alt+Shift+Tab` | Previous workspace |
| `Super+U` | Next workspace |
| `Super+H` | Focus left |
| `Super+J` | Focus down |
| `Super+K` | Focus up |
| `Super+L` | Focus right |
| `Super+Alt+Left` | Focus left monitor |
| `Super+Alt+Right` | Focus right monitor |

Note: these NightForge bindings intentionally override some Omarchy defaults.
For example, Omarchy's normal `Alt+Tab` window-cycle behavior is replaced by
workspace movement.

## Window management

| Key | Action |
|-----|--------|
| `Super+C` | Center window |
| `Super+Shift+H` | Swap window left |
| `Super+Shift+J` | Swap window down |
| `Super+Shift+K` | Swap window up |
| `Super+Shift+L` | Swap window right |
| `Super+Ctrl+H` | Shrink width |
| `Super+Ctrl+L` | Grow width |
| `Super+Ctrl+J` | Shrink height |
| `Super+Ctrl+K` | Grow height |
| `Super+Shift+Left` | Move workspace to left monitor |
| `Super+Shift+Right` | Move workspace to right monitor |
| `Super+Alt+Q` | Exit compositor |

## Shell and overlays

| Key | Action |
|-----|--------|
| `Super+Tab` | Toggle Aerial shell panel |
| `Super+A` | Toggle Omarchy overview |
| `Super+Ctrl+/` | Omarchy cheatsheets |
| `Super+Shift+V` | Vim cheatsheet section |
| `Super+Shift+Alt+L` | Lock explorer |
| `Super+Shift+Alt+S` | Toggle Snitch panel |

## Important Omarchy defaults still active

| Key | Action |
|-----|--------|
| `Super+Q` or `Super+W` | Close window |
| `Super+T` | Toggle floating/tiling |
| `Super+F` | Fullscreen |
| `Super+S` | Toggle scratchpad |
| `Super+1` … `Super+0` | Switch workspace |
| `Super+Shift+1` … `Super+Shift+0` | Move window to workspace |
| `Print` | Screenshot |
| `Alt+Print` | Screen recording |
| `Super+Print` | Color picker |
| `Super+Ctrl+Print` | OCR from screenshot |
| `Super+Ctrl+C` | Capture menu |

## Removed or unbound defaults

The user config explicitly unbinds several Omarchy defaults before replacing
or freeing them, including `Super+Return`, `Super+Ctrl+N`,
`Super+Shift+Return`, `Super+Alt+Return`, `Super+Ctrl+Return`,
`Super+Shift+O`, `Super+C`, `Super+J`, `Super+Ctrl+F`, `Alt+Tab`, and
`Alt+Shift+Tab`.

Before editing bindings, inspect the actual active set:

```bash
hyprctl -j binds | jq -r '.[] | [.modmask,.key,.description,.dispatcher,.arg] | @tsv'
```
