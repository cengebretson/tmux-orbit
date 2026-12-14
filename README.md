# tmux-orbit

Orbit is a searchable tmux popup built with Go, Bubble Tea and Lip Gloss.
Workspace works with tmux alone. The four inbox views read tmux-attention
pane state. Install its CLI on the popup's PATH for marker actions.

| View | Contents |
| --- | --- |
| Workspace | Session, window and pane tree |
| Pending | Input, blocked, review and done requests, newest first per state |
| Active | Working turns followed by idle owners, including panes with pending requests |
| Snoozed | Paused requests, earliest wake time first |
| Recent | Latest cleared marker per open pane, newest first |

## Try it

Build with Go 1.26.3 or newer and run from an attached tmux client.

```sh
go build -o tmux-orbit .
./tmux-orbit
./tmux-orbit --inbox
```

Each command opens a popup. The second picks Pending if there are requests,
Active if only tracked agents are present, or empty Pending otherwise. Only
the initial launch makes that choice. The launcher uses
the current tmux socket. For a custom tmux binding pass
`--client "#{client_name}"` to identify the invoking client explicitly.
When multiple clients share one session they also share its selected window.

| Key | Action |
| --- | --- |
| Type, Backspace, Ctrl-U | Search, edit, clear |
| Up / Down | Move selection |
| Left / Right | Collapse or expand, move to parent or first child |
| Tab / Shift-Tab | Cycle through views and restore each search |
| Ctrl-A | Toggle Workspace and the last inbox view |
| Ctrl-T | Open Active |
| Ctrl-G | Acknowledge the selected Pending or Snoozed request |
| Ctrl-S | Snooze a Pending request for 5, 15, 30 or 60 minutes |
| Ctrl-O | Resume a Snoozed request |
| Ctrl-T | Open Active |
| Ctrl-P or F2 | Toggle the preview |
| Ctrl-Y | Switch between details and recent terminal output |
| Page Up / Page Down | Scroll details |
| Enter | Jump to the selected session, window or pane |
| ? / Esc | Show help / dismiss help or exit |

The preview opens automatically at 120 popup columns. Below 100 columns,
opening it fills the popup. A snapshot refreshes every three seconds.
Orbit honors the jumper’s `@fzf_pane_switch_exclude-sessions` filter.
A linked pane appears under every visible parent in Workspace and once in
Active. Single-pane windows take one row. Counts are independent of
the current search. Details show the latest cleared event separately from
any current request. The timeline groups neighboring repeats within a minute
and omits stale timer bookkeeping. No history is stored by Orbit.

Orbit submits the selected marker ID to tmux-attention for every action and
includes the original deadline when resuming. A replacement marker survives
an action on an older selection.

## Verify

```sh
go test ./...
go vet ./...
go build -o tmux-orbit .
python3 smoke.py
# Include the tmux-attention CLI integration tests when installed
ORBIT_TEST_ATTENTION=1 python3 smoke.py
```

The smoke test starts two clients on an isolated tmux socket. It exercises
linked windows, search, preview, resize, cancellation and jumping.

See [SPEC.md](SPEC.md) for planned features. Keep the existing jumper for
session management. Orbit does not change your bindings.
