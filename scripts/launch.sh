#!/usr/bin/env bash
set -euo pipefail
source_path=$0
while [[ -L $source_path ]]; do
    target=$(readlink "$source_path")
    if [[ $target == /* ]]; then
        source_path=$target
    else
        source_path=$(dirname "$source_path")/$target
    fi
done
root=$(cd "$(dirname "$source_path")/.." && pwd)
version=$(cat "$root/VERSION")
binary="$root/.bin/tmux-orbit-$version"
if [[ ! -x "$binary" ]]; then
    mode=$(tmux show-options -gqv @orbit-install 2>/dev/null || true)
    tmux display-message "Preparing Orbit $version..." 2>/dev/null || true
    if ! "$root/scripts/install-binary.sh" "$mode"; then
        tmux display-message "Orbit install failed. Run $root/scripts/install-binary.sh ${mode:-download} for details." 2>/dev/null || true
        exit 1
    fi
fi
exec "$binary" "$@"
