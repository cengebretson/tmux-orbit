#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(cat VERSION)
out="dist/v$version"
mkdir -p "$out"
work=$(mktemp -d "$out/.package.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/docs/images" "$work/font/v2" "$work/scripts"
cp docs/images/{overview,pulls,cleanup}.png docs/images/orbit-symbols.gif "$work/docs/images/"
cp README.md VERSION CHANGELOG.md "$work/"
cp scripts/install-font.sh "$work/scripts/"
cp font/OrbitSymbols3-Regular.ttf font/attention.conf "$work/font/"
cp font/v2/*.conf "$work/font/v2/"
export CGO_ENABLED=0 COPYFILE_DISABLE=1
assets=()
for os in darwin linux; do
    for arch in arm64 amd64; do
        asset="tmux-orbit_${version}_${os}_${arch}.tar.gz"
        GOOS="$os" GOARCH="$arch" go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/tmux-orbit" .
        tar -czf "$work/$asset" -C "$work" tmux-orbit VERSION README.md CHANGELOG.md docs font scripts
        mv "$work/$asset" "$out/"
        assets+=("$asset")
    done
done
(cd "$out"
shasum -a 256 "${assets[@]}" > SHA256SUMS
shasum -a 256 -c SHA256SUMS)
