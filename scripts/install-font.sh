#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
case $(uname -s) in
    Darwin) dest="$HOME/Library/Fonts" ;;
    Linux) dest="${XDG_DATA_HOME:-$HOME/.local/share}/fonts" ;;
    *) echo "Install the bundled fonts manually on this platform." >&2; exit 1 ;;
esac
fonts=(font/OrbitSymbols-Regular.ttf font/v2/OrbitSymbols25-Regular.ttf)
if [[ $# == 1 && $1 == --caps ]]; then
    fonts+=(font/v2/OrbitCaps-Regular.ttf font/v2/OrbitUnderline-Regular.ttf font/v2/OrbitCompact-Regular.ttf)
elif [[ $# != 0 ]]; then
    echo "Usage: $0 [--caps]" >&2
    exit 2
fi
mkdir -p "$dest"
for font in "${fonts[@]}"; do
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
font-codepoint-map = U+F5100-U+F51EE=Orbit Symbols 2.5
EOF
if [[ ${1:-} == --caps ]]; then
    cat <<'EOF'
# Orbit Caps replaces two duplicate Powerline slash glyphs in Ghostty.
font-codepoint-map = U+E0BD=Orbit Caps
font-codepoint-map = U+E0BF=Orbit Caps
font-codepoint-map = U+F5700-U+F5703=Orbit Underline
# Optional inset tab caps and matching underline ends.
font-codepoint-map = U+E0B9=Orbit Compact
font-codepoint-map = U+E0BB=Orbit Compact
font-codepoint-map = U+F5704-U+F5705=Orbit Compact
EOF
fi
