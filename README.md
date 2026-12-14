# tmux-orbit

A navigation prototype for tmux built with Go, Bubble Tea and Lip Gloss.
The **Workspace** tree includes ordinary terminals. **Active** reads working
and claimed panes from tmux-attention. Orbit leaves your bindings and agent
state alone.

## Try it

Build with Go 1.26.3 or newer and run from an attached tmux client.

```sh
go build -o tmux-orbit .
./tmux-orbit
./tmux-orbit --inbox
```

Each command opens a popup. The second starts on Active. The launcher uses
the current tmux socket. For a custom tmux binding pass
`--client "#{client_name}"` to identify the invoking client explicitly.
When multiple clients share one session they also share its selected window.

| Key | Action |
| --- | --- |
| Type, Backspace, Ctrl-U | Search, edit, clear |
| Up / Down | Move selection |
| Left / Right | Collapse or expand, move to parent or first child |
| Tab, Shift-Tab, Ctrl-A | Switch views and restore the previous search |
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
Active. Single-pane windows take one row.

## Verify

```sh
go test ./...
go vet ./...
go build -o tmux-orbit .
python3 smoke.py
```

The smoke test starts two clients on an isolated tmux socket. It exercises
linked windows, search, preview, resize, cancellation and jumping.

See [SPEC.md](SPEC.md) for planned features. Keep the existing jumper for
Pending, Snoozed, Recent, marker actions and session management.
