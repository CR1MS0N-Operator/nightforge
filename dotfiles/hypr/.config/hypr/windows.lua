-- NightForge window rules — adapted to live installed apps (2026-12-22)
-- Uses Omarchy's o.window() API (PCRE/RE2 regex for class/title matchers)

-- === POPUP / MODAL FLOATING ===
o.window({ title = ".*Preferences$" }, { float = true })
o.window({ title = ".*Settings$" }, { float = true })
o.window({ title = ".*Save As$" }, { float = true })
o.window({ class = "^qs-" }, { float = true })
o.window({ class = "^nightforge" }, { float = true })

-- === TERMINALS (Liquid Glass via +terminal -> +hyprglass_enabled) ===
-- Each terminal handles its own native background opacity so text stays 100% crisp.
o.window({ class = "^so\\.stencil\\.tern$" }, { tag = "+terminal" })
o.window({ class = "^com\\.mitchellh\\.ghostty$" }, { tag = "+terminal" })
o.window({ class = "^org\\.omarchy\\.glass-test$" }, { tag = "+terminal" })
o.window({ class = "^com\\.mitchellh\\.ghostty$", title = "^tmux-picker$" }, { fullscreen = true })

-- === BROWSER (Zen) ===
o.window({ class = "^zen$", title = "^Picture-in-Picture$" }, { float = true, pin = true, size = { 480, 270 } })

-- === NOTES & PRODUCTIVITY ===
o.window({ class = "^obsidian$" }, { opacity = "0.92 0.92" })
o.window({ title = "^btop-monitor$" }, { float = true, size = { 960, 700 } })

-- === OPERATOR APPS ===
-- Infinitary: 0.92 fade matching the Obsidian rule. Compositor-side
-- because Electron cannot draw true window transparency on Wayland.
o.window({ class = "^infinitary$" }, { opacity = "0.92 0.92" })

-- === SYSTEM / CLI / CONTAINERS ===
o.window({ class = "^opencode$" }, { opacity = "0.92 0.92" })
o.window({ class = "^yazi$" }, { opacity = "0.88 0.88" })
o.window({ class = "^btop$" }, { opacity = "0.85 0.85" })
o.window({ class = "^podman$" }, { opacity = "0.88 0.88" })

-- === SECURITY (always opaque) ===
o.window({ class = "^org\\.keepassxc\\.KeePassXC$" }, { opacity = "1.0 1.0" })
o.window({ class = "^org\\.gnupg\\.pinentry$" }, { float = true, opacity = "1.0 1.0" })
