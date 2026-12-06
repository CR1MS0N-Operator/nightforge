-- NightForge look'n'feel. Loaded after Omarchy defaults.
-- Keeps the column workflow that Niri provided, on Hyprland's scrolling layout.
-- See https://wiki.hypr.land/Configuring/Layouts/Scrolling/

hl.config({
  general = {
    gaps_in = 8,
    gaps_out = 8,
    border_size = 0,
    layout = "scrolling",
  },

  decoration = {
    rounding = 8,
    dim_inactive = true,
    dim_strength = 0.15,
  },

  scrolling = {
    column_width = 0.5,
  },

  animations = {
    enabled = true,
  },
})
