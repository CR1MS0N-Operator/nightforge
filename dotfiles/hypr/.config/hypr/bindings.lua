-- NightForge keybinding overrides. Loaded after Omarchy defaults.
-- See current bindings and descriptions: omarchy menu keybindings --print
-- Only combos verified free against Omarchy's default bindings are used here.

-- Browser: open the Omarchy default browser (Omarchy binds SUPER+SHIFT+B).
o.bind("SUPER + B", "Browser", { omarchy = "browser" })

-- Operator helpers.
o.bind("SUPER + SHIFT + CTRL + E", "Engagement context", { tui = "engagement-edit" })
o.bind("SUPER + CTRL + SHIFT + G", "Show engagement context", { tui = "cat ~/.config/nightforge/engagement-context.json" })
o.bind("SUPER + CTRL + SHIFT + T", "Containers", { tui = "podman ps" })
o.bind("SUPER + ALT + R", "Rotate wallpaper", "~/.local/bin/wallpaper-rotate.sh")
