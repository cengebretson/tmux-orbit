# Changelog

## Unreleased

- Speed up fresh GitHub PR lists by loading review threads, CI and labels in parallel batches while preserving search order and cached results on batch failures.

- Recheck Git and GitHub after worktree removal before deleting a branch. Keep branches with local dependents and report partial cleanup separately.
- Separate input, cleanup updates, cards, previews, dialogs and footer code. Share UI components across lists and panels.
- Add Linux and macOS CI, terminal screen regression tests and repeatable startup, rendering, PR and worktree benchmarks.

- Simplify PR and cleanup navigation, show ticket numbers and readable titles, and reveal checkboxes and the review bar during selection. Type # to show cleanup filters.

- Streamline F10 review with expandable evidence, PR and local runtime checks, optional backup and branch archival, recovery browsing, cleanup receipts and confirmed stack stops.

- Verify default-branch ancestry without a matching PR, retain unpushed branches during individually selected checkout removal and show which ignored path blocked the scan. Recognize verified workspace links, generated files, caches and Python environments.

- Highlight selected collapsed groups consistently across Overview, PRs, Worktrees, Branches and Cleanup. Show the expand key on collapsed Workspace rows.

- Create `~/.local/bin/orbit` on first launch when available. Set `ORBIT_AUTO_LINK=0` to opt out.

- Run a persistent dashboard outside tmux with local Ghostty focus on pane jumps. Open Agents, PRs and Cleanup directly and select an attached client with `--client`.

- Open combined Cleanup with F10 in PRs. Preview a read-only audit request for selected worktrees and branches and copy it to the clipboard.

- Separate branch deletion from recoverable archives after squash merges. Filter with `#archive` or `#delete`, review the action per branch and restore commits from local recovery refs.
- Recognize fully inspected clean checkouts after a verified squash merge. Group ignored media separately with `#media`.

- Recognize disposable ignored artifacts in checkout-only cleanup. Configure per-repository patterns with `orbit.disposable` and review discarded paths separately from duplicates.

- Browse Orbit during cleanup, track progress and stop after the current item. Review numbered targets with scrolling and group merged worktrees with unverified ignored files under Review with `#files`.

- Select ready rows with checkboxes and review them together. Allow checkout-only removal for verified duplicate ignored files while preserving the local branch and primary copies.

- Stream worktree and branch checks with live progress. Display local and GitHub results independently while keeping cleanup locked until the scan finishes.

- Align PR previews with the other split views, move F4 beside the tabs and separate groups. Use GitHub label colors consistently in lists and details.

- Show the visible range in Agents and clickable counts for cards above and below the list.

- Filter Worktrees and Branches from a clickable safety summary. Inspect merge evidence, local files, pane activity and disk use before selecting removal candidates.
- Flag matching files after a possible squash or rebase for manual review. Keep unique ignored files, hidden index entries and in-progress Git operations out of cleanup.
- Select eligible rows directly, review the plan and see removed, skipped and failed counts.
- Show requested GitHub reviews and recent PR changes in PRs and Smart Overview. Filter with `#reviews`, `#mine` and `#changed`.

## 0.10.0

### Pull requests and local projects

- Enable the optional PRs tab with GitHub or a custom JSON provider. GitHub loads in the background. Use Alt-7 to open PRs and F8 to refresh.
- Switch between PRs, Worktrees and Branches with F4. Two-line rows show titles, status, local context and labels. Ctrl-L switches to compact rows.
- See linked agents, branch comparisons, commits and changed files. Ctrl-F expands details. F9 opens Jira when configured.
- Distinguish failed, pending and cancelled checks. A later successful run of the same job can supersede a cancellation on the same commit.
- Review local cleanup candidates, ignored files and disk usage. Orbit rechecks each selected item before removal and requires confirmation.

### Overview and navigation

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
