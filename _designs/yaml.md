# x/yaml: the design

Status: built. This note is the package's design; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/yaml`; its measurements end this note.

## What it is

YAML 1.2.2: a stream read into events, the events into a tree of nodes, and the nodes into a struct through reflection at compile time, as `encoding/json` reads a struct; a struct, a tree or a value written as YAML. The names are `gopkg.in/yaml.v3`'s where it has the thing, `Node`, `Kind`, `Style`, `Unmarshal`, `Marshal`, `NewDecoder`, `Decode`, `NewEncoder`, `Encode`, and the attributes a field carries are `encoding/json`'s and `x/csv`'s, `yaml.Name`, `yaml.Skip`, since a program reads the packages' structs alike.

## The reader, in three layers

The reader is libyaml's design, YAML's reference implementation in C, from which `yaml.v3` was ported: each layer is the specification's, and each is tested on its own by the suite.

- **The scanner** reads the characters into tokens: the stream's and the documents' starts and ends, directives, the block and flow indicators, keys and values, anchors, aliases, tags and scalars in each of their five styles. It keeps the indentation of the block collections open, on a stack, and the places a simple key may start, one for each level of flow collections, which is how YAML's grammar, written for a reader that looks ahead without bound, is read with a lookahead of a few characters. It holds YAML 1.2's rules where libyaml holds 1.1's: tabs separate but never indent, a flow collection's lines are indented past their block's, a `:` right after a quoted key or a flow collection is a value's indicator, and a block scalar's last line is ended by the stream's end as by a line break.
- **The parser** reads the tokens into events, the YAML specification's serialization tree read in order: a stream, its documents, each document's collections and scalars, an alias, with their anchors and tags, and their styles.
- **The composer** builds a document's events into a tree of `Node`s.

Every layer keeps its state in stacks and loops, so that no recursion is on the read's path, however deep a document nests.

The whole of the syntax is read: block and flow collections, the five styles of scalars with every escape and every rule of folding and chomping, explicit and implicit keys, anchors and aliases, tags with their handles, directives, streams of several documents. A stream that breaks a rule is refused with its line and column.

**The tree, built from the events directly.** The children of the collections open wait in one list, in order, and each collection takes its own when it ends, in content allocated to their number, so that no collection grows and copies its content as it is read. This note first had the composer write a list of nodes, an arena, which a struct was read from and the tree built from; measured on a document of a thousand servers, the arena beside the tree took 7.8 MB to read the document into structs and 10.7 MB to read its tree, where `yaml.v3` takes 4.2 MB and 3.7 MB, and the tree alone takes 3.6 MB and 3.5 MB. A struct is read from the tree, as `yaml.v3` reads one, each string taken out of its node rather than copied.

**Styles and comments are kept.** A `Node` holds its kind, its tag, its value, its style, plain, quoted, literal, folded or flow, its anchor, its line and column, and its comments: those on the lines before it, the one after it on its line, and, for a document, those after its last node, so that a program that edits a document by its tree and writes it keeps how it was written, as `yaml.v3`'s nodes do. A comment after a block scalar's header is that scalar's; the writer writes a line comment on its line, a key's and its value's together, since a line of its own would end a block scalar it follows.

**An alias holds a copy of the node its anchor names**, its `Value` the anchor and its `Content` the copy, so that every node is owned by its parent, nothing is shared, and a node is whole on its own, a struct's field of type `Node` too. This note first had an alias hold the index of its target in the document's list of nodes; with no list, a copy is what keeps a tree whole without sharing. An alias may name only a node that has ended: one within the node it names is refused, as it would make a tree hold itself. `Get`, `Index` and `Len` reach into a tree, through documents and aliases.

**The core schema.** A scalar's type is the YAML 1.2 core schema's: `null`, `~` and the empty plain scalar are null; `true` and `false` in three cases are booleans; integers in decimal, `0o` octal and `0x` hexadecimal; floats with `.inf`, `-.inf` and `.nan`; everything else, and every quoted scalar, a string. `yes`, `no`, `on` and `off` are strings, as YAML 1.2 makes them: YAML 1.1's booleans are left out. A scalar tagged `!!str`, `!!int`, `!!float`, `!!bool` or `!!null` is that type; any other tag is kept on its node, and no tag constructs a type of the program's, which keeps out the attacks such tags carry.

**Bounds.** A document's nesting is refused past 1,000 levels, deeper than any written by hand and shallow enough for the stacks it fills, and so is a tree's or a value's written deeper. An alias is refused when the copy it makes would nest the tree past that depth, each anchor's node keeping its height for it, so that a value read from a tree, a struct's recursion included, goes no deeper. Each alias copies the nodes its anchor's node holds, and each anchor's node is copied once for the aliases after it, so the composer counts the copies, and refuses a document once they pass a first allowance, 10,000, and their share of all the nodes read passes the one allowed: 99% for a document of up to 400,000 nodes, falling in proportion to 10% for one of 4,000,000 and more, the ratio `yaml.v3` holds aliases to, so that a small document makes a tree of at most some 400,000 nodes: the billion laughs is refused before it is expanded. An anchor's node is copied when it ends, whether an alias names it or not, so a document whose anchored nodes come to some 400,000 is refused by the same bound. This note first took a factor of 100 over the nodes read, `x/xml`'s method after expat's; measured, a document of 40 KB made 2,000,000 nodes, 465 MB, within it, since a node is some 200 bytes where expat counts bytes. No input costs time quadratic in its size: a struct's fields are found in a mapping of many keys through a map of them, below, and the tag handles through a map of them.

## Values and structs

`Unmarshal<T>(text)` reads the stream's first document into a value of type `T`: a struct, each field from the key of its name, or the one `yaml.Name` gives, `yaml.Skip` leaving it out; a field is a string, read from any scalar but null, a bool, a number of any width, its range checked, a float, read from an integer too, an option, `None` for null or no key, a slice, a `map[string]V`, a struct, a `Node`, taking the node as it is, or a type that implements `yaml.Marshaler` and `yaml.Unmarshaler`. A key no field takes is passed over; a field the document gives no key or null for takes its default, `None`, `""` or an empty slice or map, or is refused: null and a missing key are one, as they are to a program that writes either. A `Decoder` reads the documents of a stream one at a time; it is given the stream whole, as text, as a document is read whole. A stream that is not YAML is refused by that read and every later one; a value refused leaves the next document to be read.

**A key given twice** is refused when a mapping is read into a struct or a map, the same text of the same type, a mapping of more than 16 keys checked through a map of them, which the struct's fields are then found through; a tree keeps it, as the suite reads such a document as YAML, so that a program can read any stream the specification allows. This note first refused one in the composer.

`Marshal(value)` writes a value as one document in block style, two spaces to a level, a sequence under a key indented: a struct as a mapping of its fields in their order, a slice as a sequence, a `map[string]V` with its keys in order, `None` as null, a string plain when it reads back as the same string, literal when it holds lines, double-quoted otherwise, a float always with a point or an exponent; a `Node` as its kind and style say, with its anchor, its tag and its comments, an empty collection and a flow one in flow style, a scalar in its own style when that reads back as the same scalar, a folded scalar of more than one line as a literal one, which holds the same text, an empty item of a flow sequence as `null`. A key too long to stand before its `:`, 1,000 bytes as it is written, is written `? key` and `: value`, in flow as in block. What would not read back is refused: an alias naming no anchor written before it, a document holding more than one node, text that is not UTF-8. An `Encoder` writes documents one after another, `---` between them.

**Nesting has a limit.** A struct within a struct is read and written by a call of the same generic function for its type, as `encoding/json` reads one, so a type that holds itself recurses as deep as the document nests, bounded by the same 1,000 levels.

## Errors

An `Error` says where, the line and the column, counted from 1, and what YAML allows there; a value's error says the key it stands under, as `x/toml`'s does: `yaml: line 2, column 1: a flow sequence's entries are separated by , and closed by ]`, `yaml: the key database.ports: the integer 70000 is past the range of u16`.

## Memory

The reader holds the stream lent, and the tokens, the events and the nodes waiting for their collection in lists it owns and reuses; the tree's nodes are owned by their parents, an alias owning its copy, so that nothing is shared and nothing needs a collector. The one recursion is a struct's within a struct, bounded by the nesting limit.

## What is left out

- **YAML 1.1:** its booleans `yes`, `no`, `on`, `off`, its sexagesimal numbers, its merge keys `<<`.
- **Tags that construct a program's types**, as above.
- **UTF-16 and UTF-32 streams**: the reader reads UTF-8, its byte order mark passed over.
- **Folding on writing:** a folded scalar of several lines is written literal.
- **Comments within a flow collection** on writing: a flow collection is written on one line, its comments left out.

## Tests

The official `yaml-test-suite`, its data release of 2022-01-17, kept beside the package in `yaml/testdata/yaml-test-suite`: all 402 of its cases read into events, the 94 it marks as errors refused and the others read to the events its `test.event` gives; the 279 that give their values as JSON read to the same values by the core schema; and the 308 valid ones read as trees, written, and read back to the same trees. The package's own tests: the core schema's types, every kind of field, the bounds, the comments kept, the writer's choice of style for each kind of text.

## Measured

Beside `gopkg.in/yaml.v3`, the library Go programs use, and compared with Rust's `serde_yaml`, on one machine named with its system and compilers, every row behind reported first: a document read into a struct and written from one, and read as a tree of nodes and written from it.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 82b2115 with Apple clang 21.0.0, and Go 1.27.4 with `gopkg.in/yaml.v3` 3.0.1, the median of five runs (`yaml/bench/`, `make bench BENCHED=yaml COUNT=5`). Each row reads or writes the same document: a title, an owner, and a sequence of 1,000 servers, each a mapping of six keys with a flow sequence of two strings among them, 113,025 bytes.

**Behind first:** no row and no cell is behind.

| Row | `x/yaml` | Go |
|---|---|---|
| `Unmarshal`, the document into structs | 3.80 ms, 16,043 allocs, 3.63 MB | 7.20 ms, 96,108 allocs, 4.23 MB |
| `Unmarshal<yaml.Node>`, the document as a tree | 3.56 ms, 15,039 allocs, 3.49 MB | 5.89 ms, 73,094 allocs, 3.66 MB |
| `Marshal`, the structs as a document | 0.25 ms, 20 allocs, 0.45 MB | 6.31 ms, 44,092 allocs, 25.1 MB |
| `Marshal`, the tree as a document | 0.33 ms, 18 allocs, 0.44 MB | 6.64 ms, 33,078 allocs, 24.8 MB |

Reading into structs goes through the tree, as `yaml.v3`'s does: the tree's nodes are most of the bytes in both reading rows.
