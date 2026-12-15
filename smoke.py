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
env = dict(os.environ, TERM="xterm-256color")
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
    # Single-pane windows offer a split through the palette.
    choose("draft")
    palette = screen(b"\x0b", .25)
    assert "Split pane" in palette, palette[-300:]
    screen(b"\t"*5, .3)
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
                  "echo ORBIT_CAPTURE; sleep 180")
        tm("link-window", "-s", "work:0", "-t", "other:1")
        tm("rename-window", "-t", "home:0", "same")
        tm("set-option", "-pt", pane, "@agent_pane_owner", "codex-123")
        tm("set-option", "-pt", pane, "@agent_pane_summary", "UniqueTask")
        subprocess.run([str(exe.with_name("bind.sh"))], check=True,
                       env=dict(env, TMUX=sock + ",1,0"))
        tm("set-option", "-g", "mouse", "on")
        tm("set-option", "-s", "escape-time", "10")
        master = attach("home")
        screen()
        second = attach("other")
        screen()
        for button, expected in [(0, "Workspace"), (8, "UniqueTask")]:
            click = f"\x1b[<{button};2;35M\x1b[<{button};2;35m".encode()
            popup = screen(click, 1.2)
            assert expected in popup, (button, re.sub(' +', ' ', popup)[:700])
            screen(b"\x1b", .8)
        before = tm("list-clients", "-F", "#{client_name} #{session_name}")
        view = screen(b"\x1bj", 1.5)
        assert "Workspace" in view, view[-400:]
        assert "Active 1" in view, view[-300:]
        # Popup is 90% x 88% of the 170x35 fixture. Click the Active pill.
        active = screen(b"\x1b[<0;55;5M\x1b[<0;55;5m")
        assert "UniqueTask" in active, re.sub(" +", " ", active)[-350:]
        assert "ORBIT_CAPTURE" in screen(b"\x06")
        screen(b"\x06", .3)
        for index, label in [(7, "Pin in Active"), (8, "Copy directory")]:
            palette = screen(b"\x0b", .4)
            assert label in palette, re.sub(" +", " ", palette)[-400:]
            screen(b"\t" * index, .3)
            screen(b"\r", .85)
        assert tm("show-option", "-pqv", "-t", pane, "@orbit_favorite") == "1"
        assert tm("show-buffer") == tm("display-message", "-pt", pane, "#{pane_current_path}")
        screen(b"\x1b", .6)
        reopened = screen(b"\x1bJ", 1.2)
        assert "★" in reopened, re.sub(" +", " ", reopened)[-300:]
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
        screen(b"\r")
        after = tm("list-clients", "-F", "#{client_name} #{session_name}")
        assert after == before.replace(" home", " work"), after
        assert tm("display-message", "-pt", "work:", "#{pane_id}") == pane
        tm("set-option", "-put", pane, "@agent_pane_owner")
        empty = screen(b"\x1bJ", 1.3)
        assert "All caught up" in empty, empty[-300:]
        screen(b"\x1b")
        print("Two-client navigation and empty inbox passed")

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
            assert "Inbox 1" in pending and "approve" in pending, pending[-400:]
            assert "Currently working" in pending
            worker = screen(b"\x1b[B")
            assert "home / worker" in worker, worker[:800]
            assert "approve" in screen(b"\x1b[A")
            tm("set-option", "-put", "home:0", "@agent_pane_context_active")
            tm("rename-window", "-t", "home:0", "same")
            screen(b"\x13")
            mark("review", "replacement")
            screen(b"1", 1.5)
            assert option("attention") == "review" and not option("snooze_until")
            screen(b"\x15")
            screen(b"\x13")
            snooze = screen(b"1", 1.5)
            assert option("snooze_until"), snooze[-400:]
            screen(b"\t")
            screen(b"\t")
            resume = screen(b"\x0f", 1.5)
            assert not option("snooze_until"), resume[-400:]
            screen(b"\x1b[Z")
            screen(b"\x1b[Z")
            pending_ack = screen(b"\x07")
            assert "Undo ack" in pending_ack and option("attention") == "review"
            undo = screen(b"\x1a")
            assert "replacement" in undo and option("attention") == "review"
            ack = screen(b"\x07", 6.5)
            assert not option("attention"), ack[-400:]
            screen(b"\x1b[Z")
            recent = screen(b"\x1b[Z")
            assert "Cleared" in recent and "replacement" in recent, recent[-400:]
            screen(b"\x1b")
            print("Replacement, snooze, resume, acknowledgement and Recent passed")
        management()
    finally:
        tm("kill-server")
