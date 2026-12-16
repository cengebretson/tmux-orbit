#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd)
# Load before Attention so it can compile the shared animation frames.
style=$(tmux show-options -gqv @orbit-orby)
case "$style" in
    visor|scout|mini) tmux source-file "$root/font/v2/$style.conf" ;;
esac
exec "$root/bind.sh" --plugin
