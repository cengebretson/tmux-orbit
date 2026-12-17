#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
case $(uname -s) in
    Darwin) dest="$HOME/Library/Fonts" ;;
    Linux) dest="${XDG_DATA_HOME:-$HOME/.local/share}/fonts" ;;
    *) echo "Install the bundled fonts manually on this platform." >&2; exit 1 ;;
esac
# --caps still works for existing installations. All variants share one file.
if [[ $# != 0 && ( $# != 1 || $1 != --caps ) ]]; then
    echo "Usage: $0 [--caps]" >&2
    exit 2
fi
mkdir -p "$dest"
font=font/OrbitSymbols3-Regular.ttf
target="$dest/${font##*/}"
if [[ -e $target || -L $target ]]; then
    cmp -s "$font" "$target" || { echo "Different font already exists at $target" >&2; exit 1; }
else
    cp -n "$font" "$target"
    cmp "$font" "$target"
    if command -v fc-cache >/dev/null && [[ $(uname -s) == Linux ]]; then
        fc-cache "$dest"
    fi
fi
ranges=U+F5000-U+F502F,U+F5100-U+F51EE,U+F5700-U+F5705
if [[ ${1:-} == --caps ]]; then
    # Only override Powerline slots when the user opts in.
    ranges+=,U+E0B9,U+E0BB,U+E0BD,U+E0BF
fi
echo "Replace previous Orbit mappings in Ghostty and reload its configuration."
echo "font-codepoint-map = $ranges=Orbit Symbols 3.0"
