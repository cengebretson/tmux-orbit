#!/usr/bin/env bash
# Exercise TPM without loading the user's tmux config or binding real clients.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tpm=${1:-"$HOME/.config/tmux/plugins/tpm"}
attention=${2:-"$HOME/.config/tmux/plugins/tmux-attention"}
[[ -x "$tpm/scripts/source_plugins.sh" && -x "$attention/tmux-attention.tmux" ]] || {
    echo "Usage: scripts/test-tpm.sh PATH_TO_TPM PATH_TO_ATTENTION" >&2
    exit 1
}
tmp=$(mktemp -d /tmp/orbit-test.XXXXXX)
unset TMUX TMUX_PANE
export TMUX="$tmp/socket,0,0"
trap 'tmux -S "$tmp/socket" kill-server 2>/dev/null || true; rm -rf "$tmp"' EXIT
tmux -S "$tmp/socket" -f /dev/null new-session -d
[[ $(tmux display-message -p '#{socket_path}') == "$tmp/socket" ]]
export XDG_CONFIG_HOME="$tmp/config"
mkdir -p "$XDG_CONFIG_HOME/tmux" "$tmp/plugins"
ln -s "$root" "$tmp/plugins/tmux-orbit"
ln -s "$attention" "$tmp/plugins/tmux-attention"
printf "%s\n" "set -g @plugin 'cengebretson/tmux-orbit'" "set -g @plugin 'cengebretson/tmux-attention'" > "$XDG_CONFIG_HOME/tmux/tmux.conf"
tmux set-environment -g TMUX_PLUGIN_MANAGER_PATH "$tmp/plugins/"
tmux set-option -g @orbit-install manual
# A server without Attention must retain unrelated agent shortcuts.
tmux bind-key -n M-n display-message previous
tmux bind-key -n M-J display-message previous
tmux set-option -g @orbit-bindings replace
tmux set-environment -g TMUX_PLUGIN_MANAGER_PATH "$tmp/empty/"
./tmux-orbit.tmux
tmux list-keys -T root M-n | grep previous
tmux list-keys -T root M-J | grep previous
tmux list-keys -T root M-j | grep -- '--workspace'
tmux set-environment -g TMUX_PLUGIN_MANAGER_PATH "$tmp/plugins/"
./tmux-orbit.tmux
tmux list-keys -T root M-n | grep -- '--next'
tmux set-option -gu @orbit-bindings
tmux bind-key -n M-j display-message previous
tmux set-option -g @orbit-orby visor
"$tpm/scripts/source_plugins.sh"
tmux list-keys -T prefix O | grep -- '--overview'
tmux list-keys -T root M-j | grep previous
[[ $(tmux show-environment -g ORBIT_SYMBOLS) == ORBIT_SYMBOLS=visor ]]
[[ -n $(tmux show-options -gqv @tmux_attention_clear_delay) ]]
# Header symbols follow the existing 2.3 badges without reassigning them.
tmux source-file "$root/font/v2/header.conf"
python3 - <<'HEADER'
import subprocess

names = "session folder paired off unpaired branch pr pass fail bullet divider".split()
fmt = "".join("#{@orbit_header_" + key + "}" for key in names + ["left", "right"])
actual = subprocess.check_output(["tmux", "display-message", "-p", fmt], text=True).strip()
assert actual == "".join(map(chr, range(0xF51E4, 0xF51EF))) + "", actual
HEADER
# The badge formats must resolve in the target window, including double digits.
tmux source-file "$root/font/v2/numbers.conf"
tmux new-session -ds badges
first=$(tmux display-message -pt badges: "#{window_index}")
for index in {0..11}; do
    if [[ $index != "$first" ]]; then
        tmux new-window -d -t "badges:$index" 'sleep 90'
    fi
    tmux display-message -pt "badges:$index" '#{E:@orbit_number_outline} #{E:@orbit_number_solid}'
done > "$tmp/numbers"
python3 - "$tmp/numbers" <<'PY'
from pathlib import Path
import sys

lines = Path(sys.argv[1]).read_text().splitlines()
assert len(lines) == 12
for i, value in enumerate(lines):
    expected = f"{chr(0xF51D1 + i)} {chr(0xF51DA + i)}" if 1 <= i <= 9 else f"{i} {i}"
    assert value == expected, (i, value, expected)
PY
tmux bind-key -T prefix O display-message existing
./tmux-orbit.tmux
tmux list-keys -T prefix O | grep existing
tmux set-option -g @orbit-bindings replace
./tmux-orbit.tmux
tmux list-keys -T root M-j | grep -- '--workspace'
tmux list-keys -T root M-J | grep -- '--overview'
tmux list-keys -T root M-n | grep -- '--next'
tmux list-keys -T root M-N | grep -- '--back'
tmux set-option -g @orbit-bindings off
tmux bind-key -n M-j display-message previous
./tmux-orbit.tmux
tmux list-keys -T root M-j | grep previous
tmux set-option -g @orbit-install build
./scripts/launch.sh --version | grep -Fx "tmux-orbit $(cat VERSION)"
# Slate is explicit. Rendering must be independent of the invoking directory.
[[ -z $(tmux show-options -gqv @orbit_badge) ]]
tmux source-file "$root/font/v2/slate.conf"
tmux source-file "$root/font/v2/slate.conf"
# Exercise both branches without sending keys to a real client.
normal_width=$(tmux display-message -p '#{w;T:status-left}')
left=$(tmux show-options -gv status-left)
[[ $(tmux display-message -p '#{T:status-left}') == *│ ]]
tmux set-option -g status-left "${left/client_prefix/@test_prefix}"
tmux set-option -g @test_prefix 1
[[ $(tmux display-message -p '#{T:status-left}') == *'bg=#334c42]'*'#[fg=#334c42 bg=default]'* ]]
[[ $(tmux display-message -p '#{w;T:status-left}') == "$normal_width" ]]
tmux set-option -g status-left "$left"
tmux set-option -p @agent_pane_owner test
tmux set-option -p @agent_pane_summary "verify theme"
tmux set-option -w @agent_context_active 1
tmux set-option -w @agent_context_project sample
[[ $(tmux display-message -p '#{T:status-right}') == *'bg=#383949 noitalics]󵄆  #[italics]verify theme#[fg='* ]]
[[ $(tmux display-message -p '#{w;T:window-status-format}') == "$(tmux display-message -p '#{w;T:window-status-current-format}')" ]]
for pair in 'modified:󰏫' 'staged:󵇫' 'conflict:󰀪'; do
    tmux set-option -w @agent_context_git_state "${pair%:*}"
    [[ $(tmux display-message -p '#{T:status-right}') == *"sample "*"${pair#*:}"* ]]
done
tmux set-option -w @agent_context_git_state ''
[[ -z $(tmux display-message -p '#{E:@orbit_git}') ]]
[[ $(tmux display-message -p '#{E:@orbit_badge}') == *'bg=#303e59]󵇥 sample#[fg='* ]]
tmux set-option -p @agent_pane_summary ''
[[ $(tmux display-message -p '#{T:status-right}') != *'bg=#383949'* ]]
tmux set-option -g @orbit_min_width 10000
[[ -z $(tmux display-message -p '#{T:status-right}') ]]
echo 'TPM integration passed'
