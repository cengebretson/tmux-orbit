#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
version=$(cat "$root/VERSION")
binary="$root/.bin/tmux-orbit-$version"
if [[ ! -x "$binary" ]]; then
    if ! command -v go >/dev/null; then
        tmux display-message "Orbit needs Go 1.26.3+ or a binary at $binary"
        exit 1
    fi
    tmux display-message "Building Orbit ${version}..."
    if ! (cd "$root" && mkdir -p .bin && go build -buildvcs=false -mod=readonly -o "$binary" .); then
        tmux display-message "Orbit build failed. Run $root/scripts/launch.sh --version for details."
        exit 1
    fi
fi
exec "$binary" "$@"
