# Screenshot and recording system

NightForge uses Omarchy's capture tooling on Hyprland for screenshots and
screen recordings. Exact keyboard bindings are intentionally not duplicated in
this public documentation: use Omarchy's live keybinding list on the
workstation when needed.

```bash
omarchy menu keybindings --print
```

## Capture workflow

1. Prepare a clean workspace before capturing anything.
2. Use Omarchy's capture menu or capture commands for the screenshot/recording.
3. Store raw captures outside the repository.
4. Review every frame for operational detail.
5. Redact or crop with the operator's annotation tool of choice before sharing.

## OPSEC review checklist

Treat all of the following as sensitive until reviewed:

- hostnames, usernames, shell prompts, and machine-specific paths;
- network addresses, VPN state, interface names, and routing details;
- tokens, cookies, API keys, command-line secrets, and environment output;
- client, employer, target, or engagement identifiers;
- browser tabs, bookmarks, history, downloads, notifications, and open notes;
- terminal scrollback and command history;
- exact operator-specific key bindings or muscle-memory workflows.

Small text is not redaction. If a frame is uncertain, blur it, crop it, or cut
it. For the planned public demo, follow [DEMO-PLAN.md](DEMO-PLAN.md).
