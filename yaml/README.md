# x/yaml

YAML 1.2.2: a stream read into a struct and written from one, or read as a tree of nodes that keeps its styles and comments, for a program that does not know its shape or edits a document by hand.

```go
import "x/yaml"
```

```go
struct Database {
	Host  string @yaml.Name("host")
	Ports []u16  @yaml.Name("ports")
}

struct Config {
	Title    string   @yaml.Name("title")
	Database Database @yaml.Name("database")
	Debug    bool?    @yaml.Name("debug")
}

config := yaml.Unmarshal<Config>(document)?
config.Debug = Some(true)
written := yaml.Marshal(ref config)?

tree := yaml.Unmarshal<yaml.Node>(document)?    // its comments, styles and anchors kept
database := tree.Get("database") ?? return
same := yaml.Marshal(ref tree)?                 // written as it was read

decoder := yaml.NewDecoder(stream)
for {
	event := decoder.Decode<Event>()? ?? break
	handle(event)
}
```

## What is covered

- **The whole of the syntax:** block and flow collections, the five styles of scalars with every escape and every rule of folding and chomping, explicit and implicit keys, anchors and aliases, tags with their handles, directives, streams of several documents. A stream that breaks a rule is refused with its line and column.
- **The core schema:** null, booleans, integers in decimal, octal and hexadecimal, and floats with the infinities and not-a-number; everything else a string. `yes`, `no`, `on` and `off` are strings, as YAML 1.2 makes them. A tag of the core schema decides a scalar's type; no tag constructs a type of the program's.
- **Structs:** `Unmarshal` reads a document into a struct, a `map[string]V`, a slice or a `yaml.Node`, and a `Decoder` reads a stream's documents one at a time; `Marshal` writes one, and an `Encoder` writes documents one after another. A field is read from the key of its name or the one `yaml.Name` gives, `yaml.Skip` leaving it out; of a string, a bool, a number of any width, its range checked, a struct, a slice, a `map[string]V`, an option, a `yaml.Node`, or a type that implements `yaml.Marshaler` and `yaml.Unmarshaler`. A key no field takes is passed over; null and a missing key give a field its default, `None`, `""` or an empty slice or map, or are refused. A key a mapping gives twice is refused.
- **The tree:** `yaml.Node`, as `yaml.v3`'s: its kind, style, tag, value, anchor, content, line and column, and its comments, those before it, the one after it on its line, and a document's after its last node. An alias holds a copy of the node its anchor names, so that a node is whole on its own. `Get`, `Index` and `Len` reach into it, through documents and aliases.
- **The writer:** block style, two spaces to a level; a string plain when it reads back as the same string, literal when it holds lines, double-quoted otherwise; a float always with a point or an exponent, so that it reads back a float; a map's keys in order. A tree is written in its own styles, with its anchors, tags and comments, but those within a flow collection. A key too long to stand before its `:` is written `? key`, then `: value`. What would not read back is refused: an alias naming no anchor written before it, text that is not UTF-8.
- **Bounds:** collections nested deeper than 1,000 are refused, read or written, an alias's copy counted where it stands. The copies aliases make are refused past the first 10,000 once they pass `yaml.v3`'s share of all the nodes read, 99% of a small document's, falling to 10% of a document of 4,000,000 nodes, so that the billion laughs is refused before it is copied. No input costs time quadratic in its size: a struct's fields are found in a mapping of many keys through a map of them, and the tag handles through a map of them.
- **Errors** say where: the line and column of a stream's, `yaml: line 2, column 1: a flow sequence's entries are separated by , and closed by ]`, the dotted key of a value's, `yaml: the key database.ports: the integer 70000 is past the range of u16`.

## What is left out

- **YAML 1.1:** its booleans `yes`, `no`, `on` and `off`, its sexagesimal numbers, its merge keys `<<`.
- **Tags that construct a program's types.**
- **UTF-16 and UTF-32 streams:** a stream is read as UTF-8, its byte order mark passed over.
- **Folding on writing:** a folded scalar of several lines is written literal, holding the same text.
- **Comments within a flow collection,** on writing: a flow collection is written on one line.

## Conformance

The official `yaml-test-suite`, its data release of 2022-01-17, kept in `testdata/yaml-test-suite`: all 402 of its cases. The 94 it marks as errors are refused; the other 308 are read to the events the suite gives, and read as trees, written, and read back to the same trees; the 279 that give their values as JSON are read to the same values.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 82b2115 with Apple clang 21.0.0, and Go 1.27.4 with `gopkg.in/yaml.v3` 3.0.1, the median of five runs (`bench/`, `make bench BENCHED=yaml COUNT=5`). Each row reads or writes the same document: a title, an owner, and a sequence of 1,000 servers, each a mapping of six keys with a flow sequence of two strings among them, 113,025 bytes.

**Behind first:** no row and no cell is behind.

| Row | `x/yaml` | Go |
|---|---|---|
| `Unmarshal`, the document into structs | 3.80 ms, 16,043 allocs, 3.63 MB | 7.20 ms, 96,108 allocs, 4.23 MB |
| `Unmarshal<yaml.Node>`, the document as a tree | 3.56 ms, 15,039 allocs, 3.49 MB | 5.89 ms, 73,094 allocs, 3.66 MB |
| `Marshal`, the structs as a document | 0.25 ms, 20 allocs, 0.45 MB | 6.31 ms, 44,092 allocs, 25.1 MB |
| `Marshal`, the tree as a document | 0.33 ms, 18 allocs, 0.44 MB | 6.64 ms, 33,078 allocs, 24.8 MB |

Reading into structs goes through the tree, as `yaml.v3`'s does: the tree's nodes are most of the bytes in both reading rows.
