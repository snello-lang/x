# x/csv

Comma-separated values as RFC 4180 defines them, and as spreadsheets and databases write them: a reader and a writer of records, streaming, and records read into a struct and written from one.

```go
import "x/csv"
```

```go
r := csv.NewReader(mut file)
for {
	record := r.Read()? ?? break
	name := record.Field(0) ?? continue   // lent: nothing copied
}

w := csv.NewWriter(mut out)
w.Write(ref []string{"Ada", "London, UK"})?   // Ada,"London, UK": quoted where it must be
w.Flush()?

struct City { Name string @csv.Name("name"); Population int @csv.Name("population") }
for {
	city := r.Decode<City>()? ?? break       // the header matched to the fields by name
}
w.Encode(ref city)?
```

## What is covered

- **RFC 4180:** fields separated by a comma, records ended by `\r\n` or `\n`, read alike, the last with or without one; a field between double quotes holding the separator, a line break and a quote written twice. A quoted field's bytes are kept as they are, its line breaks too.
- **What files in use hold beyond it:** a byte order mark, skipped; empty lines, skipped; a carriage return alone in a field, kept as text.
- **The reader's options:** `Comma`, any ASCII byte that is no quote or line break, `;` and `\t` among them; `Comment`, a line it starts being no record; `FieldsPerRecord`, as many as the first record, a fixed count or any; `LazyQuotes`, a quote let stand where the format has none; `TrimLeadingSpace`, a field's leading spaces and tabs dropped.
- **Records lent:** `Read` lends the record until the next read, and `Field(i)` lends each field as a string, with nothing copied; `Strings()` copies them, `ReadAll` reads every record owned.
- **The writer:** a field quoted when it must be, when it holds the separator, a quote or a line break, starts with a space, or is `\.`; a quote in it doubled; `UseCRLF` for `\r\n`; `WriteRecord` writes a lent record as it was read.
- **Structs:** `Decode<T>` reads a record into a struct, the header matched to the fields once, by name or by `csv.Name`; `Encode` writes one, a header first. A field is a string, a bool, a number, an option of one, empty for `None`, or a type that implements `csv.Marshaler` and `csv.Unmarshaler`; `csv.Skip` leaves a field out; a field the header lacks takes its default.
- **Errors** say where: the record, its first line, and the line and the column, from 1 in bytes, of the byte at fault; a refused record is skipped and the next read goes on.

## What is left out

- **Guessing a file's separator or encoding:** the program says what it reads; a file in another encoding than UTF-8 is read as bytes.
- **A separator of more than one byte,** which neither RFC 4180 nor the spreadsheets write.
- **Nested values in a field:** a struct's field of a struct or a slice type is refused where the program is compiled.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 32b6c09 with Apple clang 21.0.0, and Go 1.27.4 with `encoding/csv`, the median of five interleaved runs (`bench/`, `make bench BENCHED=csv COUNT=5`). Each row reads or writes the same table: a header and 10,000 records of eight fields, one in four quoted for its comma and one in five holding a doubled quote, 794,106 bytes.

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

The design, and why each choice was made, is [docs/design.md](docs/design.md).
