#!/usr/bin/env python3
"""Run the original DOS release under DOSBox with the debugger.

The binary is the ground truth of this port, and this tool makes the
binary observable: it runs the release, and it can

  * dump the debugger log, which records every file the game opens,
    every video mode it sets and every interrupt it takes;
  * take screenshots of the real frame buffer at given moments;
  * break on an address and dump the registers and the memory.

The debugger is the build of DOSBox that carries it: the ordinary
`dosbox` package of Debian is built without C_DEBUG, and the string
"press alt-Pause to enter the debugger" that it carries is a leftover
of a build that has no debugger at all.

Usage:

    run.py --exe koei.com --shot /tmp/a.png --shot /tmp/b.png
    run.py --exe koei.com --log /tmp/run.log --seconds 60
    run.py --exe koei.com --break 1E5F:0000 --dump ds:si --count 20

The release must be mounted from a directory that holds the original
files; the tool copies nothing and writes nothing into it.
"""
import argparse
import os
import pty
import select
import struct
import subprocess
import sys
import time
import zlib

DEBUG_BIN = "/tmp/deb/extracted/usr/bin/dosbox-debug"


def find_debug_binary():
    """Return the path of a DOSBox build that carries the debugger."""
    for path in (DEBUG_BIN, "/usr/bin/dosbox-debug"):
        if os.path.exists(path):
            return path
    return None


def xwd_to_png(xwd_path, png_path):
    """Convert an XWD dump of the root window into a PNG."""
    d = open(xwd_path, "rb").read()
    hs = struct.unpack_from(">I", d, 0)[0]
    v = struct.unpack_from(">25I", d, 0)
    w, h, bpp, bpl, ncolors = v[4], v[5], v[11], v[12], v[19]
    pix = hs + ncolors * 12
    rows = []
    for y in range(h):
        base = pix + y * bpl
        row = bytearray()
        for x in range(w):
            p = base + x * (bpp // 8)
            row += bytes((d[p + 2], d[p + 1], d[p]))
        rows.append(b"\x00" + bytes(row))
    raw = b"".join(rows)

    def chunk(tag, body):
        c = tag + body
        return (struct.pack(">I", len(body)) + c +
                struct.pack(">I", zlib.crc32(c) & 0xFFFFFFFF))

    out = b"\x89PNG\r\n\x1a\n"
    out += chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0))
    out += chunk(b"IDAT", zlib.compress(raw, 6))
    out += chunk(b"IEND", b"")
    open(png_path, "wb").write(out)


class Session:
    """A DOSBox debugger session on a virtual display."""

    def __init__(self, raw_dir, display, cycles=2000):
        self.display = display
        self.raw_dir = raw_dir
        self.cycles = cycles
        self.xv = None
        self.fd = None
        self.out = []

    def start(self, exe):
        self.xv = subprocess.Popen(
            ["Xvfb", self.display, "-screen", "0", "1024x768x24"],
            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        time.sleep(1.5)
        conf = "/tmp/dosrun.conf"
        with open(conf, "w") as f:
            f.write("[sdl]\noutput=surface\nautolock=false\n"
                    "[render]\nframeskip=0\n"
                    "[cpu]\ncore=normal\ncycles=%d\n"
                    "[mixer]\nnosound=true\n"
                    "[dosbox]\nmachine=svga_s3\nmemsize=16\n"
                    "SHELL_STARTUP_DEBUG=true\n" % self.cycles)
        pid, self.fd = pty.fork()
        if pid == 0:
            os.environ["DISPLAY"] = self.display
            os.environ["SDL_VIDEODRIVER"] = "x11"
            os.environ["TERM"] = "xterm"
            os.execv(find_debug_binary(),
                     ["dosbox-debug", "-conf", conf,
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

    def send(self, command, wait=1.0):
        os.write(self.fd, (command + "\n").encode())
        self.pump(wait)

    def shot(self, png_path):
        xwd = "/tmp/dosrun.xwd"
        subprocess.run(["xwd", "-root", "-display", self.display, "-silent"],
                       stdout=open(xwd, "wb"), stderr=subprocess.DEVNULL)
        xwd_to_png(xwd, png_path)

    def stop(self):
        try:
            os.write(self.fd, b"quit\n")
            self.pump(1.0)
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
    ap.add_argument("--display", default=":90")
    ap.add_argument("--cycles", type=int, default=2000)
    ap.add_argument("--seconds", type=float, default=30.0)
    ap.add_argument("--shot", action="append", default=[])
    ap.add_argument("--shot-every", type=float, default=0.0)
    ap.add_argument("--log", default="")
    ap.add_argument("--break", dest="brk", action="append", default=[])
    ap.add_argument("--dump", action="append", default=[])
    ap.add_argument("--count", type=int, default=1)
    args = ap.parse_args()

    if not find_debug_binary():
        print("no DOSBox build with the debugger; fetch dosbox-debug with\n"
              "  apt-get download dosbox-debug && dpkg-deb -x "
              "dosbox-debug_*.deb /tmp/deb", file=sys.stderr)
        return 2

    s = Session(args.raw, args.display, args.cycles)
    s.start(args.exe)
    for b in args.brk:
        s.send("break %s" % b, 0.8)
    if args.brk:
        s.send("c", 1.0)
        for _ in range(args.count):
            s.send("r", 0.5)
            for d in args.dump:
                s.send("d %s" % d, 0.5)
            s.send("c", 1.0)
    elif args.shot:
        gap = args.shot_every or (args.seconds / max(1, len(args.shot)))
        for path in args.shot:
            s.pump(gap)
            s.shot(path)
            print("wrote", path)
    else:
        s.pump(args.seconds)
    s.stop()
    if args.log:
        open(args.log, "wb").write(s.log())
        print("wrote", args.log, len(s.log()), "bytes")
    return 0


if __name__ == "__main__":
    sys.exit(main())
