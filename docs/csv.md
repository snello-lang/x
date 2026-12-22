# x/csv: the design

Status: built and measured. This note is the package's design; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/csv`; its measurements end this note.

## What it is

Comma-separated values as RFC 4180 defines them, and as spreadsheets and databases write them: a reader and a writer of records, streaming, and records read into a struct and written from one through reflection at compile time, as `encoding/json` reads and writes a struct.

The names are those of Go's `encoding/csv` where it has the thing, `NewReader`, `Read`, `ReadAll`, `Comma`, `Comment`, `FieldsPerRecord`, `LazyQuotes`, `TrimLeadingSpace`, `NewWriter`, `Write`, `WriteAll`, `Flush`, `UseCRLF`; and of `encoding/json` for the struct forms, `Decode`, `Encode`, `Name`, `Skip`, since a program reads both packages' structs alike. `Comma` is a byte, and an ASCII one: every separator files use is ASCII, a byte past it would split a character of UTF-8, and a byte is compared in one instruction where a rune would be decoded first.

## The format

RFC 4180, with what files in use hold beyond it:

- A record is fields separated by `Comma`, ending at a line break, `\n` or `\r\n`, read alike; the last record may end without one.
- A field between double quotes holds anything: the separator, a line break, and a double quote written twice. Its bytes are kept as they are, line breaks included: the RFC makes them data, and a spreadsheet's cell is read back as it was written.
- A field not between quotes holds no quote; `LazyQuotes` lets one through, and a quote in a quoted field that is not doubled, as some writers make.
- A line that is empty is skipped; a line that starts with `Comment`, when one is set, too.
- A carriage return inside a field, with no `\n` after it, is kept as text; one the input ends with ends the last record, and alone it is no record.
- `TrimLeadingSpace` drops the spaces and tabs at the start of each field.
- `FieldsPerRecord`: 0, every record has as many fields as the first; above 0, that many; below 0, any number.
- The text is bytes: a field is lent as a `ref string` of the bytes it holds, UTF-8 or not, as a Snello string is. A byte order mark at the start of the input is no field's: it is skipped, since spreadsheets write one.

## Reading

`NewReader(r mut R)` makes a `Reader<R>` over any `io.Reader`, which it holds a mut borrow of; the options are its exported fields, set before the first read.

```go
r := csv.NewReader(mut file)
r.Comma = ';'
for {
	record := r.Read()? ?? break
	name := record.Field(0) ?? continue
}
```

**A record is lent.** `Read` parses the next record into a `Record` the reader owns and lends it, `Result<(ref Record)?, Error>`, until the reader is asked anything else, as `bufio.Reader.ReadSlice` lends its line. `Record.Field(i)` lends a field as a `ref string`, `Record.Len()` counts them; a program copies what it keeps, `record.Field(0)?.Clone()`, or takes them all, `record.Strings()`.

**The record's text.** The reader's `Record` holds the unquoted bytes of all its fields in one `[]byte` and the end of each field in an `[]int`, both kept from record to record, so they grow to the longest record and no further. A field is lent as a string by `[]byte.Text()`, which lends bytes as a `ref string` with nothing copied; the borrow is the record's, so the bytes cannot change while the field is in use. Reading a file costs no allocation per record or per field once the record has grown.

**The buffer.** The reader reads its input in blocks of 32 KiB into a buffer it owns, parses each record where it lies, and moves what is left to the front before the next read. The size was measured, not chosen: on a file each read is a system call, and reading an 85 MB file took 100.9 ms with 4 KiB blocks, 93.6 ms with 16 KiB, 91.3 ms with 32 KiB and 90.6 ms with 64 KiB, so 32 KiB is within a percent of the largest at half its memory. The design first said 64 KiB.

**The parse** goes over each byte once, however the input arrives. In a field not quoted, a table of the 256 bytes says which end the field, `Comma`, `\n`, `\r`, and which are refused, `"`; every other byte is copied by runs, not one at a time. In a quoted field the run ends at the next `"`, found by `Index`. A record the end of the buffer cuts is not parsed again: the reader keeps where it stands, the byte, its line and where in its field, at its start, inside a field quoted or not, after a quote or after a carriage return, and goes on from there once more is read; and since what it parsed is already in the record's text, it keeps only the bytes after it, so its buffer never grows for a record, however long. The design first parsed a cut record again from its start, which holds no state across reads; the review measured what that costs input that arrives in pieces, as from a socket: a 4 MB field read 1,500 bytes at a time took 2.76 s, each piece parsing the field again. Going on from where it stands, it takes 3 ms, and a whole buffer read pays a few percent for the state it keeps, measured: 0.86 ms where the first parse took 0.81 ms.

**Errors** say where: the record's number, its line and the column, counted from 1 in bytes, of the byte at fault, as a spreadsheet's user finds it. The kinds are a bare quote in an unquoted field, a quote that is not closed or is followed by text, a wrong count of fields, a `Comma` or a `Comment` that cannot be one (a quote, `\r`, `\n` or a byte past ASCII, or a `Comment` that is the `Comma`), refused on every read until it is right, and the input's own failure, an `io.Error`. A record refused is skipped to the end of its line, and the next `Read` reads the one after it, as Go's reader does, so a program may log and go on. Two places differ from Go's reader: a byte order mark is no text, so the columns of the line after it count from the byte after it; and a quote the input ends without closing is refused where the input ends, the line after the last line break.

`ReadAll` reads every record, owned, `[][]string`, as Go's does: the form for a small file a program takes whole.

## Writing

`NewWriter(w mut W)` makes a `Writer<W>` over any `io.Writer`; its options are `Comma` and `UseCRLF`. `Write(record ref []string)` writes one record into a buffer of 32 KiB the writer owns, which goes to `w` once it holds three quarters of it, so that a record of up to 8 KiB never grows it, and at `Flush`; `WriteAll` writes several and flushes; `WriteRecord` writes a record a `Reader` lent, with nothing copied but into the buffer. The size is the reader's, measured alike: copying an 85 MB file through a reader and a writer took 188 ms with 32 KiB and 252 ms with 4 KiB.

A field is quoted when it must be, the rule Go's writer and RFC 4180 share: when it holds `Comma`, a quote, `\r` or `\n`, or starts with a space, any character Unicode counts as one, which a reader trimming space would lose, Go's among them, though this one trims spaces and tabs alone; and a field that is exactly `\.`, which PostgreSQL's `COPY` reads as the end of the data. A quote in a quoted field is written twice. An empty field is written empty. The writer looks for those bytes with the table the reader uses, and writes a field that needs no quotes by one copy.

A record of one empty field is written `""`, which a reader would otherwise pass as an empty line, so that every record written reads back. A quoted field's bytes are written as they are under `UseCRLF` too, a line break inside one included, as the reader keeps them; `UseCRLF` ends the records alone. The writer takes `Comma` at its first write. A `Flush` that fails drops from the buffer the bytes the writer under it took, its `io.Error` saying how many, so a `Flush` tried again writes the rest and nothing twice; a record a write put in the buffer stays there when writing the buffer out fails.

## Records and structs

`Decode<T>()` reads the next record into a struct `T`; the first call reads the header, and each column is matched to the field of its name, or of the name `csv.Name` gives it. `Encode<T>(value ref T)` writes the header before the first value, then a record of each value's fields in their declared order. Both are written once for each type, as `encoding/json`'s are: the fields are gone over by reflection at compile time, and nothing describing the struct is kept when the program runs.

- **The field types:** `string`, `bool`, the integers and the floats, written as `strconv` writes them and read as it reads them; an option, whose empty field is `None`; and a type that implements `csv.Marshaler` and `csv.Unmarshaler`, which writes and reads its own text, as `encoding/json`'s traits do. Any other type is refused where the program is compiled, with the field named.
- **Attributes:** `csv.Name("column")` names a field's column, `csv.Skip` leaves a field out.
- **The header** is matched once, into a table of the column each field reads, so a record is read field by field with no lookup by name. A column no field takes is passed over, empty columns an export ends its header with among them; a column a field reads given twice is refused. A field the header lacks, or a skipped one, takes its default, `None` when it is an option, or `""` when it is a string; a field with none of those is refused at the header, before any record is read, as `encoding/json` refuses an object without it. A header refused is refused again by every later `Decode`, which reads nothing past it.
- **Errors** of a value, text that is no integer, name the record, its line and the field's column name; a value `Encode` cannot write names its field, and leaves nothing of its record, nor of the header written with it, in the buffer.

## Memory

A `Reader` holds a mut borrow of its input and owns its buffer, its `Record` and the record's text; a record is lent by `Read` as a `ref Record`, which the checker holds the program to: the next `Read` takes the reader `mut`, so no lent record or field outlives it. A program keeps a field by copying it. A `Writer` holds a mut borrow of its output and owns its buffer. `Decode` builds values the caller owns, from fields it reads lent; `Encode` reads its value lent. Nothing is shared between tasks, and nothing needs a collector.

## What is left out

- **Guessing a file's separator or its encoding:** the program says what it reads. A file in another encoding than UTF-8 is read as bytes, and converted by the program.
- **A separator of more than one byte,** which neither RFC 4180 nor the spreadsheets write.
- **Nested values in a field:** a field is text, and a struct's field of a struct or a slice type is refused.

## Tests

- Every example of RFC 4180's section 2, read back exactly.
- Files as spreadsheets write them, written for the tests: LibreOffice's and Excel's habits, a byte order mark, `\r\n` line ends, quoted fields with line breaks, empty fields, a last line with no line end, and `;` as the separator; each read back field for field.
- A table test for each option of the reader and the writer, and each kind of malformed input refused with its record, line and column.
- Records read into a struct and written from one, a header matched by name, attributes, options, and each refusal.
- Every record written and read back the same, over fields that hold each special byte.

## Measured

Beside Go's `encoding/csv`, the reference, in Go's standard library, on the machine of the measurements below, the rows behind reported first: reading every record lent and owned, decoding into a struct, writing from strings and from a struct, over one table of 10,000 records; and an 85 MB file read for its time and peak memory. `encoding/csv` maps no struct, so the struct rows set `Decode` and `Encode` beside Go's reader and writer with the conversions written by hand, as a Go program without a library does.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 32b6c09 with Apple clang 21.0.0, and Go 1.27.4 with `encoding/csv`, the median of five interleaved runs (`csv/bench/`, `make bench BENCHED=csv COUNT=5`). Each row reads or writes the same table: a header and 10,000 records of eight fields, one in four quoted for its comma and one in five holding a doubled quote, 794,106 bytes.

**Behind first.** Every row is ahead in time; four cells are behind, for two reasons.
- **`ReadAll` and `Decode` allocate more.** Go's reader allocates one string a record and cuts its fields from it, which share it. A Snello string owns its bytes, so each field a program keeps is a string of its own: `ReadAll` makes eight a record, with their bytes, and `Decode` the struct's five. Reading lent, `Read`, keeps no field and allocates none a record.
- **`Write` holds 32 KiB where Go holds 4 KiB.** On a file, each write is a system call: with 32 KiB, a copy of an 85 MB file through a reader and a writer took 188 ms, and 252 ms with 4 KiB.

| Row | `x/csv` | Go |
|---|---|---|
| `Read`, every record lent | 0.86 ms, 9 allocs, 33 KB: 927 MB/s of text parsed, from memory | 1.77 ms, 20,018 allocs, 2.1 MB |
| `Read`, Go reusing its record | | 1.49 ms, 10,018 allocs, 0.8 MB |
| `Read`, the input giving 1,500 bytes a read | 0.84 ms, 9 allocs, 33 KB | 1.47 ms, 10,018 allocs, 0.8 MB, reusing its record |
| `ReadAll`, every field owned | 1.86 ms, 90,031 allocs, 3.44 MB | 1.99 ms, 20,036 allocs, 3.06 MB |
| `Decode`, into a struct | 1.56 ms, 50,011 allocs, 0.58 MB | 2.01 ms, 10,018 allocs, 0.80 MB, converted by hand |
| `Write`, from strings | 0.73 ms, 1 alloc, 32 KB | 1.32 ms, 1 alloc, 4 KB |
| `Encode`, from a struct | 1.08 ms, 3 allocs, 33 KB | 1.92 ms, 19,901 allocs, 163 KB, converted by hand |

**A file.** Reading an 85 MB file of a million such records, every record lent, took 95.3 ms with a peak of 1.9 MB, where Go's reader, reusing its record, took 166.8 ms with a peak of 10.1 MB, the median of fifteen interleaved runs.

**A long record arriving in pieces.** A field of 4 MB in input that gives 1,500 bytes a read, as a socket does, took 3.0 ms not quoted and 0.6 ms quoted, where Go took 3.3 ms and 2.2 ms, the median of nine runs. The reader goes on from the byte it stopped at, so each byte is looked at once however the input arrives, and keeps only the bytes it has not parsed, so its buffer stays 32 KiB however long the record: its memory is that buffer and the record's text.
