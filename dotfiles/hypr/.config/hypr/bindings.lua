-- NightForge keybindings — ported from Niri keybinds.kdl
-- S226 migration: Niri → Omarchy/Hyprland
-- Uses Omarchy's o.bind() + hl.dsp API
--
-- Omarchy provides many defaults (tiling, workspaces, screenshots, media).
-- Only NightForge-specific bindings are listed below. Conflicts with
-- Omarchy defaults are unbound first with hl.unbind().

-- Helper: pass a shell command string to o.bind() (which wraps it with exec)
local function spawn(cmd)
  return cmd
end

-- === UNBIND OMARCHY DEFAULTS THAT CONFLICT ===
hl.unbind("SUPER + RETURN")        -- Omarchy default: { omarchy = "terminal" }
hl.unbind("SUPER + CTRL + N")      -- Omarchy default: nightlight toggle
hl.unbind("SUPER + SHIFT + RETURN") -- Omarchy default: browser (moved to Super+B)
hl.unbind("SUPER + ALT + RETURN")  -- Omarchy default: Tmux (user has Herdr here)
hl.unbind("SUPER + CTRL + RETURN") -- Omarchy default: Herdr (user uses Super+Alt+Return)
hl.unbind("SUPER + SHIFT + O")     -- Omarchy default: Obsidian (user has search here)
hl.unbind("SUPER + C")             -- Omarchy default: Universal copy (user has Center window)
-- SUPER + SHIFT + E restored to Omarchy default (Email)
hl.unbind("SUPER + J")             -- Omarchy default: Toggle window split (user has Focus down)
hl.unbind("SUPER + CTRL + F")      -- Omarchy default: Tiled full screen (user has yazi)

-- === APPLICATIONS (NightForge-specific) ===
hl.unbind("ALT + TAB")
hl.unbind("ALT + SHIFT + TAB")
o.bind("ALT + TAB", "Next workspace", hl.dsp.focus({ workspace = "e+1" }))
o.bind("ALT + SHIFT + TAB", "Previous workspace", hl.dsp.focus({ workspace = "e-1" }))
o.bind("SUPER + E", "Browser", { omarchy = "browser" })
o.bind("SUPER + CTRL + F", "File manager (yazi)", spawn("ghostty -e yazi"))
o.bind("SUPER + CTRL + N", "Neovim (LazyVim)", spawn("ghostty -e nvim"))

-- === TERMINAL (plain default, Herdr + fastfetch alts) ===
-- Super+Return: plain terminal (bash, no decorations)
o.bind("SUPER + RETURN", "Terminal", spawn("ghostty"))
-- Super+Shift+Return: fastfetch terminal (system info → bash)
o.bind("SUPER + SHIFT + RETURN", "Terminal (info)", spawn("ghostty -e ~/.local/bin/ghostty-fastfetch"))
-- Super+Alt+Return: Herdr terminal multiplexer
o.bind("SUPER + ALT + RETURN", "Herdr", spawn("ghostty -e herdr"))

-- === OPERATOR SHORTCUTS (NightForge-specific) ===
-- === OPERATOR SHORTCUTS (NightForge-specific) ===
-- engagement-edit and wallpaper rotate removed due missing scripts

-- === WINDOW MANAGEMENT (NightForge vim-style, overrides Omarchy arrow keys) ===
o.bind("SUPER + C", "Center window", hl.dsp.window.center())

-- Smart navigation (vim-style, arrows also work)
o.bind("SUPER + H", "Focus left", hl.dsp.focus({ direction = "l" }))
-- SUPER + K reassigned to Cheatsheets; arrows retain up focus
o.bind("SUPER + J", "Focus down", hl.dsp.focus({ direction = "d" }))

-- Workspace navigation (vim-style)
o.bind("SUPER + U", "Next workspace", hl.dsp.focus({ workspace = "e+1" }))
o.bind("SUPER + L", "Focus right", hl.dsp.focus({ direction = "r" }))


-- Focus up using SUPER + K (vim style).
o.bind("SUPER + K", "Focus up", hl.dsp.focus({ direction = "u" }))

-- Native Omarchy keybindings remain available through the Omarchy menu.
-- Cheatsheet shortcut:
o.bind("SUPER + CTRL + slash", "Cheatsheets", { launch = "omarchy-cheatsheets" })
-- Vim cheatsheet (vanilla Vim motions/operators/text objects). Sheet lives at
-- ~/.config/omarchy-cheatsheets/vim.toml; Super+Shift+V is free (verified via
-- `hyprctl -j binds`). Works while focused in any window, including nvim.
o.bind("SUPER + SHIFT + V", "Vim cheatsheet", { launch = "omarchy-cheatsheets --section vim" })

-- Lock explorer (avoiding SUPER + SHIFT + L, which is window swap).
o.bind("SUPER + SHIFT + ALT + L", "Lock explorer", "omarchy-shell lock explore")

hl.unbind("SUPER + TAB")
o.bind("SUPER + TAB", "Aerial", "omarchy-shell shell toggle reidenxerx.aerial")
o.bind("SUPER + A", "Overview", "omarchy-shell shell toggle omarchy-overview")
-- If Aerial is ever removed: set SUPER + TAB back to Overview and free/restore SUPER + A.


-- Window movement (vim-style)
o.bind("SUPER + SHIFT + H", "Swap left", hl.dsp.window.swap({ direction = "l" }))
o.bind("SUPER + SHIFT + L", "Swap right", hl.dsp.window.swap({ direction = "r" }))
o.bind("SUPER + SHIFT + J", "Swap down", hl.dsp.window.swap({ direction = "d" }))
o.bind("SUPER + SHIFT + K", "Swap up", hl.dsp.window.swap({ direction = "u" }))

-- Multi-monitor
o.bind("SUPER + SHIFT + LEFT", "Move workspace to left monitor", hl.dsp.workspace.move({ monitor = "l" }))
o.bind("SUPER + SHIFT + RIGHT", "Move workspace to right monitor", hl.dsp.workspace.move({ monitor = "r" }))
o.bind("SUPER + ALT + LEFT", "Focus left monitor", hl.dsp.focus({ monitor = "l" }))
o.bind("SUPER + ALT + RIGHT", "Focus right monitor", hl.dsp.focus({ monitor = "r" }))

-- Resizing (vim-style)
o.bind("SUPER + CTRL + H", "Shrink width", hl.dsp.window.resize({ x = -100, y = 0, relative = true }))
o.bind("SUPER + CTRL + L", "Grow width", hl.dsp.window.resize({ x = 100, y = 0, relative = true }))
o.bind("SUPER + CTRL + J", "Shrink height", hl.dsp.window.resize({ x = 0, y = -100, relative = true }))
o.bind("SUPER + CTRL + K", "Grow height", hl.dsp.window.resize({ x = 0, y = 100, relative = true }))

-- === OBSIDIAN (NightForge-specific) ===
-- Obsidian daily/search shortcuts removed as requested
o.bind("SUPER + O", "Obsidian vault", spawn("obsidian obsidian://open?vault=azrael-vault"))

-- === POWER ===
o.bind("SUPER + ALT + Q", "Quit compositor", hl.dsp.exit())

-- === LAYOUT TOGGLE ===
-- SUPER+L is Omarchy default: omarchy-hyprland-workspace-layout-toggle
-- (scrolling <-> dwindle)
-- === THEME FROM WALLPAPER ===
-- Note: SUPER+CTRL+SPACE is Omarchy's background switcher (theme picker), so use ALT to avoid conflict
o.bind("SUPER + ALT + T", "Sync theme to wallpaper", "omarchy-theme-sync")

-- === WALLPAPER ===

-- === REMOVED (duplicated Omarchy defaults — do not override) ===
-- Super+Shift+Return: Browser (moved to Super+B; plain terminal on Super+Shift+Return)
-- Super+D: App launcher
-- Super+Q: Close window
-- Super+Space: Omarchy menu
-- Super+Tab: Next workspace
-- Super+1-0: Switch workspace
-- Super+Shift+1-0: Move window to workspace
-- Print: Screenshot
-- Alt+Print: Screen recording
-- XF86 keys: Volume/brightness/media
-- Super+K: Keybindings cheatsheet
-- Super+Escape: System menu

-- BEGIN io.github.chris.snitch
o.bind("SUPER + SHIFT + ALT + S", "Snitch", "omarchy-shell shell toggle io.github.chris.snitch '{}'")
-- END io.github.chris.snitch

-- BEGIN model-servers
-- Local AI menu: the two validated recipes, status, and the plugin panel
-- (route kept as "models"; defined in ~/.config/omarchy/extensions/omarchy-menu.jsonc)
o.bind("SUPER + CTRL + M", "Local AI menu", "omarchy-menu summon models")
-- END model-servers

-- yazi is the single file manager as of S314 (2026-11-08). Strata removed.
-- SUPER+CTRL+F opens yazi; this is the alternate chord some Omarchy builds use.
o.bind("SUPER + SHIFT + F", "File manager (yazi)", spawn("ghostty -e yazi"))
