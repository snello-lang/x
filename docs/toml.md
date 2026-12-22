# x/toml: the design

Status: built. This note is the package's design; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/toml`; its measurements end this note.

## What it is

TOML 1.0.0, the whole of it: a document read into a struct through reflection at compile time and written from one, as `encoding/json` reads and writes a struct, and read as a tree of values for a program that does not know its shape. The names are those of `encoding/json` in Snello's standard library, `Value`, `Field`, `Unmarshal`, `Marshal`, and of Rust's `toml` for TOML's own types, and the attributes a field carries are `json`'s and `x/csv`'s, `toml.Name`, `toml.Skip`, since a program reads the packages' structs alike.

## The values

TOML's types are the variants of one enum, `Value`:
- `String`, `Integer`, a 64-bit integer, as the specification asks, `Float`, `Boolean`;
- the four date and time types, through `time`: `OffsetDateTime(at time.Time, offset int)`, the instant and the offset it was written with, in seconds, so that it is written back as it was read; `LocalDateTime(time.PlainDateTime)`, `LocalDate(time.PlainDate)`, `LocalTime(time.PlainTime)`, each to the nanosecond, a finer fraction truncated as the specification asks;
- `Array([]Value)` and `Table([]Field)`, a `Field` a key and its value.

Every form a document writes them in is read: strings basic and literal, on one line or many, with every escape; integers in decimal, hexadecimal, octal and binary, with underscores; floats with exponents, infinities and not-a-number; tables, inline tables and arrays of tables; dotted keys.

A table keeps its keys in the order they were written, and the writer writes them in that order, but for the keys that hold values, which TOML requires before the sub-tables: a table defined by dotted keys before a key that holds a value is written after it. It is a list of fields, as `encoding/json`'s object is, where this note first gave a type `Table` of its own: a variant and a type of one name are one name in a package, and the list is what `json` already gives a program. `Get`, `Index`, `Len`, `Text`, `Int`, `Float`, `Bool` and `Set` reach into a tree as `json.Value`'s do.

## The reader

`Unmarshal<T>(text)` reads a document into a struct, a `map[string]V`, or a `Value`, the tree, whose root is a table; this note first gave the tree a function of its own, `Parse`, which `Unmarshal<toml.Value>` makes one more way to do one thing. A document is read whole, as it is short and its tables may be defined in any order: a struct's field can be given by a table defined anywhere in the document.

**One pass into nodes, then the values.** The parse writes the document into a list of nodes, each a table, an array or a value, its parent's children linked from it, as `x/xml`'s `Decode` builds its tree, and the values of its scalars into a list of their own: no recursion, however deep arrays and inline tables nest. A table of many keys finds a key through a map of them, as `x/xml` finds its attributes, so that it is read in time linear in them. A struct is read from the nodes, a string taken out of its node and not copied, and never builds the tree; the tree is built with a stack of the nodes being walked, each table and array from its children's values once they are built. The nodes and the keys are made room for at once, from the length of the text, up to 65,536 of each, which keeps a long document of few nodes from being given room for many, so that they are not grown and copied as a document is read: measured, this, the values kept apart from the nodes, and each table's fields made at their size, brought the bytes a document of a thousand servers allocates from 5.3 MB to 2.3 MB.

**The key being read** is kept in one buffer, a key added as a field is read and dropped after, and made a string only for an error, so that reading a field allocates nothing for it; the writer keeps the key being written the same way.

**What a document may define, and when.** The specification's rules, each a state of a table node: a table defined by its header, `[a]`, is defined once; one only made by a longer header, `[a.b]`, may be defined later; one defined by dotted keys, `a.b = 1`, is not defined again by a header, and gives its sub-tables headers of their own; an inline table and a static array are whole, and nothing is added to them; an array of tables, `[[a]]`, is not a static array, and a key is defined once. Each is refused with the line and the column of the key that breaks it.

**Errors** say where, the line and the column counted from 1, the column in characters, and what TOML allows there: `toml: line 3, column 9: a number has no leading zero`; a value read into a field says the dotted key of it instead, `toml: the key servers.port: the integer 70000 is past the range of u16`. The text is UTF-8, every character one TOML allows: control characters other than tab are refused, in a comment as in a string.

## Records and structs

A field is read from the key of its name, or the one `toml.Name("key")` gives, and `toml.Skip` leaves it out. Its type is a string, a bool, an integer of any width, its range checked, a float, `time.Time`, read from an offset date-time, `time.PlainDateTime`, `time.PlainDate`, `time.PlainTime`, a `Value`, which takes the value as it is, a struct, read from a table, a slice, read from an array, of tables for a slice of structs, a `map[string]V`, read from a table whose keys the program does not know, an option, `None` when the key is not there, or a type that implements `toml.Marshaler` and `toml.Unmarshaler`, which read and write a `Value`. Any other type is refused where the program is compiled. A key no field takes is passed over; a field with no key takes its default, `None`, `""` or an empty slice, or is refused.

`Marshal(value)` writes a struct, a `map[string]V`, its keys in order, or a `Value` that is a table as a document: the fields that are values first, as `key = value`, then, in the order of the fields, each struct or map as a table, `[name]`, and each slice of structs as an array of tables, `[[name]]`, nested under their parent's name, as the specification requires keys before sub-tables. A struct inside an array is written as an inline table. A `None` writes nothing; a float that is whole is written with `.0`, so it reads back a float; infinities and not-a-number as TOML writes them; a key that is not bare is quoted; an offset date-time in the offset it was read with, a `time.Time` in UTC. What would not read back is refused: a key a table gives twice, an offset of no whole minutes or past 23:59, text that is not UTF-8.

**Nesting has a limit.** A struct within a struct is read and written by a call of the same generic function for its type, as `encoding/json` reads one, so a type that holds itself recurses as deep as the document nests: arrays and tables nested deeper than 128 are refused, read or written, the limit `encoding/json` keeps, since a task's stack does not grow. The writer counts the levels as the reader does, the root at none, each value one more than what holds it, an array of tables a level and each of its tables one more, so that it writes nothing the reader refuses. A tree is written with a stack of the tables and arrays being written, as it is built, with no recursion.

## Memory

The nodes, their values and texts and the stack of open arrays and inline tables are owned by the parse and dropped when it ends; `Unmarshal` gives the caller the values it owns, the tree among them. `Marshal` writes into a buffer it owns. Nothing is shared between tasks, nothing needs a collector, and no recursion is on the parse's path; the one recursion is a struct's, bounded by its limit.

## What is left out

- **What TOML 1.1 changes**, which the issue leaves to a later version: newlines and a trailing comma in an inline table, a time without its seconds, `\e` and `\xHH` in a string; a document that uses one is refused, as TOML 1.0 refuses it.
- **Comments and layout,** which a document read and written does not keep: a program that edits a document by hand keeps the text.

## Tests

The official `toml-test` suite, release 2.2.0, kept beside the package in `toml/testdata/toml-test`, its `tests` directory and its licence, MIT, unchanged: every case of TOML 1.0.0 its `files-toml-1.0.0` lists, 205 valid documents read to the values the suite's JSON gives, compared as its runner compares them, and 474 invalid ones refused. The package's own tests: every type, every refusal with its line and column, the rules of definition, structs read and written back to the same values, every kind of field.

## Measured

Beside Go's `BurntSushi/toml`, the library Go programs use, and compared with Rust's `toml`, on one machine named with its system and compilers, every row behind reported first: a document read into a struct and written from one, and read as a tree.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 82b2115 with Apple clang 21.0.0, and Go 1.27.4 with `github.com/BurntSushi/toml` 1.6.0, the median of five runs (`toml/bench/`, `make bench BENCHED=toml COUNT=5`). Each row reads or writes the same document: a title, an owner table, and an array of 1,000 tables of servers, each with six keys, an array of two strings and an offset date-time among them, 147,023 bytes.

**Behind first:** no row and no cell is behind.

| Row | `x/toml` | Go |
|---|---|---|
| `Unmarshal`, the document into structs | 0.77 ms, 7,036 allocs, 2.34 MB | 6.52 ms, 75,135 allocs, 4.38 MB |
| `Unmarshal<toml.Value>`, the document as a tree | 0.92 ms, 15,060 allocs, 2.74 MB | 5.04 ms, 50,129 allocs, 3.40 MB |
| `Marshal`, the structs as a document | 0.19 ms, 24 allocs, 0.47 MB | 4.76 ms, 97,065 allocs, 2.41 MB |

The tree's row is Go's read into a `map[string]any`, its own tree.
