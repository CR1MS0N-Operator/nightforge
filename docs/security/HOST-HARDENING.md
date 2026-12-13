# NightForge host hardening (2026-11)

Changes the owner approved after the deep system audit (N1, N3, N4, N6, N7, N8, N9).
Config files live in [`system/hardening/`](../../system/hardening/). Every step that
needs root is a command the owner runs; nothing here runs automatically.

Run the blocks in order from the repository root on NightForge.

## 1. Hardened sshd on the tailnet (N1)

**Why it was down:** `sshd_config` listens only on `<nightforge-tailnet-ip>:22222`. At boot sshd
started before Tailscale had brought that address up, failed with
`Cannot assign requested address` five times and hit systemd's start limit.
The drop-in orders sshd after `tailscaled`, waits up to 90 s for the tailnet address,
and keeps retrying instead of giving up.

```bash
sudo install -Dm644 system/hardening/sshd/sshd.service.d-10-wait-for-tailscale.conf \
  /etc/systemd/system/sshd.service.d/10-wait-for-tailscale.conf
sudo install -Dm644 system/hardening/sshd/sshd_config.d-30-nightforge.conf \
  /etc/ssh/sshd_config.d/30-nightforge.conf
sudo sshd -t && sudo systemctl daemon-reload && sudo systemctl reset-failed sshd \
  && sudo systemctl restart sshd && systemctl --no-pager status sshd | head -5
sudo ufw status numbered | grep -E '22222|tailscale0' || echo "no UFW rule for 22222 yet"
# only if the line above printed "no UFW rule":
sudo ufw allow in on tailscale0 to any port 22222 proto tcp comment 'sshd over tailnet'
```

Check a login from the Windows desktop or the phone: `ssh -p 22222 cr1ms0n@nightforge`.
Only after that works, turn Tailscale SSH off so sshd is the one remote-shell path
(no sudo needed, `cr1ms0n` is the Tailscale operator):

```bash
tailscale set --ssh=false
tailscale debug prefs | grep RunSSH   # expect false
```

### Tailnet policy, tailnet lock, key expiry

These are set in the Tailscale admin console or across devices, not on NightForge alone.

1. **Policy:** merge [`system/hardening/tailscale/policy-ssh-snippet.hujson`](../../system/hardening/tailscale/policy-ssh-snippet.hujson)
   into the policy at <https://login.tailscale.com/admin/acls/file>. It allows only the Windows
   desktop and the iPhone to reach `nightforge:22222` and removes every Tailscale SSH rule.
   Fill in the `<...-tailnet-ip>` placeholders in its `hosts` map with each device's
   `tailscale ip -4` first; keep the real addresses out of the repository.
   If the policy is still the default allow-all, this replaces it, so add a rule for any other
   port you reach on NightForge over the tailnet before saving. Use the editor's preview to check it.
2. **Tailnet lock:** needs two or more signing nodes. On the Windows desktop run
   `tailscale lock status` and copy its `tlpub:` key, then on NightForge:
   ```bash
   tailscale lock init --gen-disablements 3 --confirm \
     tlpub:ef0ca57881c3727921c835a20d4f6b3f9dd285bd2379eabd8c262eabe6af2cbe \
     tlpub:<desktop key>
   ```
   Store the three printed disablement secrets in your password manager. They are the only way
   to turn tailnet lock off if both signing nodes are lost. New devices then have to be signed:
   `tailscale lock sign <nodekey>`.
3. **Node key expiry:** already on. Keys expire 2027-03-01 (NightForge), 2027-05-15 (desktop) and
   2027-05-10 (iPhone). Keep "Disable key expiry" unset on each machine at
   <https://login.tailscale.com/admin/machines>. You can shorten the period (default 180 days) at
   <https://login.tailscale.com/admin/settings/keys>.
4. **Device approval:** turn it on at <https://login.tailscale.com/admin/settings/device-management>.

## 2. AppArmor and auditd (N3)

The kernel already runs the AppArmor LSM (`lsm=...apparmor` on the command line), and
`apparmor` 4.1.8 and `audit` 4.2.1 are installed. Only the services were off, so no profiles
were loaded at boot and nothing was audited.

```bash
sudo systemctl enable --now apparmor.service
sudo aa-status | head -5          # profiles loaded / enforced / complain

sudo install -d -m755 /etc/pacman.d/hooks   # watched dirs must exist when the rules load
sudo system/hardening/audit/install.sh "$HOME"
sudo systemctl enable --now auditd.service
sudo augenrules --check && sudo augenrules --load
sudo auditctl -s | grep -E 'enabled|backlog_limit'   # expect enabled 1
sudo ausearch -k root-cmd -ts recent | tail            # commands run via sudo appear here
sudo touch /etc/pacman.d/hooks/.t && sudo rm /etc/pacman.d/hooks/.t && sudo ausearch -k pacman-hooks -ts recent | tail -3
```

The installer renders `system/hardening/audit/50-nightforge.rules.template` for the supplied home directory. The audit rules record commands run as root by a logged-in user (key `root-cmd`) and
writes to identity, sudoers, PAM, polkit, sshd, Tailscale state, `/boot`, sysctl, systemd
unit and pacman hook directories, AppArmor and audit config. Search one area with
`sudo ausearch -k <key> -i`, for example `-k sudoers`.

### Custom profiles

See [`system/hardening/apparmor/`](../../system/hardening/apparmor/README.md) for the profiles
written for NightForge's own long-running services and how to move them from complain to enforce.

### The tools the audit listed as not installed

| Tool | What it does | Overlap on NightForge |
|---|---|---|
| Tetragon (`tetragon-bin`, installed, not running) | eBPF agent that watches process exec, file access and network calls in the kernel and can kill a process on a policy match | Does what the auditd rules do and more, but needs its own policies and a running daemon |
| USBGuard | Allows or blocks USB devices by an allow-list, so an unknown keyboard or storage stick is refused when plugged in | Physical-access control; you said physical access is not a concern |
| AIDE | Records hashes of system files and reports later changes to them | Integrity check for after a compromise; `pacman -Qkk` covers packaged files |
| arch-audit | Lists installed packages with known CVEs from the Arch security tracker | Read-only check worth running after upgrades |

None of these is installed by this change.

## 3. PATH order and sudo timestamp (N4)

```bash
sudo install -m440 -o root -g root system/hardening/sudoers/zz-nightforge-timestamp /etc/sudoers.d/zz-nightforge-timestamp
sudo visudo -c
sudo -k; sudo -l | grep timestamp_timeout   # expect timestamp_timeout=0
```

sudo now asks for the password every time. If that proves too much, `timestamp_timeout=1`
keeps most of the benefit.

PATH put `~/.local/bin`, `~/.bun/bin`, `~/.cargo/bin`, mise shims and agent-account
directories ahead of `/usr/bin`, so anything that can write to your home could plant a
`sudo` or `git` that runs first. Before switching, list the commands that will change
resolution (your copy in a user directory currently wins over a system copy):

```bash
for d in ${PATH//:/ }; do case $d in /usr/*|/bin|/sbin|/opt/*) continue;; esac
  for f in "$d"/*; do n=${f##*/}; [ -x "/usr/bin/$n" ] && echo "$n: $f shadows /usr/bin/$n"; done
done 2>/dev/null | sort -u
```

Then source the reorder snippet last from each shell (no sudo needed):

```bash
install -Dm644 system/hardening/user/path-order.bash ~/.config/nightforge/path-order.bash
grep -q nightforge/path-order ~/.bashrc || echo '. ~/.config/nightforge/path-order.bash' >> ~/.bashrc
[ -f ~/.zshrc ] && { grep -q nightforge/path-order ~/.zshrc || echo '. ~/.config/nightforge/path-order.bash' >> ~/.zshrc; }
exec bash -l; echo "$PATH" | tr : '\n' | head -4   # /usr/local/sbin, /usr/local/bin, /usr/bin first
```

It also drops directories that no longer exist, such as `~/fleet/firstmate/bin`. If a
command listed above must keep its user-directory version, call it by full path or alias it.

## 4. Package purges and privileged binaries (N6, N7)

Of the five packages you asked to purge, only `omawarden-bin` is still installed as a pacman
package. `freebuff-bin`, `zcode-cli`, `warp-terminal` and `bws-bin` are gone, but their data
directories remain. `firejail` was installed explicitly and nothing depends on it.
`bubblewrap` stays: flatpak, glycin, webkit2gtk-4.1 and Perplexity require it, and it does
the same sandboxing job without being SUID root.

```bash
pacman -Qq | grep -iE 'warp|freebuff|zcode|bws|omawarden'   # what is still installed
sudo pacman -Rns omawarden-bin firejail
# leftover per-user data (bws and omawarden directories may hold Bitwarden tokens and vault cache)
rm -rf ~/.config/omawarden ~/.local/share/omawarden ~/.config/bws \
       ~/.config/warp-oss ~/.local/share/warp-oss ~/.cache/warp-oss
```

After removal, revoke the Bitwarden Secrets Manager access token that `bws` used, in the
Bitwarden web vault under Secrets Manager > Machine accounts. Deleting the local copy does not
invalidate it.

**What `blocky-bin` does:** [blocky](https://github.com/0xERR0R/blocky) is a DNS proxy and ad
blocker. It runs as `blocky.service` and answers on `127.0.0.1:53`, filtering ad and tracker
domains from block lists before it forwards queries upstream. Keep it. Step 6 points its
upstream queries at an encrypted resolver.

**btop:** it had `cap_dac_read_search,cap_perfmon`, which lets anyone running it read any
file through a btop bug. The hook strips them now and after every btop upgrade. btop then
shows only your own processes' I/O, and the CPU package power reading goes away.

```bash
sudo install -Dm644 system/hardening/pacman-hooks/zz-btop-no-caps.hook /etc/pacman.d/hooks/zz-btop-no-caps.hook
sudo setcap -r /usr/bin/btop; getcap /usr/bin/btop   # expect no output
```

## 5. Core dumps and scratch files (N8)

```bash
sudo install -Dm644 system/hardening/coredump/coredump.conf.d-50-nightforge.conf \
  /etc/systemd/coredump.conf.d/50-nightforge.conf
sudo install -Dm644 system/hardening/coredump/sysctl.d-99-zz-nightforge-coredump.conf \
  /etc/sysctl.d/99-zz-nightforge-coredump.conf
sudo sysctl --system >/dev/null && sysctl fs.suid_dumpable   # expect 0
```

Programs that honour `TMPDIR` (agents, Node, Go, Python `tempfile`) then write scratch files
to `~/.cache/tmp` (mode 0700, entries older than 10 days removed) instead of world-readable
files in `/tmp`. No sudo needed; the graphical session picks it up at the next login.

```bash
install -Dm644 system/hardening/user/environment.d/60-private-tmpdir.conf ~/.config/environment.d/60-private-tmpdir.conf
install -Dm644 system/hardening/user/user-tmpfiles.d/private-tmpdir.conf ~/.config/user-tmpfiles.d/private-tmpdir.conf
systemd-tmpfiles --user --create && stat -c '%a %n' ~/.cache/tmp   # expect 700
# existing scratch files: make them private now instead of waiting for the reboot that clears /tmp
find /tmp -maxdepth 2 -user "$USER" -type f -perm -o=r -exec chmod go-rwx {} + 2>/dev/null
```

## 6. Encrypted DNS through blocky (N9)

Today blocky forwards to its upstreams in plaintext and systemd-resolved still takes the
resolvers your router hands out over DHCP, with Quad9, Cloudflare and Google as plaintext
fallbacks. After this change every lookup goes resolved → blocky (filtering) → Quad9 or
Cloudflare over DNS-over-TLS, and nothing goes out on port 53.

```bash
sudo cp -a /etc/blocky/blocky.yml /etc/blocky/blocky.yml.bak
sudoedit /etc/blocky/blocky.yml     # replace upstreams/bootstrapDns with system/hardening/dns/blocky-upstreams.yml
sudo blocky validate --config /etc/blocky/blocky.yml
sudo systemctl restart blocky && journalctl -u blocky -n 20 --no-pager | grep -iE 'error|upstream'
dig +short @127.0.0.1 archlinux.org            # answers through blocky

sudo install -Dm644 system/hardening/dns/resolved.conf.d-30-nightforge-blocky.conf \
  /etc/systemd/resolved.conf.d/30-nightforge-blocky.conf
sudo systemctl restart systemd-resolved
# stop each connection's DHCP resolvers from being used alongside blocky
nmcli -t -f NAME,TYPE con show --active | grep -vE ':(loopback|bridge|tun|wireguard)' | cut -d: -f1 |
  while read -r c; do sudo nmcli con mod "$c" ipv4.ignore-auto-dns yes ipv6.ignore-auto-dns yes; sudo nmcli con up "$c"; done
resolvectl status | grep -E 'DNS Servers|Fallback'   # only 127.0.0.1 (and the tailnet resolver on tailscale0)
sudo timeout 20 tcpdump -ni any 'port 53 and not host 127.0.0.1 and not net 172.17.0.0/16' -c 5   # expect nothing
```

Docker containers keep using `172.17.0.1`, which resolved forwards the same way.
To undo: restore `blocky.yml.bak` as `/etc/blocky/blocky.yml`, remove the resolved drop-in,
restart `blocky` and `systemd-resolved`, then run
`sudo nmcli con mod "<name>" ipv4.ignore-auto-dns no ipv6.ignore-auto-dns no && sudo nmcli con up "<name>"`
for each connection changed above and check `resolvectl status`.
