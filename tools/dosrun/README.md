# Running the original release

The binary is the ground truth of this port, and this tool makes the
binary observable. It runs the English DOS release under DOSBox and

- dumps the debugger log, which records every file the game opens, every
  video mode it sets and every interrupt it takes;
- takes screenshots of the real frame buffer;
- breaks on an address and dumps the registers and the memory.

## The build of DOSBox

The `dosbox` package of Debian is built **without** the debugger. It
carries the string "press alt-Pause to enter the debugger", which is a
leftover of a build that has no debugger at all: the binary holds none of
the strings of the debugger (`BPS`, `breakpoint`, `BPM`).

The `dosbox-debug` package carries the debugger. No root is needed:

    apt-get download dosbox-debug
    dpkg-deb -x dosbox-debug_*.deb /tmp/deb

## The launch chain

`MAIN.EXE` cannot be started on its own. The release has a launcher and
two drivers, and `MAIN.EXE` calls `int 0x66` with `ax = 0xF100` and
`ax = 0xF101`, which is the interface of the sound driver:

    koei.com  ->  FMDRV.COM   the OPL-II sound driver, owns int 0x66
              ->  OPEN.EXE    the opening, reads OPGRAPH.LZW
              ->  MAIN.EXE    the game

Starting `MAIN.EXE` directly gives an endless
`CPU:Illegal Unhandled Interrupt Called 66`, because no handler is
installed for `int 0x66`.

## The debugger

The debugger reads its commands from the terminal, so the tool runs
DOSBox on a virtual display with a pseudo terminal. The keys go to the
emulated keyboard through Xlib, because the terminal belongs to the
debugger.

    python3 tools/dosrun/run.py --exe koei.com --shot /tmp/a.png
    python3 tools/dosrun/run.py --exe koei.com --log /tmp/run.log

## What the log records

The log pane of the debugger records the calls of the DOS kernel, and
the file opens are the ones that matter here. The order in which the
release opens its files when a new game starts is:

    KAO.LZW, MESSAGE.DAT, MESSAGE2.DAT, MENU.DAT, DATA1.LZW,
    D2.MML, GRAPH2.DAT, KOUKAI2.DAT

Note what is **not** in the list: `PORTMAP.LZW` and `PORTCHIP.LZW` are
never opened by a new game, so the town is not drawn from the grids of
the maps of the ports.
