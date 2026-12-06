# Screenshot System

Current screenshot capture is Omarchy-native. The older satty/swappy pipeline
is retired: neither `satty` nor `swappy` is installed on the audited host.

## Tools

| Tool | Status |
|------|--------|
| `omarchy-capture-screenshot` | Active wrapper used by Omarchy bindings |
| `omasnap` | Active native Wayland capture/annotation UI |
| `grim` / `slurp` / `wl-copy` | Present as lower-level Wayland utilities |
| `hyprpicker` | Present; used for color picking |
| `satty` / `swappy` | Absent/retired |

## Keybindings

| Key | Action |
|-----|--------|
| `Print` | Screenshot through `omarchy-capture-screenshot` |
| `Super+Ctrl+Alt+C` | Screenshot through `omarchy-capture-screenshot` |
| `Super+Ctrl+C` | Capture menu |
| `Alt+Print` | Screen recording / stop-recording menu behavior |
| `Super+Print` | Color picker (`hyprpicker`) |
| `Super+Ctrl+Print` | OCR text extraction from screenshot |

## `omasnap` behavior

With no target, `omasnap` lets the operator drag a region, click a window, or
click open space for the focused monitor. Captures are saved and copied to the
clipboard, with a preview that can be pinned or edited.

Useful modes:

```bash
omasnap --capture-region
omasnap --capture-window
omasnap --capture-fullscreen
omasnap --copy
omasnap --save
omasnap --editor window
omasnap --scroll
omasnap --file /path/to/image.png
omasnap --clipboard
```

Starting `omasnap` while its overlay is already open dismisses the overlay;
it acts as a toggle rather than launching a second capture UI.

## OPSEC workflow

1. Capture the minimum necessary region or window.
2. Use the annotation editor to blur/redact sensitive data before sharing.
3. Do not assume clipboard contents are safe to paste into untrusted tools.
4. Clear or overwrite sensitive clipboard captures when finished.

## Retired pipeline

The old documentation described a `scripts/screenshot.sh` interface with
`region`, `full`, and `window` modes using satty/swappy. That script and tool
chain are not the current system. In particular, the old documented `window`
mode was not actually implemented by the retired script.
