"""Run after go build. Exercise the external UI without touching a real server."""
import fcntl
import os
from pathlib import Path
import pty
import re
import select
import shutil
import struct
import subprocess
import tempfile
import termios
import time

binary = Path(__file__).resolve().with_name("tmux-orbit")


def tm(*args):
    return subprocess.check_output(["tmux", *args], env=env, text=True).strip()


def terminal(*args):
    pid, fd = pty.fork()
    if not pid:
        fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", 34, 165, 0, 0))
        os.execvpe(args[0], args, env)
    return pid, fd


def screen(fd, keys=b"", delay=1):
    if keys:
        os.write(fd, keys)
    end = time.monotonic() + delay
    out = b""
    while select.select([fd], [], [], max(0, end - time.monotonic()))[0]:
        try:
            buf = os.read(fd, 65536)
        except OSError:
            break
        if not buf:
            break
        out += buf
        if time.monotonic() >= end:
            break
    return re.sub(rb"\x1b\[[0-9;?]*[A-Za-z]", b"", out).decode(errors="ignore")


def close(ui):
    pid, fd = ui
    screen(fd, b"\x03", .5)
    os.close(fd)
    assert os.waitpid(pid, 0)[1] == 0


with tempfile.TemporaryDirectory() as tmp:
    env = dict(os.environ, HOME=tmp, ORBIT_AUTO_LINK="1", TMUX_TMPDIR=tmp, TERM="xterm-256color",
               TERM_PROGRAM="orbit-fixture", ORBIT_STATIC="1")
    env.pop("TMUX", None)
    env.pop("TMUX_PANE", None)
    tm("-f", "/dev/null", "new-session", "-ds", "alpha", "-c", tmp, "sleep 90")
    try:
        tm("new-session", "-ds", "beta", "-c", tmp, "sleep 90")
        tm("new-session", "-ds", "gamma", "-c", tmp, "sleep 90")
        first = terminal("tmux", "attach", "-t", "alpha")
        screen(first[1])
        name = tm("list-clients", "-F", "#{client_name}")
        assert name
        # Exclude any existing orbit command while testing a fresh install.
        Path(tmp, "tmux").symlink_to(shutil.which("tmux"))
        path = env["PATH"]
        env["PATH"] = tmp
        ui = terminal(str(binary), "--workspace")
        env["PATH"] = path
        assert "beta" in screen(ui[1], delay=1.5)
        command = Path(tmp, ".local/bin/orbit")
        assert command.is_symlink() and command.samefile(binary)
        screen(ui[1], b"beta")
        screen(ui[1], b"\r")
        assert tm("list-clients", "-F", "#{session_name}") == "beta"
        screen(ui[1], b"\x1b[15~")
        assert tm("list-clients", "-F", "#{session_name}") == "alpha"
        close(ui)
        second = terminal("tmux", "attach", "-t", "gamma")
        screen(second[1])
        refusal = subprocess.run([binary], env=env, capture_output=True, text=True)
        assert refusal.returncode and "--client" in refusal.stderr
        ui = terminal(str(command), "--dashboard", "--workspace", "--client", name)
        screen(ui[1], delay=1.5)
        screen(ui[1], b"beta")
        screen(ui[1], b"\r")
        assert sorted(tm("list-clients", "-F", "#{session_name}").splitlines()) == ["beta", "gamma"]
        close(ui)
        tm("set-option", "-g", "@tmux_attention_tab_icon", "1")
        provider = Path(tmp, "fixture")
        provider.write_text("#!/bin/sh\necho '[]'\n")
        provider.chmod(0o700)
        tm("set-option", "-g", "@orbit-pr-provider", "custom")
        tm("set-option", "-g", "@orbit-pr-command", str(provider))
        for view, label in [("agents", "Search agents"), ("prs", "Search PRs"), ("cleanup", "Search cleanup")]:
            ui = terminal(str(binary), "--client", name, "--" + view)
            out = screen(ui[1], delay=1.5)
            assert label in out, (view, out[:350])
            close(ui)
        print("External dashboard, Enter, F5, client isolation and direct views passed")
    finally:
        tm("kill-server")
