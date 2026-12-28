# Nightforge for Omarchy

Crimson ember on deep slate. `theme.toml` is the native Omarchy 4.6+ theme;
`colors.toml` is the generated palette it unpacks to, kept beside it as a
fallback for older releases. No app configs are shipped here — Omarchy
generates them from the palette and `theme.toml`.

Apply with `OMARCHY_THEME_WAIT=1 omarchy theme set Nightforge`.

## Six-color map for Infinitary

| Omarchy key | Infinitary seed |
| --- | --- |
| `background` | `background` `#0D1117` |
| `foreground` | `text` `#F0F3F6` |
| `accent` | `accent` `#FF5C77` |
| `yellow` | `hot` `#F0B35E` |
| `red` | `danger` `#C93B4B` |
| `cyan` | `captain` `#56D4DD` |

`red` is a deeper signal crimson than `accent` so the two stay distinct in
OKLab after Infinitary works out its tokens.

## Backgrounds

Downloaded from Wallhaven (general, landscape, 1920x1080 or larger):

- `1-crimson-corridor.jpg` — wallhaven-72woj3
- `2-crimson-arch.jpg` — wallhaven-q6x2dd
- `3-amber-shoji.jpg` — wallhaven-og7lpp
- `4-forest-shrine.jpg` — wallhaven-6okky7

`preview.png` is the `omarchy agent look theme` desktop preview.
