# tmux-orbit

Find a tmux pane, preview its terminal and jump there without leaving the keyboard.
Orbit opens a searchable popup over your current pane. It works with tmux alone.

![Orbit Overview with a request for input selected, its Git branch and directory, and a list of working agents](docs/images/overview.png)

*Smart Overview with [tmux-attention](https://github.com/cengebretson/tmux-attention) and GitHub enabled. Screenshots use sample data.*

[Install with TPM](#install-with-tpm) · [Manual install](#install-a-release-manually) · [Doctor](#check-your-setup) · [Keyboard shortcuts](#keyboard-shortcuts) · [Font setup](#orbit-symbols) · [Overview](#overview) · [PRs](#pull-requests) · [Local cleanup](#cleanup-inside-prs)

## Features

- **Find a pane.** Search the Workspace tree across sessions, windows and panes.
  Press Tab to complete a session name, Enter to jump and F5 to jump back.
- **Preview before switching.** Check the directory and Git branch in Details.
  Press Ctrl-Y for live terminal output or Ctrl-F to fill the popup.
- **Manage your workspace.** Open the action palette with Ctrl-K to create a
  session, split a window or rename a pane.
- **Review [pull requests](#pull-requests).** Find conflicts, failing checks
  and unresolved threads. Jump to the pane working on a branch or open the PR.
- **Follow agent activity.** With tmux-attention, see which agents need input in
  Overview, pin an agent in Agents and revisit earlier events in History.
  Acknowledge a request with Ctrl-G and undo with Ctrl-Z.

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
# Install Orbit Symbols on this machine. Then follow Terminal setup and tips.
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

### Terminal setup and tips

Orbit Symbols is optional. If you enable it, your terminal also needs to know
when to use the font. Orbit never edits that configuration for you.

| Terminal | What to set |
| --- | --- |
| Ghostty | Copy the `font-codepoint-map` line from [Orbit Symbols](#orbit-symbols). |
| kitty | Use the same ranges with `symbol_map`, as shown below. |
| WezTerm | Add `'Orbit Symbols 3.0'` after your main font in `wezterm.font_with_fallback`. |
| Others | Look for a per-range or fallback font setting. If there isn't one, the result depends on the system's font fallback. |

```conf
# kitty.conf
symbol_map U+F5000-U+F502F,U+F5100-U+F51FC,U+F5700-U+F5705,U+F5800-U+F586F,U+FDD0-U+FDD7,U+E0B9,U+E0BB,U+E0BD,U+E0BF Orbit Symbols 3.0
```

Orbit is tuned and tested in Ghostty on macOS. The kitty and WezTerm settings
follow their documentation but have not been tested with Orbit. In WezTerm,
your main font keeps any symbols it already has, including Powerline glyphs.

- **Check the mapping after every update.** A new Orbit version can add symbols
  outside your current ranges. The font updates, but your terminal setting does
  not. Compare it with [Orbit Symbols](#orbit-symbols) and reload the terminal.
- **Boxes, blanks or wrong icons?** Run `tmux-orbit --symbol-preview` outside
  tmux in a new terminal window. `orbit doctor` checks that the font file is
  installed and, in Ghostty, that your mapping covers every range. It can't
  check the mapping in other terminals.
- **Gaps in the square frame?** `square-medium` depends on Ghostty's cell size.
  Use `set -gu @orbit-frame` to go back to the rounded frame.
- **Using SSH?** Install the font and mapping on the computer running your
  terminal, not on the server.
- **No custom font?** Leave the font and Orby options unset. Orbit works with
  plain symbols.

## Install a release manually

Verify the downloaded archive against its entry in `SHA256SUMS` with
`shasum -a 256 <archive>`. Extract into an empty folder. Run the included
`./tmux-orbit --version` and place the executable on PATH for manual use.
For TPM, copy it to `.bin/tmux-orbit-0.10.0` under the Orbit plugin directory
(create `.bin` first). Match the version in the plugin’s `VERSION` file.
The archive includes the unified font, Slate header and shared Attention presets.

## Try it

Build with Go 1.26.3 or newer. Keep a tmux client attached.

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
there are only tracked agents. Tab cycles through the available views.
The launcher uses the current tmux socket. For a custom tmux binding pass
`--client "#{client_name}"` to identify the invoking client explicitly.
When multiple clients share one session they also share its selected window.

### Persistent dashboard

The first time you open Orbit (normally **prefix + O**), it creates
`~/.local/bin/orbit` if the path is free and no `orbit` command is on
`PATH`. TPM installs link to the plugin launcher so upgrades work automatically.
Source builds named `tmux-orbit` link directly to the executable.

Orbit leaves existing files and symlinks untouched. It doesn't edit your shell
configuration. If needed, add `~/.local/bin` to your PATH (in Fish, run
`fish_add_path ~/.local/bin`). To disable automatic linking, set
`ORBIT_AUTO_LINK=0` before launching Orbit. For tmux, use
`set-environment -g ORBIT_AUTO_LINK 0` in tmux.conf.

Run `orbit` inside tmux for the popup or in a second terminal outside tmux
for a persistent dashboard. `--dashboard` explicitly keeps Orbit running
in the current terminal. Choose one starting view with `--overview`,
`--workspace`, `--inbox`, `--agents`, `--prs` or `--cleanup`. Agents requires
tmux-attention. PRs and Cleanup require a configured PR provider.

**Enter** on a pane switches the attached client, leaving the dashboard
open. **F5** jumps back. In a local macOS Ghostty dashboard, Orbit asks
Ghostty to focus the terminal matching the client's tty. macOS may request
Automation access. If focus fails, the tmux switch still takes effect.
**Esc** backs out or closes the dashboard. **Ctrl-C** exits when idle.

With multiple clients, list them and choose one explicitly. Reopen Orbit
after detaching that client. These examples use the default tmux server.

```sh
tmux list-clients -F '#{client_name} #{session_name}'
orbit --client /dev/ttys000 --workspace
```

For a remote server, install Orbit on the remote host and attach to tmux
in one SSH window. Run `ssh -t myhost 'orbit --dashboard'` in a second
window using the same account and server. Use the remote executable's
absolute path if the SSH shell lacks your usual PATH. Git, tmux and PR
lookups run there. SSH does not forward Ghostty focus to the local Mac.

### Detecting tmux-attention

Orbit checks for tmux-attention’s loaded tab icon setting or
pane markers and history on each refresh. An open Workspace keeps its search
when the extra views appear. Having the CLI on PATH alone does not enable them.

Orbit reads tmux-attention pane state. Marker actions use the CLI on PATH or the copy in TPM’s tmux-attention plugin.
Update tmux-attention alongside Orbit. Acknowledgements require a CLI that
supports `ack --expect-until`. Orbit leaves the request in place if the CLI
rejects that option.

## Check your setup

In Orbit, press **Ctrl-K**, type `doctor` and press **Enter**. The panel
runs checks in the background and shows the results with suggested fixes.
Press **F8** to check again, scroll with the arrow keys, PgUp/PgDn or the
mouse wheel, and press **Esc** to return to your view.

Run `orbit doctor` from a shell inside or outside tmux. For a manual
build, use `./tmux-orbit doctor`. The report checks PATH, Git, the tmux
server and attached clients, PR configuration and Orbit Symbols. When you
use Ghostty on the same computer, it also warns if `font-codepoint-map` is
missing any Orbit ranges. These checks cannot verify terminal rendering.
Use `orbit --symbol-preview` to check the glyphs visually.

With the GitHub provider enabled, doctor makes one read-only GraphQL
request to check connectivity and remaining quota. Use
`orbit doctor --offline` to skip that request. It checks the age of PR
searches for the configured scope and the current account. When background
refresh is enabled it checks the worker lock and cleanup cache too.

Doctor does not start the dashboard or worker, run custom PR providers,
install files or refresh caches. It omits credentials, repository names
and local paths. Exit codes are 0 for a usable setup (including warnings),
1 for failed checks and 2 for invalid arguments.

## Keyboard shortcuts

Press `?` for grouped shortcuts and Smart Search examples. Use the arrow
keys, mouse wheel, Page Up or Page Down to scroll. Esc returns to the
same selection and search.

| Key | Action |
| --- | --- |
| Type, Backspace, Ctrl-U | Search, edit, clear |
| Up / Down | Move selection |
| Ctrl-Right | Accept the suggested search suffix for the current selection |
| Ctrl-L | Toggle compact rows for this popup |
| Left / Right | Move the cursor while searching. With an empty query, Left collapses a Workspace session or window and Right expands it. |
| Home / End | Move to the start or end of the query |
| Delete / Ctrl-W | Delete the next character or the previous word |
| Tab / Shift-Tab | Accept a suggested filter with Tab, otherwise cycle views and restore each search |
| Ctrl-A | Toggle Workspace and the last non-Workspace view, or select visible eligible rows in Worktrees or Branches |
| Ctrl-T | Open Agents |
| F5 or Ctrl-K → Jump back | Return to the previous Orbit destination |
| Alt-1 / Alt-2 / Alt-3 / Alt-5 / Alt-6 | Workspace, requests, Agents, History or Overview |
| Alt-7 | Open PRs when a provider is configured |
| Space | With empty search, select a ready cleanup row or expand details elsewhere. In cleanup mode, toggle selection. |
| Ctrl-F | Expand PR or cleanup details, or terminal output for a pane. Esc restores the previous layout. |
| Ctrl-G | Queue acknowledgement and select the next request |
| Ctrl-Z | Undo the most recent queued acknowledgement |
| Ctrl-E | Toggle the full timeline, including repeated events |
| Ctrl-K | Open the action palette. Use arrows or Tab, then Enter. |
| Ctrl-N | Create a session on a session row, a window on a window row, or a split on a pane row |
| Ctrl-R | Rename the selected session, window or pane |
| Ctrl-D | Confirm detaching all clients of the selected session |
| Ctrl-X | Confirm killing the selected session, window or pane |
| Ctrl-P or F2 | Toggle the preview |
| Ctrl-Y | Switch between Details and live terminal output outside the PRs tab |
| Page Up / Page Down | Scroll details or terminal output |
| Enter | Jump to the selected session, window or pane, or follow the selected item in Overview or PRs |
| ? / Esc | Show help / dismiss help or exit |

| Key | Where it applies |
| --- | --- |
| F3 | Cycle the activity graph range |
| F4 | In History, change the time range. In PRs, cycle PRs, Worktrees and Branches. |
| F6 / F7 | Switch widgets or pause and resume a rotating header |
| F8 | Refresh PRs and cleanup assessments in PRs or GitHub-backed Overview |
| Ctrl-O / F9 | Open the selected PR in a browser or follow its linked Jira issue |

### Search and actions

Hover highlights tabs and rows without changing selection. Ctrl-L hides task
descriptions in the tree and reduces cards to one row. Search suggestions
appear in muted text and only affect the query when accepted. Each tab
remembers its query and cursor position. Click within the search text to
move the cursor. The focused field uses a blinking bar, steady in static mode.

Start with an agent (`@codex`), state (`#working`, `#blocked`) or session
(`/tools`). Tab accepts a suggested filter. Ctrl-Right also completes
ordinary text. In Overview, searching by agent, state or ticket such as
`DEMO-123` includes matching idle panes.

Combine filters in any order before search text. Each word must occur
within a single field, ignoring case. Words can match different fields
in any order. Use `~` before the text for fuzzy matching, for example
`@codex ~tsts` to find “tests”. Agents and History show matching and
total counts on the selected tab when filtered. For example,
`@claude #blocked /tools` finds blocked Claude panes in matching sessions.
`/tools @claude #input login` also searches for “login”. All filters must
match. History checks the event's state and the pane's current agent and
session.

Ctrl-K or `>` opens the action palette for the selected target. Orbit groups available
commands under Navigation, Requests, Workspace, Utilities and Danger zone.
Short popups use inline labels when space allows. Only sessions with attached
clients offer Detach. Copy actions depend on the selected pane’s available
directory, branch and ticket. Type to hide headings and fuzzy-filter
actions, use Up/Down or Tab to choose, and press Enter to run. Ctrl-U clears
the action filter. Esc returns to the original search and selection.
Kill and detach still require confirmation. Hover highlights
an option without moving the keyboard selection. Click to select it and press
Enter to run it.

The palette can copy a directory, branch or ticket key to a tmux paste buffer.
Clipboard forwarding depends on the client and terminal settings.

## Overview

**Overview** opens first with tmux-attention. Click a heading or press Left on a row to fold
its section. Right or Enter expands it. Searching temporarily reveals matches
inside folded sections. Alt-2 clears the Overview search and jumps to requests.

Without a PR provider, **Needs attention** lists requests, **Working now**
shows active agents and **Recently completed** shows finished tasks.
Use Ctrl-T to see idle agents too.

**Smart Overview** appears when PRs are enabled. **Needs you** combines live
requests with non-draft PRs that have conflicts, failed checks, change requests
or open threads. **In progress** shows working agents. **Completed & ready** includes
completed work and approved PRs with passing checks, no pending checks or open
threads, complete results and a clean merge state. A matching agent and PR in
the same section share a row when the checkout identifies a single PR.

Completed pane rows show the numbered window and the recorded outcome.
When multiple sessions are visible, each row includes the session name.
Routine shell completions leave Overview after one hour and other pane
completions after 12 hours. Ages and sorting use the original event time when available. The recap
omits completions already shown in this section.
For generic notifications Orbit uses the current pane summary when available.
The notification history does not store a snapshot of that summary.

**Enter** opens a PR in the browser or jumps to the agent on a shared row.
**Ctrl-K** offers relevant actions. **Space** expands details with an empty
search. With GitHub, **F8** refreshes PRs and cleanup assessments. Custom PR
commands still run only from the PRs tab.

**Housekeeping** summarizes verified cleanup candidates. The GitHub scan runs
in the background after the first workspace refresh in Overview. Disk usage
is shown only if all eligible worktrees could be measured. **Enter** opens
the filtered `#safe` list. **Ctrl-K** lets you choose worktrees or branches.
Removal still requires explicit review and confirmation.

**Since you were away** starts on your second Overview visit. It shows the
latest new input, review, blocked or completed event per pane, newest first,
below live requests and working agents. Enter jumps to the pane. Use the live
row to manage a request. Search hides the recap and Left folds it. The recap
uses retained tmux-attention history for open panes and stays fixed while
you browse. Opening Workspace alone does not advance the visit time.

History and the recap identify the session and numbered window. Completed
events keep specific details and omit the generic “Response ready” message.

Each attached client has its own previous destination and Overview visit
time. These live in tmux server options alongside fingerprints for events
on the visit boundary. Reattaching resets these client-specific records. Clients sharing
a session still share tmux's active window and pane.

### Counters and activity

**Waiting** counts active Input, Blocked and Review requests. **Done**
counts uncleared completions within the one-hour and 12-hour limits above.
A cleared event can still appear in the completed list.

Click a nonzero counter to focus working, waiting or uncleared completed
items in Overview or the first idle agent in Agents.
The orbit indicator moves while agents work unless `ORBIT_STATIC=1` is set.
At 146 columns and above, the title, tabs and counters share a single row.
Click the activity graph or event count to open History. The graph
shades from lavender to cyan and highlights the most recent interval.

Click the range label or press F3 to cycle through 12h, 24h, 1h, 3h and
6h. Each popup starts at 12h. The count is the total for that range.
The sparkline divides the range into twelve equal intervals, newest on
the right. It counts retained timeline events from visible open panes,
including repeated events. Linked panes count once. Search filters the rows
while the chart stays global.

## Requests and history

### Jump to a request

Option-N via bind.sh runs `--next` without opening the picker. It skips
the current pane, requests deferred by tmux-attention and Done, prioritizing Input, Blocked,
then Review, newest first within each state. Jumping never acknowledges
a marker directly. To keep Input and Blocked visible when visiting a pane,
set these options before loading tmux-attention.

```tmux
set -g @tmux_attention_clear_states "review done"
set -g @tmux_attention_clear_delay 4
```

### Acknowledge a request

Ctrl-G immediately removes a request from the queue and advances to the next
matching request. Ctrl-Z restores the most recent queued request.
Orbit waits five seconds before sending each acknowledgement to
tmux-attention. Closing Orbit or jumping to a pane sends any
remaining acknowledgements immediately. If a refresh fails, Orbit pauses
queued acknowledgements until a successful refresh revalidates them. Closing
Orbit while refresh is failing leaves those requests unacknowledged.
Orbit sends the original marker ID and expected deadline to tmux-attention.
If either changes before the acknowledgement takes effect, Orbit leaves
the replacement request untouched.

### History

With tmux-attention 0.22.0 or newer, History covers the last 24 hours per open pane. F4 changes the History range independently of the graph, cycling through
24h (default), 1h, 3h, 6h and 12h. Claiming, disowning or closing a pane clears
its history. Older versions supply only the eight most recent events.
Upgrading preserves those entries but cannot recover discarded events.
Use `#input` to find past requests even after an agent returns to work.
`@agent`, `/session` and ticket searches use current pane metadata.

The timeline groups consecutive matching events
within 15 minutes of the newest occurrence and skips stale timer bookkeeping.
Details shows the three newest groups by default. Ctrl-E expands all retained
events and shows individual occurrences. Orbit stores no history.

## Workspace and agents

Orbit honors the jumper’s `@fzf_pane_switch_exclude-sessions` filter.
A linked pane appears under every visible parent in Workspace and once in
Agents. Searching by session selects the matching parent of a linked pane.
Single-pane windows take one row.

In Workspace, select a session to see agent activity, current tasks, declared
projects and a window index. The percentage is the share of tracked agents
working. A dot marks each session’s active window. Select a split window to
see its proportions. Hover highlights a pane and a single left click inside
it jumps directly there, even when the pane is outside the search results.
Dividers do nothing. For keyboard navigation use Right, Up/Down and Enter.
The map uses live tmux coordinates and falls back to the text list when
geometry is unavailable or a split is too small to label.

Ctrl-K offers **Pin in Agents** for tracked agents. Pins follow the tmux pane
until unpinned or the pane closes. Working and idle pins appear
in a collapsible Pinned section. Requests and live completions take
precedence over pinning.

### Jump back

**Jump back** returns to the exact session, window and pane you left via
Orbit, including Option-N. Press F5 in the popup, use the action palette,
or run `tmux-orbit --back`. With replacement bindings, Shift-Option-N works
outside the popup. Use it again to switch between the two panes. Orbit
skips closed or excluded targets and never substitutes a different link.

### Pane previews

The preview opens automatically at 120 popup columns. Below 100 columns,
opening it fills the popup. A snapshot refreshes every three seconds.

Details shows the current task and any pending question first. Directory
shows the pane’s working directory. Git lists the worktree, branch and any
cached PR information when a repository is detected. Both sections appear
above the timeline. Details never captures terminal output.

The latest cleared event appears separately from any current request. Inbox cards highlight questions from the marker
reason, activity or task when available. Orbit does not infer a question
from terminal output.

Ctrl-Y shows a live terminal preview. Ctrl-F expands it. Both refresh about
once per second and retain terminal colors and text styling. Scroll up to
pause the feed and return to the bottom to resume. Orbit reads the visible
screen plus up to 60 lines of history and ignores terminal commands.

Click a tab or card to select it. Scroll over the list to move the selection
or over the preview to read more. A range on the lower border indicates
additional content. The thicker segment on the right tracks scroll position.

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

## Pull requests

![Pull requests grouped by review status with CI checks, labels and a local branch preview](docs/images/pulls.png)

Opt in by adding these options to tmux.conf. Orbit works without GitHub,
tmux-attention or a custom font. The PR tab is hidden by default.

```tmux
set -g @orbit-pr-provider github
set -g @orbit-pr-scope workspace
set -g @orbit-pr-refresh 120
set -g @orbit-pr-drafts on
```

Sign in with `gh auth login` for github.com or provide `GH_TOKEN` through
your environment. The native Go provider uses GitHub CLI authentication.
Leave tokens out of tmux.conf. When GitHub is enabled, Orbit preloads your
open PRs and requested reviews in the background once the workspace is visible. You can keep
navigating while it fetches. Custom commands wait until you visit **PRs**.
Drafts are hidden unless enabled.

**Your review** groups PRs that GitHub returns for `review-requested:@me`.
Use `#reviews` for incoming requests or `#mine` for authored PRs. Both
use the configured scope and draft setting. Set `@orbit-pr-reviews off`
to skip the additional GitHub search. Custom providers run as before.

### PR actions

Search `#action` for PRs with a next step or `#ready` for merge candidates.
Combine filters such as `#action #mine !#draft`. The preview recommends
one action. **Ctrl-G** opens it from PRs or Overview. **Ctrl-K** lists
all applicable actions, so a conflict never hides failed checks or an
unresolved discussion. **Enter** keeps its usual jump or open behavior.

For incoming reviews, Orbit opens the changed files. For your PRs, it
prioritizes conflicts, checks, unresolved discussions and requested changes.
Older cached discussions without an anchor open the files view. Custom
providers without GitHub links open their original PR URL.

**Ready** requires approval, a clean merge state, a successful CI rollup
with passing checks, no pending or problematic checks, and no unresolved
threads. Drafts, incoming reviews and incomplete results are excluded.
Orbit opens the PR for final review on GitHub. It never merges, submits a
review, resolves a thread or reruns a job.

Use `#changed` to see the latest detected change per PR within 24 hours.
Orbit compares complete GitHub snapshots within each account and scope.
The first fetch establishes a baseline. Later refreshes report review
decisions, CI failures and recovery, and changes in comment and open
thread counts. These are net changes between polls. The compact list
marks changes with a dot. The preview shows the details.

Smart Overview puts review requests in **Needs you**. Changes to other
PRs appear on their existing rows or in **Since you were away** after
your next visit. The recap uses detection time, so it can include an
older GitHub event first discovered on refresh.

| Scope | Repositories |
| --- | --- |
| `workspace` (default) | GitHub origins discovered from visible tmux pane directories, once per repository across worktrees |
| `current` | The originating client's pane repository |
| `all` | Your open PRs across GitHub, including repositories without a pane |

Press **Alt-7** or click PRs. Type a repository, title, branch, reviewer,
label or PR number. Combine terms with `#failing`, `#cancelled`, `#pending`, `#conflict`,
`#threads`, `#attention`, `#waiting`, `#draft` or `#approved`. Prefix a term
with `!` to exclude it. Approval describes the review decision alone.
PRs with conflicts, failed checks, change requests or unresolved threads
appear under Needs attention even if approved. Drafts have their own group.

PRs, Worktrees and Branches show titles and status on the first line.
The second line shows the PR number and issue key or the local branch,
age and any linked PR labels. Extra labels collapse into a +N count.
The list and preview share GitHub label colors with tinted backgrounds
and lighter text for dark labels. Labels without color data use a stable
color based on the name. F8 refreshes older cached GitHub labels.
The two-line layout adds a blank row between groups when space allows.
**Ctrl-L** switches to compact rows. Short panes use compact rows automatically.
Drafts and protected branches start collapsed. Click a heading or use
**Left/Right** to fold or expand a group with an empty search. Filtering
shows matches even in collapsed groups.

- **Enter** jumps to a matching origin and head branch when available.
  Orbit checks the branch again before jumping. Otherwise Enter opens the URL.
- **Ctrl-O** opens the PR in the system browser. **Ctrl-P** toggles details.
- **Ctrl-F** expands the selected PR to show full links, paths and change
  details even while filtering. **Space** also expands with an empty search.
  **PgUp/PgDn** scroll, **↑/↓** switch PRs and **Esc** restores the previous layout.
- **F9** opens the linked Jira issue. **Ctrl-K** also offers this action.
- **Ctrl-K** copies a URL or a short report of the filtered list to tmux,
  opens a linked issue when supplied, or refreshes the list.
- **F8** refreshes immediately. Automatic GitHub refresh runs in Overview and PRs
  every 120 seconds by default (10–86400 seconds).

The search bar shows the scope and time of the oldest result. GitHub data
is cached as user-only JSON under `tmux-orbit/pulls-v3` in the OS user
cache directory, keyed by credential and repository. This includes private
PR metadata. Tokens are never written to the cache. Entries older than 24
hours are ignored. Failed requests are flagged and may show older results.
Orbit searches for up to 1,000 open PRs in pages of 50 IDs, then loads
each page's details in parallel. Authored PRs, incoming reviews and additional
CI pages share a limit of four concurrent requests per refresh. This trades
more API requests for shorter waits on larger lists. If a detail batch fails
or a PR closes during the refresh, Orbit keeps the last cached result for
that search and signals an incomplete refresh. Use **F8** to retry.

#### Background refresh

To keep the GitHub and cleanup views warm while Orbit is closed, add these
options before TPM starts and reload tmux.

```tmux
set -g @orbit-pr-provider github
set -g @orbit-background on
```

One worker per tmux server starts at `@orbit-pr-refresh`, with a minimum
of two minutes between passes. Unchanged results double the wait up to
eight minutes. Longer configured intervals are preserved. At the default
setting the worker waits two, four and then eight minutes between scans.

After the minimum wait, changes to pane directories, agent timestamps or
cached checkout metadata can wake the worker on its next 15-second poll.
PR, CI and branch changes reset the interval when the worker sees them.
Remote changes alone can take the full idle interval to appear. Opening
the dashboard still uses its regular refresh schedule. **F8** refreshes
immediately.

The worker uses the server's GitHub credentials and visible pane directories.
With `current` scope it uses the active pane at refresh time. Custom PR
commands never run in the worker.
The PR views show its state at the right of the navigation bar: `● Worker on`,
`○ Worker off` or `▲ Worker stopped`. With Orbit Symbols, your Orby is awake,
asleep or surprised instead. Narrow panes show the icon alone. Click it to
open Doctor. If it has stopped, reload your tmux configuration to start
it again. The worker retries when tmux is slow to answer.

To stop it, set `@orbit-background off`. It checks the option every 15 seconds
between scans and exits when the server closes. For manual installations,
run `orbit --background` with the same settings.

The worker spreads the first round of rechecks across five groups of
worktrees. It reuses file checks for up to ten minutes when the checkout,
tip, index, HEAD file and top-level directory timestamps are unchanged.
Edits deeper in the tree can take until the next full check to appear.
Only display labels, groups, timestamps and hashed identities go into the
private `tmux-orbit/cleanup-v1` cache. Orbit ignores entries over 15 minutes
old. A `~` marks a previous result while the dashboard checks live data.
Open the preview for its timestamp. Cleanup remains locked throughout the
scan. **F8** skips these hints and requests a full inspection.

The dashboard can reuse a worker check that found local changes or
unresolved ignored files. The preview shows the check time. If you’ve
just resolved a blocker, press **F8** to check again. Orbit always runs
a fresh file inspection before showing a worktree as ready to remove.
The worker shares blockers in memory through a private local socket.

For 30 seconds after a branch history request starts, the dashboard can
reuse the worker’s matching response through the same socket. This
requires the same tmux server, GitHub credentials and query. The worker
keeps replies in memory. If sharing fails, Orbit asks GitHub directly.
Every scan still checks the open PR list live. Likely PR worktrees wait
up to eight seconds for confirmation before falling back to file checks.
F8 and final removal checks always bypass shared replies.

#### CI counts

Orbit uses GitHub's aggregate
totals. Orbit counts cancellations separately from failures. A later successful
run of the same workflow, trigger and job on the same commit clears the
cancellation from the badge and Smart Overview. Details retain the replaced
count and GitHub’s original status. If Orbit cannot verify the replacement,
the cancellation stays visible. Details flag partial results above 100 review threads, 50 labels
or 50 review requests per PR.

### Project context

With PRs enabled, Workspace and Agents previews show a **Project** section
when exactly one loaded PR matches the checkout's GitHub origin and branch.
For split windows Orbit follows the focused pane. A session can span multiple
projects, so its summary stays separate.

The compact preview shows the branch, review decision, checks and local
Git state. The heading includes the issue key and any provider-supplied Jira
status. Press **Space** with an empty search for the title and full links.
**Ctrl-K** offers Open PR, Open Jira and Reveal worktree when available.
Revealing selects the linked checkout inside Worktrees and clears its filter
only if the filter hides that checkout.

In PRs, **Local Workspace** shows the matching pane, agent status and
running time when available. **Enter** jumps to that pane. Press **Ctrl-F**
for the task and full paths. **F8** refreshes the cached comparison and
Git state. Clean describes Git status. Worktree removal also checks for
ignored files and active panes.

### Cleanup inside PRs

![Cleanup with one worktree selected and its safety checks visible](docs/images/cleanup.png)

Press **F10** inside PRs or click **Cleanup** for a combined list.
A linked worktree represents its checked-out branch. **Ready to remove** lists
worktree removals first, then branch deletions and recoverable archives.
**Ctrl-A** selects visible eligible rows except those marked **Local commits**. **Enter** reviews their actions.
The default removal leaves the branch in place. The compact review shows each
action and branch, plus local file warnings. **D** expands paths, commit IDs
and evidence. **B** switches the whole selection to backup and archive when
every target qualifies. Read to the end and press **y** to confirm. Changing
modes restarts review. Both actions are also available for individual ready
worktrees through **Ctrl-K**.

**B** saves a verified ZIP before removing each eligible checkout. It checks
GitHub and Git again after removal before archiving the branch. A failed
second check leaves the branch intact. Standalone eligible branches in the
same review are archived. Local commits requiring individual checkout-only
review cannot use **B**. An unchecked-out, unpublished local branch with no
upstream, remote namesake or open PR can be archived separately through
**Ctrl-K** after verification.

#### Cleanup history and recovery

With empty search in Cleanup, **L** shows the latest 50 local cleanup and
backup runs across repositories. Use **↑/↓** to select a run and **Enter**
to read its receipt. **R** on a run or receipt lists only its matching
archives and file backups in currently discovered repositories. **Esc**
returns to the receipt or list. Ordinary deletions create no restore record.

Orbit saves progress after each target, including skipped, partial and failed
actions. Estimated space freed counts only removed checkouts and subtracts
new backup sizes. Shared disk blocks and subsequent changes can affect actual
free space. Missing measurements show as unknown.

Receipts contain local paths, branch names and outcomes. Orbit stores them as
private JSON under `$XDG_STATE_HOME/tmux-orbit/cleanup`, defaulting to
`~/.local/state/tmux-orbit/cleanup`. Older receipts stay on disk. Removing a
receipt leaves the underlying recovery records intact.

From Cleanup, **R** browses all recovery records in discovered repositories. Type to filter and press **Ctrl-U** to clear. Select a record with the arrows, press
**Enter** to review it and **y** to restore. A branch is recreated only if
its original name is free. Files go to a new private `~/orbit-restored-*`
directory. Neither action overwrites a checkout or consumes the recovery record.

**Ctrl-K → Back up working files** also works on dirty linked checkouts.
A backup does not make a dirty tree eligible for deletion. ZIP files in
`<git-common-dir>/orbit-recovery/` include ignored files, potentially secrets,
and symlinks. They are unencrypted. They exclude Git administration files
and staged-only versions. They preserve working files, not an entire Git
repository. Keep this directory private and budget space for generated files.
No snapshots are automatically uploaded or expired.

#### Activity checks

Use **#pr** for PR-linked rows and **#runtime** for local activity.
PR links count rows, so an original branch and its sync checkout can both
point to the same PR. A paginated repository-wide GitHub scan protects open
heads by branch, exact commit or tracked upstream and protects PR bases.
Ambiguous matches stay protected. An incomplete scan blocks cleanup.
Orbit checks open files and working directories with `lsof` when installed.
A lone REBASE_HEAD or AUTO_MERGE marker is advisory. Active Git operations
still block removal.

Local Docker bind mounts on running containers appear in the checkout
preview, including container names and published ports. Orbit uses the
local Docker CLI when available. Set `ORBIT_DOCKER=0` to disable checks or
`ORBIT_DOCKER=1` to require a reachable local Docker engine. **Ctrl-K →
Stop stack** shows the affected containers, rechecks their IDs and stops
them only after confirmation. Shared containers may serve other projects.
This action keeps the checkout, containers and volumes. Review cleanup
separately after the next scan.

For a project-specific integration set `ORBIT_STACK_HOOK` to a trusted
absolute executable path in the launching environment. This replaces Docker
discovery. Orbit passes `status <checkout>` and expects `idle` or a stable
one-line stack identifier (120 bytes maximum). Failure blocks cleanup.
After explicit confirmation it calls `stop <checkout> <identifier>` and
checks status again. Arguments are passed directly. Never print credentials.

For a read-only second opinion, select **Needs review** rows with **Space**.
Checkboxes appear during selection. Press **A** or click **Preview prompt**.
With no selection and an empty search, **A** previews the current row.
Use **Ctrl-K** to find the audit action while searching. Review the prompt
with **PgUp/PgDn**, then click **Copy to clipboard** or press **Enter**.
Orbit uses the Mac clipboard when available and otherwise requests
clipboard forwarding through tmux. The prompt includes paths, repository
and branch names, commit IDs and PR numbers. Review it before sharing.
Orbit never launches an agent or sends the prompt. Audit selections cannot
be used to run cleanup. Press **Esc** to close the prompt and again to clear
selection. **F10** returns to your previous list.

Use **F4** to cycle through **PRs → Worktrees → Branches**, or click a label
or scroll over the navigation row beneath search. The active view is highlighted. Each
list keeps its own search and selection. **F8** refreshes the assessment.
Orbit scans repositories found in visible tmux panes. The current scope
limits discovery to the originating pane. Workspace and all use visible
pane directories. Worktrees excludes the primary checkout. Branches includes
every local branch, even those without a checkout.

File inspections, GitHub batches and ancestry checks update the list
as they finish. Pending rows appear under **Checking**. The progress
counts track local worktrees and branches requiring GitHub verification.
Rows can move between groups as results arrive. You can search, browse
and inspect details while the scan runs. Cleanup stays locked until it
finishes, and Orbit repeats the safety checks before removal.

Orbit prioritizes selected and visible checkouts, then new or changed tips.
Automatic scans can defer file checks for checkouts that GitHub has already
confirmed match an open PR exactly. These stay active and may be missing
from file filters until you press **F8** for a full scan. Orbit reuses
matching file comparisons for unchanged commit pairs within the dashboard,
and checks the full open PR list on every scan. Automatic scans can reuse
the worker’s branch history and base information for up to 30 seconds.

In views at least 22 rows high, type `#` to show the filters. Click a category count to replace
the search with its filter. Click it again to clear the filter. Counts
cover the entire scan. **Select safe** skips local commits. When some rows need individual selection, the button shows how many it will select.
The total estimates disk usage only when all ready worktrees were measured.

Start with `#safe` to find eligible items. Clear search with **Ctrl-U** and
use **Left/Right** to fold or expand a group. **Ctrl-F** expands the
assessment, **PgUp/PgDn** scroll and **Esc** returns. **Enter** jumps to
a matching pane, opens a linked PR or expands its details.

| Group | Meaning |
| --- | --- |
| Ready to remove / Ready for cleanup | Verified removal, deletion or archive. **Local commits** requires individual selection and always keeps the branch. |
| Needs review | **Check files** means the merge matches but ignored files still block removal. Also includes other ignored files, missing or uncertain merge evidence, a changed remote tip or a possible squash or rebase merge |
| Active | Open PR, visible pane or checked-out branch |
| Keep | Local changes, sensitive ignored entries, hidden index flags, Git operations in progress, commits ahead of upstream, local-only tip, locked or unreadable checkout |
| Protected | Default, main, master, trunk, dev, develop, development, staging, production, release, `release/*`, `release-*` or a configured protected branch |

Combine filters with search text, for example `#merged #ignored` or
`#stale !#active`. Filters match independently of the displayed group.

| Filter | Matches |
| --- | --- |
| `#safe` | Eligible for cleanup, including recoverable archives |
| `#delete` | Local branches eligible for normal Git deletion |
| `#archive` | Local branches with matching merged files and rewritten history |
| `#media` | Worktrees with ignored `media` or `uploads` paths. Use `#files !#media` to inspect other blocked paths first. |
| `#checkout` | Checkout-only candidates that retain the branch |
| `#review` / `#inuse` / `#keep` / `#protected` | Exact category shown in the summary |
| `#config` / `#generated` | Sensitive ignored names / only likely generated entries |
| `#files` | Review worktrees with matching merge evidence and ignored files that need inspection. This filter never authorizes removal. |
| `#inspect` | Merged worktrees with ignored entries, no visible pane, open PR, local edits or commits ahead. **Inspect merged** opens this list without selecting items. |
| `#rewritten` | Merged PR with matching file results but different history |
| `#merged` | Verified merged PR at the exact local tip |
| `#contained` | No matching merged PR, but Git proves the local tip is in GitHub's current default branch |
| `#manual` | Checkout-only candidates with local commits. Use **Space** to select individually |
| `#dirty` / `#ignored` | Modified or untracked files / ignored entries |
| `#unpushed` | Ahead of upstream or a local tip absent from fetched remote history |
| `#orphan` | Configured tracking branch missing locally |
| `#active` | In use, checked out (Branches), or open PR |
| `#stale` | Last commit and observed checkout HEAD movement at least 30 days ago |

The GitHub provider checks branch names against their GitHub origin in
batches, including checkouts with ignored files. Custom providers can
link PRs but cannot authorize cleanup. Orbit reads local remote-tracking
refs without fetching. Refresh those refs separately if they are stale.
A missing remote branch alone never authorizes deletion. Local-only tip
detection examines up to 50,000 commits outside fetched remote history.
Branch deletion requires positive ancestry evidence. For a merged PR,
Orbit checks its fetched target. Without an exact PR match, Orbit uses
the default branch commit ID reported by GitHub and requires that commit
to be available locally. A missing object cannot prove containment.
Both paths require a complete PR check, no matching open PR, an unchanged
or absent remote branch, and no local-only or ahead commits. Configure additional protected names or slash-aware
globs with `git config --add orbit.protectedBranch 'support/*'`.

If the exact PR head was merged but is absent from the target history,
Orbit checks the reported merge commit against the fetched target and
compares the resulting files on all paths changed by the branch. Matching
files can indicate a squash or rebase. Unique intermediate commits can
still exist, so this evidence alone never permits deletion.

In **Branches**, **Delete** uses `git branch -d`. **Archive** moves the
branch tip into `refs/orbit/archive/<branch>/<full-commit-id>` in the same
repository. For a rewritten merge Orbit requires matching changed files at the verified merge,
an unchanged or absent remote branch, and no checkout, protection, open PR
or commits ahead of the upstream. It rechecks these conditions before
creating the recovery ref and removing the local branch name in one Git
transaction. A changed tip or an existing archive cancels the transaction.

An archive retains the tip and pins distinct commits from its branch reflog
under `refs/orbit/recovery/`. Combined checkout archives also pin HEAD reflog
commits. Reflog timestamps and messages are not restored. Archives retain
commit storage. Branch-specific local Git
configuration can remain. No archive is pushed. To list recovery refs and
recreate a local branch, use the full ref from the first command.

```sh
git for-each-ref --format='%(refname)' refs/orbit/archive/
git branch recovered 'refs/orbit/archive/example/FULL_COMMIT_ID'
```

The preview shows a safety checklist, last commit, most recent HEAD
reflog movement and available pane events. These timestamps describe Git
and tmux activity. External editors and other tmux servers may still be
using a checkout. Disk usage is estimated with `du`. Ignored entries
include paths and hints for likely generated files and local configuration.
The first 100 paths are listed and the first 20 are measured as time permits.
Orbit checks the names Git reports. An ignored directory can hide
sensitive files inside it. Ignored entries block removal unless the
**Checkout only** checks below pass. Disk usage may differ from space freed.

**Checkout only** keeps the local branch. Every ignored entry must qualify
as a duplicate or match a disposable pattern.

- Orbit compares up to 32 root-level regular files, each at most 4 MiB,
  against independent copies of the same name, mode and bytes in the
  primary checkout. An unmatched `.env` stays in Keep.
- Nested `components.d.ts`, `peak-styles.css` and `mockServiceWorker.js`
  need an identical independent copy at the same primary checkout path.
  A changed or untracked worker matching the installed MSW package gets
  an **MSW copy** review label and still blocks removal. Orbit never resets it.
- Orbit compares `.fast-worktree-required` against the complete literal
  marker in a committed primary setup script. It never runs project scripts.
- The default disposable patterns are `.cache/`, `test-results/`, `.venv/`,
  `node_modules/`, `.pytest_cache/`,
  `__pycache__/`, `.vite/`, `dist/`, `build/`, `coverage/`, `*.pyc` and `*.mo`.
  Matching directories are discarded in full. Orbit checks inside for
  recognizable credentials, databases, media, nested repositories and
  links. Orbit accepts package executables under `node_modules/.bin/`
  and relative workspace links to matching package manifests inside
  the checkout. It reads the link text without traversing the link.
- Cache and test-result folders must contain only recognized ESLint,
  TypeScript or Playwright outputs. Virtual environments require a tracked
  lockfile, Python environment metadata and matching SHA-256 hashes in
  package RECORD files. Interpreter links, standard activation scripts
  and bytecode have separate layout checks. Pip's bundled CA file must
  match its package hash. Review generated paths before confirming.
  Local tools can customize generated files, including activation scripts.
- Set `git config --local --add orbit.disposable 'client/dist/'` to
  **replace** the defaults for a repository. Repeat with `--add` for
  each pattern. A trailing slash selects directories. Basenames match
  anywhere, paths match from the checkout root, and `*` stays within one
  path component. Use `git config --local --replace-all orbit.disposable ''`
  to disable pattern matching or `git config --local --unset-all orbit.disposable`
  to restore defaults.


**Local commits** permits checkout removal without proof of a merge
only when the exact commit stays on the linked local branch. Orbit requires
a clean inspection, verified GitHub status, no open PR or active pane,
and a remote branch that is absent, at the same tip or a proven ancestor.
Use `#manual` and **Space** for these rows. Orbit rechecks the branch
immediately before removal. The confirmation lists disposable paths
and identifies retained copies.
Orbit rechecks the plan and files before removal.

- **Single item** — use **Ctrl-K** on a ready row. Standard worktrees can keep
  the local branch or request its deletion too. Branches shows the eligible
  archive or delete action for each unchecked-out branch.
- **Bulk** — press **Space** on a ready row with empty
  search, `#safe`, `#archive`, `#delete` or `#checkout`. You can also use
  **Ctrl-A** directly, or choose **Ctrl-K → Select for cleanup**.
  Once selection starts, click a checkbox or press **Space** to toggle an item. **Ctrl-A** replaces the selection with
  ready items in the filtered, expanded groups except **Local commits**. Click **Review selected**, press **Enter** or
  choose **Ctrl-K → Clean up selected** to review every target. By default,
  removing a worktree keeps its branch. Press **B** when available to back up
  the selected worktrees and archive their branches in the same run.
- **During cleanup** — keep Orbit open. Search, scroll or change tabs while
  the footer tracks the current item, removals, skips and failures. Press
  **Ctrl-C** to stop after the current item. Jumps, exit and another cleanup
  wait until the run finishes. Orbit then refreshes the list.
- **Confirm** — press **D** to inspect paths, branches, evidence and commit IDs. Page through
  longer lists with **PgDn**. Press **y** to confirm or **Esc** to cancel.
  Orbit repeats checks before each operation, including a fresh pane check
  on the current tmux server for worktree removal. Changed or unsafe targets
  are skipped. The receipt lists removed trees, archived or deleted branches, skips and failures. A partial action means Orbit removed the checkout and kept its branch.
  Git may refuse local branch deletion even after removing its
  worktree. Orbit never forces removal, deletes remote branches or closes panes.

### Branch preview and Jira

Use Page Up and Page Down to scroll. The preview compares the PR's base
and head commits in a local checkout, shows the linked worktree when
available, and lists up to 10 commits and 30 changed files. It uses the
merge base for files. If Git lacks those commits, Orbit fetches the selected
PR's changes from GitHub and omits local ahead/behind counts. Changing
selection cancels the previous lookup.

Orbit looks for a ticket key in the branch, then the PR title. For Jira
links, export a template in your local shell environment before starting
tmux. For example, in Fish

```fish
set -gx ORBIT_JIRA_URL_TEMPLATE 'https://example.atlassian.net/browse/{key}'
```

When the template is unset, `PR_REPORT_JIRA_SITE` supplies a hostname for
the standard HTTPS browse link. An explicit provider URL takes precedence.
Only HTTPS links open. Link generation needs no Jira credentials or API
calls. Jira status appears only when a custom provider supplies it.

### Custom JSON provider

Set `@orbit-pr-provider custom` and `@orbit-pr-command` to the absolute path
of a trusted executable. Orbit runs it directly without shell parsing or
arguments in a representative pane directory per repository, with
`ORBIT_PR_REPO` and `ORBIT_PR_SCOPE` in the environment. In `all` scope it
runs once with an empty repository. Custom reports stay in memory.
Write a JSON array to stdout, use `[]` for no results and exit nonzero on errors.

```json
[{
  "repository": "example/app", "number": 42, "title": "Fix retries",
  "url": "https://github.com/example/app/pull/42", "branch": "fix/retries",
  "reviewDecision": "REVIEW_REQUIRED", "isDraft": false,
  "checks": {"passed": 18, "failed": 0, "pending": 2},
  "copilotUnresolved": 1, "reviewerThreads": 0, "hasMergeConflicts": false
}]
```

Only number, title and HTTPS URL are required, plus repository in all scope.
Optional fields include `headRepository`, `mergeStateStatus`, `labels`,
`requestedReviewers`, RFC 3339 `updatedAt` and `jira` with key, status and URL.

## Display

Orbit uses rounded cards and colored tabs on larger terminals. Spacious
Agents cards reserve a second line for notes and leave one blank line between
cards. When agents extend beyond the list, the search bar shows the visible
range. Click the counts above or below in the strip under the cards to move
to the next hidden agent, or use the arrow keys or mouse wheel.
Working timestamps turn sapphire at 10 minutes, lavender at 30 minutes
and mauve at one hour. The time beside a request measures its age.
Details shows the duration of a concurrent agent turn separately. The clock
and animations run locally between tmux snapshots.
Waiting ages turn peach after five minutes and red after fifteen.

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

### Activity curve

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

## Orbit Symbols

[Orbit Symbols 3.0](font/OrbitSymbols3-Regular.ttf) is the only Orbit font
to install. Its 423 glyphs cover Classic, all Orby styles, number badges,
header icons, statusline icons, corners, the floating underline and activity curves.
Version 3.011 adds the optional square-medium popup frame.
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
through 3.010 files by checksum. It leaves custom fonts untouched and
prints a Ghostty setting without editing your configuration.

Replace all earlier Orbit mappings with this line and reload Ghostty.
For kitty, WezTerm and others, see [Terminal setup and tips](#terminal-setup-and-tips).

```ini
font-codepoint-map = U+F5000-U+F502F,U+F5100-U+F51FC,U+F5700-U+F5705,U+F5800-U+F586F,U+FDD0-U+FDD7,U+E0B9,U+E0BB,U+E0BD,U+E0BF=Orbit Symbols 3.0
```

For a flush square border with blue corner highlights, enable Orbit Symbols
and set `set -g @orbit-frame square-medium` in tmux.conf after updating the
font and reloading Ghostty. This style uses internal noncharacters
`U+FDD0`–`U+FDD7` for edge strokes. It is tuned for Ghostty on macOS with
19 × 59 pixel cells, a 41 pixel baseline and 32 pixel em. Other cell metrics
may show gaps. Omit the option or use `set -gu @orbit-frame` to restore the
rounded frame. Plain mode and small unframed popups are unchanged.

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

CI runs on pull requests and pushes to main. Linux checks formatting, vet,
race tests, ShellCheck, installation and cross-platform packaging. macOS
runs Go tests and exercises TPM, the popup and the standalone dashboard
with isolated tmux clients.

Run these checks from a source checkout.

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
python3 dashboard_smoke.py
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

### Screen regression tests

The Go suite compares terminal cells against the text files in
`testdata/screens/`. It checks row widths before trimming trailing spaces.
The fixtures cover a narrow PR view, cleanup selection, Overview and the
actions dialog. ANSI colors and font rendering still need visual inspection.

After an intentional layout change, regenerate and review the affected screens.

```sh
ORBIT_UPDATE_SCREENS=1 go test -count=1 -run '^TestOrbitScreens$'
git diff -- testdata/screens
```

### Performance checks

```sh
go test -run '^$' -bench . -benchmem -count=3
```

Startup measures parsing 32 panes through the first rendered frame. The
cleanup benchmark renders a viewport over 400 branches. Pull fetching uses
two local JSON pages with 100 PRs total, excluding network latency. The
worktree benchmark runs Git against 32 temporary linked checkouts and
excludes setup, Docker and GitHub. Compare repeated runs on the same host.
