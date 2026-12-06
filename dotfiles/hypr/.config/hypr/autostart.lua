-- NightForge autostart entries. Loaded after Omarchy defaults.

o.launch_on_start("systemctl --user start podman-restart.service")
o.launch_on_start("systemctl --user enable --now wallpaper-rotate.timer")
o.launch_on_start("systemctl --user start mpd.service")
