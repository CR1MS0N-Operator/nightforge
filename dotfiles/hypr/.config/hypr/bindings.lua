-- NightForge keybindings — cleaned & audited 2026-12-22
-- Uses Omarchy's o.bind() + hl.dsp API
--
-- Omarchy provides many defaults (tiling, workspaces, screenshots, media).
-- Only NightForge-specific overrides are listed below. Every override
-- explicitly unbinds the conflicting Omarchy default first with hl.unbind().

local function spawn(cmd)
  return cmd
end

-- === UNBIND OMARCHY DEFAULTS THAT CONFLICT ===
hl.unbind("SUPER + RETURN")         -- Omarchy default: { omarchy = "terminal" }
hl.unbind("SUPER + SHIFT + RETURN") -- Omarchy default: browser
hl.unbind("SUPER + ALT + RETURN")   -- Omarchy default: Tmux
hl.unbind("SUPER + CTRL + N")       -- Omarchy default: nightlight toggle
hl.unbind("SUPER + CTRL + F")       -- Omarchy default: Tiled full screen
hl.unbind("SUPER + SHIFT + O")      -- Omarchy default: Obsidian
hl.unbind("SUPER + C")              -- Omarchy default: Universal copy
hl.unbind("SUPER + J")              -- Omarchy default: Toggle window split
hl.unbind("SUPER + K")              -- Omarchy default: Keybindings overlay
hl.unbind("SUPER + L")              -- Omarchy default: Cycle workspace layout
hl.unbind("SUPER + U")              -- Omarchy default: Toggle agent workspace
hl.unbind("SUPER + TAB")            -- Omarchy default: Next workspace
hl.unbind("SUPER + SHIFT + LEFT")   -- Omarchy default: Swap window left
hl.unbind("SUPER + SHIFT + RIGHT")  -- Omarchy default: Swap window right
hl.unbind("SUPER + ALT + LEFT")     -- Omarchy default: Move window to group left
hl.unbind("SUPER + ALT + RIGHT")    -- Omarchy default: Move window to group right
hl.unbind("SUPER + CTRL + H")       -- Omarchy default: Hardware menu
hl.unbind("SUPER + CTRL + K")       -- Omarchy default: Herdr keybindings
hl.unbind("SUPER + CTRL + L")       -- Omarchy default: Lock system (use Super+Escape menu)
hl.unbind("SUPER + W")              -- Omarchy default: duplicate Close window (keep SUPER + Q)
hl.unbind("SUPER + CTRL + W")       -- Omarchy default: Background switcher (replaced by Wallpaper Reel)

-- === APPLICATIONS ===
o.bind("SUPER + E", "Browser", { omarchy = "browser" })
o.bind("SUPER + CTRL + F", "File manager (Folio)", { omarchy = "files" })
o.bind("SUPER + CTRL + N", "Neovim (LazyVim)", spawn("tern -e nvim"))
o.bind("SUPER + SHIFT + O", "Obsidian (ai-lab-vault)", spawn("obsidian obsidian://open?vault=ai-lab-vault"))

-- === TERMINALS (Tern primary, Ghostty backup) ===
o.bind("SUPER + RETURN", "Terminal (Tern)", spawn("tern"))
o.bind("SUPER + SHIFT + RETURN", "Terminal backup (Ghostty)", spawn("ghostty"))
o.bind("SUPER + ALT + RETURN", "Quick terminal (Tern)", spawn("tern quick"))

-- === WINDOW MANAGEMENT (vim-style) ===
o.bind("SUPER + C", "Center window", hl.dsp.window.center())

o.bind("SUPER + H", "Focus left", hl.dsp.focus({ direction = "l" }))
o.bind("SUPER + J", "Focus down", hl.dsp.focus({ direction = "d" }))
o.bind("SUPER + K", "Focus up", hl.dsp.focus({ direction = "u" }))
o.bind("SUPER + L", "Focus right", hl.dsp.focus({ direction = "r" }))

o.bind("SUPER + U", "Next workspace", hl.dsp.focus({ workspace = "e+1" }))

o.bind("SUPER + SHIFT + H", "Swap left", hl.dsp.window.swap({ direction = "l" }))
o.bind("SUPER + SHIFT + J", "Swap down", hl.dsp.window.swap({ direction = "d" }))
o.bind("SUPER + SHIFT + K", "Swap up", hl.dsp.window.swap({ direction = "u" }))
o.bind("SUPER + SHIFT + L", "Swap right", hl.dsp.window.swap({ direction = "r" }))

o.bind("SUPER + CTRL + H", "Shrink width", hl.dsp.window.resize({ x = -100, y = 0, relative = true }))
o.bind("SUPER + CTRL + J", "Shrink height", hl.dsp.window.resize({ x = 0, y = -100, relative = true }))
o.bind("SUPER + CTRL + K", "Grow height", hl.dsp.window.resize({ x = 0, y = 100, relative = true }))
o.bind("SUPER + CTRL + L", "Grow width", hl.dsp.window.resize({ x = 100, y = 0, relative = true }))

-- === MULTI-MONITOR ===
o.bind("SUPER + SHIFT + LEFT", "Move workspace to left monitor", hl.dsp.workspace.move({ monitor = "l" }))
o.bind("SUPER + SHIFT + RIGHT", "Move workspace to right monitor", hl.dsp.workspace.move({ monitor = "r" }))
o.bind("SUPER + ALT + LEFT", "Focus left monitor", hl.dsp.focus({ monitor = "l" }))
o.bind("SUPER + ALT + RIGHT", "Focus right monitor", hl.dsp.focus({ monitor = "r" }))

-- === OVERLAYS, SWITCHERS & CHEATSHEETS ===
o.bind("SUPER + TAB", "Exposé", hl.dsp.event("expose.window-overview:toggle"))
o.bind("SUPER + CTRL + slash", "Cheatsheets", { launch = "omarchy-cheatsheets" })
o.bind("SUPER + SHIFT + V", "Vim cheatsheet", { launch = "omarchy-cheatsheets --section vim" })
o.bind("SUPER + SHIFT + ALT + L", "Lock explorer", "omarchy-shell lock explore")

-- === WALLPAPER & THEME ===
o.bind("SUPER + ALT + W", "Wallpaper Reel (next)", "omarchy-shell foxems.wallpaper-reel next")
o.bind("SUPER + CTRL + W", "Wallpaper Reel (gallery)", "omarchy-shell foxems.wallpaper-reel open")
o.bind("SUPER + ALT + T", "Sync theme to wallpaper", "omarchy-theme-sync")

-- === POWER ===
-- Lock / Suspend / Reboot / Shutdown: Omarchy default Super+Escape (System menu)
o.bind("SUPER + ALT + Q", "Quit compositor", hl.dsp.exit())

-- BEGIN model-servers
-- Local AI menu: defined in ~/.config/omarchy/extensions/omarchy-menu.jsonc
o.bind("SUPER + CTRL + M", "Local AI menu", "omarchy-menu summon models")
-- END model-servers

-- omarchy-liquid-glass >>>
o.bind("SUPER + CTRL + G", "Glass Tuner", "python3 /home/cr1ms0n/.local/share/omarchy-liquid-glass/tuner/tuner.py")
-- <<< omarchy-liquid-glass

-- omalt-tab (ALT+TAB / ALT+SHIFT+TAB window & workspace switcher)
do
  local omalt = os.getenv("HOME") .. "/.config/omarchy/plugins/io.github.codesmith28.omalt-tab/hypr/bindings.lua"
  local f = io.open(omalt, "r")
  if f then f:close(); dofile(omalt) end
end
