# The disassembler of the executable of the release

`disasm.py` reads `MAIN.EXE` of the original release and shows the
instructions at an offset of a unit of the program.

The program is a Turbo Pascal MZ executable. Its load module holds the units
of the program, and the relocation table names them: the segment of an entry
is the unit it belongs to, and the size of a unit follows from the largest
offset of its entries.

The units interleave code and data, so a linear disassembly from the start
of a unit does not work: it stops at the first byte of the data. Search for
the byte pattern of the instruction that you expect, and disassemble at
that offset.

## The use

    python3 disasm.py --exe=MAIN.EXE 0x1E5F 0x46BA 0x40

The first argument is the segment in hexadecimal, the second the offset in
hexadecimal and the third the length in hexadecimal.

The program needs the `capstone` module, which is the disassembler of the
x86 code that it uses.

## The segments

The segment numbers of the disassembly are hexadecimal, and the table of
`docs/executable-notes.md` gives them in decimal. The two numberings are
side by side in that document.

| Decimal | Hexadecimal | Contents                        |
| ------- | ----------- | ------------------------------- |
| 0       | 0x0000      | the start-up and the main program |
| 4036    | 0x0FC4      | the map, the wind and the sailing |
| 7775    | 0x1E5F      | the user interface              |
| 11775   | 0x2DFF      | the runtime library and constants |
| 13915   | 0x365B      | the global data segment         |
| 16954   | 0x423A      | a last, short unit              |
