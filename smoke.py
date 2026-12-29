"""Run after go build. Uses two real clients on a private tmux socket."""
import os
import pty
import re
import select
import subprocess
import tempfile
import termios
import fcntl
import struct
import time
from pathlib import Path

exe = Path(__file__).resolve().parent / "tmux-orbit"
env = dict(os.environ, ORBIT_AUTO_LINK="0", TERM="xterm-256color")
plain = env.get("ORBIT_PLAIN") == "1"
for key in ["TMUX", "TMUX_PANE"]:
    env.pop(key, None)


def tm(*args):
    return subprocess.check_output(["tmux", "-S", sock, *args],
                                   env=env, text=True).strip()


def resize(fd, size):
    fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", *size, 0, 0))


def attach(name):
    pid, fd = pty.fork()
    if not pid:
        resize(0, (35, 170))
        os.execvpe("tmux", ["tmux", "-S", sock, "attach", "-t", name], env)
    return fd


def screen(keys=b"", delay=.7):
    os.write(master, keys)
    buf = b""
    end = time.monotonic() + delay
    while select.select([master], [], [], max(0, end-time.monotonic()))[0]:
        buf += os.read(master, 65536)
        if time.monotonic() >= end:
            break
    buf = re.sub(rb"\x1b\[[0-9;?]*[A-Za-z]", b"", buf)
    return buf.replace(b"\x1b(B", b"").decode(errors="ignore")


def management():
    # Keep all created shells and commands on the test server.
    tm("set-option", "-g", "default-command", "sleep 120")
    tm("set-option", "-g", "@fzf_pane_switch_exclude-sessions", "phone-*")
    tm("new-session", "-d", "-s", "phone-work", "-t", "work")
    view = screen(b"\x1bj", 1)
    assert "phone-work" not in view
    assert "New session" in screen(b"\x0b")
    screen(b"\x1b", .25)

    def choose(name):
        screen(b"\x15", .15)
        screen(name.encode(), .25)

    def named(key, name):
        screen(key, .25)
        screen(name.encode(), .2)
        return screen(b"\r", .75)

    def sessions():
        return tm("list-sessions", "-F", "#{session_name}").splitlines()

    def windows():
        return tm("list-windows", "-t", "renamed", "-F", "#{window_name}").splitlines()

    choose("home")
    output = named(b"\x0e", "scratch")
    assert "scratch" in sessions(), output[-250:]
    choose("scratch")
    output = named(b"\x12", "renamed")
    assert "renamed" in sessions(), output[-250:]
    sid = tm("display-message", "-pt", "renamed:", "#{session_id}")
    tm("rename-window", "-t", "renamed:0", "manual")
    screen(delay=3.3)
    choose("manual")
    output = named(b"\x0e", "buildtest")
    assert "buildtest" in windows(), output[-300:]
    choose("buildtest")
    output = named(b"\x12", "draft")
    assert "draft" in windows(), output[-300:]
    choose("draft")
    screen(b"\x0b", .25)
    screen(b"rename pane", .3)
    output = named(b"\r", "solo-label")
    assert tm("show-options", "-pqv", "-t", "renamed:draft", "@pane_name") == "solo-label", output[-300:]
    assert "draft" in windows()
    # Doctor runs inside the palette's popup without changing the target.
    screen(b"\x0b", .25)
    screen(b"doctor", .25)
    report = screen(b"\r")
    assert "Orbit Doctor" in report and "PR provider" in report, report[-500:]
    screen(b"\x1b", .3)
    # Single-pane windows offer a split through the palette.
    choose("draft")
    palette = screen(b"\x0b", .25)
    assert "Split pane" in palette, palette[-300:]
    assert "Navigation" in palette and "Danger zone" in palette, palette[-400:]
    # Jump back appears only while the previous destination is available.
    screen(b"\t" * (6 if "Jump back" in palette else 5), .3)
    screen(b"\r", .25)
    output = screen(b"y")
    assert tm("display-message", "-pt", "renamed:draft", "#{window_panes}") == "2", output[-300:]
    target = tm("list-panes", "-t", "renamed:draft", "-F", "#{pane_id}").splitlines()[1]
    choose(target)
    output = named(b"\x12", "test pane")
    assert tm("show-options", "-pqv", "-t", target, "@pane_name") == "test pane", output[-300:]
    choose("test pane")
    screen(b"\x18")
    screen(b"\x1b", .3)
    assert target in tm("list-panes", "-a", "-F", "#{pane_id}").splitlines()
    screen(b"\x18", .25)
    output = screen(b"y")
    assert target not in tm("list-panes", "-a", "-F", "#{pane_id}").splitlines(), output[-300:]
    choose("draft")
    screen(b"\x18", .25)
    output = screen(b"y")
    assert windows() == ["manual"], output[-300:]
    choose("renamed")
    screen(b"\x18", .25)
    output = screen(b"y")
    assert sid not in tm("list-sessions", "-F", "#{session_id}").splitlines(), output[-300:]
    choose("other")
    screen(b"\x04", .25)
    output = screen(b"y")
    assert "other" not in tm("list-clients", "-F", "#{session_name}"), output[-300:]
    assert "other" in sessions()
    screen(b"\x1b", .3)
    print("Palette, create, rename, cancel, kill, detach and grouped exclusion passed")

    # Simulate an existing phone hook. Orbit must switch the originating client
    # to the real session and let tmux redirect it to the grouped mirror.
    tm("new-session", "-d", "-s", "phone-home", "-t", "home")
    tm("set-hook", "-g", "client-session-changed",
       'if-shell -F "#{&&:#{<:#{client_width},90},#{==:#{session_name},home}}" '
       '"switch-client -t phone-home"')
    resize(master, (23, 65))
    screen()
    screen(b"\x1bj", 1.2)
    choose("home")
    screen(b"\r", 1)
    assert tm("list-clients", "-F", "#{session_name}") == "phone-home"
    print("Narrow client hook routing passed")


with tempfile.TemporaryDirectory() as directory:
    sock = directory + "/orbit"
    tm("-f", "/dev/null", "new-session", "-ds", "home", "sleep 180")
    try:
        tm("new-session", "-ds", "other", "sleep 180")
        tm("new-session", "-ds", "work", "-n", "same", "sleep 180")
        pane = tm("split-window", "-dP", "-F", "#{pane_id}", "-t", "work",
                  r"printf '\033[32mORBIT_CAPTURE\033[0m\n'; read -r line; "
                  r"printf '\033[35mLIVE_UPDATE\033[0m\n'; sleep 180")
        tm("link-window", "-s", "work:0", "-t", "other:1")
        tm("rename-window", "-t", "home:0", "same")
        tm("set-option", "-pt", pane, "@agent_pane_owner", "codex-123")
        tm("set-option", "-pt", pane, "@agent_pane_summary", "UniqueTask")
        subprocess.run([str(exe.with_name("bind.sh"))], check=True,
                       env=dict(env, TMUX=sock + ",1,0"))
        tm("set-option", "-g", "mouse", "on")
        tm("set-option", "-g", "@orbit-activity-graph", "rotate")
        tm("set-option", "-s", "escape-time", "10")
        if env.get("ORBIT_TEST_PIN"):
            tm("set-option", "-g", "@tmux_attention_icon_pinned", env["ORBIT_TEST_PIN"])
        master = attach("home")
        screen()
        second = attach("other")
        screen()
        home = next(line.split()[0] for line in tm(
            "list-clients", "-F", "#{client_name} #{session_name}"
        ).splitlines() if line.endswith(" home"))
        # A path containing delimiters must not shift the attention columns.
        tricky = Path(directory) / "tab\tline\nbreak%09"
        tricky.mkdir()
        tm("new-session", "-ds", "waiting", "-c", str(tricky), "sleep 20")
        tm("set-option", "-pt", "waiting:", "@agent_pane_summary", "task\twith\nbreaks")
        tm("set-option", "-pt", "waiting:", "@agent_pane_attention", "input")
        screen(b"\x1bn", 1)
        clients = tm("list-clients", "-F", "#{client_name} #{session_name}").splitlines()
        assert f"{home} waiting" in clients and any(c.endswith(" other") for c in clients), clients
        screen(b"\x1bN", 1)
        clients = tm("list-clients", "-F", "#{client_name} #{session_name}").splitlines()
        assert f"{home} home" in clients and any(c.endswith(" other") for c in clients), clients
        tm("kill-session", "-t", "waiting")
        screen()
        print("Next request and Jump back targeted only the initiating client")
        for button, expected in [(0, "Workspace"), (8, "Sessions & projects")]:
            click = f"\x1b[<{button};2;35M\x1b[<{button};2;35m".encode()
            popup = screen(click, 1.2)
            assert expected in popup, (button, re.sub(' +', ' ', popup)[:700])
            screen(b"\x1b", .8)
        before = tm("list-clients", "-F", "#{client_name} #{session_name}")
        view = screen(b"\x1bj", 1.5)
        assert "Workspace" in view and "·  home" not in view, view[:450]
        # A partial redraw can send only the changed count after loading.
        home_client = next(line.split()[0] for line in before.splitlines()
                           if line.endswith(" home"))
        if "Agents 1" not in view:
            tm("refresh-client", "-t", home_client)
            view = screen()
        assert "Agents 1" in view, view[:650]
        if env.get("ORBIT_SYMBOLS") in ("1", "visor", "scout", "mini") and not plain:
            assert any(0xF5840 <= ord(c) <= 0xF585F for c in view), view[:650]
            heatmap = screen(b"\x1b[17~", .5)
            assert any(0xF5868 <= ord(c) <= 0xF586F for c in heatmap), heatmap[-400:]
            activity = screen(b"\x1b[17~", .5)
            assert any(0xF5840 <= ord(c) <= 0xF585F for c in activity), activity[-400:]
        else:
            assert not any(0xF5800 <= ord(c) <= 0xF585F for c in view)
        suggestions = screen(b"@co", .4)
        assert "Tab Complete" in suggestions, suggestions[-350:]
        screen(b"\t", .3)
        guide = screen(b"?", .5)
        assert "Smart Search" in guide, guide[:450]
        restored = screen(b"\x1b", .5)
        assert "@codex" in restored, restored[:450]
        screen(b"\x15", .3)
        # Popup is 90% x 88% of the 170x35 fixture. Click the Agents tab.
        # Plain mode omits the icon and two edges on each preceding tab.
        x = 50 if plain else 60
        active = screen(f"\x1b[<0;{x};4M\x1b[<0;{x};4m".encode())
        assert "UniqueTask" in active, re.sub(" +", " ", active)[-350:]
        assert "ORBIT_CAPTURE" in screen(b"\x06")
        tm("send-keys", "-t", pane, "Enter")
        assert "LIVE_UPDATE" in screen(delay=2)
        screen(b"\x06", .3)
        for query, label in [(b"pin", "Pin in Agents"), (b"copy dir", "Copy directory")]:
            palette = screen(b"\x0b", .4)
            assert label in palette, re.sub(" +", " ", palette)[-400:]
            screen(query, .3)
            screen(b"\r", .85)
        assert tm("show-option", "-pqv", "-t", pane, "@orbit_favorite") == "1"
        assert tm("show-buffer") == tm("display-message", "-pt", pane, "#{pane_current_path}")
        screen(b"\x1b", .6)
        screen(b"\x1bJ", 1.2)
        reopened = screen(b"\x14")
        # Require the pin from the active font, including the classic preset.
        preset = None if plain else env.get("ORBIT_SYMBOLS")
        pin = "★"
        if preset == "1":
            pin = chr(0xF5000 + 28)
        elif preset in ("visor", "scout", "mini"):
            pin = chr(0xF5100 + 28)
        if env.get("ORBIT_TEST_PIN") and not plain:
            pin = env["ORBIT_TEST_PIN"]
        assert pin in reopened, re.sub(" +", " ", reopened)[-300:]
        assert "ORBIT_CAPTURE" in screen(b"\x19")
        screen(b"\x10")
        resize(master, (23, 65))
        screen()
        screen(b"\x1b")
        assert tm("list-clients", "-F", "#{client_name} #{session_name}") == before
        resize(master, (35, 170))
        screen()
        screen(b"\x1bj", 1.2)
        mapped = screen(b"workUniqueTask")
        assert "├" in mapped and "┤" in mapped, mapped[-400:]
        # Select the upper pane from the map while search selects the lower one.
        top = tm("display-message", "-pt", "work:0.0", "#{pane_id}")
        assert top != pane
        screen(b"\x1b[<0;124;13M\x1b[<0;124;13m")
        assert tm("display-message", "-pt", "work:", "#{pane_id}") == top
        assert tm("list-clients", "-F", "#{client_name} #{session_name}") == before.replace(" home", " work")
        screen(b"\x1bj", 1.2)
        screen(b"workUniqueTask")
        screen(b"\r")
        after = tm("list-clients", "-F", "#{client_name} #{session_name}")
        assert after == before.replace(" home", " work"), after
        assert tm("display-message", "-pt", "work:", "#{pane_id}") == pane
        tm("set-option", "-put", pane, "@agent_pane_owner")
        standalone = screen(b"\x1bJ", 1.3)
        assert "Install tmux-attention" in standalone and "Workspace" in standalone, standalone[:600]
        assert "Agents" not in standalone and "History" not in standalone
        # Load the plugin's status option after opening Orbit. The next refresh
        # should restore agent shortcuts without changing the current view.
        tm("set-option", "-g", "@tmux_attention_tab_icon", "fixture")
        screen(delay=3.5)
        agents = screen(b"\x14")
        assert "No tracked agents" in agents, agents[:600]
        screen(b"\x1b")
        empty = screen(b"\x1bJ", 1.3)
        assert "Sessions & projects" in empty and "Needs attention" not in empty, empty[-300:]
        screen(b"\x1b")
        print("Two-client navigation and empty inbox passed")

        # Keep this fixture offline, including when the developer is signed in.
        provider = Path(directory) / "pull-fixture"
        provider.write_text("""#!/bin/sh
printf '%s\\n' '[{"repository":"sample/tool","title":"Fix retries","url":"https://github.com/sample/tool/pull/42","number":42,"checks":{"failed":2}}]'
""")
        provider.chmod(0o700)
        tm("set-option", "-g", "@orbit-pr-provider", "custom")
        tm("set-option", "-g", "@orbit-pr-scope", "all")
        tm("set-option", "-g", "@orbit-pr-command", str(provider))
        screen(b"\x1bj", 1.2)
        prs = screen(b"\x1b7", 1.5)
        assert "Fix retries" in prs and "2 failed" in prs, prs[-500:]
        assert "Copy pull request URL" in screen(b"\x0b")
        screen(b"\x1b")
        screen(b"\x1b")
        for option in ("provider", "scope", "command"):
            tm("set-option", "-gu", "@orbit-pr-" + option)
        print("PR provider, tab and command palette passed")

        if os.environ.get("ORBIT_TEST_ATTENTION"):
            def mark(state, reason):
                subprocess.run(["tmux-attention", state, "--target", pane,
                                "--reason", reason], check=True,
                               env=dict(env, TMUX=sock + ",1,0"))

            def option(key):
                return tm("show-options", "-pqv", "-t", pane, "@agent_pane_" + key)

            # The v2 renderer only sends changed cells. Use distinct window
            # names here so the shared suffix isn't omitted from the PTY stream.
            tm("rename-window", "-t", "home:0", "worker")
            tm("set-option", "-pt", "home:0", "@agent_pane_context_active", "1")
            mark("input", "approve")
            pending = screen(b"\x1bJ", 1.2)
            if "Needs attention" not in pending or "approve" not in pending:
                tm("refresh-client", "-t", home_client)
                pending = screen()
            assert "Needs attention" in pending and "approve" in pending, re.sub(" +", " ", pending)[:850]
            assert "Since you were away" in pending, pending[:700]
            assert "Working now" in pending
            screen(b"\x1b1")
            overview = screen(b"\x1b6")
            assert "Needs attention" in overview and "Working now" in overview
            screen(b"\x1b2")
            worker = screen(b"\x1b[B")
            assert "home / worker" in worker, worker[:800]
            screen(b"\x12", .3)
            screen(b"reviewdesk", .3)
            output = screen(b"\r", 1.2)
            assert tm("display-message", "-pt", "home:0", "#{window_name}") == "reviewdesk", output[-300:]
            tm("rename-window", "-t", "home:0", "worker")
            screen(delay=3.3)
            assert "approve" in screen(b"\x1b[A")
            tm("set-option", "-put", "home:0", "@agent_pane_context_active")
            tm("rename-window", "-t", "home:0", "same")
            actions = screen(b"\x0b", .25)
            assert "Snooze" not in actions and "Resume" not in actions
            assert "Acknowledge" in actions or "Acknowledge" in screen(b"acknowledge", .25)
            screen(b"\x1b")
            original_id = option("attention_id")
            mark("review", "replacement")
            replacement_id = option("attention_id")
            assert replacement_id and replacement_id != original_id
            # Wait for Orbit's three-second refresh before selecting the new marker.
            updated = ""
            for _ in range(20):
                updated += screen(delay=.25)
                if "replacement" in updated:
                    break
            assert "replacement" in updated and option("attention") == "review", updated[-400:]
            screen(b"\x1b2")
            pending_ack = screen(b"\x07")
            assert "Undo ack" in pending_ack and option("attention") == "review"
            undo = screen(b"\x1a")
            assert option("attention_id") == replacement_id and option("attention") == "review"
            if "replacement" not in undo:
                tm("refresh-client", "-t", home_client)
                undo += screen()
            assert "replacement" in undo, undo[-400:]
            ack = screen(b"\x07", 6.5)
            assert not option("attention"), ack[-400:]
            screen(b"\x1b1")
            overview = screen(b"\x1b6")
            assert "Sessions & projects" in overview
            recent = screen(b"\x1b[Z")
            assert "Acknowledged" in recent and "replacement" in recent, recent[-400:]
            screen(b"\x1b")
            print("Replacement, acknowledgement and History passed")
            if os.environ.get("ORBIT_TEST_DAY"):
                mark("input", "archived-request")
                for i in range(10):
                    mark("input", "newer-" + str(i))
                screen(b"\x1bJ", 1.2)
                screen(b"\x1b5")
                archived = screen(b"archived", 1)
                assert "archived-request" in archived, archived[-700:]
                screen(b"\x15")
                screen(b"\x1b")
                mark("clear", "cleanup")
                print("Rolling History found a request beyond the eight newest events")
        management()
    finally:
        tm("kill-server")
