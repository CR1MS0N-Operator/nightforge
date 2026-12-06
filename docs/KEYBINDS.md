# Omarchy / Hyprland Keybindings

NightForge keeps Omarchy's default Hyprland bindings and adds a small
operator-specific layer in `dotfiles/hypr/.config/hypr/bindings.lua`.

## OPSEC rule

This guide intentionally does not duplicate exact operator-specific bindings.
The repository's documentation policy requires docs to describe the
environment generically rather than publish operator keybindings. Inspect the
source file in a trusted checkout when the exact binding is needed.

## Live reference

Use Omarchy itself for the authoritative live list:

```bash
omarchy menu keybindings --print
```

Omarchy owns the default terminal, launcher, window-management, workspace,
capture, and lock bindings. NightForge's additional layer is limited to
browser launch, container inspection, and wallpaper rotation.
