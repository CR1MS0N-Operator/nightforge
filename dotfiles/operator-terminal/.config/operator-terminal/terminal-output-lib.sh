# shellcheck shell=bash
# Shared output sanitization for terminal status modules.

terminal_sanitize() {
    local value="${1-}"
    value="${value//[[:cntrl:]]/}"

    # ASCII control bytes are only half of the display-injection surface:
    # Unicode bidi/zero-width format characters can reorder or conceal text in
    # a terminal prompt too. Strip the high-risk format characters without
    # spawning a Python/Perl process for every prompt module.
    local chars=(
        $'\u061c'                     # Arabic letter mark
        $'\u200b' $'\u200c' $'\u200d' # zero-width space/non-joiner/joiner
        $'\u200e' $'\u200f'          # LTR/RTL marks
        $'\u202a' $'\u202b' $'\u202c' $'\u202d' $'\u202e' # embeddings/override
        $'\u2066' $'\u2067' $'\u2068' $'\u2069' # isolates
        $'\ufeff'                     # byte-order mark/zero-width no-break space
    )
    local char
    for char in "${chars[@]}"; do
        value="${value//$char/}"
    done
    printf '%s' "$value"
}
