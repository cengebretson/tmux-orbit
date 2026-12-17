# tmux-orbit

Find a tmux pane, preview its terminal and jump there without leaving the keyboard.
Orbit opens a searchable popup over your current pane. It works with tmux alone.

![Orbit Overview with a request for input selected, its Git branch and directory, and a list of working agents](docs/images/overview.png)

*Overview with [tmux-attention](https://github.com/cengebretson/tmux-attention) and sample tasks.*

[Install with TPM](#install-with-tpm) · [Manual install](#install-a-release-manually) · [Keyboard shortcuts](#try-it) · [Font setup](#orbit-symbols)

## Features

- **Find a pane.** Search the Workspace tree across sessions, windows and panes.
  Press Tab to complete a session name, Enter to jump and F5 to jump back.
- **Preview before switching.** Check the directory and Git branch in Details.
  Press Ctrl-Y for live terminal output or Ctrl-F to fill the popup.
- **Manage your workspace.** Open the action palette with Ctrl-K to create a
  session, split a window or rename a pane.
- **Follow agent activity.** With tmux-attention, see which agents need input in
  Overview, pin an agent in Agents and revisit earlier events in History.
  Acknowledge a request or snooze it until you're ready.

## Icon gallery

![Animated Classic, Visor, Scout and Mini robots, six task states, navigation icons and a Slate header with window 2 selected](docs/images/orbit-symbols.gif)

The top row plays the working animations from the four [Orbit Symbols](#orbit-symbols)
presets. The next two rows show task states and navigation icons. In the
[Slate header](#slate-header-opt-in) example, the filled peach badge and underline
mark the active window.

The font and header are optional. To compare the animations in your terminal,
[run the symbol preview](#preview-and-animation-presets).

## Install with TPM

These instructions describe the current source tree. Check [CHANGELOG.md](CHANGELOG.md)
for changes since the last binary release. TPM runs the binary for the version
in its installed checkout. To test local Go changes, build and run
`./tmux-orbit` directly.

Add this line before TPM starts, reload tmux.conf and press **prefix + I**.
Open Orbit with **prefix + O**. Orbit preserves an existing prefix + O binding.

```tmux
set -g @plugin 'cengebretson/tmux-orbit'
```

On macOS and Linux (x86-64 or ARM64), TPM loads Orbit in the background
and Orbit downloads its matching GitHub release using curl. It verifies the
archive against the release’s SHA256SUMS with sha256sum or shasum, extracts
the executable with tar and caches it under `.bin/`. No Go installation is
needed. Update with **prefix + U**, select Orbit and reload the configuration.
Cached versions start offline. If setup fails, launching retries the install.
Run `scripts/install-binary.sh` in the plugin directory to see any errors.

Optional settings go before TPM starts.

```tmux
# Install Orbit Symbols on this machine. See the Ghostty mapping below.
set -g @orbit-install-font on
# Take over the jumper keys and clicks listed in Optional bindings.
set -g @orbit-bindings replace
# Only after installing the font on all attached clients.
set -g @orbit-orby visor
# Load Attention after Orbit for shared status symbols.
set -g @plugin 'cengebretson/tmux-attention'
```

Set `@orbit-install build` before first load for a local build with Go 1.26.3+
on the tmux server’s PATH, or `@orbit-install manual` to disable automatic
binary setup. Both modes reuse an existing binary for the current version.
For a local checkout, use `run-shell '/absolute/path/to/tmux-orbit/tmux-orbit.tmux'`
in place of the TPM entry.

Font installation copies Orbit Symbols to the tmux host. It leaves terminal
configurations unchanged. On a remote server, install the font on the machine
running your terminal and configure its mapping there.

Use `@orbit-bindings off` to skip bindings. To roll back, remove the preset
and replacement options, disable Orbit bindings and reload your original
bindings. Removing a setting alone leaves the current server’s keys and
environment in place. New servers start with the updated configuration.
Load Orbit before Attention so both use the same Visor, Scout or Mini frames.
Attention owns the hooks, status, timers and history. Set up its agent hooks
separately. Orbit also works as a standalone navigator.

## Install a release manually

Verify the downloaded archive against its entry in `SHA256SUMS` with
`shasum -a 256 <archive>`. Extract into an empty folder. Run the included
`./tmux-orbit --version` and place the executable on PATH for manual use.
For TPM, copy it to `.bin/tmux-orbit-0.8.1` under the Orbit plugin directory
(create `.bin` first). Match the version in the plugin’s `VERSION` file.
The archive includes the unified font, Slate header and shared Attention presets.

## Try it

Build with Go 1.26.3 or newer and run from an attached tmux client.

```sh
go build -o tmux-orbit .
./tmux-orbit
./tmux-orbit --inbox
./tmux-orbit --workspace
./tmux-orbit --next
```

Orbit is built with Go, Bubble Tea v2 and Lip Gloss v2. With tmux alone,
Orbit opens Workspace and hides the activity graph, agent views and their
shortcuts. Even `--overview` and `--inbox` open Workspace in this mode.

With tmux-attention, Orbit opens Overview by default. Use `--workspace` for the tree or
`--overview` for an explicit dashboard launch. The legacy `--inbox`
entry point opens a focused request queue, falling back to Agents when
there are only tracked agents. Tab cycles through the four main views.
The launcher uses
the current tmux socket. For a custom tmux binding pass
`--client "#{client_name}"` to identify the invoking client explicitly.
When multiple clients share one session they also share its selected window.

| Key | Action |
| --- | --- |
| F4 in History | Cycle 24h (default), 1h, 3h, 6h and 12h |
| F6 / F7 | In rotating mode, switch widgets / pause or resume rotation |
| Type, Backspace, Ctrl-U | Search, edit, clear |
| Up / Down | Move selection |
| Ctrl-Right | Accept the suggested search suffix for the current selection |
| Ctrl-L | Toggle compact rows for this popup |
| Left / Right | Move the cursor while searching. With an empty query, Left collapses a Workspace session or window and Right expands it. |
| Home / End | Move to the start or end of the query |
| Delete / Ctrl-W | Delete the next character or the previous word |
| Tab / Shift-Tab | Accept a suggested filter with Tab, otherwise cycle views and restore each search |
| Ctrl-A | Toggle Workspace and the last non-Workspace view |
| Ctrl-T | Open Agents |
| F5 or Ctrl-K → Jump back | Return to the previous Orbit destination |
| Alt-1 / Alt-2 / Alt-3 / Alt-5 / Alt-6 | Workspace, requests, Agents, History or Overview |
| Space | Expand details when search is empty, otherwise type a space |
| Ctrl-F | Expand terminal output to fill the popup. Esc restores the previous layout. |
| Ctrl-G | Queue acknowledgement and select the next request |
| Ctrl-Z | Undo the most recent queued acknowledgement |
| Ctrl-E | Toggle the full timeline, including repeated events |
| Ctrl-K → Snooze | Defer a request for 5, 15, 30 or 60 minutes |
| Ctrl-O | Resume a Snoozed request |
| Ctrl-K | Open the action palette. Use arrows or Tab, then Enter. |
| Ctrl-N | Create a session on a session row, a window on a window row, or a split on a pane row |
| Ctrl-R | Rename the selected session, window or pane |
| Ctrl-D | Confirm detaching all clients of the selected session |
| Ctrl-X | Confirm killing the selected session, window or pane |
| Ctrl-P or F2 | Toggle the preview |
| Ctrl-Y | Switch between Details and live terminal output |
| Page Up / Page Down | Scroll details or terminal output |
| Enter | Jump to the selected session, window or pane |
| ? / Esc | Show help / dismiss help or exit |

**Overview** opens first with tmux-attention. Click a heading or press Left on a row to fold
its section. Right or Enter expands it. Searching temporarily reveals matches
inside folded sections. Alt-2 clears the Overview search and jumps to requests.
Snoozed appears only while reminders exist. Search `#snoozed` in Overview
to find them in wake order. Ctrl-O resumes the selected reminder.

**Since you were away** starts on your second Overview visit. It shows the
latest new input, review, blocked or completed event per pane, newest first,
below live requests and working agents. Enter jumps to the pane. Use the live
row to manage a request. Search hides the recap and Left folds it. The recap
uses retained tmux-attention history for open panes and stays fixed while
you browse. Opening Workspace alone does not advance the visit time.

Click a nonzero counter to focus
working or waiting items in Overview or the first idle agent in Agents.
The orbit indicator moves while agents work unless `ORBIT_STATIC=1` is set.
At 146 columns and above, the title, tabs and counters share a single row.
Click the activity graph or event count to open History. The graph
shades from lavender to cyan and highlights the most recent interval.

For a smooth activity curve, install [Orbit Symbols](#orbit-symbols) 3.008
or newer and update the font mapping on every attached terminal. Enable
the curve in tmux.conf and launch Orbit with `--symbols` or an Orby preset.

```tmux
set -g @orbit-activity-graph curve
```

The dot at the right marks the newest interval. Click the rounded time
selector or press F3 to animate the change between ranges. `ORBIT_STATIC=1`
keeps the dot still and switches ranges immediately. Leave the option unset
for older fonts. Plain mode and popups without Orbit Symbols use Braille.

In `rotate` mode, Workspace shows a 12-cell heatmap beside each session
when space allows. It stays visible as the header rotates. In `curve` mode,
sessions use sparklines. Both styles share a scale across sessions and follow the F3 range.
They stay visible when you collapse a session. Selection moves immediately
while the highlight glides into place. Set `ORBIT_STATIC=1` to skip the glide.

### Rotating header

With Orbit Symbols 3.009 or newer mapped on every client, use this setting
instead of `curve`. Launch with `--symbols` or an Orby preset and tmux-attention.

```tmux
set -g @orbit-activity-graph rotate
```

Orbit alternates between Activity and Heatmap every ten seconds, starting
on Activity. Hover to hold a view.
Scroll over the widget or press F6 to switch manually. F7 pauses or resumes
rotation for this popup. Static mode keeps manual switching available.

| Widget | What it shows | Click |
| --- | --- | --- |
| Activity | Event counts across twelve intervals, newest on the right | History |
| Heatmap | The same intervals as Activity. Taller, warmer cells mark busier intervals relative to the peak. | History |

Click the time selector or press F3 to change the range for both views.

Press `?` for grouped shortcuts and Smart Search examples. Use the arrow
keys, mouse wheel, Page Up or Page Down to scroll. Esc returns to the
same selection and search.

Combine filters in any order before search text. Each word must occur
within a single field, ignoring case. Words can match different fields
in any order. Use `~` before the text for fuzzy matching, for example
`@codex ~tsts` to find “tests”. Agents and History show matching and
total counts on the selected tab when filtered. For example,
`@claude #blocked /riskos` finds blocked Claude panes in matching sessions.
`/riskos @claude #input login` also searches for “login”. All filters must
match. History checks the event's state and the pane's current agent and
session. Tab completes the last filter without replacing the earlier ones.

Type `@`, `#` or `/` to see suggestions from live panes. Keep typing to
narrow them and press Tab to accept the inline suggestion. Without a
suggested filter, Tab switches views. Ctrl-Right also completes ordinary
search text.

Start a search with `@codex` for an agent, `#working` or `#blocked` for a
state, or `/tools` for a session. Add a space and search text to narrow
the results. In Overview, an agent, state, or ticket search such as
`DEMO-123` also finds matching idle panes. Type `>` to open actions for
the selected target, then filter with a command name such as `rename`.
Press Esc to return without running an action.

Use arrows or the mouse to select rows, Enter to jump and Right on a session
to browse its windows in Workspace. Use Ctrl-G to acknowledge, Ctrl-Z to undo or
Ctrl-K → Snooze to defer a request. The completion list shows pending Done markers and the latest
cleared Done marker on panes without newer work. Pinned working and idle agents have a collapsible Pinned section.
Requests, snoozes and live completions take precedence over pinning.
Waiting ages turn peach after five minutes and red after fifteen.
On wide lists, working time gains a bar at 10, 30 and 60 minutes.
These bars indicate elapsed time, not estimated completion.
Session rows summarize declared projects and window counts.

Click the range label or press F3 to cycle through 12h, 24h, 1h, 3h and
6h. Each popup starts at 12h. The count is the total for that range.
The sparkline divides the range into twelve equal intervals, newest on
the right. It counts retained timeline events from visible open panes,
including repeated events. Linked panes count once. Search filters the rows
while the chart stays global. With tmux-attention 0.22.0 or newer,
History covers the last 24 hours per open pane. F4 narrows the timeline
independently of the graph. Claiming, disowning or closing a pane clears
its history. Older versions supply only the eight most recent events.
Upgrading preserves those entries but cannot recover discarded events.
Use #input to find past requests even after an agent returns to work.
@agent, /session and ticket searches use current pane metadata.

### Detecting tmux-attention

Orbit checks for tmux-attention’s loaded tab icon setting or
pane markers and history on each refresh. An open Workspace keeps its search
when the extra views appear. Having the CLI on PATH alone does not enable them.

Orbit reads tmux-attention pane state. Marker actions use the CLI on PATH or the copy in TPM’s tmux-attention plugin.
Update tmux-attention alongside Orbit. Acknowledgements require a CLI that
supports `ack --expect-until`. Orbit leaves the request in place if the CLI
rejects that option.

### Jump to a request

**Jump back** returns to the exact session, window and pane you left via
Orbit, including Option-N. Press F5 in the popup, use the action palette,
or run `tmux-orbit --back`. With replacement bindings, Shift-Option-N works
outside the popup. Use it again to switch between the two panes. Orbit
skips closed or excluded targets and never substitutes a different link.

Each attached client has its own previous destination and Overview visit
time. These live in tmux server options alongside fingerprints for events
on the visit boundary. Reattaching starts a fresh history. Clients sharing
a session still share tmux's active window and pane.

Option-N via bind.sh runs --next without opening the picker. It skips
the current pane, snoozed requests and Done, prioritizing Input, Blocked,
then Review, newest first within each state. Jumping never acknowledges
a marker directly. To keep Input and Blocked visible when visiting a pane,
set these options before loading tmux-attention.

```tmux
set -g @tmux_attention_clear_states "review done"
set -g @tmux_attention_clear_delay 4
```

In Workspace, select a session to see agent activity, current tasks, declared
projects and a window index. The percentage is the share of tracked agents
working. A dot marks each session’s active window. Select a split window to
see its proportions. Hover highlights a pane and a single left click inside
it jumps directly there, even when the pane is outside the search results.
Dividers do nothing. For keyboard navigation use Right, Up/Down and Enter.
The map uses live tmux coordinates and falls back to the text list when
geometry is unavailable or a split is too small to label.

Hover highlights tabs and rows without changing selection. Ctrl-L hides task
descriptions in the tree and reduces cards to one row. Search suggestions
appear in muted text and only affect the query when accepted. Each tab
remembers its query and cursor position. Click within the search text to
move the cursor. The focused field uses a blinking bar, steady in static mode.

Ctrl-K opens the action palette for the selected target. Orbit groups available
commands under Navigation, Requests, Workspace, Utilities and Danger zone.
Short popups use inline labels when space allows. Only sessions with attached
clients offer Detach. Copy actions depend on the selected pane’s available
directory, branch and ticket. Type to hide headings and fuzzy-filter
actions, use Up/Down or Tab to choose, and press Enter to run. Ctrl-U clears
the action filter. Esc returns to the original search and selection.
Kill and detach still require confirmation. Hover highlights
an option without moving the keyboard selection. Click to select it and press
Enter to run it. The thicker segment of the right border tracks preview scroll
position.

Click a tab or card to select it. Scroll over the list to move the selection
or over the preview to read more. A range on the lower border indicates
additional content. Waiting counts unsnoozed Input, Blocked and Review requests.
Done has its own counter for uncleared completions. Use ↑/↓, the wheel or a
click to select requests and working agents below them. Search filters both
sections. Enter jumps to the selected pane. Ctrl-T includes idle agents too.

Ctrl-K offers **Pin in Agents** for tracked agents. Pins follow the tmux pane
until unpinned or the pane closes. The palette can copy the directory,
detected branch or ticket key into a tmux paste buffer. Clipboard forwarding
depends on the client and terminal settings.

## Orbit Symbols

[Orbit Symbols 3.0](font/OrbitSymbols3-Regular.ttf) is the only Orbit font
to install. Its 423 glyphs cover Classic, all Orby styles, number badges,
header icons, statusline icons, corners, the floating underline and activity curves.
Version 3.010 smooths the activity curve without changing the font mapping.
Version 3.009 adds meter segments and heatmap cells at `U+F5860` through `U+F586F`.
Version 3.008 adds the curve segments and endpoints at `U+F5800` through `U+F585F`.
Version 3.007 adds 14 icons at `U+F51EF` through `U+F51FC` for editor modes,
worktrees, model selection, auto mode, effort levels and meter cells.
Existing codepoints and preset paths are unchanged.

On the computer running your terminal, enable `@orbit-install-font on` in tmux
or run `./scripts/install-font.sh --caps`
from the extracted archive or plugin checkout. It installs one file for the
current macOS or Linux user and upgrades unmodified Orbit Symbols 3.000
through 3.009 files by checksum. It leaves custom fonts untouched and
prints a Ghostty setting without editing your configuration.

Replace all earlier Orbit mappings with this line and reload Ghostty.

```ini
font-codepoint-map = U+F5000-U+F502F,U+F5100-U+F51FC,U+F5700-U+F5705,U+F5800-U+F586F,U+E0B9,U+E0BB,U+E0BD,U+E0BF=Orbit Symbols 3.0
```

With Orbit Symbols, Workspace uses outlined numbers 1–9 and a filled peach
badge for the current tmux window. The row highlight follows your selection.
Other indices and plain mode keep numeric text and the current-window dot.
Orbit uses Slate’s soft corners when the attached client uses those caps.

The four U+E0xx slots replace Powerline glyphs throughout Ghostty. For the
picker without Slate, run the installer without `--caps` to print a mapping
that omits those slots. Both commands install the same font. For remote
tmux, install the font locally and load the presets on the server.

After verifying the new mapping, you can archive earlier Orbit Symbols,
Orbit Caps, Orbit Compact and Orbit Underline files. Keep them if another
terminal configuration still references their original family names.

Source `font/v2/header.conf` for the header formats alone. For example,
`#{@orbit_header_folder} ` draws the project folder. Allow one trailing space
for pictograms. The bullet, divider and left/right caps each occupy one cell.

### Slate header (opt in)

Install Orbit Symbols 3.0 with `--caps` and apply the printed mapping. Source the preset after other status plugins, adjusting the
path to your checkout. Loading Orbit by itself leaves your status bar alone.

```tmux
source-file ~/.config/tmux/plugins/tmux-orbit/font/v2/slate.conf
```

The session turns into a rounded green badge while the prefix is active.
Slate uses a blue project badge and a slate badge with a static robot and italic agent summary.
Without tmux-attention it falls back to the current directory and window names.
With tmux-attention 0.23.0 or newer, Slate enables Git state. A peach pencil
means unstaged tracked changes, a green check means staged changes only, and a
red warning means conflicts. Clean projects have no icon. Untracked files
and submodules are excluded. State updates when tmux-attention refreshes.

The preset sets the top status layout and window formats. With the unified font
installed in a detected user font directory it replaces the top pane border with a second
status row. A 350 ms underline follows the active tab in Ghostty when the
window list fits. The underline uses session-window-changed hook slot 174.
Tested with tmux 3.8a. Keep the preset files together for relative includes.

Set `@orbit_min_width` to a column count to hide the right modules and tab
labels on narrow clients. The default is 0. Use `@orbit_status_prefix` and
`@orbit_status_suffix` for optional tmux formats around the badges.

### Preview and animation presets

Run `tmux-orbit --symbol-preview` outside tmux in a new Ghostty window.
Compare Classic (0), Visor (1), Scout (2) and Mini (3). Number keys switch
the expression gallery. Space pauses, Left and Right step through frames,
and Esc closes the preview. Each pair shows 2.0 then 3.0.
At 72 columns and 26 rows or larger, select 1–3 to compare animated tmux tabs.

Inside tmux try `tmux-orbit --orby visor`, `--orby scout` or `--orby mini`.
Each v2 animation repeats after 12 seconds. To use the same design for tmux
tabs, source one of `font/v2/visor.conf`, `font/v2/scout.conf` or
`font/v2/mini.conf` before loading tmux-attention. Each preset sets
`ORBIT_SYMBOLS` to its design name. Rebuild with `uv run font/v2/build.py`.

For optional C+ window badges, install Orbit Symbols 3.0 on every client. Source the following file before your
theme, adjusting the path for your checkout or extracted release.

```tmux
source-file ~/.config/tmux/plugins/tmux-orbit/font/v2/numbers.conf
```

Use `#{E:@orbit_number_outline}` in the inactive window format and
`#{E:@orbit_number_solid}` in the current window format. Leave a space
after each badge. Indexes 1–9 use badges, while 0 and 10 or higher use
plain numbers. The file defines formats only and leaves bindings alone.

Run `tmux-orbit --symbols` inside tmux to try the icons in one popup.
The flag also works with `--workspace` and `--inbox`.

For a shared v1 setup, source [font/attention.conf](font/attention.conf)
before loading tmux-attention. This sets the server's status icons and
animation frames, and exports `ORBIT_SYMBOLS=1` for new processes.
Use this only when all attached clients can display the font.
Without an explicit preset, status icons follow tmux-attention. Versions with
`@tmux_attention_icon_set` support automatic Orbit Symbols detection and a
Unicode fallback. The popup's own symbols are configured separately. For a single
popup, `--symbols=false` disables the custom interface icons, and
`ORBIT_PLAIN=1` forces standard text symbols for pane status too.

Rebuild the distributable font with `uv run font/build_unified.py`. The
checked-in component fonts are build inputs retained for compatibility.
When editing their artwork, first run the relevant generator
(`font/build.py`, `font/v2/build.py` or `font/v2/build_caps.py`). The
installer and release archive use only `OrbitSymbols3-Regular.ttf` and need
no Python. Keep the glyph order stable when editing the
drawings because the picker addresses them by codepoint.

## Display

Orbit uses rounded cards and colored tabs on larger terminals. Card spacing
adapts to the number of results. The time beside a request measures its age.
Details shows the duration of a concurrent agent turn separately. The clock
and animations run locally between tmux snapshots.

Orbit reads the single-cell status icons and working animation from
tmux-attention on each refresh. The default working star cycles through
✧ ✦ ✶ ✦. A static ✦ indicates a working turn when motion is off.
The robot identifies Codex. Change the icons or frames in tmux-attention
and reload that plugin to update the picker. A single-cell
`@tmux_attention_icon_pinned` overrides the preset pin on agent cards and in
the action palette. Plain mode keeps the standard star on cards.

A Nerd Font supplies the icons and rounded tab ends. Use
`ORBIT_PLAIN=1 ./tmux-orbit` for standard Unicode symbols or
`ORBIT_STATIC=1 ./tmux-orbit` to disable motion. The header rotates while agents work,
changed rows and new request counts briefly light up, a check fades after completion,
fresh requests pulse for 12 seconds, and the undo bar shrinks as its deadline
approaches. Static mode keeps the numeric countdown. Empty views use the
whole popup and restore the preview when a selection becomes available.
Ctrl-Y shows a live terminal preview. Ctrl-F expands it. Both refresh about
once per second and retain terminal colors and text styling. Scroll up to
pause the feed and return to the bottom to resume. Orbit reads the visible
screen plus up to 60 lines of history and ignores terminal commands.

Details shows the current task and any pending question first. Directory
shows the pane’s working directory. Git lists the worktree, branch and any
cached PR information when a repository is detected. Both sections appear
above the timeline. Details never captures terminal output. Press Ctrl-Y for
a live terminal in the preview panel or Ctrl-F for a full-screen terminal.

The preview opens automatically at 120 popup columns. Below 100 columns,
opening it fills the popup. A snapshot refreshes every three seconds.
Orbit honors the jumper’s `@fzf_pane_switch_exclude-sessions` filter.
A linked pane appears under every visible parent in Workspace and once in
Agents. Searching by session selects the matching parent of a linked pane.
Single-pane windows take one row. Counts are independent of
the current search. Details show the latest cleared event separately from
any current request. Inbox cards highlight questions from the marker
reason, activity or task when available. Orbit does not infer a question
from terminal output. The timeline groups consecutive matching events
within 15 minutes of the newest occurrence and skips stale timer bookkeeping.
Details shows the three newest groups by default. Ctrl-E expands all retained
events and shows individual occurrences. Orbit stores no history.

Ctrl-G immediately removes a request from the queue and advances to the next
matching request. Ctrl-Z restores the most recent queued request, including
its original snooze deadline. Each acknowledgement waits five seconds before
being sent to tmux-attention. Closing Orbit or jumping to a pane sends any
remaining acknowledgements immediately. If a refresh fails, Orbit pauses
queued acknowledgements until a successful refresh revalidates them. Closing
Orbit while refresh is failing leaves those requests unacknowledged.
A changed marker or snooze deadline cancels a queued acknowledgement.
tmux checks both values again when applying the clear, including on exit.

Orbit checks the deadline before snoozing. With the concurrent snooze guard
in tmux-attention, the first client to snooze a request keeps its deadline
even if another client submits at the same time.

Orbit submits the selected marker ID to tmux-attention for every action and
includes the original deadline when acknowledging or resuming. A replacement marker survives
an action on an older selection.

## Managing the workspace

Ctrl-R renames a single-pane window from any view. In split windows, select
the window row to rename the window or a pane row to rename that pane.
Ctrl-K → Rename pane lets you label a lone pane independently. Session rows
always rename the session. Filtering a split down to one match preserves
the pane target.

Ctrl-K also offers explicit creation options. To split a single-pane window,
select its window row and choose **Split pane**. New windows accept an empty
name for automatic naming. Pane renames set both `@pane_name` and the pane
title. The Details panel reads the selected directory’s Git branch locally
and shows cached PR status when the pane is active in its window.

Check the displayed target before pressing **y** to split, kill or detach.
Esc cancels. Killing a linked window affects every session that shares it.
Closing its final pane also closes the window. Orbit rechecks the target
before submitting a command and cancels stale prompts on refresh.
Orbit checks agent ownership and the panes covered by a kill confirmation,
including panes hidden by a search. A new claim also resets a scrolled
terminal preview. Older tmux-attention versions expose only the owner ID,
so Orbit cannot distinguish two launches that reuse that ID on those versions.

## Optional bindings

Running Orbit directly leaves your shortcuts alone. To replace the jumper
bindings for the current server, run `./bind.sh` from an attached client
after building. It uses the absolute path of the local binary.

| Shortcut | Opens |
| --- | --- |
| Option-N | Next waiting request |
| Shift-Option-N | Jump back |
| Option-J or status-left click | Workspace |
| Shift-Option-J or Option-click on status-left | Overview |

The replacement bindings for Overview and Next are skipped when there is no
loaded Attention preset, TPM installation or pane marker at binding time.
Reload tmux.conf after installing Attention to enable those global shortcuts.
Clicks require tmux mouse mode. Orbit leaves mouse settings and session
hooks alone. To restore the jumper, source the tmux config that defines your
previous bindings. A server restart also drops these temporary bindings.

## Verify

```sh
go test ./...
go vet ./...
shellcheck bind.sh tmux-orbit.tmux scripts/*.sh
scripts/test-install.sh
scripts/test-tpm.sh ~/.config/tmux/plugins/tpm ~/.config/tmux/plugins/tmux-attention
# Cross-build four archives and SHA256SUMS under dist/v<version>/
scripts/package.sh
go build -o tmux-orbit .
python3 smoke.py
# Include the tmux-attention CLI integration tests when installed
env -u ORBIT_SYMBOLS ORBIT_TEST_ATTENTION=1 python3 smoke.py
ORBIT_SYMBOLS=visor ORBIT_TEST_ATTENTION=1 python3 smoke.py
ORBIT_SYMBOLS=visor ORBIT_TEST_PIN=♣ ORBIT_TEST_ATTENTION=1 python3 smoke.py
ORBIT_PLAIN=1 ORBIT_SYMBOLS=visor ORBIT_TEST_PIN=♣ ORBIT_TEST_ATTENTION=1 python3 smoke.py
```

The smoke test starts two clients on an isolated tmux socket. It checks
keyboard and status-left launches, linked windows, search, resize, exact
jumps, management actions, cancellation and simulated phone mirror routing.
The optional attention run also tests replacing a marker mid-prompt.

See [SPEC.md](SPEC.md) for the distribution plan.
