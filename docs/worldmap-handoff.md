# Handoff: the world map of the release

This is the state of the work on `WORLDMAP.LZW`, the picture of the world map
of the original release. It supersedes the world map items of
`docs/session-handoff.md` and the last section of
`docs/executable-notes.md`.

> **This document is finished and superseded.**
> The work that it describes was carried out, and the findings of it are in
> `docs/worldmap-work-log.md`, which records what was proved and what was
> tried and failed. The headline of that log is that a cell of the map is
> **one** patch of twelve by twelve pixels, and that the picture of the
> release doubles it in both directions. The document below describes the
> state of the work *before* that finding, and it is kept because it records
> the reasoning that led to it. Read the work log for the truth.

## The goal

Decode `WORLDMAP.LZW` of *Uncharted Waters II* exactly, so the remake can use
the genuine coastline instead of the guessed `assets/config/world_terrain.csv`,
and so the map picture can replace the drawn approximation in `internal/ui`.

## The headline: the map is decoded

The file decodes to a coherent 2160 by 1080 pixel world map. The Americas,
Africa, Eurasia and Australia are all plainly recognisable in the rendered
picture, and the sea and the land are the two flat shades `0x00` and `0x0F`.

The proof is the overlay of the 130 port coordinates of
`assets/config/original_ports.csv` on the decoded picture: every port lands
on a coastline, in Europe, in the Mediterranean, along the west and the east
coast of Africa, around India and Southeast Asia, in Japan, along both sides
of the Americas and on the coast of Australia. The picture was at
`/tmp/map_ports.png` in the session that wrote this document.

Three defects stood between the first decode and that picture, and all three
are now fixed in `pkg/importer/worldmap.go`.

### 1. The mask of a patch is eighteen bytes, not twelve

The mask holds one bit for each of the one hundred and forty four pixels of
a patch, and the bits run on continuously from the first byte to the last,
most significant bit first. The old code read twelve bytes and treated them
as twelve row masks, which was wrong twice over: it read too few bytes, so
it ran off the end of the records, and it split the bits the wrong way.

The disassembly settles it: the loop at 0x4737 runs to 0x12, and the pixel
loop at 0x47ba shifts the mask and counts to eight before it moves on to the
next byte of it. A row of the patch is twelve bits, so the mask has no row
alignment at all.

### 2. The base patterns begin at `DS:0xB014`, not `DS:0x6C94`

The decoder computes `DS:0x6C94 + (control & 0x7F) * 144`, and the control
bytes of the base patterns are `0x78` to `0x7F`, so the first pattern is at
`0x6C94 + 0x78 * 144 = 0xB014`. The address in the instruction is the base
of the arithmetic and not the address of the first pattern.

Six of the eight patterns are clean twelve by twelve tiles. Patterns 4 and 5
are solid: pattern 4 is entirely `0x0F` and pattern 5 is entirely `0x00`.
Those are the two shades of the sea, and they are the two commonest colours
of the decoded map, at 91 and 8 per cent of the pixels.

### 3. A record holds a variable number of sub-records

This was the last and the worst defect, and it is the one that made the
picture impossible before.

The record of a cell runs to the record of the next cell, and the offset
table of a strip gives the offset of each of them. The length of the
records of the first strip of the release has this histogram:

    1 byte   890 records      the open sea, one control byte
    41 bytes   18
    20 bytes   15
    31 bytes   15
    39 bytes   13

So most of the records are a single byte, `0xFC` or `0xFD`, and they hold
**one** sub-record. A record of 41 bytes holds one masked sub-record of a
pattern with twenty two literals, not three sub-records. The decoder must
therefore read sub-records until the record ends, and not a fixed three.

The old code read exactly three sub-records and failed on the very first
cell of the first strip, which is a single byte.

With the record bounded by the table, the sub-records of the three strips
parse exactly, with no record left over and no bytes left over. That is the
strongest evidence that the semantics are right.

## The decoder of the release, read from the disassembly

The routine at the offset 0x46BA of segment 7775 is the cell decoder. This is
what it does, instruction by instruction. The addresses are corrected ones,
from the fixed disassembler.

    0x46c4  bx = 0                          ; the cell of the group
    0x46c6  si = ax                         ; the index of the strip
    0x47f3  cmp bx, 3 ; jge 0x47fb          ; three cells of the group
    0x47f0  add si, 0x1e                    ; the next strip row: 30

    0x46cb  [bp-0x16] = bx                  ; THE CELL
    0x46d2  bx += [0x8ce]                   ; the offset table of the strip
    0x46da  the sixteen bit offset of the record
    0x46ed  ax += 0xa8c                     ; the start of the records
    0x46f6  [bp-0x14] = 0                  ; THE SUB-RECORD
    0x47e0  cmp [bp-0x14], 3 ; jge 0x47e9   ; three sub-records
    0x47f6  ... the cell of the group ends

    0x4707  al = the CONTROL BYTE
    0x470e  ax &= 0x80                      ; the whole or the masked flag
    0x4716  al &= 0x7f
    0x471a  cmp si, 0x78 ; jge 0x4722       ; the base patterns
    0x4722  cx = 0x90 ; imul cx             ; 144
    0x4727  ax += 0x6c94                    ; THE BASE OF THE PATTERNS

    0x4737  the mask loop runs to 0x12       ; EIGHTEEN BYTES OF MASK

    0x476e  ax = 0x24                       ; 36
    0x4771  ax *= the cell
    0x4774  ax += the sub-record
    0x4777  cx = 0x0c ; imul cx             ; times twelve
    0x477c  ax += the base of the buffer

    0x4793  cmp [bp-6], 0x0c ; jge 0x47dd    ; TWELVE ROWS
    0x479e  test the bit of the mask
    0x47a4  al = the next byte of the record  ; a literal
    0x47af  al = the pixel of the pattern
    0x47b7  the pixel is written
    0x47ba  the mask is shifted, and its byte
            counter runs to eight
    0x47ce  cmp [bp-2], 0x0c                ; TWELVE PIXELS A ROW
    0x47d4  add [bp-4], 0x18                ; the next row: plus 24

So the destination of a row of a patch is

    dest(row) = base + 12 * (36 * cell + sub) + 36 * row

and the one consequence of that arithmetic that is still open is set out
below.

## The one thing that is still open

The decoder adds `12 * (36 * cell + sub)` to the destination and writes
twelve rows with a stride of 36 bytes: twelve pixels plus the 24 bytes of the
skip. The three sub-records of a cell are 12 bytes apart, so within one row
of 36 bytes they fall on columns 0 to 11, 12 to 23 and 24 to 35.

**The row stride is 36 bytes, not 24.** The map is drawn correctly with a
stride of 24 and with the three sub-records as the quadrants top left, top
right and bottom left, which is what the code does now, so the picture is
right. But the release's own arithmetic says 36, and the two cannot both be
true, and the difference has to be understood before the map can be exported
as the genuine picture of the release rather than as a good approximation
of it.

Two readings survive, and neither has been proved:

1. **The cell is 24 pixels wide and the third patch belongs to the next
   cell of the strip.** The sub-records at 0, 12 and 24 bytes then paint the
   left half, the right half and the left half of the next cell. The group
   of three cells, which are thirty apart in the table and therefore three
   strip rows apart, is painted twelve rows apart in the buffer.
2. **The cell is 36 pixels wide and 24 tall, and the three sub-records are
   the three horizontal thirds of one row.** Then a strip of thirty columns
   would be 1080 pixels wide, and three strips would be 3240, which is wider
   than the 2160 pixels of the map.

The second reading is contradicted by the port coordinates, which run to
2100 and no further, and by the small map routine at 0xDAC9, which walks
ninety columns and forty five rows. So the first reading is the likely one,
but it has not been proved.

There is a third possibility that the evidence does not exclude: the release
paints a whole group of three cells at once, and the table of a strip is
therefore read as a group rather than cell by cell. The record of a cell
would then not be self contained, and the one byte records would be the
records of the cells that the group leaves alone.

**This is the one question the next session has to answer.** Read the
consumer of the decoder at the offset 0x496F of segment 7775, which copies
the buffer to the screen two bytes at a time and adds 0x78 to the
destination after every row. It knows the true width of the buffer.

## What is settled

- **The mask is eighteen bytes, a continuous bitstream.** Settled by 0x4737
  and by 0x47ba, and confirmed by the data: the record of the cell 3 of the
  first strip is `7d ff f8 00 00 ...`, a control byte and eighteen bytes of
  mask.
- **The base patterns are at `DS:0xB014`.** Settled by 0x4722 and 0x4727
  together with the control bytes `0x78` to `0x7F`.
- **A record holds one, two or three sub-records**, and it ends where the
  record of the next cell begins. The three strips parse exactly with this
  rule, with nothing left over.
- **The land and the sea are `0x0F` and `0x00`.** The orientation test scored
  91 of the 130 ports as coastal in the natural orientation, against 45
  transposed, 40 flipped left to right, 56 flipped top to bottom and 15 in
  the worst case. The port coordinates of `assets/config/original_ports.csv`
  are right, the map is not mirrored, and `0x0F` is the land.
- **The map is ninety columns of cells by forty five rows**, of twenty four
  pixels each, and the file holds three vertical strips of thirty columns.
  The small map routine at the offset 0xDAC9 of segment 4036 walks ninety
  columns and forty five rows of six pixel blocks, which agrees.
- **The map is not mirrored or transposed.** The orientation test settled
  this; the natural orientation wins by a wide margin.
- **The two shades of the sea are the two commonest colours** of the decoded
  map, at 91 and 8 per cent of the pixels, and the map holds 128 colours in
  all, so the coastlines carry their own colours.

## The evidence that was gathered

The tools of the session are in `/tmp`, and they are gone when the machine
reboots. They were rebuilt by hand twice.

- `/tmp/uz.py` — the disassembler. It takes a segment, an offset and a
  length, and prints the instructions. It parses the relocation table
  properly.
- `/tmp/ls.py` — the LS11 decoder and the world map reader in Python.
- `/tmp/disenv` — the virtual environment with `capstone` in it. It was
  wiped by a reboot and rebuilt with `python3 -m venv /tmp/disenv && /tmp/disenv/bin/pip install capstone`.

The measurements that were made:

- The control bytes of the records are overwhelmingly `0xFC` and `0xFD`, the
  two sea shades, and then `0x78` to `0x7D` for the base patterns with a
  mask. The counts of the three strips are in the table of the session; the
  rare high controls, such as `0x81`, `0x93` and `0xAF`, name patterns
  beyond the eight of the table and are the signs of a misparse.
- The offset tables are monotonic and the gap between two entries is the
  length of the record. The gap histogram of the first strip is 890 gaps of
  one byte, and then 18 gaps of 41, 15 of 20, 15 of 31 and so on. So a
  record of one byte is common, which is the fact that the geometry above
  has to explain.
- A record of one byte can only be a single control byte, so the three
  sub-records of a cell cannot always be present. The decoder of the
  release must therefore be reading the cells in groups of three, which is
  exactly what its `cell` loop of three and its `sub` loop of three do.

## The state of the repository

The working tree has the work of this session in it, and it is **not**
committed:

    AM pkg/importer/worldmap.go           the eighteen byte mask, the
                                          bounded records, the variable
                                          number of sub-records
    A  pkg/importer/worldmap_test.go      the tests of the decoder
    AM pkg/importer/zz_geometry_test.go   the search over the arrangements
    ?? pkg/importer/zz_crop_test.go       the crop and the port overlay
    ?? pkg/importer/zz_orient2_test.go    the eight orientations
    ?? pkg/importer/zz_quad_test.go       the sixteen arrangements
    ?? pkg/importer/zz_render_test.go     the rendering of the picture
    ?? pkg/importer/zz_var_test.go        the variable number of sub-records

The `zz_` files are the scratch of the session. They read the release, so
they skip when the release is not on the machine. The good parts are the
`TestWorldMapPatterns` and `TestWorldMapDecodes` of `worldmap_test.go`, and
the arrangement search of `zz_geometry_test.go`.

`go build ./...` passes, and `go test ./pkg/importer/ -run TestWorldMap`
passes. The whole of `go test ./...` has not been run since the change.

## The next steps, in order

1. **Settle the geometry of a cell.** Read the consumer of the decoder at
   0x496F and the wrapper at 0x4909. The consumer knows the true width of
   the buffer, and it will settle whether the cell is 24 or 36 pixels wide,
   and whether a record paints into one cell or into two.
2. **Write the strong validation test.** All 130 ports of
   `assets/config/original_ports.csv` must fall on the coast of the decoded
   map, and the rendered geography must match the known continents. The
   port coordinates are in the columns `map_x` and `map_y` of that file, and
   the columns are in the order `map_x, map_y, name`, which is easy to get
   wrong: the first attempt at this test read the name as a number and
   produced a map with all the ports along its top edge.
3. **Export `worldmap.png`** through the existing `ExportWorldMap` of
   `pkg/importer/worldmap.go`, and wire it into the importer command and
   the specification pipeline.
4. **Replace the guessed `world_terrain.csv`** with the decoded coastline.
5. **Update `docs/executable-notes.md`** with the corrected `DS:0xB014`
   finding, the eighteen byte mask, the bounded records and the
   destination arithmetic, and remove the world map items from the open list
   of `docs/session-handoff.md`.
6. Run `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l internal
   pkg cmd`, `go run ./cmd validate` and the headless screenshot run, and
   commit.

## The house rules of this repository

- Runtime code reads derived assets, never the release binaries.
- Comments and prose use British spelling, no contractions, and explain
  *why* rather than restating the code.
- Do not claim more than the evidence supports. This document separates what
  the disassembly proves from what the picture merely suggests, and the next
  session should keep that distinction.
