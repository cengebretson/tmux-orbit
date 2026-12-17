# tmux-orbit contributor guide

Read README.md for current behavior and CHANGELOG.md for pending changes.
SPEC.md records the original plan. Check the implementation before treating a
proposal there as shipped.

## Boundaries

- Orbit owns the popup, navigation, session management, Slate theme and Orbit
  Symbols. Workspace works on a plain tmux server. Keep the standalone
  experience usable without tmux-attention, agent hooks or a custom font.
- tmux-attention owns pane state, requests and history. Read these through
  tmux formats. Use its CLI for acknowledgements, snoozes and reminders.
  Preserve marker IDs, expected deadlines and ownership checks across refreshes.
- Keep popup targeting and jump history scoped to the invoking client. Test
  grouped sessions, excluded mirrors and multiple clients. Preserve deliberate
  window names and the existing session exclusion option.
- Moshi controls and which-key menu entries belong to the user's configuration.
  The optional replacement bindings in bind.sh differ from local key choices.

## Code and installation

Start with main.go for launching and snapshots, model.go for updates,
interaction.go for input, and layout.go and view.go for rendering. Keep hit
testing, help, search hints and keyboard actions consistent across modes.
Check both an empty Attention server and one without Attention.

TPM executes tmux-orbit.tmux. The versioned launcher uses scripts/install-binary.sh
and scripts/launch.sh. Keep downloads matched to VERSION, verify checksums before
execution and preserve manual and source-build modes. Font installation is opt-in.
Build the unified font with `uv run font/build_unified.py` after updating the
component fonts. Keep codepoints compatible with Attention and Ghostty.

## Verification and release

Run `go test ./...`, `go vet ./...`, `shellcheck bind.sh tmux-orbit.tmux scripts/*.sh`
and `scripts/test-install.sh`. Use the README verification commands for the
isolated TPM suite and two-client smoke tests. Build the local executable before
running smoke.py. Test plain and Visor modes when changing rendering.

Keep changes in the Unreleased section until release. For a release, update
VERSION and CHANGELOG.md, then run `scripts/package.sh`. Publish all four
archives and SHA256SUMS for the matching version tag. Check the download
before advancing main so TPM can install the version it reads. Verify the
remote tag, main, release digests and the installed launcher separately.
