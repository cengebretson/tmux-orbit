#!/usr/bin/env bash
# Opt in on the current tmux server only. Re-source the old config to roll back.
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd)
binary="$root/tmux-orbit"
mode=replace
if [[ ${1:-} == --plugin ]]; then
    binary="$root/scripts/launch.sh"
    mode=$(tmux show-options -gqv @orbit-bindings)
fi
if [[ ! -x "$binary" ]]; then
    printf 'Build tmux-orbit before binding it.\n' >&2
    exit 1
fi
# Quote for the tmux server shell and escape literal format characters.
binary=${binary//\#/\#\#}
binary=${binary//\'/\'\\\'\'}
launch="'$binary' --client #{q:client_name}"
case "$mode" in
    off) exit 0 ;;
    replace) ;;
    *)
        if ! tmux list-keys -T prefix O >/dev/null 2>&1; then
            tmux bind-key -T prefix O run-shell -b "$launch --overview"
        fi
        exit 0 ;;
esac
tmux bind-key -n M-j run-shell -b "$launch --workspace" \; \
    bind-key -n M-N run-shell -b "$launch --back" \; \
    bind-key -n MouseDown1StatusLeft run-shell -b "$launch --workspace"

# TPM sources Orbit before Attention. Check its installation directory as
# well as loaded options and marker-only integrations.
plugins=$(tmux show-environment -g TMUX_PLUGIN_MANAGER_PATH 2>/dev/null || true)
plugins=${plugins#TMUX_PLUGIN_MANAGER_PATH=}
if [[ -n $(tmux show-options -gqv @tmux_attention_tab_icon) ]] ||
    [[ -n $plugins && -x ${plugins%/}/tmux-attention/tmux-attention.tmux ]] ||
    [[ -n $(tmux list-panes -a -F '#{@agent_pane_owner}#{@agent_pane_attention}#{@agent_pane_attention_id}') ]]; then
    tmux bind-key -n M-n run-shell -b "$launch --next --from #{pane_id}" \; \
        bind-key -n M-J run-shell -b "$launch --overview" \; \
        bind-key -n M-MouseDown1StatusLeft run-shell -b "$launch --overview"
fi
