-- NightForge look'n'feel — ported from Niri compositor.kdl
-- S226 migration: Niri → Omarchy/Hyprland
-- Uses Omarchy's hl API (hl.config, hl.curve, hl.animation)

-- === GENERAL ===
-- Niri: gaps 8, border { off }, prefer-no-csd
hl.config({
  general = {
    gaps_in = 8,
    gaps_out = 8,
    border_size = 0,  -- Niri: border off
    col = {
      active_border = "rgba(00000000)",    -- invisible (border off)
      inactive_border = "rgba(00000000)", -- invisible (border off)
    },
    resize_on_border = false,
    allow_tearing = false,
    layout = "dwindle",
  },
})

-- === DECORATION ===
-- Niri: geometry-corner-radius 8, focus-ring { off }
hl.config({
  decoration = {
    rounding = 8,  -- Niri: geometry-corner-radius 8
    shadow = { enabled = false },
    blur = { enabled = false },
  },
})

-- === CURSOR ===
-- Niri: xcursor-theme "Adwaita", xcursor-size 24
-- Omarchy sets XCURSOR_SIZE via hl.env; we add XCURSOR_THEME + keep size.
hl.env("XCURSOR_THEME", "Adwaita")
hl.env("XCURSOR_SIZE", "24")
hl.env("HYPRCURSOR_THEME", "Adwaita")
hl.env("HYPRCURSOR_SIZE", "24")
-- Cursor backstop (2026-10-10): omarchy's startup-cursor.lua resolves the pointer
-- ~15s after boot via env vars; after omarchy updates this has twice left the
-- cursor unresolved (S270, S272 — "mouse not working"). hide_on_key_press was
-- removed the same day: its reveal path was the visible failure mode. Re-assert
-- the theme once, after omarchy's own restore has completed.
hl.timer(function()
  hl.exec_cmd("hyprctl setcursor Adwaita 24")
end, { timeout = 17000, type = "oneshot" })

-- === ANIMATIONS ===
-- Niri: slowdown 0.5, 80ms durations, ease-out-cubic/expo curves
hl.config({
  animations = {
    enabled = false,
  },
})

-- Define curves matching Niri's animation curves
-- Niri ease-out-cubic → bezier(0.22, 1, 0.36, 1)
hl.curve("nfEaseOutCubic", { type = "bezier", points = { { 0.22, 1 }, { 0.36, 1 } } })
-- Niri ease-out-expo → bezier(0.15, 0, 0.25, 1)
hl.curve("nfEaseOutExpo", { type = "bezier", points = { { 0.15, 0 }, { 0.25, 1 } } })

-- Windows: 80ms open/close (snappy)
hl.animation({ leaf = "windows", enabled = true, speed = 10, bezier = "nfEaseOutCubic" })
hl.animation({ leaf = "windowsIn", enabled = true, speed = 10, bezier = "nfEaseOutCubic", style = "popin 90%" })
hl.animation({ leaf = "windowsOut", enabled = true, speed = 10, bezier = "nfEaseOutExpo", style = "popin 90%" })
-- Fade
hl.animation({ leaf = "fade", enabled = true, speed = 10, bezier = "nfEaseOutCubic" })
-- Workspaces: 80ms switch
hl.animation({ leaf = "workspaces", enabled = false })  -- Niri workspace switch was snappy; disable for instant feel

-- === DWIDDLE / LAYOUT ===
-- Niri: preset-column-widths { 0.33333, 0.5, 0.66667 }, default-column-width 0.5
-- Hyprland dwindle doesn't have column widths, but we can set pseudotile toggle
hl.config({
  dwindle = {
    preserve_split = true,
    force_split = 2,
    smart_split = false,
  },
})

-- === SCROLLING LAYOUT ===
-- Niri's column concept maps to Hyprland's scrolling layout
hl.config({
  scrolling = {
    column_width = 0.5,  -- Niri default-column-width 0.5
  },
})

-- === MASTER LAYOUT ===
hl.config({
  master = {
    new_status = "master",
  },
})

-- === RENDER & CURSOR VRR (180Hz direct scanout — ai-lab-vault-s1gi.5) ===
hl.config({
  render = {
    direct_scanout = 1,
  },
  cursor = {
    no_break_fs_vrr = 1,
  },
})

-- === MISC ===
-- Niri: hotkey-overlay { skip-at-startup } — no Hyprland equivalent
hl.config({
  misc = {
    disable_hyprland_logo = true,
    disable_splash_rendering = true,
    disable_scale_notification = true,
    focus_on_activate = true,
    anr_missed_pings = 3,
  },
})

-- REMOVED (Niri-specific, no Hyprland equivalent):
-- screenshot-path: handled by omarchy-capture-screenshot
-- hotkey-overlay skip-at-startup: use omarchy menu keybindings instead
-- Opt another application in to Omarchy's standard transparency.
-- Find its class with: hyprctl clients
-- o.transparent_window("my-app")
-- o.transparent_window("my-app", "0.9 0.85") -- Custom active/inactive opacity.
