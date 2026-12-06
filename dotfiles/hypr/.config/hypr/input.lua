-- NightForge input config — ported from Niri input.kdl
-- S226 migration: Niri → Omarchy/Hyprland

-- Keyboard: US layout, numlock on, standard repeat
hl.config({
  input = {
    kb_layout = "us",
    numlock_by_default = true,
    repeat_delay = 250,
    repeat_rate = 40,
  },
})

-- Touchpad: tap enabled, natural scrolling
hl.config({
  input = {
    touchpad = {
      natural_scroll = true,
      tap_to_click = true,
    },
  },
})

-- Mouse: flat acceleration, natural scroll
hl.config({
  input = {
    natural_scroll = true,
    accel_profile = "flat",
    sensitivity = 0.0,
  },
})

-- REMOVED (Niri-specific, no Hyprland equivalent):
-- warp-mouse-to-focus: Hyprland focuses without warping by design
-- focus-follows-mouse: not supported natively (would need a daemon)

-- App-specific scroll speeds for Ghostty
o.window("com.mitchellh.ghostty", { scroll_touchpad = 0.2 })