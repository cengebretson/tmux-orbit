# Changelog

## Unreleased

- Align the Done counter, ages and ordering with completion expiry. Match empty-state messages to section names and show session and window icons in History and the away recap.

- Remove Snooze and Resume from Orbit. Keep acknowledgement, undo and the existing navigation shortcuts.

- Show session names in multi-session completion rows, expire old completions and avoid repeating them in the away recap.

- Use the same session puzzle piece and numbered window in agent card borders and previews.

- Hide stray pill edges behind Actions and confirmation dialogs while keeping the dialog controls rounded.

- Identify completed panes by numbered window and show specific outcomes or the current pane summary in Overview.

- Show the session puzzle piece and numbered window in pane previews and linked PR, worktree and branch details.

- Give PRs, Worktrees and Branches two-line rows with label chips, quieter status indicators and collapsible groups.

- Separate cancelled checks from failures in PR badges and Smart Overview. Show pending counts and keep replaced cancellations in PR details.

- Add a flush square-medium frame with blue corner highlights. Enable `@orbit-frame square-medium` with Orbit Symbols 3.011 and the `U+FDD0-U+FDD7` mapping.

- Soften the popup frame with subtle corner accents that follow the selected tab.

- Use Slate’s outlined and filled window numbers in the session preview grid with Orbit Symbols.

- Add Smart Overview with actionable PRs, linked agent context and a summary of verified worktree and branch cleanup candidates.

- Add a Branches view, grouped cleanup assessments, filters, ignored path and disk usage previews, and confirmed bulk cleanup with per-item rechecks.

- Align agent cards with or without notes and replace runtime blocks with subtle timestamp colors.

- Connect Workspace and Agents previews to matching PRs, Jira links and local worktrees. Show the related pane and agent in PR details.

- Switch between PRs, linked worktrees and local branches below search with F4, clicks or the mouse wheel. Inspect local state and confirm cleanup of verified merged worktrees through Ctrl-K.

- Simplify the PR preview and expand it with Ctrl-F to see full links and paths. Esc restores the previous layout.

- Align PR numbers, ticket keys, titles and status badges. Show a shared repository in section headings and the time since each update on wider panes.

- Preload GitHub PRs in the background. Preview branch comparisons, commits, changed files, labels and worktrees. F9 opens a Jira link configured through the local environment.

- Add an optional PRs tab (Alt-7) with GitHub and custom JSON providers, scoped repository discovery, review and CI filters, and jumps to matching tmux panes. F8 refreshes the list.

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
