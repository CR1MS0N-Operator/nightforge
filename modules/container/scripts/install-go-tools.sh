#!/usr/bin/env bash
# Install pinned third-party Go tools with explicit vulnerability remediation
# overrides. A temporary main module per tool makes the overrides part of the
# module graph instead of editing upstream source.
set -euo pipefail
umask 022

manifest="${1:?usage: install-go-tools.sh MANIFEST [OUTPUT_DIR]}"
output_dir="${2:-/usr/local/bin}"

validate_module_path() {
    [[ "$1" =~ ^[A-Za-z0-9][A-Za-z0-9./_+-]*[A-Za-z0-9]$ ]]
}

validate_version() {
    [[ "$1" =~ ^v[0-9]+(\.[0-9]+){0,2}([-+][A-Za-z0-9._-]+)?$ ]]
}

install_go_tool() {
    local module_path="$1"
    local module_version="$2"
    local install_package="$3"
    local binary_name="$4"
    shift 4

    validate_module_path "$module_path" || { echo "invalid module path: $module_path" >&2; return 2; }
    validate_version "$module_version" || { echo "invalid module version: $module_version" >&2; return 2; }
    validate_module_path "$install_package" || { echo "invalid package path: $install_package" >&2; return 2; }
    [[ "$binary_name" =~ ^[A-Za-z0-9._-]+$ ]] || { echo "invalid binary name: $binary_name" >&2; return 2; }

    local override override_module override_version
    for override in "$@"; do
        override_module="${override%@*}"
        override_version="${override##*@}"
        validate_module_path "$override_module" || { echo "invalid override module: $override" >&2; return 2; }
        validate_version "$override_version" || { echo "invalid override version: $override" >&2; return 2; }
    done

    local build_dir
    build_dir="$(mktemp -d)"
    # Go module cache entries are read-only; make the temporary tree removable
    # when a failed build still leaves cache data below it.
    trap 'chmod -R u+w "$build_dir" 2>/dev/null || true; rm -rf "$build_dir"' RETURN

    (
        cd "$build_dir"
        go mod init nightforge-toolbuild >/dev/null
        go get "$install_package@$module_version"
        if [ "$#" -gt 0 ]; then
            go get "$@"
        fi
        # Upgraded modules can introduce dependencies absent from upstream's
        # original go.sum. Download the complete resolved graph before build.
        go mod download all
        mkdir -p "$build_dir/bin"
        GOBIN="$build_dir/bin" go install -trimpath -buildvcs=false "$install_package"
    )
    install -m 0755 "$build_dir/bin/$binary_name" "$output_dir/$binary_name"
}

while read -r module_path module_version install_package binary_name override_list extra; do
    [ -z "${module_path:-}" ] && continue
    case "$module_path" in \#*) continue ;; esac
    if [ -n "${extra:-}" ] || [ -z "${module_version:-}" ] || [ -z "${install_package:-}" ] || [ -z "${binary_name:-}" ] || [ -z "${override_list:-}" ]; then
        echo "malformed go-tools manifest line: $module_path $module_version $install_package $binary_name $override_list $extra" >&2
        exit 2
    fi

    overrides=()
    if [ "$override_list" != "-" ]; then
        IFS=',' read -r -a overrides <<< "$override_list"
    fi
    echo "Installing $binary_name ($module_path@$module_version)"
    install_go_tool "$module_path" "$module_version" "$install_package" "$binary_name" "${overrides[@]}"
done < "$manifest"
