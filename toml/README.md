# x/toml

TOML 1.0.0, the whole of it: a document read into a struct and written from one, and read as a tree of values for a program that does not know its shape.

```go
import "x/toml"
```

```go
struct Database {
	Host  string @toml.Name("host")
	Ports []u16  @toml.Name("ports")
}

struct Config {
	Title    string   @toml.Name("title")
	Database Database @toml.Name("database")
	Debug    bool?    @toml.Name("debug")
}

config := toml.Unmarshal<Config>(document)?
config.Debug = Some(true)
written := toml.Marshal(ref config)?

tree := toml.Unmarshal<toml.Value>(document)?
database := tree.Get("database") ?? return
fmt.Println(database.Len())                     // 2: host and ports
```

## What is covered

- **Every type:** strings basic and literal, on one line or many, with every escape; integers in decimal, hexadecimal, octal and binary, with underscores; floats with exponents, infinities and not-a-number; booleans; the four date and time types, an offset date-time kept with the offset it was written with; arrays; tables, inline tables and arrays of tables; dotted keys.
- **The rules of definition:** a table defined once, a table made by a longer header defined later, a table of dotted keys not reopened by a header, an inline table and a static array whole, a key defined once. A document that breaks one is refused with the line and column of the key that does.
- **Structs:** `Unmarshal` reads a document into a struct, a `map[string]V` or a `toml.Value`; `Marshal` writes one. A field is read from the key of its name or the one `toml.Name` gives, `toml.Skip` leaving it out; of a string, a bool, an integer of any width, its range checked, a float, `time.Time`, `time.PlainDateTime`, `time.PlainDate`, `time.PlainTime`, a `toml.Value`, a struct, a slice, a `map[string]V`, an option, or a type that implements `toml.Marshaler` and `toml.Unmarshaler`. A key no field takes is passed over; a field with no key takes its default, `None`, `""` or an empty slice, or is refused.
- **The writer:** keys that hold values first, then each table, `[name]`, and each array of tables, `[[name]]`, in the order of the fields; a map's keys in order; a key that is not bare quoted; a whole float written with `.0`, so that it reads back a float. What would not read back is refused: a key a table gives twice, an offset of no whole minutes or past 23:59, text that is not UTF-8.
- **The tree:** `toml.Value`, an enum of TOML's types, a table keeping its keys in the order they were written; `Get`, `Index`, `Len`, `Text`, `Int`, `Float`, `Bool` and `Set` reach into it.
- **Bounds:** arrays and tables nested deeper than 128 are refused, read or written. No document costs time quadratic in its size: a table of many keys finds a key through a map of them.
- **Errors** say where: the line and column of a document's, the dotted key of a value's, `toml: the key servers.port: the integer 70000 is past the range of u16`.

## What is left out

- **What TOML 1.1 changes:** newlines and a trailing comma in an inline table, a time without its seconds, `\e` and `\xHH`; a document that uses one is refused, as TOML 1.0 refuses it.
- **Comments and layout,** which a document read and written does not keep.

## Conformance

The official `toml-test` suite, release 2.2.0, kept in `testdata/toml-test` with its licence: every case of TOML 1.0.0 it lists, 205 valid documents read to the values the suite gives, and 474 invalid ones refused.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 82b2115 with Apple clang 21.0.0, and Go 1.27.4 with `github.com/BurntSushi/toml` 1.6.0, the median of five runs (`bench/`, `make bench BENCHED=toml COUNT=5`). Each row reads or writes the same document: a title, an owner table, and an array of 1,000 tables of servers, each with six keys, an array of two strings and an offset date-time among them, 147,023 bytes.

**Behind first:** no row and no cell is behind.

| Row | `x/toml` | Go |
|---|---|---|
| `Unmarshal`, the document into structs | 0.77 ms, 7,036 allocs, 2.34 MB | 6.52 ms, 75,135 allocs, 4.38 MB |
| `Unmarshal<toml.Value>`, the document as a tree | 0.92 ms, 15,060 allocs, 2.74 MB | 5.04 ms, 50,129 allocs, 3.40 MB |
| `Marshal`, the structs as a document | 0.19 ms, 24 allocs, 0.47 MB | 4.76 ms, 97,065 allocs, 2.41 MB |

The tree's row is Go's read into a `map[string]any`, its own tree.
