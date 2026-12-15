#!/usr/bin/env bash
# Opt in on the current tmux server only. Re-source the old config to roll back.
set -euo pipefail
binary="$(cd "$(dirname "$0")" && pwd)/tmux-orbit"
if [[ ! -x "$binary" ]]; then
    printf 'Build tmux-orbit before binding it.\n' >&2
    exit 1
fi
# Quote for the tmux server shell and escape literal format characters.
binary=${binary//\#/\#\#}
binary=${binary//\'/\'\\\'\'}
launch="'$binary' --client #{q:client_name}"
tmux bind-key -n M-j run-shell -b "$launch --workspace" \; \
    bind-key -n M-J run-shell -b "$launch --overview" \; \
    bind-key -n MouseDown1StatusLeft run-shell -b "$launch --workspace" \; \
    bind-key -n M-MouseDown1StatusLeft run-shell -b "$launch --overview"
