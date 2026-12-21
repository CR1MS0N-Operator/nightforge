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
    -- Fraction of monitor width per column. 0.5 fits two columns on a 27"
    -- 2560x1440 panel; on a 34" ultrawide (3440x1440) 1/3 shows three columns
    -- side by side, matching the browser/terminal/notes bounce. Adjust when
    -- the ultrawide lands; the layout itself is monitor-agnostic.
    column_width = 0.5,
  },

  animations = {
    enabled = true,
  },
})
