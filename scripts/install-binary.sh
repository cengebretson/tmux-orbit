#!/usr/bin/env bash
# Called on TPM load and on demand by launch.sh. Publish only a complete binary.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(cat VERSION)
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
binary=".bin/tmux-orbit-$version"
[[ ! -x $binary ]] || exit 0
mode=${1:-download}
fail() { echo "Orbit: $*" >&2; exit 1; }
case "$mode" in
    manual) fail "Install $binary manually" ;;
    download|build) ;;
    *) fail "Use download, build or manual for @orbit-install" ;;
esac
mkdir -p .bin
work=$(mktemp -d .bin/install.XXXXXXXX)
trap 'rm -rf "$work"' EXIT

if [[ $mode == build ]]; then
    go build -buildvcs=false -mod=readonly -o "$work/tmux-orbit" .
else
    case $(uname -s) in
        Darwin) os=darwin ;;
        Linux) os=linux ;;
        *) fail "Unsupported OS. Set @orbit-install build to use Go." ;;
    esac
    case $(uname -m) in
        arm64|aarch64) arch=arm64 ;;
        x86_64|amd64) arch=amd64 ;;
        *) fail "Unsupported CPU. Set @orbit-install build to use Go." ;;
    esac
    asset="tmux-orbit_${version}_${os}_${arch}.tar.gz"
    url="https://github.com/cengebretson/tmux-orbit/releases/download/v$version"
    fetch() {
        curl -q -fsSL --proto '=https' --proto-redir '=https' --connect-timeout 8 \
            --max-time 45 --retry 1 -o "$work/$1" "$url/$1"
    }
    fetch SHA256SUMS
    expected=$(awk -v file="$asset" '$2 == file { print $1 }' "$work/SHA256SUMS")
    [[ $expected =~ ^[0-9a-f]{64}$ ]] || fail "Missing or invalid checksum for $asset"
    fetch "$asset"
    if command -v sha256sum >/dev/null; then
        actual=$(sha256sum "$work/$asset")
    else
        actual=$(shasum -a 256 "$work/$asset")
    fi
    [[ ${actual%% *} == "$expected" ]] || fail "Checksum mismatch for $asset"
    tar -xOzf "$work/$asset" tmux-orbit > "$work/tmux-orbit"
fi
chmod 755 "$work/tmux-orbit"
[[ $("$work/tmux-orbit" --version) == "tmux-orbit $version" ]] || fail "Version mismatch"
mv -f "$work/tmux-orbit" "$binary"
