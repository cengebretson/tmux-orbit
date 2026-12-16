#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
case $(uname -s) in
    Darwin) dest="$HOME/Library/Fonts" ;;
    Linux) dest="${XDG_DATA_HOME:-$HOME/.local/share}/fonts" ;;
    *) echo "Install the bundled fonts manually on this platform." >&2; exit 1 ;;
esac
mkdir -p "$dest"
for font in font/OrbitSymbols-Regular.ttf font/v2/OrbitSymbols24-Regular.ttf; do
    target="$dest/${font##*/}"
    if [[ -e $target || -L $target ]]; then
        cmp -s "$font" "$target" || { echo "Different font already exists at $target" >&2; exit 1; }
    else
        cp -n "$font" "$target"
        cmp "$font" "$target"
    fi
done
if command -v fc-cache >/dev/null && [[ $(uname -s) == Linux ]]; then
    fc-cache "$dest"
fi
cat <<'EOF'
Add these mappings to Ghostty, replacing earlier Orbit mappings, then open a new window.
font-codepoint-map = U+F5000-U+F502F=Orbit Symbols
font-codepoint-map = U+F5100-U+F51EE=Orbit Symbols 2.4
EOF
