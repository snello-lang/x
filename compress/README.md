# compress

DEFLATE, RFC 1951, and its two wrappers, zlib, RFC 1950, and gzip, RFC 1952: readers and writers that stream, at every level from stored to the smallest.

- `x/compress/flate` reads and writes DEFLATE streams; `x/compress/zlib` and `x/compress/gzip` add their headers and checksums, an Adler-32 and a CRC-32 with the length, which a reader checks.
- Every reader and writer borrows the reader or writer under it, as `bufio`'s do, and streams: a reader holds a window of 32 KiB and a writer two, so a file of any size is read or written in the memory of one reader, 40 KiB, or one writer, under 600 KiB.
- Output is read by every other implementation: Python's `zlib` and `gzip` and `gzip -d` read what these write, at every level, and these read what they write.
- Nothing panics: input that is not a stream of its format is an `io.Error` naming what was wrong and where.

## Using it

```go
import (
	"x/compress/flate"
	"x/compress/gzip"
	"x/compress/zlib"
)
```

### Reading

```go
f := os.Open("notes.txt.gz")?
z := gzip.NewReader(mut f)?
z.Header().Name // "notes.txt"
io.Copy(mut out, mut z)? // the data, each member's CRC-32 and length checked at its end
```

A gzip file of several members reads as one stream, as `gzip -d` reads it; `Multistream(false)` stops at the end of each, and `Next` goes on to the next. `zlib.NewReader` and `flate.NewReader` read the same way; a zlib stream written with a dictionary is read with `zlib.NewReaderDict`, given the same dictionary.

### Writing

```go
w := gzip.NewWriterLevel(mut conn, gzip.BestSpeed)?
w.Header.Name = "report.csv"
w.Write(ref data)?
w.Close()? // the last block, the CRC-32 and the length
```

A writer holds what it was given until a block is full, so `Close` must be called, and is deferred where the writer is made; `Flush` writes every byte so far, so that a reader at the other end of a connection has them. A gzip header's name and comment are Latin-1, and a character Latin-1 has not is refused.

### Levels

| Level | Constant | What it does |
|---|---|---|
| -2 | `HuffmanOnly` | every byte a literal, coded with the block's own Huffman code |
| -1 | `DefaultCompression` | level 6 |
| 0 | `NoCompression` | stored blocks |
| 1 | `BestSpeed` | zstd's fast matcher: one position for each hash of five bytes, stepping further where nothing matches |
| 2 to 6 | | hash chains, the longest match taken at once, searching 4 to 12 positions |
| 7 | | the same, lazy: a match is taken only when the match a byte further is not better |
| 8 and 9 | `BestCompression` is 9 | lazy, looking two bytes further, searching 300 and 600 positions |

Blocks end where the data changes, and each is written with the fixed codes or with its own, whichever is smaller, or stored when that is smaller still and the writer's window still holds the block's bytes.

### Errors

A stream cut short is an `io.Error` of the kind `UnexpectedEOF`; corrupt input is one of the kind `Other`, its message naming what was wrong, and for a DEFLATE stream the byte it was found at:

```
flate: corrupt input at byte 812: distance too far back
zlib: checksum mismatch
gzip: invalid header
```

The first error a reader or writer meets is kept, and every later call returns it.

## What it covers, and what it leaves out

- **Covered:** DEFLATE's three kinds of block, preset dictionaries, zlib's header and Adler-32, gzip's header with every field, its CRC-32, members, and the CRC of its header.
- **Left out:** compressing or decompressing a whole buffer in one call, zlib's strategies other than the default and Huffman-only, near-optimal parsing past level 9, a public Adler-32, and windows smaller than 32 KiB.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from source and Go 1.27, in one session, the median of three runs.

**Behind first:** compressing the 100,000 bytes of `testdata/text.in` at level 6 takes 28% longer than Go's: its few words, drawn at random, make long hash chains, which Go's level 6, with no chains, does not search. On the Silesia corpus level 6 is level with Go and writes less. Every other row is ahead.

**The Silesia corpus,** its twelve files, 211,938,580 bytes, each compressed, read back and compared (`bench/silesia`):

| Level | `x/compress` | Go's `compress/flate` |
|---|---|---|
| 1 | **244 MB/s**, 77,485,266 bytes | 218 MB/s, 80,109,952 bytes |
| 6 | **117 MB/s**, 70,159,023 bytes | 116 MB/s, 70,410,524 bytes |
| 9 | **35 MB/s**, 66,819,904 bytes | 20 MB/s, 68,148,259 bytes |
| Decompression of each level's output | **415 to 452 MB/s** | 222 to 251 MB/s |

Ahead of Go at every level, in time and in size both: level 1 writes 3% less, level 6 0.4%, level 9 2%, and decompression is 1.8 times as fast. Go's levels 1 to 6 are klauspost/compress's encoders since Go 1.27.

**Memory,** a reader and a writer of the 100,000 bytes of `testdata/text.in` (`bench/`):

| Row | `x/compress` | Go's `compress/flate` |
|---|---|---|
| Decompressing level 6's stream | **211 µs, 2 allocations, 40,592 B** | 415 µs, 10, 40,728 B |
| Compressing at level 1 | **366 µs, 6, 478,828 B** | 476 µs, 13, 813,698 B |
| Compressing at level 6 | 1,048 µs, **6, 609,900 B** | **816 µs**, 13, 1,075,840 B |
| Compressing at level 9 | **5,518 µs, 6, 609,900 B** | 9,404 µs, 14, 1,142,656 B |

A reader holds 40 KiB in two allocations and a writer under 600 KiB in six, where Go's make ten and thirteen.

`bench/silesia` runs the corpus, which is a download from https://sun.aei.polsl.pl/~sdeor/corpus/silesia.zip and not in this repository: `snello run ./main DIRECTORY FILES 1,6,9 3` in `bench/silesia/snello`, and `go run . DIRECTORY FILES 1,6,9 3` in `bench/silesia/go`. `bench/snello` runs the memory rows with `snello test -bench . ./bench`, and `bench/go` the same rows for Go with `go test -bench .`.

The design, and why each choice was made, is [docs/design.md](docs/design.md).
