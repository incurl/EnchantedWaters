#!/usr/bin/env python3
"""The disassembler of the Turbo Pascal executable of the release.

The program is an MZ executable whose load module holds the units of the
program. The segments of the units are given by the relocation table, and
the offsets of the instructions are the offsets inside a unit.

The units interleave code and data, so a linear disassembly from the start
of a unit does not work: search for the byte pattern of the instruction
that you expect, and disassemble at that offset.

    disasm.py --exe=MAIN.EXE 0x1E5F 0x46BA 0x60

The first argument is the segment in hexadecimal, the second the offset in
hexadecimal and the third the length in hexadecimal.
"""

import argparse
import collections
import struct
import sys

import capstone


def segments(data):
    """Returns the segments of the load module and their sizes.

    The relocation table holds an entry for every word of the load module
    that holds an address, and the segment of each entry names the unit it
    belongs to. The size of a unit follows from the largest offset of its
    entries.
    """
    header = struct.unpack_from('<H', data, 8)[0] * 16
    count = struct.unpack_from('<H', data, 6)[0]
    # The table of the relocations is at the offset that the header gives
    # at 0x18, and it holds an entry for every word of the load module
    # that holds an address. The segment of each entry names the unit it
    # belongs to, and the size of a unit follows from the largest offset
    # of its entries.
    table = struct.unpack_from('<H', data, 24)[0]
    by_segment = collections.defaultdict(list)
    for i in range(count):
        offset, segment = struct.unpack_from('<HH', data, table + i * 4)
        by_segment[segment].append(offset)
    sizes = {s: ((max(o) + 16) // 16) * 16 for s, o in by_segment.items()}
    bases = {s: header + s * 16 for s in by_segment}
    return bases, sizes


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--exe', required=True, help='the MAIN.EXE of the release')
    ap.add_argument('segment', help='the segment, in hexadecimal')
    ap.add_argument('offset', help='the offset in the segment, in hexadecimal')
    ap.add_argument('length', nargs='?', default='0x60', help='the length to show')
    args = ap.parse_args()

    data = open(args.exe, 'rb').read()
    bases, sizes = segments(data)

    segment = int(args.segment, 0)
    offset = int(args.offset, 0)
    length = int(args.length, 0)
    if segment not in bases:
        print('the segment %s is not in the file' % args.segment, file=sys.stderr)
        print('the segments are %s' % ', '.join(hex(s) for s in sorted(bases)),
              file=sys.stderr)
        return 1

    base = bases[segment]
    md = capstone.Cs(capstone.CS_ARCH_X86, capstone.CS_MODE_16)
    for ins in md.disasm(data[base + offset:base + offset + length], offset):
        print('  %04x  %-16s %s %s' % (ins.address, ins.bytes.hex(),
                                        ins.mnemonic, ins.op_str))
    return 0


if __name__ == '__main__':
    sys.exit(main())
