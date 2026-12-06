-- NightForge window rules — ported from Niri window-rules.kdl
-- S226 migration: Niri → Omarchy/Hyprland
-- Uses Omarchy's o.window() API for window matching and properties

-- === GLOBAL APPEARANCE ===
-- Niri: geometry-corner-radius 8, clip-to-geometry true
-- Hyprland: rounding is set in looknfeel.lua (decoration.rounding = 8)
-- clip-to-geometry is handled by Hyprland automatically

-- === POPUP / MODAL FLOATING ===
o.window({ title = ".*Preferences$" }, { float = true })
o.window({ title = ".*Settings$" }, { float = true })
o.window({ title = ".*Save As$" }, { float = true })

-- === QUICKSHELL POPUPS ===
o.window({ class = "^qs-" }, { float = true })
o.window({ class = "^nightforge" }, { float = true })
o.window({ title = "^NightForge Music$" }, { float = true, size = { 700, 650 } })

-- === BROWSERS ===
o.window({ class = "^waterfox$" }, { opacity = "0.92 0.92" })
o.window({ class = "^waterfox$", title = "^.*Picture-in-Picture$" }, { float = true, size = { 400, 300 } })
o.window({ title = "^.* — Waterfox$" }, { float = true })
o.window({ class = "firefox$" }, { opacity = "0.92 0.92" })
o.window({ class = "firefox$", title = "^.*Picture-in-Picture$" }, { float = true, size = { 400, 300 } })

-- === TERMINALS ===
o.window({ class = "^com%.mitchellh%.ghostty$" }, { opacity = "0.65 0.65" })
o.window({ class = "^com%.mitchellh%.ghostty$", title = "^tmux-picker$" }, { fullscreen = true, opacity = "0.65 0.65" })
o.window({ title = "^btop-monitor$" }, { float = true, size = { 960, 700 } })

-- === NOTES (Obsidian) ===
o.window({ class = "obsidian$" }, { opacity = "0.90 0.90" })

-- === AI TOOLS ===
o.window({ class = "^opencode$" }, { opacity = "0.92 0.92" })
o.window({ class = "^code$", title = "^.*OpenCode.*$" }, { opacity = "0.92 0.92" })
o.window({ class = "^electron$", title = "^Claude$" }, { opacity = "0.65 0.65" })

-- === SYSTEM TOOLS ===
o.window({ class = "yazi$" }, { opacity = "0.85 0.85" })
-- file manager: yazi only as of S314 (2026-11-08). Strata removed; thunar/XFCE removed 2026-11-01.
o.window({ class = "btop$" }, { opacity = "0.80 0.80" })
o.window({ class = "pavucontrol$" }, { float = true, opacity = "0.92 0.92" })

-- === SCREENSHOT / RECORDING ===
o.window({ class = "satty$" }, { float = true, opacity = "0.95 0.95" })
o.window({ class = "fuzzel$" }, { float = true })
o.window({ class = "^wf%-recorder$" }, { float = true, opacity = "0.0 0.0" })

-- === CONTAINER / VM TOOLS ===
o.window({ class = "podman$" }, { opacity = "0.85 0.85" })
o.window({ class = "virt%-viewer$" }, { float = true, opacity = "0.92 0.92" })
o.window({ class = "^org%.remmina%.Remmina$" }, { float = true, opacity = "0.92 0.92" })

-- === SECURITY ===
-- Note: block-out-from "screen-capture" has no direct Hyprland equivalent.
-- KeePassXC windows will be visible in screen captures. Use Hyprland's
-- security module or a screen capture filter if this is a concern.
o.window({ class = "^org%.keepassxc%.KeePassXC$" }, { opacity = "1.0 1.0" })
o.window({ class = "^org%.gnupg%.pinentry$" }, { float = true, opacity = "1.0 1.0" })
o.window({ class = "^ssh$" }, { opacity = "0.85 0.85" })

-- === COMMUNICATION ===
o.window({ class = "^discord$" }, { opacity = "0.90 0.90" })
o.window({ class = "signal$" }, { opacity = "0.90 0.90" })
o.window({ class = "element$" }, { opacity = "0.90 0.90" })

-- === WORKSPACE ASSIGNMENTS (silent: no focus steal) ===
-- Omarchy gives each monitor its own workspace block (1-10 primary,
-- 11-20 secondary), so these extend naturally to a dual-monitor setup.
o.window({ class = "^(zen|zen-browser|firefox|brave|chromium)" }, { workspace = "1 silent" })
o.window({ class = "^obsidian$" }, { workspace = "2 silent" })
o.window({ class = "^(signal|Signal|discord|com\\.discordapp\\.Discord|org\\.telegram\\.desktop|slack|Slack)" }, { workspace = "3 silent" })
o.window({ class = "^steam$" }, { workspace = "9 silent" })
o.window({ class = "^(mpv|spotify|Spotify)$" }, { workspace = "10 silent" })

-- === MENU-LAUNCHED OPERATOR TUIs ===
-- Menu entries launch TUIs with distinct nightforge.* app-ids (a shared id
-- would make omarchy-launch-or-focus return the wrong window). They get the
-- same float/center/size treatment Omarchy gives its floating windows.
o.window({ class = "^nightforge\\." }, { float = true, center = true, size = { 875, 600 } })
