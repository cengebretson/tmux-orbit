# tmux-orbit

**Draft for review · product and implementation plan**

Orbit is a keyboard-first tmux popup for finding a terminal, seeing which agents need attention, and jumping back into work. A user should be able to open the picker, type part of a project or task, and press Enter without knowing the tmux session or pane number.

## Product boundaries

- Orbit owns navigation, search, presentation and interactive actions. It runs only while the popup is open. Workspace works with tmux alone.
- tmux-attention remains responsible for hooks, ownership, markers, timers, notifications, history and status bar integration. Orbit reads its state and requests actions through its CLI.
- Keep tmux-fzf-jump available during development. Test Orbit side by side before changing any existing bindings. The migration checklist below defines when it can take over.

## First working slice

Build a Go binary with Bubble Tea v2 for interaction and Lip Gloss v2 for layout and overlay composition. Use a disposable tmux server for development.

## Navigation

| Entry | Initial view |
| --- | --- |
| Default, `--overview`, Shift-Option-J or Option-click on status-left | Overview |
| `--workspace`, Option-J or status-left click | Workspace |
| `--inbox` | Legacy focused queue with Agents fallback |

Choose the initial view once. A refresh must never change tabs, steal focus or reset the search. Without attention data or integration, offer Workspace and explain how to enable the inbox if requested. Existing pane data remains readable when the attention CLI is unavailable. Disable unsupported actions with a short explanation.

| View | Contents and default order |
| --- | --- |
| Overview | Requests ordered by priority, working agents, snoozed reminders by wake time, completions and sessions. Hide empty sections, show counts and allow independent folding. |
| Workspace | Sessions by last attachment, then windows and panes by index. Preserve manual names. |
| Agents | Pinned first, then working and idle agents. |
| History | Show the last 24 hours across open panes, newest first. F4 narrows the range to 1, 3, 6 or 12 hours. Keep later live requests distinct. |

The masthead shows Orbit, navigation and clickable nonzero counts. Clicking the activity chart opens History. Activity beside the tabs counts events from open panes in twelve equal buckets over 12 hours by default. F3 or clicking the range cycles through 12h, 24h, 1h, 3h and 6h. Count linked panes once. Hide the chart when space is limited.

## Interaction

| Keys | Behavior |
| --- | --- |
| Type, Backspace, Ctrl-U | Fuzzy search the current view, edit or clear the query |
| Up / Down, Enter | Move selection and jump to the selected target |
| Ctrl-Right | Accept the suggested search suffix for the current selection |
| Ctrl-L | Toggle compact rows for this popup |
| Left / Right | Move the cursor while searching. With an empty query, navigate the workspace tree. |
| Home / End | Move to the start or end of the query |
| Delete / Ctrl-W | Delete the next character or the previous word |
| Tab / Shift-Tab | Tab accepts an inline filter suggestion when present. Otherwise cycle views forward or backward. |
| Ctrl-A / Ctrl-T | Toggle Workspace and the last non-Workspace view / go directly to Agents |
| Ctrl-P or F2 / Ctrl-Y | Hide or restore the preview / switch between details and terminal |
| Ctrl-Z | Undo the latest queued acknowledgement within five seconds |
| Ctrl-E | Toggle the full timeline, including repeated events |
| Ctrl-G / Ctrl-K → Snooze / Ctrl-O | Acknowledge pending or snoozed, snooze pending for 5, 15, 30 or 60 minutes, or resume snoozed |
| Ctrl-N / Ctrl-R | Create a child appropriate to the selected level, or rename a target |
| Ctrl-D / Ctrl-X | Detach all clients of a session, or kill the selected target. Confirm scope and target first. |
| Ctrl-K / ? | Open a searchable action palette or key help. Ctrl-U clears only the palette filter while open. |
| Esc | Cancel the current prompt or overlay, otherwise close without switching |

Show a scrollable shortcut guide on `?` with Smart Search examples first. Restore the current query and selection on dismissal. Color the leading filter and suggest live agents (`@`), states (`#`) and sessions (`/`). Match each remaining word within a field, ignoring case. A leading `~` on the text enables fuzzy matching within each field. A leading `>` opens the filtered action palette for the selection.

Search session, window, pane label, command, path, agent, project, ticket and task summary. Preserve ancestors of matches in Workspace, expand them temporarily and restore collapse state when the query clears. Retain query, selected target and scroll offset per view for the life of the popup. Distinguish no matches from an empty queue. Never jump or act on an empty selection.

## Visual direction

Use Catppuccin Mocha Mantle across the popup, list and preview, with a raised search field, bright active tab and a short contextual footer. Show Directory and Git before the three newest timeline groups. Ctrl-E reveals the full retained timeline. Reserve a rounded outline for the selected card. Keep other rows compact. Selection should be apparent without color. A state glyph and text carry meaning together. Use one identity icon per agent and a moving spinner for Working, with a static option.

```text
 Overview   Workspace   [ Agents 3 ]   History 4
 Search  ›                                      2 working · 1 idle

 ╭─ Codex ─────────── Working ── 32s ─╮   ╭─ Details ──────────────╮
 │ DEMO-7 · Build search              │   │ Codex · app / api      │
 │ Add keyboard navigation            │   │                        │
 ╰─ app / api ────────────────────────╯   │ Git                    │
                                          │ feature/demo-search    │
   Claude                 Idle            │                        │
   Review query tests                     │ Timeline               │
   app / tests                            │ ├─  2m  Completed      │
                                          │ ╰─  5m  Input ×3       │
                                          ╰────────────────────────╯
 Enter Jump    Tab View    Ctrl-P Preview    Ctrl-K Actions    ? Help
```

- Keep card heights stable when moving the selection. Align ages by terminal cell width. Clip long text at grapheme boundaries and retain full text in Details. Provide plain glyphs for terminals without Nerd Fonts.
- Workspace uses tree connectors, disclosure arrows and small activity badges. Show children and counts for a selected session or window. Pane Details shows identity, task, location, elapsed time, Git worktree and branch, and cached PR or CI status when attributable to the pane. Omit missing fields.
- Highlight a supplied question on Inbox cards and in Details. Prefer the marker reason, then activity and task metadata. Keep terminal capture separate.
- On acknowledgement, advance to the next matching request and allow undo for five seconds. Send outstanding acknowledgements on exit or jump. Discard queued actions if the marker or snooze deadline changes.
- Show a newest-first timeline in natural language. Group adjacent identical events with the same state and reason within 15 minutes of the newest event. Allow expansion to show each occurrence. Hide stale timer housekeeping in the normal view. Preserve raw history in tmux-attention. A cleared marker does not imply a successful task.
- In Workspace, hover highlights a pane in the split map and clicking its interior jumps to its session-qualified pane ID. Dividers and unavailable maps have no click targets.
- Refresh terminal mode about once per second while at the bottom. Pause on scrollback. Capture pane output only in terminal mode. Show a Ctrl-Y hint in the Details border when space allows.
- At 120 or more popup columns, start with a split view. Below that, hide the preview initially. At phone widths, show a compact list and use Ctrl-P to open a full-width preview. Reflow on resize without losing selection. Test actual popup dimensions before settling breakpoints.
- Keep shortcuts in the footer. Alt-2 focuses requests in Overview. Offer Snooze only in the action palette and hide empty reminder sections.

## Runtime contract

1. Read batched tmux snapshots on open, after actions and about every three seconds while visible. Animate locally. Keep subprocesses off the UI loop, discard outdated results and cancel them on exit. No GitHub requests on navigation.
2. Use the initiating client and tmux socket. Key tree selections by session, window and pane IDs. A linked window may appear under multiple sessions. Qualify jumps with the chosen session and preserve existing phone mirror hooks. Respect the current session exclusion glob in all views, including counts.
3. Isolate tmux-attention formats in one adapter. Read pane owner, context activity, project, summary, marker state, marker ID, timestamps, snooze deadline, last-clear receipt and history slots. Treat owner IDs as opaque except for known identity prefixes. Never display owner tokens. Validate the adapter against the sibling plugin.
4. Send attention actions to the selected pane with the marker ID captured at selection. Use the existing ack and snooze commands. Resume via the guarded wake command with the original deadline. Clear inherited agent ownership for user actions. If the marker changes, refresh and explain the stale selection. Never retry against a replacement.
5. If a target vanishes, select the nearest survivor and cancel any open confirmation for the old target. Use direct argument arrays for commands. Treat terminal captures and labels as untrusted display data. Reconstruct text and SGR styling only, discard other terminal controls, bound preview size and avoid logging pane contents.
6. On snapshot failure, mark displayed data stale and disable mutations until refresh succeeds. If the popup cannot start, leave the current client untouched and report the error.

## Delivery and acceptance

| Phase | Exit check |
| --- | --- |
| 1. Navigation prototype | Workspace and Agents work on an isolated tmux socket. Search, tree expansion, preview, resize, cancellation and exact jumps work with linked windows and duplicate names. |
| 2. Inbox | All four views, counts, refresh and attention actions work. Replacing a marker during a snooze prompt leaves the new request untouched. History distinguishes old and current state. |
| 3. Jumper parity | Create, rename, detach and confirmed kill behave correctly at each supported level. Manual names, session filtering, grouped sessions, phone routing, mouse launch and preview toggles survive migration. |
| 4. Distribution | TPM launcher and documented local builds work. Provide checksummed macOS and Linux binaries for arm64 and amd64. Verify an opt-in switch and rollback to the existing jumper before retiring it locally. |

Use table-driven tests for sorting, event grouping, matching and state transitions. Snapshot layouts at 65, 100 and 160 columns with long names, Unicode, empty and populated states. Exercise the real binary in a pseudo-terminal with a private tmux server, two clients and simulated attention events. Verify that Esc leaves focus unchanged and Enter changes only the initiating client where tmux permits independent selection.

After parity, evaluate persistent favorites, recent destinations, mouse navigation within the popup and additional themes. Keep saved preferences separate from live tmux state.
