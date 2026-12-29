#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd)
# Keep TPM startup independent of network and build times.
mode=$(tmux show-options -gqv @orbit-install)
if [[ $(tmux show-options -gqv @orbit-background) == on && $(tmux show-options -gqv @orbit-pr-provider) == github ]]; then
    "$root/scripts/launch.sh" --background </dev/null >/dev/null 2>&1 &
elif [[ $mode != manual && ! -x "$root/.bin/tmux-orbit-$(cat "$root/VERSION")" ]]; then
    "$root/scripts/install-binary.sh" "$mode" </dev/null >/dev/null 2>&1 &
fi
if [[ $(tmux show-options -gqv @orbit-install-font) == on ]]; then
    if ! "$root/scripts/install-font.sh" --caps >/dev/null; then
        tmux display-message "Orbit font installation failed. Run $root/scripts/install-font.sh --caps for details."
    fi
fi
# Load before Attention so it can compile the shared animation frames.
style=$(tmux show-options -gqv @orbit-orby)
case "$style" in
    visor|scout|mini) tmux source-file "$root/font/v2/$style.conf" ;;
esac
exec "$root/bind.sh" --plugin
