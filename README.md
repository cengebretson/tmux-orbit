# tmux-orbit

Orbit is a searchable tmux popup built with Go, Bubble Tea v2 and Lip Gloss v2.
Workspace works with tmux alone. The four inbox views read tmux-attention
pane state. Install its CLI on the popup's PATH for marker actions.

| View | Contents |
| --- | --- |
| Workspace | Session, window and pane tree |
| Inbox | Input, blocked, review and done requests, newest first per state |
| Active | Pinned agents first, then working turns and idle owners |
| Snoozed | Paused requests, earliest wake time first |
| Recent | Latest cleared marker per open pane, newest first |

## Try it

Build with Go 1.26.3 or newer and run from an attached tmux client.

```sh
go build -o tmux-orbit .
./tmux-orbit
./tmux-orbit --inbox
```

Each command opens a popup. The second picks Inbox if there are requests,
Active if only tracked agents are present, or empty Inbox otherwise. Only
the initial launch makes that choice. The launcher uses
the current tmux socket. For a custom tmux binding pass
`--client "#{client_name}"` to identify the invoking client explicitly.
When multiple clients share one session they also share its selected window.

| Key | Action |
| --- | --- |
| Type, Backspace, Ctrl-U | Search, edit, clear |
| Up / Down | Move selection |
| Ctrl-Right | Accept the suggested search suffix for the current selection |
| Ctrl-L | Toggle compact rows for this popup |
| Left / Right | Collapse or expand, move to parent or first child |
| Tab / Shift-Tab | Cycle through views and restore each search |
| Ctrl-A | Toggle Workspace and the last inbox view |
| Ctrl-T | Open Active |
| Alt-1 through Alt-5 | Open Workspace, Inbox, Active, Snoozed or Recent |
| Space | Expand details when search is empty, otherwise type a space |
| Ctrl-F | Expand terminal output to fill the popup. Esc restores the previous layout. |
| Ctrl-G | Queue acknowledgement and select the next request |
| Ctrl-Z | Undo the most recent queued acknowledgement |
| Ctrl-E | Expand or collapse repeated events in Details |
| Ctrl-S | Snooze an Inbox request for 5, 15, 30 or 60 minutes |
| Ctrl-O | Resume a Snoozed request |
| Ctrl-K | Open the action palette. Use arrows or Tab, then Enter. |
| Ctrl-N | Create a session on a session row, a window on a window row, or a split on a pane row |
| Ctrl-R | Rename the selected session, window or pane |
| Ctrl-D | Confirm detaching all clients of the selected session |
| Ctrl-X | Confirm killing the selected session, window or pane |
| Ctrl-P or F2 | Toggle the preview |
| Ctrl-Y | Switch between details and recent terminal output |
| Page Up / Page Down | Scroll details or terminal output |
| Enter | Jump to the selected session, window or pane |
| ? / Esc | Show help / dismiss help or exit |

In Workspace, select a session to see agent activity, current tasks, declared
projects and a window index. The percentage is the share of tracked agents
working. A dot marks each session’s active window. Select a split window to
see its proportions, then use Right and Up/Down to highlight individual panes.
The map uses live tmux coordinates and falls back to the text list when
geometry is unavailable or a split is too small to label.

Hover highlights tabs and rows without changing selection. Ctrl-L hides task
descriptions in the tree and reduces cards to one row. Search suggestions
appear in muted text and only affect the query when accepted.

Ctrl-K floats the action palette over a dimmed workspace. Hover highlights
an option without moving the keyboard selection. Click to select it and press
Enter to run it. The thicker segment of the right border tracks preview scroll
position.

Click a tab or card to select it. Scroll over the list to move the selection
or over the preview to read more. A range on the lower border indicates
additional content. The Inbox badge counts requests. Use ↑/↓, the wheel or a
click to select requests and working agents below them. Search filters both
sections. Enter jumps to the selected pane. Ctrl-T includes idle agents too.

Ctrl-K offers **Pin in Active** for tracked agents. Pins follow the tmux pane
until unpinned or the pane closes. The palette can copy the directory,
detected branch or ticket key into a tmux paste buffer. Clipboard forwarding
depends on the client and terminal settings.

## Display

Orbit uses rounded cards and colored tabs on larger terminals. Card spacing
adapts to the number of results. The time beside a request measures its age.
Details shows the duration of a concurrent agent turn separately. The clock
and animations run locally between tmux snapshots.

A Nerd Font supplies the icons and rounded tab ends. Use
`ORBIT_PLAIN=1 ./tmux-orbit` for standard Unicode symbols or
`ORBIT_STATIC=1 ./tmux-orbit` to disable motion. The header rotates while agents work,
fresh requests pulse for 12 seconds, and the undo bar shrinks as its deadline
approaches. Static mode keeps the numeric countdown. Empty views use the
whole popup and restore the preview when a selection becomes available.
Details includes a short tail of terminal output
when there is room. Set `ORBIT_NO_SNIPPET=1` to hide that automatic preview
while retaining explicit terminal access. These options can be combined.

The preview opens automatically at 120 popup columns. Below 100 columns,
opening it fills the popup. A snapshot refreshes every three seconds.
Orbit honors the jumper’s `@fzf_pane_switch_exclude-sessions` filter.
A linked pane appears under every visible parent in Workspace and once in
Active. Single-pane windows take one row. Counts are independent of
the current search. Details show the latest cleared event separately from
any current request. Inbox cards highlight questions from the marker
reason, activity or task when available. Orbit does not infer a question
from terminal output. The timeline groups consecutive matching events
within 15 minutes of the newest occurrence and skips stale timer bookkeeping.
Ctrl-E shows individual occurrences. Orbit stores no history.

Ctrl-G immediately removes a request from the queue and advances to the next
matching request. Ctrl-Z restores the most recent queued request, including
its original snooze deadline. Each acknowledgement waits five seconds before
being sent to tmux-attention. Closing Orbit or jumping to a pane sends any
remaining acknowledgements immediately. A changed marker or snooze deadline
cancels a queued acknowledgement when detected.

Orbit submits the selected marker ID to tmux-attention for every action and
includes the original deadline when resuming. A replacement marker survives
an action on an older selection.

## Managing the workspace

Ctrl-K also offers explicit creation options. To split a single-pane window,
select its window row and choose **Split pane**. New windows accept an empty
name for automatic naming. Pane renames set both `@pane_name` and the pane
title. The Details panel reads the selected directory’s Git branch locally
and shows cached PR status when the pane is active in its window.

Check the displayed target before pressing **y** to split, kill or detach.
Esc cancels. Killing a linked window affects every session that shares it.
Closing its final pane also closes the window. Orbit rechecks the target
before submitting a command and cancels stale prompts on refresh.

## Optional bindings

Running Orbit directly leaves your shortcuts alone. To replace the jumper
bindings for the current server, run `./bind.sh` from an attached client
after building. It uses the absolute path of the local binary.

| Shortcut | Opens |
| --- | --- |
| Option-J or status-left click | Workspace |
| Shift-Option-J or Option-click on status-left | Inbox |

Clicks require tmux mouse mode. Orbit leaves mouse settings and session
hooks alone. To restore the jumper, source the tmux config that defines your
previous bindings. A server restart also drops these temporary bindings.

## Verify

```sh
go test ./...
go vet ./...
go build -o tmux-orbit .
python3 smoke.py
# Include the tmux-attention CLI integration tests when installed
ORBIT_TEST_ATTENTION=1 python3 smoke.py
```

The smoke test starts two clients on an isolated tmux socket. It checks
keyboard and status-left launches, linked windows, search, resize, exact
jumps, management actions, cancellation and simulated phone mirror routing.
The optional attention run also tests replacing a marker mid-prompt.

See [SPEC.md](SPEC.md) for the distribution plan.
