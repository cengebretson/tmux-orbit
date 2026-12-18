#!/usr/bin/env bash
# Exercise install and update behavior without network or changes to user fonts.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d /tmp/orbit-install.XXXXXXXX)
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp/home" XDG_DATA_HOME="$tmp/data" PATH="$tmp/bin:$PATH"
mkdir -p "$tmp"/{bin,scripts,font,release}
cp scripts/{launch,install-binary,install-font}.sh "$tmp/scripts/"
cp font/OrbitSymbols3-Regular.ttf "$tmp/font/"
cp tmux-orbit.tmux "$tmp/"
cd "$tmp"
cat > bin/curl <<'CURL'
#!/usr/bin/env bash
set -eu
while [[ $1 != -o ]]; do shift; done
[[ $3 == "https://github.com/cengebretson/tmux-orbit/releases/download/v$(cat VERSION)/${2##*/}" ]]
echo "${2##*/}" >> requests
cp "release/${2##*/}" "$2"
CURL
cat > bin/tmux <<'TMUX'
#!/usr/bin/env bash
case "${*: -1}" in
    @orbit-install) echo "${MODE:-}" ;;
    @orbit-install-font) echo "${FONT:-off}" ;;
esac
TMUX
printf '#!/bin/sh\nexit 0\n' > bind.sh
cp bind.sh bin/fc-cache
chmod +x bind.sh bin/*
release() {
    echo "$1" > VERSION
    printf '#!/bin/sh\necho "tmux-orbit %s"\n' "$1" > release/tmux-orbit
    local file="tmux-orbit_${1}_darwin_arm64.tar.gz"
    (cd release && tar czf "$file" tmux-orbit && shasum -a 256 "$file" > SHA256SUMS)
}
cat > bin/uname <<'UNAME'
#!/bin/sh
case "$1" in
    -s) echo Darwin ;;
    -m) echo arm64 ;;
esac
UNAME
chmod +x bin/uname
release 1.0.0
MODE=manual ./tmux-orbit.tmux
[[ ! -e requests && ! -e $HOME/Library ]]
FONT=on ./tmux-orbit.tmux
for ((i=0; i<100; i++)); do
    [[ ! -x .bin/tmux-orbit-1.0.0 ]] || break
    sleep .05
done
[[ -x .bin/tmux-orbit-1.0.0 ]]
installed="$HOME/Library/Fonts/OrbitSymbols3-Regular.ttf"
cmp font/OrbitSymbols3-Regular.ttf "$installed"
mapping=$(scripts/install-font.sh --caps)
[[ $mapping == *U+F5800-U+F586F*U+FDD0-U+FDD7* ]]
echo custom > "$installed"
if scripts/install-font.sh 2>error; then exit 1; fi
grep -q 'Different font' error
[[ $(cat "$installed") == custom ]]
[[ $(scripts/launch.sh --version) == 'tmux-orbit 1.0.0' ]]
[[ $(wc -l < requests) -eq 2 ]]
mkdir -p "$HOME/.local/bin"
ln -s "$PWD/scripts/launch.sh" "$HOME/.local/bin/orbit"
[[ $("$HOME/.local/bin/orbit" --version) == 'tmux-orbit 1.0.0' ]]
release 1.1.0
[[ $("$HOME/.local/bin/orbit" --version) == 'tmux-orbit 1.1.0' ]]
release 1.2.0
echo corrupt >> release/tmux-orbit_1.2.0_darwin_arm64.tar.gz
if scripts/launch.sh --version 2>error; then exit 1; fi
grep -q 'Checksum mismatch' error
[[ ! -e .bin/tmux-orbit-1.2.0 && -x .bin/tmux-orbit-1.1.0 ]]
echo 'Install, font opt-in, cache, upgrade and checksum checks passed'
