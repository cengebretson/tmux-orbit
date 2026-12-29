# Orbit implementation contract

[README](README.md) covers setup, controls and visible behavior.
[CHANGELOG](CHANGELOG.md) tracks changes by release. Use this guide when a
change crosses views, processes or tmux clients.

## Popup and client identity

Orbit runs while the popup is open. Workspace must work on a plain tmux
server. Discover tmux-attention from live tmux state and enable PRs only
when configured. A refresh can add available views without moving the user
out of Workspace or replacing their query.

- Use the invoking socket and client. Keep jump-back destinations and
  Overview visit boundaries per client. Clients attached to the same
  session share tmux's active window and pane.
- Identify a destination by session, window and pane IDs. Preserve manual
  names and apply session exclusions before counting or searching. Show
  linked panes under each visible Workspace parent. In flat lists, choose
  a matching parent before deduplicating by pane.
- Recheck targets before acting. If a target disappears, cancel its
  confirmation. Never transfer a pending operation to an adjacent row or
  another link. Cancelling the popup must preserve the client's focus.

## Refresh and display

Batch tmux reads. Run expensive work outside the input loop, discard stale
results and cancel outstanding work on exit. Keep animation local. On a
failed snapshot, show stale state and suspend mutations until a successful
refresh revalidates the targets.

Preserve selection, search and scroll position through refresh and resize
where possible. Measure terminal cells, clip at grapheme boundaries and
derive mouse targets from the rendered layout. Split-map dividers and
missing geometry have no pane targets. Provide plain glyphs and static
rendering independently of each other.

Treat labels and terminal output as untrusted. Pass arguments directly to
commands. Capture bounded pane output only for terminal previews. Preserve
text and SGR styling, discard other terminal controls and keep pane content
out of logs. Pause live capture while reading scrollback.

## Requests, history and Overview

tmux-attention owns markers, timers, ownership and history. Read pane
metadata through tmux formats. Keep owner tokens private. Use the CLI for
acknowledgements and preserve its ownership checks.

- Queue the original marker ID and expected deadline together. Revalidate
  both after refresh and send both to the CLI. Never retry an expired
  action against a replacement marker, including during shutdown.
- Keep the live request, last clear receipt and historical events distinct.
  A cleared request alone does not establish success. Use the original
  completion time when available so a later clear cannot extend eligibility.
- Apply the same age limits to completed rows and the Done counter. Only
  uncleared completions contribute to that counter. Deduplicate the recap
  against displayed completions by event identity. Preserve distinct events
  from the same pane and events on the visit boundary.
- Group repeated timeline entries for display only. Retain access to
  individual occurrences. Search filters list rows while the activity
  graph counts events across visible open panes.

See [Overview](README.md#overview) and [Requests and history](README.md#requests-and-history)
for time limits, priorities and acknowledgement behavior.

## PRs and local cleanup

Keep GitHub reads asynchronous. Allow navigation during fetches and
scope cached results to the relevant account and repositories. Run custom
providers only from PRs. Combine an agent and PR in Overview only when
the checkout identifies one PR in the same section. Keep ambiguous matches
separate. Missing check data cannot establish readiness.

Worker file results may keep a dashboard checkout blocked, never make it
eligible. Match the account, server, repository, checkout, branch and tip.
Reject expired or changed file stamps. F8 and removal checks bypass sharing.

[Cleanup](README.md#cleanup-inside-prs) requires complete GitHub verification.
Deletion needs local ancestry in the merged PR target or, without an exact
PR match, in the current GitHub default branch commit. Never delete an
unpushed tip. After removing a checkout, recheck Git and GitHub evidence
before deleting or archiving its branch. Preserve the branch if evidence
changes. Report this as a partial action. Derive counts from recorded
effects independently of the wording of user-facing messages. Individually selected clean linked checkouts can be removed
with local commits only when the named branch still retains the exact tip.
Skip these rows during bulk selection. For checkout-only removal
with verified duplicates or checked disposable paths, matching changed paths at a verified
merge commit on the target can substitute for tip ancestry. Always retain
the branch in this case and recheck the primary copies before removal. A missing upstream,
custom provider result or generated-file hint cannot authorize deletion.
Require confirmation and repeat safety checks for each target. Recheck
pane use before worktree removal. Skip changed or uncertain targets.
Never force removal, close panes or delete remote branches.
A rewritten tip with verified matching files can only leave the local
branch list through an explicitly reviewed archive. Recheck the exact PR,
remote, protection, worktree state and merge evidence. Atomically create
a new local recovery ref and remove the expected branch tip. Never fall
back to deletion after an archive failure.

F10 collects repository-wide open PR heads and bases, including alternate
branch names at the same commit and tracking relationships. Missing pages
block mutation. Check local activity during scan and again before removal.
Keep backup and stack actions separate from cleanup permission. The optional
combined action requires a verified local copy, normal removal checks and
fresh archive verification. A partial success must report the retained branch.
Manual unpublished archives require separate confirmation and recovery pins.
Restore only into an unused branch name or new private directory.

## Regression checks

Use the [verification commands](README.md#verify) from a source checkout.

| Change | Exercise |
| --- | --- |
| Launch or targeting | Standalone mode, exclusions, linked windows, grouped sessions, duplicate names and two clients on an isolated server |
| Request handling | Marker or deadline replacement during undo, failed refresh, exit and jump |
| Overview | Completion cutoffs, recap overlap, ambiguous PR matches and incomplete checks |
| Layout | Narrow and wide popups, resize, Unicode, empty views, mouse hit testing, plain and Orbit Symbols modes |
| Cleanup | Dirty and ignored files, protected branches, stale refs, active panes and changes after confirmation |
| Distribution | TPM and manual install, matching VERSION, all four archive checksums and bundled README assets |
