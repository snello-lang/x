# `x/compress`: DEFLATE, gzip and zlib

Status: built. This note is the packages' design; where building them changed a decision, the section says so and why. Their use is the packages' documentation and examples, `snello doc x/compress/flate`, `x/compress/gzip` and `x/compress/zlib`; their measurements end this note.

## What it is for

Compressed data a program reads or writes: an HTTP body sent with `Content-Encoding: gzip`, a `.gz` file, a PNG's or a PDF's zlib stream, a log rotated and compressed. `x/http` compresses and reads compressed bodies through it. The packages are written as packages of a program's own: no function without a body, none of the standard library's privileges, no C. Compression is in `x`, not the standard library, by the standard library's rule: a package joins it when the language needs it or nearly every program would write it, and compression is neither.

## The standards

- **DEFLATE, RFC 1951:** the compressed format itself, blocks of LZ77 literals and matches coded with Huffman codes, a window of 32 KiB.
- **zlib, RFC 1950:** DEFLATE with a two-byte header, an optional preset dictionary's Adler-32, and an Adler-32 of the data at the end.
- **gzip, RFC 1952:** DEFLATE with a header of a name, a comment, a time, the system it was written on and optional extra fields, and a CRC-32 and the length at the end; a file may hold several members, one after another, read as one.

The reference implementations are zlib, which `gzip`, Python, PNG libraries and most programs use; libdeflate, the fastest compressor and decompressor of DEFLATE in use, which writes smaller output than zlib at each level; zstd's fast matcher, the standard for the fastest levels of LZ77 compressors; and Go's `compress` packages, whose names this package takes and whose encoders since Go 1.27 are klauspost/compress's. The reader builds zlib's decoding tables in libdeflate's form; the writer takes zstd's fast matcher for level 1 and libdeflate's matchers and splitting of blocks for the rest.

## The shape

Three packages, `x/compress/flate`, `x/compress/gzip` and `x/compress/zlib`, after Go's, with Go's names. Each reader and writer borrows the reader or writer under it, `mut`, for as long as it lives, as `bufio`'s do, so the program keeps its file or connection and the compressor is a borrow lent to calls; `Get` lends the one under it:

```go
f := os.Open("notes.txt.gz")?
z := gzip.NewReader(mut f)?
z.Header().Name                   // "notes.txt"
io.Copy(mut out, mut z)?          // the data, its CRC-32 and length checked at the end

w := gzip.NewWriterLevel(mut conn, gzip.BestSpeed)?
w.Header.Name = "report.csv"
w.Write(ref data)?
w.Close()?                        // the last block, the CRC-32 and the length
```

**`flate`:**

- **`NewReader(r mut R) Reader<R>`** and **`NewReaderDict(r mut R, dict ref []byte) Reader<R>`**: a `Reader` implements `io.Reader`, giving the data decompressed. It reads the reader under it in blocks of 2 KiB, so it may read past the stream's end; **`ReadUnused`** gives those bytes and the ones after them, the trailer gzip and zlib read, as Python's `unused_data` gives them, and **`Reset`** starts a new stream on the input that follows, as a gzip file's next member does.
- **`NewWriter(w mut W, level int) Result<Writer<W>, io.Error>`** and **`NewWriterDict`**: a level is `NoCompression` 0, stored blocks, `BestSpeed` 1 to `BestCompression` 9, `DefaultCompression` -1, which is 6, or `HuffmanOnly` -2, every byte a literal coded with the block's own Huffman code; any other is refused. A `Writer` implements `io.Writer`; **`Flush`** writes what it holds and an empty stored block, so that a reader has every byte written so far, as zlib's `Z_SYNC_FLUSH` does; **`Close`** writes the last block. A writer dropped without `Close` leaves a stream with no end, as a `bufio.Writer` dropped without `Flush` loses what it holds, so a program defers `Close`.

**`zlib`:** `NewReader` and `NewReaderDict`, which read the header at once, and `NewWriter`, `NewWriterLevel` and `NewWriterLevelDict`, which write it; the header and the Adler-32 checked on reading and written on writing; a stream that names a dictionary is refused by a reader given none, or another.

**`gzip`:**

- **`NewReader(r mut R) Result<Reader<R>, io.Error>`** reads the first member's header, its CRC checked when the header carries one; **`Header()`** gives it: `Name`, `Comment`, `Extra`, `ModTime`, a `time.Time?`, none for a header's zero, and `OS`. The members that follow are read on as one stream, as `gzip -d` reads them, unless **`Multistream(false)`** stops at the end of each, as Go's does, so that a program reads them one by one with **`Next`**.
- **`NewWriter(w mut W)`** and **`NewWriterLevel(w mut W, level int)`**, both `Result<Writer<W>, io.Error>`, since flate refuses a level: the writer's `Header` field is written with the first `Write`, `Flush` or `Close`. `OS` is 255, unknown, unless set, as Go writes it; a name or a comment with a character Latin-1 has not is refused.

## Reading: inflate

**zlib's tables, in libdeflate's entries.** A Huffman code is decoded by a table indexed by the next bits of the input: a first table of 9 bits for literals and lengths and of 6 for distances, zlib's, with second tables for longer codes, 1,444 entries of 32 bits in all, the code of the code lengths built in the literal table's place before it, as zlib builds it. Each entry holds what the code means, a literal, a length's base and extra bits, a distance's, or the end of the block, and how many bits it takes, a second table's entry the whole code's. A table is built by zlib's `inflate_table`, and a set of lengths that is no code, too many codes of a length or, but for a code of one symbol of one bit, which RFC 1951 allows of distances, too few, is refused before any symbol is read.

**A window of 32 KiB, a ring.** The output is decoded into the window at its position's lowest 15 bits, and handed out from it; output is decoded while what is not yet handed out leaves room for the longest match, so no byte is overwritten before it is handed out. A first design slid a window of 64 KiB, so that no copy wrapped; it held 94 KiB where Go's decompressor holds 41 KiB, and the ring is how zlib and Go hold it.

**A fast loop and a careful one,** as zlib's `inflate_fast` and its state machine are: while 8 bytes of input and the room of a match are at hand, the symbols are decoded by one loop over locals, the bit buffer refilled to 56 bits at least at each symbol, eight bytes loaded at once, so that a length and a distance with their extra bits need no further check of the input; near either end, a step at a time checks and stops cleanly when the input runs out, to go on when more comes. A stream read a byte at a time gives the same output as one read whole, which a test checks.

**Every distance is checked** against the bytes decoded so far, and a dictionary's, so that a match never reads before the stream's start; the reader refuses exactly the streams zlib refuses, which a test checks over every byte of a stream flipped three ways.

## Writing: deflate

**The matchers, by level:**

| Level | Matcher | Searched | Insert limit |
|---|---|---|---|
| 1 | zstd's fast matcher: one position for each hash of five bytes, a match taken at once and extended back into the bytes not yet coded; with no match, the search steps further the longer it has gone without one | one | two positions of a match |
| 2 to 6 | hash chains by four bytes, and a table of the last position by three; the longest match taken at once | 4, 6, 6, 8 and 12 positions | matches of 8, 8, 16, 16 and 32 bytes |
| 7 | the same, lazy: a match taken only when the match a byte further is not better by its length less the bits of its distance | 35 | every match |
| 8 and 9 | the same, looking two bytes further | 300 and 600 | every match |

The chained matchers are libdeflate's `hc_matchfinder` and its greedy, lazy and lazy2 parsers. A match of three bytes far back is no match, since its distance costs more than its literals, and libdeflate's minimum length of a match is raised for a block whose literals are few, estimated from its first bytes and again as it goes; the table of three-byte hashes is read and written only while a block takes matches of three bytes. The length of a match is found eight bytes at a time, the first difference by its lowest set bit. A greedy level puts the positions inside a match in the chains only when the match is no longer than its insert limit, as zlib's fast levels do, since a long match is likely followed by another and inserting its positions costs as much as the search saves.

**This is the third design of the writer.** The first followed zlib 1.2.12 step for step, its output zlib's byte for byte at every level, which the tests checked against Python's `zlib`. It ran within a few percent of zlib's own C, but zlib's algorithm is behind what Go 1.27 ships: Go's levels 1 to 6 are klauspost/compress's fast encoders, twice as fast as zlib at level 1 and seven times at level 6 on the test text. The second took libdeflate's matchers at every level, ahead of Go at level 9 but behind it at levels 1 and 6 on the Silesia corpus. The third takes zstd's fast matcher at level 1, ahead of Go on time and size, and moves level 6 to a greedy search with an insert limit, level with Go on time and smaller, chosen on the corpus.

**Blocks end where the data changes,** as libdeflate's `should_end_block` judges: every 512 symbols, in a block of 5,000 bytes or more, the counts of ten kinds of symbol since the last check, literals by two high bits and the low bit, and matches shorter than nine bytes or not, are compared with the block's, and a difference past a threshold, lower as the block grows, ends it. A block also ends at 65,536 literals, 16,384 matches or 300,000 bytes, its literals and matches together below 65,520, since its frequencies are 16-bit, and at level 1 at 65,535 bytes. Each block is written with the fixed codes or with its own, whichever is smaller, or stored when that is smaller still and the window still holds the block's bytes, which a block that began before the window last slid it has lost, so that incompressible data costs a few hundred bytes a megabyte more than stored; its codes built as zlib's `build_tree` builds them, with a heap and lengths limited to 15 bits, without recursion; a stored block longer than 65,535 bytes is written as several.

**A block is literals and matches, as libdeflate holds it:** its literals in order in one buffer, a run of them one copy, and each match as the run of literals before it and its length and distance; its literals are counted when it is written, into four histograms interleaved, as zstd counts them, so that a run of one byte does not wait on one count.

**The loops hold their slices in registers.** A matcher runs a block's positions in one loop, the encoder writes a block's bits from locals eight bytes at a time, a code and its length packed in one word so that two literals are coded before a word is written, and the decoder decodes from locals. Each is lent its slices as views, `window[0:length]`, which it holds in registers: a slice lent `mut` or `ref` is reached through the writer's field, and a store to a table made the compiler reload it, which kept the loop that slides the tables, 65,536 positions every 32 KiB, from being vectorised; lent as a view, it is, and level 1 ran a quarter faster.

**Memory:** a window of 64 KiB, tables of 256 KiB, 128 KiB at level 1, a block's literals of 64 KiB, its matches and histograms of 132 KiB, its codes of 9 KiB and its output; under 600 KiB a writer, where Go's holds 0.8 to 1.1 MiB.

## Checksums

- **CRC-32** of gzip is the standard library's `hash/crc32`, which uses the processor's instructions where it has them.
- **Adler-32** of zlib is in the `zlib` package, unexported: the two sums, taken modulo 65521 once every 5,552 bytes, the most that cannot overflow, as zlib's `adler32` does.

## Errors

Every failure is an `io.Error`, since a `Reader` is an `io.Reader`, and nothing panics:

- **Input that ends too soon,** in a block, a header or a checksum, is of the kind `UnexpectedEOF`.
- **Corrupt input** is of the kind `Other`, as the standard library's `io` asks of a parser of a file format, with the operation, `flate`, `zlib` or `gzip`, and a message naming what was wrong, and for a DEFLATE stream the byte of the input that holds the last bit read: `corrupt input at byte 812: distance too far back`, `checksum mismatch`, `invalid header`.
- **A failure of the reader or writer under** is passed up as it is.

The first error a reader or writer meets is kept, and every call after it returns that error.

`io`'s kinds have none for data that is not what it should be, which a program would test for in place of a message; that is a gap in the core, recorded in the issue's progress, to be raised in Snello's repository.

## Memory

- **A reader** makes two allocations: one of bytes, its window and its input buffer, 34 KiB, and one of 32-bit words, its decoding tables, under 6 KiB; 40,592 bytes in all, where Go's makes ten allocations of 40,728.
- **A writer** makes six: its window, its tables of positions, and its block's literals, matches, codes and output. It makes them on its first `Write`, `Flush` or `Close`, not when it is made, so that a server that makes one for a response that may be compressed pays nothing when the response is not.
- **No large value on a task's stack:** every table is a slice, never an array in a struct, so a reader or writer lent to a task costs its stack a few words.
- **No recursion:** the codes are built with a heap and a loop, so that the packages give no task a large stack.
- **Memory safe with no collector:** every buffer is a slice whose length bounds each read and write; the borrow rules hold a reader or writer to the stream it was made over.

## What is left out

- **A whole buffer compressed or decompressed in one call,** libdeflate's way, faster for data that fits in memory: `x/http`'s bodies stream. It can come later as a function of its own.
- **zlib's strategies** other than the default and Huffman-only, `Z_RLE`, `Z_FILTERED` and `Z_FIXED`, which Go leaves out too.
- **libdeflate's near-optimal parsing,** its levels 10 to 12; DEFLATE's levels stop at 9, and level 9's lazy matcher is ahead of Go's level 9 on time and size.
- **A public Adler-32,** which Go has as `hash/adler32`.
- **Raw DEFLATE with a window smaller than 32 KiB,** zlib's `windowBits` below 15.

## How it is tested

- **Others' output read:** streams written by Python's `zlib` stored, at levels 1, 6 and 9, with Huffman codes alone, with the fixed codes and with a dictionary; zlib streams with and without a dictionary; gzip files of Python's, of two members, and one with every field of the header.
- **Corrupt and cut input:** every byte of a small stream flipped three ways, refused exactly when zlib refuses it; every prefix of a stream, a zlib stream and a gzip file refused as cut short; code lengths that are no code; checksums that are not the data's.
- **Round trips** at every level, of empty input, of one byte, of text and of random bytes, in writes of every size from one byte, with `Flush` between them, with a dictionary, and of matches of exactly 258 bytes, which have no extra bits.
- **Others read what is written:** the raw, zlib and gzip streams of every level, of the test text and of the Silesia corpus's `dickens`, read back exactly by Python's `zlib` and `gzip` and by `gzip -d`; this is checked outside the tests, which run Snello alone, when the writer changes.
- **Sizes:** at levels 1, 6 and 9 the test text is written no larger than it is now.

## How it is measured

Against Go's `compress/flate`, on one machine named, on the Silesia corpus, which is a download, not in the repository: `compress/bench/silesia` holds the harness in Snello and in Go, each file compressed at levels 1, 6 and 9, read back and compared, the median of three runs, in time and size both ways. `compress/bench/` holds the rows of the allocations and bytes below. Every row behind is reported first, below.

On an Apple M1, macOS 27.2, three processors, Snello built from source and Go 1.27, in one session, the median of three runs.

**Behind first:** compressing the 100,000 bytes of `compress/testdata/text.in` at level 6 takes 28% longer than Go's: its few words, drawn at random, make long hash chains, which Go's level 6, with no chains, does not search. On the Silesia corpus level 6 is level with Go and writes less. Every other row is ahead.

**The Silesia corpus,** its twelve files, 211,938,580 bytes, each compressed, read back and compared (`compress/bench/silesia`):

| Level | `x/compress` | Go's `compress/flate` |
|---|---|---|
| 1 | **244 MB/s**, 77,485,266 bytes | 218 MB/s, 80,109,952 bytes |
| 6 | **117 MB/s**, 70,159,023 bytes | 116 MB/s, 70,410,524 bytes |
| 9 | **35 MB/s**, 66,819,904 bytes | 20 MB/s, 68,148,259 bytes |
| Decompression of each level's output | **415 to 452 MB/s** | 222 to 251 MB/s |

Ahead of Go at every level, in time and in size both: level 1 writes 3% less, level 6 0.4%, level 9 2%, and decompression is 1.8 times as fast. Go's levels 1 to 6 are klauspost/compress's encoders since Go 1.27.

**Memory,** a reader and a writer of the 100,000 bytes of `compress/testdata/text.in` (`compress/bench/`):

| Row | `x/compress` | Go's `compress/flate` |
|---|---|---|
| Decompressing level 6's stream | **211 µs, 2 allocations, 40,592 B** | 415 µs, 10, 40,728 B |
| Compressing at level 1 | **366 µs, 6, 478,828 B** | 476 µs, 13, 813,698 B |
| Compressing at level 6 | 1,048 µs, **6, 609,900 B** | **816 µs**, 13, 1,075,840 B |
| Compressing at level 9 | **5,518 µs, 6, 609,900 B** | 9,404 µs, 14, 1,142,656 B |

A reader holds 40 KiB in two allocations and a writer under 600 KiB in six, where Go's make ten and thirteen.

`compress/bench/silesia` runs the corpus, which is a download from https://sun.aei.polsl.pl/~sdeor/corpus/silesia.zip and not in this repository: `snello run ./main DIRECTORY FILES 1,6,9 3` in `compress/bench/silesia/snello`, and `go run . DIRECTORY FILES 1,6,9 3` in `compress/bench/silesia/go`. `compress/bench/snello` runs the memory rows with `snello test -bench . ./bench`, and `compress/bench/go` the same rows for Go with `go test -bench .`.
