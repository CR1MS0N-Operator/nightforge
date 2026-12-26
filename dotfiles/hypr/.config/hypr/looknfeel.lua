-- NightForge look'n'feel — unified with Liquid Glass & 180Hz displays (2026-12-22)
-- Uses Omarchy's hl API (hl.config, hl.curve, hl.animation)

-- === GENERAL ===
-- Aligned with liquid_glass.lua & yakumy.station (gaps_in=8, gaps_out=16, border=1)
hl.config({
  general = {
    gaps_in = 8,
    gaps_out = 16,
    border_size = 1,
    col = {
      active_border = "rgba(22d3eeff)",
      inactive_border = "rgba(ffffff18)",
    },
    resize_on_border = false,
    allow_tearing = false,
    layout = "dwindle",
  },
})

-- === DECORATION ===
-- Aligned with liquid_glass.lua (rounding=12, shadow=true)
hl.config({
  decoration = {
    rounding = 12,
    shadow = { enabled = true },
    blur = { enabled = true },
  },
})

-- === CURSOR ===
hl.env("XCURSOR_THEME", "Adwaita")
hl.env("XCURSOR_SIZE", "24")
hl.env("HYPRCURSOR_THEME", "Adwaita")
hl.env("HYPRCURSOR_SIZE", "24")
-- Cursor backstop: re-assert cursor theme once after Omarchy's startup-cursor.lua finishes
hl.timer(function()
  hl.exec_cmd("hyprctl setcursor Adwaita 24")
end, { timeout = 17000, type = "oneshot" })

-- === ANIMATIONS (snappy 80ms curves tuned for 180Hz displays) ===
hl.config({
  animations = {
    enabled = true,
  },
})

hl.curve("nfEaseOutCubic", { type = "bezier", points = { { 0.22, 1 }, { 0.36, 1 } } })
hl.curve("nfEaseOutExpo", { type = "bezier", points = { { 0.15, 0 }, { 0.25, 1 } } })

hl.animation({ leaf = "windows", enabled = true, speed = 4, bezier = "nfEaseOutCubic" })
hl.animation({ leaf = "windowsIn", enabled = true, speed = 4, bezier = "nfEaseOutCubic", style = "popin 90%" })
hl.animation({ leaf = "windowsOut", enabled = true, speed = 4, bezier = "nfEaseOutExpo", style = "popin 90%" })
hl.animation({ leaf = "fade", enabled = true, speed = 4, bezier = "nfEaseOutCubic" })
hl.animation({ leaf = "workspaces", enabled = false }) -- instant workspace switching

-- === LAYOUTS ===
hl.config({
  dwindle = {
    preserve_split = true,
    force_split = 2,
    smart_split = false,
  },
  scrolling = {
    column_width = 0.5,
  },
  master = {
    new_status = "master",
  },
})

-- === RENDER & CURSOR VRR (180Hz direct scanout — ai-lab-vault-s1gi.5) ===
hl.config({
  render = {
    direct_scanout = true,
  },
  cursor = {
    no_break_fs_vrr = 1,
  },
})

-- === MISC (180Hz fullscreen-only VRR) ===
hl.config({
  misc = {
    disable_hyprland_logo = true,
    disable_splash_rendering = true,
    disable_scale_notification = true,
    focus_on_activate = true,
    anr_missed_pings = 3,
    vrr = 2, -- fullscreen-only adaptive sync (tear-free video/games, rock-solid desktop)
  },
})
