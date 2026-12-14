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
    return buf.decode(errors="ignore")


with tempfile.TemporaryDirectory() as directory:
    sock = directory + "/orbit"
    tm("-f", "/dev/null", "new-session", "-ds", "home", "sleep 90")
    try:
        tm("new-session", "-ds", "other", "sleep 90")
        tm("new-session", "-ds", "work", "-n", "same", "sleep 90")
        pane = tm("split-window", "-dP", "-F", "#{pane_id}", "-t", "work",
                  "echo ORBIT_CAPTURE; sleep 90")
        tm("link-window", "-s", "work:0", "-t", "other:1")
        tm("rename-window", "-t", "home:0", "same")
        tm("set-option", "-pt", pane, "@agent_pane_owner", "codex-123")
        tm("set-option", "-pt", pane, "@agent_pane_summary", "UniqueTask")
        tm("bind-key", "-n", "F2", "run-shell", f"'{exe}' --client '#{{client_name}}'")
        tm("bind-key", "-n", "F3", "run-shell", f"'{exe}' --inbox --client '#{{client_name}}'")
        master = attach("home")
        screen()
        second = attach("other")
        screen()
        before = tm("list-clients", "-F", "#{client_name} #{session_name}")
        view = screen(b"\x1bOQ", 1.5)
        assert "Workspace" in view, view[-400:]
        assert "Active 1" in view, view[-300:]
        active = screen(b"\x01")
        assert "UniqueTask" in active, active[-350:]
        assert "ORBIT_CAPTURE" in screen(b"\x19")
        screen(b"\x10")
        resize(master, (23, 65))
        screen()
        screen(b"\x1b")
        assert tm("list-clients", "-F", "#{client_name} #{session_name}") == before
        resize(master, (35, 170))
        screen()
        screen(b"\x1bOQ", 1.2)
        screen(b"workUniqueTask")
        screen(b"\r")
        after = tm("list-clients", "-F", "#{client_name} #{session_name}")
        assert after == before.replace(" home", " work"), after
        assert tm("display-message", "-pt", "work:", "#{pane_id}") == pane
        tm("set-option", "-put", pane, "@agent_pane_owner")
        empty = screen(b"\x1bOR", 1.3)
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

            mark("input", "approve")
            pending = screen(b"\x1bOR", 1.2)
            assert "Pending 1" in pending and "approve" in pending, pending[-400:]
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
            ack = screen(b"\x07", 1.5)
            assert not option("attention"), ack[-400:]
            screen(b"\x1b[Z")
            recent = screen(b"\x1b[Z")
            assert "Cleared" in recent and "replacement" in recent, recent[-400:]
            screen(b"\x1b")
            print("Replacement, snooze, resume, acknowledgement and Recent passed")
    finally:
        tm("kill-server")
