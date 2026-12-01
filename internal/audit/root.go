package audit

// RootCommand is a check auditctl does not run because it needs root. The
// operator runs Command and keeps its output with the report.
type RootCommand struct {
	Area    string `json:"area"`
	Command string `json:"command"`
	Look    string `json:"look_for"`
}

// RootCommands lists the privileged checks, in the order to run them. All but
// the LUKS header backup are read-only; that one is an optional write.
func RootCommands() []RootCommand {
	return []RootCommand{
		{"firewall", "sudo ufw status verbose; sudo nft list ruleset", "default deny incoming; every ALLOW scoped to tailscale0 or 127.0.0.1"},
		{"listening sockets", "sudo ss -tulpnH", "anything bound to 0.0.0.0 or [::] that is not meant to be reachable from the LAN"},
		{"sshd", "sudo sshd -T | grep -Ei '^(permitrootlogin|passwordauthentication|kbdinteractiveauthentication|pubkeyauthentication|allowusers|listenaddress|x11forwarding) '; sudo sshd -t; systemctl status sshd --no-pager; journalctl -u sshd -b --no-pager | tail -n 30", "effective config, a clean `sshd -t`, and the reason the unit fails if it does"},
		{"/boot", "sudo find /boot -maxdepth 2 -printf '%M %u:%g %p\\n'; sudo bootctl status 2>/dev/null | head -n 30", "/boot and the ESP not world-readable (random-seed, loader entries); Secure Boot state"},
		{"bootloader cmdline", "sudo cat /boot/loader/entries/*.conf 2>/dev/null; sudo cat /etc/kernel/cmdline 2>/dev/null; grep GRUB_CMDLINE /etc/default/grub 2>/dev/null", "where to add the kernel parameters sys.kernel-cmdline lists"},
		{"crypttab", "sudo cat /etc/crypttab; ls -l /etc/crypttab", "every encrypted volume listed; keyfiles (if any) mode 0400 root:root; no `discard` unless accepted"},
		{"LUKS header", "lsblk -o NAME,TYPE,FSTYPE,MOUNTPOINT; sudo cryptsetup luksDump /dev/<luks-partition> | grep -E 'Version|Cipher|PBKDF|Key Slot|Keyslots' -A2", "LUKS2, argon2id PBKDF, aes-xts-plain64 512-bit, only the key slots you expect"},
		{"LUKS header backup", "sudo cryptsetup luksHeaderBackup /dev/<luks-partition> --header-backup-file ~/luks-header-$(hostname).img && chmod 600 ~/luks-header-*.img", "a header backup stored off the machine (writes a file; not part of the read-only audit)"},
		{"sudoers", "sudo cat /etc/sudoers; sudo ls -l /etc/sudoers.d; sudo cat /etc/sudoers.d/*; sudo visudo -c", "no NOPASSWD: ALL, no wildcard commands, files mode 0440, visudo parses cleanly"},
		{"polkit", "sudo ls -l /etc/polkit-1/rules.d /usr/share/polkit-1/rules.d; sudo cat /etc/polkit-1/rules.d/*.rules", "no rule returning polkit.Result.YES for a whole group without auth"},
		{"AppArmor", "sudo aa-status; ls /etc/apparmor.d", "profiles loaded, how many enforce vs complain, and unconfined processes with network access"},
		{"auditd", "sudo auditctl -s; sudo auditctl -l", "enabled 1, backlog large enough, and rules for credential files and execve"},
		{"setuid binaries", "sudo find / -xdev -perm -4000 -type f -printf '%M %u %p\\n' 2>/dev/null", "only expected setuid binaries (firejail is one to remove)"},
		{"tailscale", "tailscale status; tailscale debug prefs | grep -Ei 'ShieldsUp|RunSSH|AdvertiseRoutes'; tailscale lock status", "tailnet lock enabled, node key expiry on, shields-up unless the node serves SSH"},
	}
}
