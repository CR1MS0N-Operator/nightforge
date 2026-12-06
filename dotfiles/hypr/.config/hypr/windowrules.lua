-- NightForge window/workspace/app rules. Loaded after Omarchy defaults.
--
-- Omarchy already ships high-quality rules for PiP overlays (pin + size +
-- corner placement), file/save dialogs, Steam secondary windows, and floating
-- TUIs (default/hypr/apps). This file adds only what Omarchy does not cover.
--
-- Omarchy gives every monitor its own workspace block of ten (1-10 on the
-- first monitor, 11-20 on the second), Niri-style. The assignments below use
-- the first block only, so they land on the primary monitor; with a second
-- monitor plugged in they still apply, the second block stays free for
-- spillover. Rules for apps that are not installed simply never match.
--
-- o.window(match, rules) — match keys: class (string) or a table of
-- class/title/xwayland; rule props: float, center, size, move, pin, workspace,
-- tile, opacity, idle_inhibit, tag. See default/hypr/helpers.lua.

-- ---------------------------------------------------------------------------
-- Dialogs: Preferences/Settings windows float centered regardless of the app.
-- Omarchy covers file pickers; this covers in-app settings dialogs.
-- ---------------------------------------------------------------------------
o.window({ title = "^(Preferences|Settings)$" }, { float = true, center = true })

-- ---------------------------------------------------------------------------
-- Workspace assignments, "silent" so windows open in the background without
-- yanking focus. Layout follows the three-column bounce on a single monitor:
--   ws 1  browsing        ws 2  notes/review     ws 3  comms
--   ws 9  games/launchers ws 10 media
-- Terminals are deliberately unassigned: the terminal is the working surface
-- of the agentic workflow and opens as a new column wherever you are.
-- ---------------------------------------------------------------------------
o.window("^(zen|zen-browser|firefox|brave|chromium)", { workspace = "1 silent" })
o.window("^obsidian$", { workspace = "2 silent" })
o.window("^(signal|Signal|discord|com\\.discordapp\\.Discord|org\\.telegram\\.desktop|slack|Slack)", { workspace = "3 silent" })
o.window({ class = "steam", title = "^Steam$" }, { workspace = "9 silent" })
o.window("^(mpv|spotify|Spotify)$", { workspace = "10 silent" })

-- ---------------------------------------------------------------------------
-- App polish.
-- ---------------------------------------------------------------------------
-- Obsidian: slightly opaque so notes stay legible over wallpapers without
-- going full glass (Omarchy transparency is opt-in per window).
o.transparent_window("^obsidian$", "0.98 0.94")

-- Note on calls: Hyprland applies float/pin only when a window is first
-- mapped, not when its title changes, so a browser window that navigates
-- INTO a Meet/Zoom call cannot be auto-floated by a static rule. Omarchy
-- already floats+pins separate PiP windows (default/hypr/apps/pip.lua);
-- use the browser's built-in pop-out for call windows.

-- Menu-launched operator TUIs carry distinct nightforge.* app-ids (a shared
-- id would make omarchy-launch-or-focus return the wrong window). They get
-- the same float/center/size treatment Omarchy gives its floating windows.
o.window({ class = "^nightforge\\." }, { float = true, center = true, size = { 875, 600 } })
