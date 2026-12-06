-- NightForge window/workspace/app rules. Loaded after Omarchy defaults.
--
-- Omarchy already ships high-quality rules for PiP overlays (pin + size +
-- corner placement), file/save dialogs, Steam secondary windows, and floating
-- TUIs (default/hypr/apps). This file adds only what Omarchy does not cover:
-- generic dialog floating, workspace assignments, and app-specific polish.
-- o.window(match, rules) — match keys: class (string) or a table of
-- class/title/xwayland; rule props: float, center, size, move, pin, workspace,
-- tile, opacity, idle_inhibit, tag. See default/hypr/helpers.lua.

-- ---------------------------------------------------------------------------
-- Dialogs: Preferences/Settings windows float centered regardless of the app.
-- Omarchy covers file pickers; this covers in-app settings dialogs.
-- ---------------------------------------------------------------------------
o.window({ title = "^(Preferences|Settings)$" }, { float = true, center = true })

-- ---------------------------------------------------------------------------
-- Workspace assignments. Windows open on their workspace without stealing
-- focus away from what you are doing (suffix "silent").
-- 1 = browsing, 2 = notes/review, 9 = games/launchers.
-- Adjust or delete to taste — Hyprland workspaces are dynamic and cheap.
-- ---------------------------------------------------------------------------
o.window("^(zen|zen-browser|firefox|brave|chromium)", { workspace = "1 silent" })
o.window("^obsidian$", { workspace = "2 silent" })
o.window({ class = "steam", title = "^Steam$" }, { workspace = "9 silent" })

-- ---------------------------------------------------------------------------
-- App polish.
-- ---------------------------------------------------------------------------
-- Obsidian: slightly opaque inactive so notes stay legible over wallpapers
-- without going full glass (Omarchy transparency opts in per-tag).
o.transparent_window("^obsidian$", "0.98 0.94")
