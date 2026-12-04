#!/usr/bin/env python3
"""Drive the DOSBox debugger of the original release.

The debugger of DOSBox reads its commands from the terminal, and it only
reads them when the emulated CPU is stopped. The keys of the emulated
keyboard go through Xlib, because the terminal belongs to the debugger.

The sequence that works is:

1. let the release run until the moment of interest;
2. move the pointer over the DOSBox window and click, so that the window
   takes the focus;
3. send Alt+Pause, which makes the debugger take over the screen and the
   keyboard;
4. write the commands to the terminal.

Without the click the window does not have the focus and Alt+Pause is
lost. Without Alt+Pause the commands go to the DOS shell, which the log
records as `EXEC:Parsing command line: BPINT 21`.

Usage:

    python3 tools/dosrun/debug.py --after 35 --cmd "BPINT 21" --cmd "C"
"""
import argparse
import ctypes
import os
import pty
import select
import subprocess
import sys
import time

DEBUG_BIN = "/tmp/deb/extracted/usr/bin/dosbox-debug"


class Debugger:
    """A DOSBox debugger session on a virtual display."""

    def __init__(self, raw_dir, display, cycles=6000):
        self.raw_dir = raw_dir
        self.display = display
        self.cycles = cycles
        self.fd = None
        self.xv = None
        self.out = []
        self._x11 = ctypes.CDLL("libX11.so.6")
        self._xtst = ctypes.CDLL("libXtst.so.6")
        self._x11.XOpenDisplay.restype = ctypes.c_void_p
        self._x11.XOpenDisplay.argtypes = [ctypes.c_char_p]
        self._x11.XStringToKeysym.restype = ctypes.c_ulong
        self._x11.XStringToKeysym.argtypes = [ctypes.c_char_p]
        self._x11.XKeysymToKeycode.restype = ctypes.c_ubyte
        self._x11.XKeysymToKeycode.argtypes = [ctypes.c_void_p, ctypes.c_ulong]
        self._x11.XDefaultRootWindow.restype = ctypes.c_ulong
        self._x11.XDefaultRootWindow.argtypes = [ctypes.c_void_p]
        self._x11.XWarpPointer.argtypes = [
            ctypes.c_void_p, ctypes.c_ulong, ctypes.c_ulong, ctypes.c_int,
            ctypes.c_int, ctypes.c_uint, ctypes.c_uint, ctypes.c_int,
            ctypes.c_int]
        self._x11.XFlush.argtypes = [ctypes.c_void_p]
        self._xtst.XTestFakeKeyEvent.argtypes = [
            ctypes.c_void_p, ctypes.c_uint, ctypes.c_int, ctypes.c_ulong]
        self._xtst.XTestFakeButtonEvent.argtypes = [
            ctypes.c_void_p, ctypes.c_uint, ctypes.c_int, ctypes.c_ulong]
        # The display is opened after Xvfb has started: XOpenDisplay on a
        # display that does not exist yet crashes the process.
        self.dpy = None
        self.root = None

    def open_display(self):
        self.dpy = self._x11.XOpenDisplay(self.display.encode())
        if not self.dpy:
            raise RuntimeError("cannot open the display %s" % self.display)
        self.root = self._x11.XDefaultRootWindow(self.dpy)

    def start(self, exe):
        self.xv = subprocess.Popen(
            ["Xvfb", self.display, "-screen", "0", "1024x768x24"],
            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        time.sleep(1.5)
        conf = "/tmp/dosrun-debug.conf"
        with open(conf, "w") as f:
            f.write("[sdl]\noutput=surface\nautolock=false\n"
                    "[render]\nframeskip=0\n"
                    "[cpu]\ncore=normal\ncycles=%d\n"
                    "[mixer]\nnosound=true\n"
                    "[dosbox]\nmachine=svga_s3\nmemsize=16\n" % self.cycles)
        self.open_display()
        pid, self.fd = pty.fork()
        if pid == 0:
            os.environ["DISPLAY"] = self.display
            os.environ["SDL_VIDEODRIVER"] = "x11"
            os.environ["TERM"] = "xterm"
            os.execv(DEBUG_BIN, ["dosbox-debug", "-conf", conf,
                                 "-c", "mount c %s" % self.raw_dir,
                                 "-c", "c:", "-c", exe])
        self.pump(5.0)

    def pump(self, seconds):
        end = time.time() + seconds
        while time.time() < end:
            r, _, _ = select.select([self.fd], [], [], 0.2)
            if r:
                try:
                    d = os.read(self.fd, 1 << 20)
                except OSError:
                    return
                if not d:
                    return
                self.out.append(d)

    def keycode(self, name):
        return self._x11.XKeysymToKeycode(
            self.dpy, self._x11.XStringToKeysym(name.encode()))

    def key(self, name, down):
        self._xtst.XTestFakeKeyEvent(self.dpy, self.keycode(name), down, 0)
        self._x11.XFlush(self.dpy)
        time.sleep(0.08)

    def button(self, down):
        self._xtst.XTestFakeButtonEvent(self.dpy, 1, down, 0)
        self._x11.XFlush(self.dpy)
        time.sleep(0.05)

    def enter(self):
        """Take the focus and give the debugger the keyboard."""
        self._x11.XWarpPointer(self.dpy, 0, self.root, 0, 0, 0, 0, 500, 380)
        self._x11.XFlush(self.dpy)
        time.sleep(0.4)
        self.button(1)
        self.button(0)
        time.sleep(0.4)
        self.key("Alt_L", 1)
        self.key("Pause", 1)
        self.key("Pause", 0)
        self.key("Alt_L", 0)
        self.pump(2.5)

    def send(self, command, wait=1.5):
        """Write a command to the debugger through the terminal."""
        os.write(self.fd, (command + "\n").encode())
        self.pump(wait)

    def stop(self):
        try:
            os.close(self.fd)
        except OSError:
            pass
        if self.xv:
            self.xv.terminate()

    def log(self):
        return b"".join(self.out)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--raw", default="/home/peter/Downloads/Uncharted2")
    ap.add_argument("--exe", default="koei.com")
    ap.add_argument("--display", default=":110")
    ap.add_argument("--cycles", type=int, default=6000)
    ap.add_argument("--after", type=float, default=30.0,
                    help="seconds to let the release run first")
    ap.add_argument("--cmd", action="append", default=[])
    ap.add_argument("--wait", type=float, default=1.5)
    ap.add_argument("--log", default="")
    args = ap.parse_args()

    if not os.path.exists(DEBUG_BIN):
        print("no DOSBox build with the debugger at %s" % DEBUG_BIN,
              file=sys.stderr)
        return 2

    d = Debugger(args.raw, args.display, args.cycles)
    d.start(args.exe)
    d.pump(args.after)
    d.enter()
    for c in args.cmd:
        d.send(c, args.wait)
    # The log is written before the session is torn down, because the
    # teardown closes the pseudo terminal and the log lives in it.
    data = d.log()
    if args.log:
        with open(args.log, "wb") as f:
            f.write(data)
        print("wrote", args.log, len(data), "bytes")
    d.stop()
    return 0


if __name__ == "__main__":
    sys.exit(main())
