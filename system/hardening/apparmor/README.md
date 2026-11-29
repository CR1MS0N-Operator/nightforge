# AppArmor profiles for NightForge

`apparmor.service` loads the 157 profiles Arch ships in `/etc/apparmor.d` (browsers,
Electron apps, container runtimes, common tools), each in the mode its package set.
That covers the third-party software. The programs AppArmor has no profile for are
NightForge's own long-running user services, so they are profiled from what they
actually do on this machine instead of from a guess.

Services to profile (they run unconfined today):
`llamacpp-lane`, `no-mistakes-daemon`, `owed`, `hyprmoncfgd`, `cr1ms0n-egress-broker`, `harnessd`.

## Workflow, per service

```bash
svc=harnessd
bin=$(systemctl --user show -p ExecStart "$svc" | sed -n 's/.*path=\([^ ;]*\).*/\1/p'); echo "$bin"
sudo aa-autodep "$bin"            # minimal profile in /etc/apparmor.d/, loaded in complain mode
systemctl --user restart "$svc"
# use the service normally for a few days, then turn its logged accesses into rules:
sudo aa-logprof                   # answer each prompt; deny anything you do not recognise
sudo aa-enforce "$bin"
systemctl --user restart "$svc" && journalctl --user -u "$svc" -n 20 --no-pager
sudo journalctl -k -g 'apparmor="DENIED"' --since -10min    # nothing for $svc means the profile fits
```

Copy each finished profile back into this directory (`sudo cat /etc/apparmor.d/<name>`) so it
is versioned. Binaries under `~/` change path when rebuilt; give the profile the stable install
path, not a build directory.

Move a profile back to complain mode with `sudo aa-complain "$bin"` if it blocks something you need.
