#!/usr/bin/env bash
# Shared scope filtering for recon pipelines.
#
# Scope rule semantics:
#   example.com       matches exactly example.com
#   *.example.com     matches subdomains of example.com
#   192.0.2.0/24      matches IPs in the CIDR range
#   192.0.2.10        matches that exact IP
#   !rule             excludes matches even when another rule includes them
#
# With no positive rules every host is included unless excluded. Malformed
# rules fail closed: scanning with an uncertain scope boundary is worse than
# not scanning.

scope_safe_filename() {
    local value="$1"
    value="${value//[^A-Za-z0-9._-]/_}"
    printf '%s\n' "$value"
}

_scope_filter_file_mode() {
    local mode="$1"
    shift
    local scope_file="$1"
    local exclude_file="$2"
    local input_file="$3"
    local output_file="$4"

    if [[ ! -e "$input_file" ]]; then
        : > "$output_file"
        return 0
    fi

    local tmp_out
    tmp_out="$(mktemp "${output_file}.tmp.XXXXXX")" || return 1
    if ! python3 /dev/stdin "$mode" "$scope_file" "$exclude_file" "$input_file" "$tmp_out" <<'PYEOF'
import ipaddress
import os
import sys

mode, scope_path, exclude_path, input_path, output_path = sys.argv[1:6]


def read_lines(path):
    if not path:
        return []
    with open(path, encoding="utf-8", errors="replace") as handle:
        return [line.strip() for line in handle]


def load_rules(path, label):
    rules = []
    for number, line in enumerate(read_lines(path), 1):
        if not line or line.startswith("#"):
            continue
        negative = line.startswith("!")
        raw = line[1:] if negative else line
        raw = raw.strip()
        if not raw or any(ch.isspace() for ch in raw):
            raise ValueError(f"{label}:{number}: malformed scope rule")
        kind = None
        value = raw.lower().rstrip(".")
        if "/" in raw:
            try:
                value = ipaddress.ip_network(raw, strict=False)
                kind = "network"
            except ValueError as exc:
                raise ValueError(f"{label}:{number}: invalid CIDR rule {raw!r}") from exc
        else:
            try:
                value = ipaddress.ip_address(raw)
                kind = "address"
            except ValueError:
                pass
        if kind is None:
            if raw.startswith("*."):
                suffix = raw[2:].lower().rstrip(".")
                if not suffix or "*" in suffix or "/" in suffix:
                    raise ValueError(f"{label}:{number}: invalid wildcard rule {raw!r}")
                kind, value = "wildcard", suffix
            else:
                if "*" in raw or "/" in raw or not all(ch.isalnum() or ch in ".-" for ch in raw):
                    raise ValueError(f"{label}:{number}: invalid host rule {raw!r}")
                kind, value = "domain", raw.lower().rstrip(".")
        rules.append((negative, kind, value))
    return rules


def parse_host(raw):
    host = raw.strip().lower().rstrip(".")
    try:
        return "address", ipaddress.ip_address(host)
    except ValueError:
        return "domain", host


def valid_host(host_kind, host):
    if host_kind == "address":
        return True
    if not host or len(host) > 253 or any(ord(ch) < 0x21 or ord(ch) > 0x7E for ch in host):
        return False
    labels = host.split(".")
    return all(
        0 < len(label) <= 63
        and all(ch.isalnum() or ch in "_-" for ch in label)
        and not label.startswith("-")
        and not label.endswith("-")
        for label in labels
    )


def matches(rule, host_kind, host):
    negative, kind, value = rule
    del negative
    if kind == "network":
        return host_kind == "address" and host in value
    if kind == "address":
        return host_kind == "address" and host == value
    if host_kind != "domain":
        return False
    if kind == "domain":
        return host == value
    if kind == "wildcard":
        return host.endswith("." + value) and host[: -len(value) - 1] != ""
    return False


try:
    scope_rules = load_rules(scope_path, "scope") if scope_path else []
    exclude_rules = load_rules(exclude_path, "exclude") if exclude_path else []
    positives = [rule for rule in scope_rules if not rule[0]]
    exclusions = [rule for rule in scope_rules if rule[0]] + exclude_rules

    included = []
    with open(input_path, encoding="utf-8", errors="replace") as handle:
        for line in handle:
            raw = line.strip()
            if not raw:
                continue
            host_kind, host = parse_host(raw)
            if not valid_host(host_kind, host):
                continue
            positive_ip_rules = any(kind in {"network", "address"} for _, kind, _ in positives)
            if mode == "candidates" and positive_ip_rules and host_kind == "domain":
                # A hostname cannot be finally matched against an IP/CIDR rule
                # until DNS resolution. Keep it as a resolution candidate; the
                # resolved filter below makes the enforceable scan decision.
                is_included = True
            else:
                is_included = not positives or any(matches(rule, host_kind, host) for rule in positives)
            is_excluded = any(matches(rule, host_kind, host) for rule in exclusions)
            if is_included and not is_excluded:
                included.append(raw)

    with open(output_path, "w", encoding="utf-8") as handle:
        for host in included:
            handle.write(host + "\n")
except (OSError, ValueError) as exc:
    print(f"scope filter: {exc}", file=sys.stderr)
    try:
        os.unlink(output_path)
    except OSError:
        pass
    sys.exit(2)
PYEOF
    then
        rm -f -- "$tmp_out"
        return 1
    fi
    mv -- "$tmp_out" "$output_file"
}

# Strictly filter literal hosts and addresses. This is the final decision for
# input that is not going through DNS resolution.
scope_filter_file() {
    _scope_filter_file_mode hosts "$@"
}

# Filter hostnames that are only DNS-resolution candidates. Hostnames remain
# candidates when positive IP/CIDR rules exist because only resolution can
# show whether they match those rules; scope_filter_resolved_file makes the
# enforceable scan decision afterward.
scope_filter_candidates_file() {
    _scope_filter_file_mode candidates "$@"
}

# Filter dnsx JSON-lines output into the hosts that may be scanned. Positive
# host rules match names; positive IP/CIDR rules match resolved addresses.
# Any excluded resolved address excludes the host because a scanner may use
# that address even when another address appears permissible.
scope_filter_resolved_file() {
    local scope_file="$1"
    local exclude_file="$2"
    local input_file="$3"
    local output_file="$4"
    local resolved_text_file="${5:-}"

    if [[ ! -e "$input_file" ]]; then
        : > "$output_file"
        [[ -n "$resolved_text_file" ]] && : > "$resolved_text_file"
        return 0
    fi

    local tmp_out tmp_resolved
    tmp_out="$(mktemp "${output_file}.tmp.XXXXXX")" || return 1
    tmp_resolved=""
    if [[ -n "$resolved_text_file" ]]; then
        tmp_resolved="$(mktemp "${resolved_text_file}.tmp.XXXXXX")" || {
            rm -f -- "$tmp_out"
            return 1
        }
    fi
    if ! python3 /dev/stdin resolved "$scope_file" "$exclude_file" "$input_file" "$tmp_out" "$tmp_resolved" <<'PYEOF'
import ipaddress
import json
import os
import sys

mode, scope_path, exclude_path, input_path, output_path, resolved_text_path = sys.argv[1:7]
if mode != "resolved":
    print("scope filter: internal mode mismatch", file=sys.stderr)
    sys.exit(2)


def read_lines(path):
    if not path:
        return []
    with open(path, encoding="utf-8", errors="replace") as handle:
        return [line.strip() for line in handle]


def load_rules(path, label):
    rules = []
    for number, line in enumerate(read_lines(path), 1):
        if not line or line.startswith("#"):
            continue
        negative = line.startswith("!")
        raw = line[1:] if negative else line
        raw = raw.strip()
        if not raw or any(ch.isspace() for ch in raw):
            raise ValueError(f"{label}:{number}: malformed scope rule")
        kind = None
        value = raw.lower().rstrip(".")
        if "/" in raw:
            try:
                value = ipaddress.ip_network(raw, strict=False)
                kind = "network"
            except ValueError as exc:
                raise ValueError(f"{label}:{number}: invalid CIDR rule {raw!r}") from exc
        else:
            try:
                value = ipaddress.ip_address(raw)
                kind = "address"
            except ValueError:
                pass
        if kind is None:
            if raw.startswith("*."):
                suffix = raw[2:].lower().rstrip(".")
                if not suffix or "*" in suffix or "/" in suffix:
                    raise ValueError(f"{label}:{number}: invalid wildcard rule {raw!r}")
                kind, value = "wildcard", suffix
            else:
                if "*" in raw or "/" in raw or not all(ch.isalnum() or ch in ".-" for ch in raw):
                    raise ValueError(f"{label}:{number}: invalid host rule {raw!r}")
                kind, value = "domain", raw.lower().rstrip(".")
        rules.append((negative, kind, value))
    return rules


def parse_host(raw):
    host = raw.strip().lower().rstrip(".")
    try:
        return "address", ipaddress.ip_address(host)
    except ValueError:
        return "domain", host


def valid_host(host_kind, host):
    if host_kind == "address":
        return True
    if not host or len(host) > 253 or any(ord(ch) < 0x21 or ord(ch) > 0x7E for ch in host):
        return False
    labels = host.split(".")
    return all(
        0 < len(label) <= 63
        and all(ch.isalnum() or ch in "_-" for ch in label)
        and not label.startswith("-")
        and not label.endswith("-")
        for label in labels
    )


def matches(rule, host_kind, host):
    negative, kind, value = rule
    del negative
    if kind == "network":
        return host_kind == "address" and host in value
    if kind == "address":
        return host_kind == "address" and host == value
    if host_kind != "domain":
        return False
    if kind == "domain":
        return host == value
    if kind == "wildcard":
        return host.endswith("." + value) and host[: -len(value) - 1] != ""
    return False


try:
    scope_rules = load_rules(scope_path, "scope") if scope_path else []
    exclude_rules = load_rules(exclude_path, "exclude") if exclude_path else []
    positives = [rule for rule in scope_rules if not rule[0]]
    exclusions = [rule for rule in scope_rules if rule[0]] + exclude_rules

    included = []
    resolved_lines = []
    with open(input_path, encoding="utf-8", errors="replace") as handle:
        for number, line in enumerate(handle, 1):
            if not line.strip():
                continue
            try:
                record = json.loads(line)
            except json.JSONDecodeError as exc:
                raise ValueError(f"dnsx JSON line {number}: malformed record") from exc
            raw_host = str(record.get("host", "")).strip()
            if not raw_host:
                raise ValueError(f"dnsx JSON line {number}: missing host")
            host_kind, host = parse_host(raw_host)
            if not valid_host(host_kind, host):
                continue
            ips = []
            for field in ("a", "aaaa"):
                values = record.get(field) or []
                if not isinstance(values, list):
                    raise ValueError(f"dnsx JSON line {number}: invalid {field} record")
                for value in values:
                    try:
                        ips.append(ipaddress.ip_address(str(value)))
                    except ValueError as exc:
                        raise ValueError(f"dnsx JSON line {number}: invalid IP {value!r}") from exc
            if not ips:
                continue

            candidate_kinds = [(host_kind, host)] + [("address", ip) for ip in ips]
            positive_ip_rules = [rule for rule in positives if rule[1] in {"network", "address"}]
            host_positive_match = any(matches(rule, host_kind, host) for rule in positives)
            if host_positive_match:
                # An explicitly in-scope hostname/address is authorized by name.
                positive_match = True
            elif positive_ip_rules and host_kind == "domain":
                # A scanner may choose any resolved address. For IP/CIDR-only
                # scope, every resolved address must be inside a positive rule;
                # one in-scope answer must not authorize an out-of-scope peer.
                positive_match = all(
                    any(matches(rule, "address", ip) for rule in positive_ip_rules)
                    for ip in ips
                )
            else:
                positive_match = any(
                    matches(rule, candidate_kind, candidate)
                    for rule in positives
                    for candidate_kind, candidate in candidate_kinds
                )
            exclusion_match = any(
                matches(rule, candidate_kind, candidate)
                for rule in exclusions
                for candidate_kind, candidate in candidate_kinds
            )
            is_included = (not positives or positive_match) and not exclusion_match
            if is_included:
                included.append(raw_host)
                for ip in ips:
                    resolved_lines.append(f"{raw_host} [{ip}]")

    with open(output_path, "w", encoding="utf-8") as handle:
        for host in included:
            handle.write(host + "\n")
    if resolved_text_path:
        with open(resolved_text_path, "w", encoding="utf-8") as handle:
            for line in resolved_lines:
                handle.write(line + "\n")
except (OSError, ValueError) as exc:
    print(f"scope filter: {exc}", file=sys.stderr)
    for path in (output_path, resolved_text_path):
        if path:
            try:
                os.unlink(path)
            except OSError:
                pass
    sys.exit(2)
PYEOF
    then
        rm -f -- "$tmp_out"
        [[ -n "$tmp_resolved" ]] && rm -f -- "$tmp_resolved"
        return 1
    fi
    mv -- "$tmp_out" "$output_file"
    if [[ -n "$tmp_resolved" ]]; then
        mv -- "$tmp_resolved" "$resolved_text_file"
    fi
}
