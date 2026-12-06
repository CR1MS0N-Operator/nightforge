-- NightForge autostart — ported from Niri config.kdl spawn-at-startup
-- S226 migration: Niri → Omarchy/Hyprland

-- REMOVED: awww-daemon (not installed; Omarchy has native background plugin)
-- REMOVED: aether-sync.sh call (use: omarchy theme set <wallpaper>)

-- Podman services (NightForge operator stack)
o.launch_on_start("systemctl --user start podman-restart.service")

-- Wallpaper rotation (15 min)
o.launch_on_start("systemctl --user enable --now wallpaper-rotate.timer")

-- Screensharing env (was XDG_CURRENT_DESKTOP=niri)
o.launch_on_start("bash -c 'sleep 2 && dbus-update-activation-environment --systemd WAYLAND_DISPLAY XDG_CURRENT_DESKTOP=Hyprland'")

-- MPD user service
o.launch_on_start("systemctl --user start mpd.service")

-- REMOVED: quickshell spawns (replaced by Omarchy bar)
-- o.launch_on_start("bash -c 'quickshell &'")
-- o.launch_on_start("bash -c 'sleep 1 && quickshell -p $HOME/.config/quickshell/TopBar.qml &'")
