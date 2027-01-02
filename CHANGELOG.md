# Changelog

## Unreleased

## 0.14.0

- Show whether the background worker is on, off or stopped beside the PR views. Orbit Symbols shows an awake, sleeping or surprised Orby. Click it to open Doctor.
- Keep the background worker running when a tmux call is slow or fails. It now stops only when the server closes or the option is turned off.
- `orbit doctor` warns when the Ghostty font mapping is missing or does not cover every Orbit Symbols range.
- Document font setup for Ghostty, kitty, WezTerm and other terminals, with a reminder to check the mapping after updates.
- Separate Overview groups with a blank line when space allows. Compact mode keeps the tighter layout.
- Fix a crash when opening Worktrees or Branches while Orbit refreshes cached results.

## 0.13.0

- Open Orbit Doctor from Ctrl-K on any tab. F8 refreshes the report without leaving the panel.
- Run `orbit doctor` to check the installation, tmux clients, GitHub connectivity, worker, caches and font configuration. Use `--offline` to skip the GitHub request.
- Slow background refresh when the workspace is unchanged. Resume the configured pace on activity, with a two-minute minimum. Manual refresh stays immediate.
- Capture open file paths before Git inspects worktrees so Orbit’s own Git commands do not make an idle checkout appear busy.

## 0.12.0

- Filter PRs with `#action` and `#ready`. Ctrl-G opens the suggested GitHub destination and Ctrl-K lists other actions.
- Press L to browse cleanup receipts and estimated disk savings, then R to review recovery records for the selected run.
- Reduce repeat Git checks for verified open PRs, stagger background file scans and share recent GitHub branch history with the dashboard.
- Speed up dashboard scans by reusing recent checks that found local changes or unresolved ignored files. Worktree previews show when files were checked. F8 and final removal checks always use fresh results.

## 0.11.0

- Enable optional GitHub and cleanup refresh while Orbit is closed with `@orbit-background on`. Cached rows show a tilde until live checks finish.
- Prioritize visible worktrees, overlap runtime and file checks, and reuse matching commit comparisons on automatic refresh. F8 inspects every checkout, including exact open PR matches.

## 0.10.0

### Standalone dashboard

- Run `orbit` outside tmux and jump into an attached client. Orbit can focus Ghostty on a jump. Open Agents, PRs or Cleanup directly.
- Create `~/.local/bin/orbit` on first launch when available. Set `ORBIT_AUTO_LINK=0` to opt out.

### Cleanup and recovery

- Open Cleanup with F10 to review worktrees and branches together. Press Space to select, Enter to review, and D for paths and evidence.
- Check open PRs, ancestry, local changes, ignored files and active processes before removal. Review generated files and duplicate copies. Local Docker detection and stack hooks are optional.
- Keep the branch by default when removing a worktree. When eligible, B backs up files and archives the branch. Local ZIPs include ignored files and may contain secrets. They are unencrypted.
- Recheck Git and GitHub before removing a branch after checkout removal. Keep dependent branches and report partial actions separately.
- Browse recovery records with R and the last cleanup receipt with L. Copy a read-only audit prompt for selected items with A.

### Pull requests and local projects

- Fetch GitHub details in parallel batches. Show requested reviews and recent changes with `#reviews`, `#mine` and `#changed`. Match label colors in the list and preview.
- Enable the optional PRs tab with GitHub or a custom JSON provider. GitHub loads in the background. Use Alt-7 to open PRs and F8 to refresh.
- Switch between PRs, Worktrees and Branches with F4. Two-line rows show titles, status, local context and labels. Ctrl-L switches to compact rows.
- See linked agents, branch comparisons, commits and changed files. Ctrl-F expands details. F9 opens Jira when configured.
- Distinguish failed, pending and cancelled checks. A later successful run of the same job can supersede a cancellation on the same commit.
- Review local cleanup candidates, ignored files and disk usage. Orbit rechecks each selected item before removal and requires confirmation.

### Overview and navigation

- Highlight selected collapsed groups consistently and show the visible range and overflow counts in Agents.
- See actionable PRs, linked agents and verified cleanup candidates in Smart Overview. Shared rows connect matching PRs and panes.
- Identify completed tasks by window and show session names when multiple sessions are visible. The away recap omits duplicate completions.
- Use the original completion time for ordering, ages and expiry. Routine command completions leave Overview after one hour and other completions after 12 hours.
- Remove Snooze and Resume. Ctrl-G acknowledges a request and Ctrl-Z undoes a queued acknowledgement.
- Match History, agent cards and previews with session icons and numbered windows. Align card spacing, simplify elapsed times and clean up dialog backdrops.

### Orbit Symbols

- Install Orbit Symbols 3.011 and map U+FDD0-U+FDD7 to use the optional square-medium frame. The default popup frame has subtle corner highlights.

## 0.9.0

- Compare session activity in Workspace with 12-cell heatmaps in `rotate` mode or sparklines in `curve` mode. The selection highlight glides between rows. Plain and static modes skip the animation.
- Set `@orbit-activity-graph rotate` to alternate between Activity and Heatmap. F3 changes the range, F6 switches views and F7 pauses rotation. Use `curve` for the activity line alone. The default graph remains Braille.
- Install Orbit Symbols 3.010 and add `U+F5800-U+F586F` to the Ghostty font mapping for smooth curves, rounded range controls and heatmap cells.
- Add 14 statusline icons for editor modes, worktrees, model selection, auto mode, effort levels and meter cells. Extend the existing statusline mapping to `U+F51FC`.
- Match Slate’s soft corners, enlarge the session puzzle and Orbit icons, and refine the Overview and Input badges.
- Show boxed window numbers, a filled badge for the current window and fold indicators beside Workspace counts.
- Upgrade the original 3.000 font automatically while preserving custom files.

## 0.8.0

- Start in Workspace when tmux-attention is absent. Hide agent controls until the plugin loads or panes have activity, and keep the current search when views return.

## 0.7.0

- TPM downloads and verifies the matching macOS or Linux binary for Intel and ARM64. Updating Orbit picks up the new version automatically.
- Set `@orbit-install-font on` to install Orbit Symbols for the current user. Terminal configuration stays under your control.
- Choose `@orbit-install build` for Go builds or `manual` for offline installations.

## 0.6.0

- Highlight the session with a rounded green badge while the tmux prefix is active. Tab positions stay fixed.
- Center the peach divider between the session and the first tab.
- Consolidate Classic, Orby, badges, dividers, corners and underlines into Orbit Symbols 3.0. One font and one Ghostty mapping cover the entire set.

## 0.5.0

- Add the optional Slate header with project and summary badges, Git icons and an animated tab underline.
- Show tracked Git changes with tmux-attention 0.23.0 or newer. A static robot marks the italic agent summary.
- Center the divider in Orbit Symbols 2.5 and include Orbit Compact and Orbit Underline with the optional caps.

## 0.4.0

- Orbit Symbols 2.4 adds a header preset with native Powerline caps, a bullet, a rounded divider, session and folder icons, three Moshi expressions, and branch, pull request and CI icons. All 2.3 codepoints are unchanged.
- Add optional Orbit Caps for shallower active tabs and project badges in Ghostty. Install with `scripts/install-font.sh --caps` and apply the printed mappings.

## 0.3.0

- Search the last 24 hours of events per open pane with tmux-attention 0.22.0. F4 narrows the range to 1, 3, 6 or 12 hours.

- Match words within fields across all views. Use `~` for fuzzy text after smart filters.
- Highlight combined filters and search terms, show filtered counts on Agents and History, and keep the History preview within the selected search and time range.

## 0.2.0

### New features

- Return to the previous Orbit pane with F5, Jump back or `--back`. Shift-Option-N is available with replacement bindings.
- See the latest requests and completions per client in the “Since you were away” section of Overview.
- Combine agent, state and session filters with fuzzy search and contextual completion.
- Use optional outlined or filled window numbers for 1–9 with plain numbers for other indexes.
- Orbit Symbols 2.3 adds a pushpin, updates idle, blocked and done states, and lowers Visor, input and branch icons.

### Attention integration

Update tmux-attention to [v0.21.0](https://github.com/cengebretson/tmux-attention/releases/tag/v0.21.0) for guarded acknowledgements and ownership tracking.

- Check the original marker ID and snooze deadline when acknowledging. Pause acknowledgements on refresh failure and leave them unsent if Orbit closes while stale.
- Cancel stale snooze prompts and respect another client's snooze deadline.
- Show permission requests and closures in History. Honor the configured pin and preserve the plain-text star in plain mode.

### Fixes

- Rank prefix matches above substrings and search all linked sessions in Agents, Inbox and History.
- Keep History focus on same-second events and preserve paths containing tabs or newlines for Git and copying.
- Cancel stale pin, copy and kill actions when the target changes. Clear branch details on directory changes.
- Restart scrolled terminal previews when a pane or its owner changes.

## 0.1.0

- Browse sessions, windows and panes with searchable previews.
- Track requests, active agents and recent history through optional tmux-attention integration.
- Install through TPM with optional jumper bindings and shared Orbit Symbols 2.1 presets.
- Bundle Visor, Scout and Mini with macOS and Linux builds for arm64 and amd64.
