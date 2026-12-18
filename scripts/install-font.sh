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
if ! cmp -s "$font" "$target"; then
    if [[ -e $target || -L $target ]]; then
        # Only replace known, unmodified Orbit fonts.
        v3010=83d72858f77a5e1ff8b849b7189ab6b035e038fa22ba6c987336646a8cc36558
        v3009=0bd8e4d33e24538540f280131e01c039ab626d56969c76fdacd33075158e7a4f
        v3008=914429fc6028615ee9694bba19f89478ff75c612c9928e5891cea2398ebec3f1
        original=07269d72522926e163ec5b982126417fb98c7c1d548ff5c798b9dd154634bf5a
        v3007=6be3ee6b471fac294a48f1c36dd716da8ff4f8f5106d7efce342a2309468690b
        v3006=eee82c3e0b3d83cc3b000938ebfb683820c7b0ecb6ef37c36b3e853902e057d8
        v3005=9a0ec1efa52baf6b52b09cb0b5e29020fcc0b57b7b7d8b2b6bd8d16b6e20f5ad
        v3004=2c6498b02b951d1299f9712c4e0b9fb798123c00ef0569ff0bd6581a4c7d8a41
        v3003=f29b98910f08e6f424cecb01094e9dcf6b534f421e80fb3be61db7dac17bf23b
        v3002=54110a19ab97a3bdd3e05e52b760b1d72de61566b9e18cb05e6a75ebf30275a9
        previous=8e5908419f6001ffdcbe84def813ba00af20148e6600e7b694a01f5a8b83e4cf
        if command -v sha256sum >/dev/null; then
            digest=$(sha256sum "$target")
        else
            digest=$(shasum -a 256 "$target")
        fi
        known=("$original" "$previous" "$v3002" "$v3003" "$v3004" "$v3005" "$v3006" "$v3007" "$v3008" "$v3009" "$v3010")
        if [[ -L $target || " ${known[*]} " != *" ${digest%% *} "* ]]; then
            echo "Different font already exists at $target" >&2
            exit 1
        fi
        tmp=$(mktemp "$dest/.orbit.XXXXXXXX")
        trap 'rm -f "$tmp"' EXIT
        cp "$font" "$tmp"
        chmod 644 "$tmp"
        mv -f "$tmp" "$target"
    else
        cp -n "$font" "$target"
    fi
    cmp "$font" "$target"
    if command -v fc-cache >/dev/null && [[ $(uname -s) == Linux ]]; then
        fc-cache "$dest"
    fi
fi
ranges=U+F5000-U+F502F,U+F5100-U+F51FC,U+F5700-U+F5705,U+F5800-U+F586F,U+FDD0-U+FDD7
if [[ ${1:-} == --caps ]]; then
    # Only override Powerline slots when the user opts in.
    ranges+=,U+E0B9,U+E0BB,U+E0BD,U+E0BF
fi
echo "Replace previous Orbit mappings in Ghostty and reload its configuration."
echo "font-codepoint-map = $ranges=Orbit Symbols 3.0"
