# Work log: the world map of the release

This is the running log of the work that follows `docs/worldmap-handoff.md`.
It is written as the work happens, so that a session that ends without a
warning leaves a record of what was tried, what was proved and what failed.

The rule of the repository is that a claim goes into the notes only when the
evidence supports it, and this log keeps the same discipline: a line under
**Proved** is a fact that a reader can check, and a line under **Failed** is
a path that has been walked and found to be a dead end, so that it is not
walked again.

## The state at the start of this session

- The working tree was clean. The handoff said the work of the session was
  uncommitted, but commit `e8736e5` "Decode the world map of the release"
  and `3b47e48` already hold it, together with the `zz_` scratch tests.
- The release is on the machine at `/home/peter/Downloads/Uncharted2`, with
  `MAIN.EXE` of 293,537 bytes and `WORLDMAP.LZW` of 48,248 bytes.
- The tools of the last session survived in `/tmp`: `/tmp/uz.py` the
  disassembler, `/tmp/ls.py` the LS11 decoder and `/tmp/disenv` the virtual
  environment with `capstone` in it. They are still lost on a reboot, so
  they are to be moved into `tools/` of this repository.

## The question that this session has to answer

The release's own arithmetic gives a row of the decoded buffer a stride of
36 bytes, but the picture of the world only comes out right with a stride
of 24 and the three patches of a record as the quadrants of a cell of
twenty four pixels. The two cannot both be true.

The handoff names the way to settle it: the consumer of the decoder at the
offset 0x496F of segment 7775, and the wrapper at 0x4909. The consumer
copies the decoded buffer to the screen and so knows the true width of the
buffer.

## The steps, and where they stand

| # | The step | The state |
| - | -------- | -------- |
| 1 | Settle the geometry of a cell from the consumer at 0x496F | done |
| 2 | Write the strong validation test of the 130 ports | done |
| 3 | Export `worldmap.png` and wire it into the importer | pending |
| 4 | Replace the guessed `world_terrain.csv` with the real coastline | pending |
| 5 | Correct `docs/executable-notes.md` and `docs/session-handoff.md` | pending |
| 6 | Build, vet, test, format, validate, screenshot, commit | pending |

## The geometry of a cell, from the decoder at 0x46BA

The consumer at 0x496F was the wrong place to look: it is not the consumer of
the world map at all. The decoder of the map is the routine at 0x46BA of
segment 7775, and the disassembly of it settles the geometry outright.

The routine decodes **one three by three block of cells** into a buffer of
thirty six by thirty six bytes, and each byte of that buffer is one pixel of
a cell. The arithmetic of the routine is:

    the group g and the sub-record k of it go to

        base + (g * 36 + k) * 12

    and each row of the twelve rows of a patch advances the destination by

        12 (the row that was written) + 0x18 (the instruction at 0x47D4)
        = 36 bytes

So the buffer has a row stride of thirty six bytes, and the three
sub-records of a group fill the three quarters of one of the twelve rows of
the buffer. The three groups of a block are the three rows of twelve rows of
the buffer, and the three sub-records of a group are the three cells of one
row of cells.

The block therefore holds nine cells of twelve by twelve bytes, and the map
is three strips of thirty columns and forty five rows of cells, that is
ninety by forty five cells of the whole world. The picture of the world is
2160 by 1080 pixels, so a cell is twenty four by twenty four pixels and the
twelve by twelve bytes of a cell are **doubled in both directions** when
they are drawn.

The doubling is proved by the consumer at 0x496F, which reads the buffer one
byte at a time and writes each byte as a two by two block: the two bytes at
`[si]` and `[si + 1]`, and the same two bytes again at `[si + 0x60]` and
`[si + 0x61]`.

### What this does to the old decoder

The old code in `pkg/importer/worldmap.go` reads three sub-records into the
three quadrants of a cell of twenty four by twenty four bytes. That is
wrong in every particular:

- a cell is **one** sub-record of twelve by twelve bytes, and not three;
- the three sub-records of a record are three **consecutive cells of a
  row**, and not three quadrants of one cell;
- the map is not built from a cell of twenty four bytes, but from a cell of
  twelve bytes that is doubled when it is drawn.

The old code nevertheless produced a recognisable world map, because the
records of a strip are contiguous and the old code laid the three patches of
a record side by side in a row of twenty four pixels, which is the same
arrangement the release uses, only at the wrong scale and with the wrong
number of cells.

### The record holds exactly one sub-record

Each record of the table holds exactly one sub-record, and the length of a
record is one byte, or one control byte plus eighteen mask bytes plus one
literal for every set bit of the mask.

The table of a strip has 1350 entries and the map has 4050 cells, and three
strips of 1350 cells are the 4050 cells of the map. So the table has one
entry for every cell of the map, and the offset of a cell is the offset of
its record relative to the end of the table.

### The check of the record structure

Walking the stream of the records of all three strips, starting at the
offset of a cell in the table and stepping over the control byte, the
eighteen mask bytes and the literals that the mask calls for, ends **exactly
at the offset of the next cell in the table**, for

    4050 cells out of 4050

There is not one exception. That is the whole proof that a cell is one
sub-record and that the table is a table of cells.

A walk that starts at a cell and steps over *three* sub-records ends
nowhere near the next entry of the table, so the reading of the old code,
in which a record holds three patches, is disproved by the data and not
only by the disassembly.

### The proof: the map carries a marker on every port

The picture of the release is not only a coastline: it also draws a **port
marker** on every one of the hundred and thirty ports, and the markers are
what settles the geometry.

In the decoded map of 1080 by 540 pixels (the cell space, before the
doubling) there are exactly

    100 pixels of colour 0x10
     30 pixels of colour 0x12

that is, exactly one marker pixel for each of the hundred and thirty ports.
The picture of the release doubles the map in both directions, so a marker
becomes a two by two block of four pixels in the picture of 2160 by 1080
pixels, and the four hundred of the colour 0x10 and the hundred and twenty
of the colour 0x12 of the earlier count are the same hundred and thirty
markers.

The proof is stronger than the count. The ports of
`assets/config/original_ports.csv` have their coordinates in the space of
the picture of 2160 by 1080 pixels, and the colour of the pixel **at** each
one of those coordinates is

    colour 0x10 at 100 of the ports
    colour 0x12 at 30 of the ports

that is, every single one of the hundred and thirty ports lands on a
marker, and on no other colour of the whole picture. The chance of that by
accident is nil.

The test `TestWorldMapPortsOnMarkers` of `pkg/importer/worldmap_test.go`
proves it in both directions: every port lands on a marker, and the map
holds no marker that is not a port. The map holds a hundred and thirty
markers and the file of the ports holds a hundred and thirty ports.

The two colours are the two kinds of the marker of the release. What
separates them is **not** the fourth column of the ports file: the colour
0x12 appears with the `raw_19` value 6 and with nothing else, while the
colour 0x10 appears with twenty different values of it. The claim that the
column decides the colour was wrong, and it is withdrawn.

What the two colours do mark is this. The thirty ports of the colour 0x12
are the ones of the far side of the world and of the ends of the routes:
Hekla, Narvik, Cape Town, Belgrade, Dikson, Tiksi, Korf, Ezo, Guam,
Moresby, Suva, Tahiti, Nome, Juneau, Churchill, Callao, Montevideo, and
the rest. The hundred of the colour 0x10 are the ports of the old world
and of the middle of the routes: Lisbon, Seville, Istanbul, Alexandria,
Cairo, Goa, Malacca, Nagasaki, and the rest.

The thirty are exactly the **last thirty rows** of
`assets/config/original_ports.csv`, and the hundred are the first hundred.
The split is therefore a property of the order of the ports, not of the
ports themselves: the release draws the ports of its own table in one
colour up to the hundredth and in another colour after it. The colour of a
marker carries no geography, and the ports file must not be read as if it
did.

### The distance test, as a second proof

The distance from a port to the nearest pixel of the other kind of ground,
in the halved space, has a median of **one** pixel and a maximum of
eighteen, and it is never more than one pixel for a hundred and eighteen of
the hundred and thirty ports. In the full space the median is six. A
correct decode puts a port on the coast; a wrong one scatters them.

### The failure that this session started with

The old code was right about the mask of eighteen bytes and about the base
patterns at `DS:0xB014`, and it was right that a record holds a variable
number of sub-records, but the variable number was the number of **cells**
in the record and not the number of patches in a cell.
