# x/xml: the design

Status: built. This note is the package's design; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/xml`; its measurements end this note.

## What it is

XML 1.0, fifth edition, and Namespaces in XML 1.0, third edition: a streaming reader of tokens, a writer, and values read into a struct and written from one through reflection at compile time, as `encoding/json` reads and writes a struct. The reader is a *non-validating processor* as section 5.1 of the specification defines one: it checks that a document is well formed, and that it is namespace-well-formed, reads the document's internal DTD subset, and does not read external entities.

The names are those of Go's `encoding/xml` where it has the thing, `NewDecoder`, `Token`, `StartElement`, `EndElement`, `CharData`, `Comment`, `ProcInst`, `Directive`, `Name`, `Attr`, `NewEncoder`, `EncodeToken`, `Encode`, `EncodeElement`, `Decode`, `DecodeElement`, `Unmarshal`, `Marshal`, `Indent`. The attributes a struct's fields carry are named for what they make a field, `xml.Element`, `xml.Attribute`, `xml.Text`, `xml.Space`, and `xml.Skip` as `encoding/json` and `x/csv` name it: building it showed that `xml.Name` and `xml.Attr`, which this note first gave them, are the token's types, which Go's names keep.

## Well-formedness, as a non-validating processor

Section 5.1 asks of a non-validating processor what it asks of any: to check every well-formedness constraint of the document entity and of the internal DTD subset; to read the internal subset's declarations, up to the first reference to a parameter entity it does not read, and use them to replace internal entity references, to normalize attribute values and to supply attributes' default values. It does not ask it to read external entities, and this reader reads none: neither the external DTD subset, nor an external parameter or general entity. So nothing outside the document is ever fetched or opened, which keeps out the attacks external entities carry, a file read or a request made on the document's word.

What the reader checks:
- **The document's grammar**, production by production: the prolog, one root element, elements, attributes, character data, CDATA sections, comments, processing instructions, character and entity references, the XML declaration, its version, encoding and standalone parts, in their order.
- **The characters**: every character is one the `Char` production allows; names are made of the fifth edition's name characters, `NameStartChar` and `NameChar`; `]]>` is not in character data; `--` is not in a comment; a processing instruction's target is not `xml` in any case but the declaration's.
- **The internal subset**: the syntax of every markup declaration, element, attribute list, entity and notation, comments and processing instructions between them, and parameter entity references only between declarations; entities declared there are used, internal general entities expanded where they are referenced, with their replacement text parsed as content and balanced, elements started in an entity ended in it; no entity refers to itself, directly or not; no `<` in an attribute value once expanded; no reference to an unparsed entity in content.
- **References**: a character reference names a `Char`; an entity reference names a declared entity, unless the document has an external subset or a parameter entity it did not read and is not standalone, as the constraint *Entity Declared* allows.
- **Attributes**: no attribute twice in one tag; values normalized as section 3.3.3 says, white space replaced by spaces, and declared non-CDATA values collapsed; default values supplied from the attribute lists read.
- **Namespaces**: every prefix used is declared; `xml` and `xmlns` are bound only as the specification binds them; no prefix is undeclared, as Namespaces in XML 1.0 does not allow; no two attributes of a tag have one expanded name; names hold no colon but a prefix's.

A document that breaks one is an `Error` with its line and column, and the reader stops: a fatal error, section 1.2 says, ends normal processing.

**Entity expansion has a limit.** An internal entity may refer to others, and a small document can expand to gigabytes, the "billion laughs". The reader counts the bytes it expands, and the attributes it supplies from their declared defaults, which a short declaration can make many of, and refuses a document once they pass the bytes it read by a factor, 100 by default, after a first allowance, 8 MiB: the limits and the method of expat's protection. `MaxExpansion` and `ExpansionFactor` change them.

**No input costs time quadratic in its size.** A tag's attributes are checked for one given twice, the namespaces in scope searched for a prefix, an attribute list's names for one declared twice, through a set or a map once they are many; while they are few, comparing each is the faster, and the reader switches at 16.

**Encodings.** UTF-8, the default, and UTF-16, little- or big-endian, by its byte order mark, are the two every processor reads; and US-ASCII and ISO-8859-1, named in a declaration, since documents in use carry them. Any other declared encoding is refused, which the specification allows: a fatal error, for an encoding the processor cannot read. Input in UTF-16 or ISO-8859-1 is converted to UTF-8 as it is read, so the parse reads UTF-8 alone; line breaks are normalized as the document is read.

## The reader

`NewDecoder(r mut R)` makes a `Decoder<R>` over any `io.Reader`. `Token()` reads the next token and lends it until the decoder is asked anything else, `Result<(ref Token)?, Error>`, as `x/csv`'s `Read` lends a record. A `Token` is one of the kinds Go's are, `StartElement`, `EndElement`, `CharData`, `Comment`, `ProcInst` and `Directive`, a DOCTYPE given as its text, and gives what it holds lent: `Name()`, a `Name` of the element's namespace, its prefix and its local name; `Attrs()`, which walks its attributes, each an `Attr` of a `Name` and a value, and `Attr(space, local)`, one by its name; `Text()`, the character data with its references replaced, a comment's text, a processing instruction's. A program copies what it keeps. An empty element gives a `StartElement` and an `EndElement`, as Go's does.

**The prefix is kept.** Go's `Name` holds the namespace and the local name, and a document read and written back by Go loses the prefixes it was written with, a long-standing complaint of its users; `Name` holds the prefix as well, so that `EncodeToken` writes a token read as it was read, and a program that writes one names the prefix it wants or leaves it empty.

**The token's text.** The decoder keeps one buffer for a token's text and one for its attributes' bounds, reused from token to token, so reading a document allocates nothing a token once they have grown; a string is lent by `[]byte.Text()`.

**The buffer and the scan.** The decoder reads its input in blocks into a buffer it owns. A token is found, then parsed: the scan for a token's end keeps where it is, inside a quoted attribute value, a comment, a CDATA section, so that a token the end of the buffer cuts is scanned on from where it stopped, each byte looked at once however the input arrives, as `x/csv`'s reader goes on from the byte it stopped at.

**Entities in content.** An entity's replacement text that holds markup is read as input of its own, on a stack of inputs, the document's at the bottom: tokens come from the top one until it ends, and an element it starts must end in it.

## The writer

`NewEncoder(w mut W)` makes an `Encoder<W>` over any `io.Writer`, with a buffer it owns. It writes tokens, `StartElement`, `EndElement`, `CharData`, `Comment`, `ProcInst`, `Directive`, and `EncodeToken` a token a `Decoder` read, checking that each is well formed: an end that matches its start, a name that is a name, a comment without `--`, a processing instruction without `?>`, text of characters a document holds, and escaping text and attribute values, `&`, `<`, `>`, quotes, and the white space that would not read back as itself. A namespace an element or an attribute is in is declared where it is not in scope, under the prefix its name gives, the default namespace for an element given none, or a prefix made up for an attribute given none, which has no default namespace. A prefix in scope for another namespace is never bound again by an attribute, which would move the element, or an attribute written before it, to another namespace; the attribute is written under another prefix. Every name, namespace and text is checked before anything of its token is written, and a token refused partway, or a value `Encode` refuses, by a field's `Marshaler` among others, writes nothing: the Encoder puts its buffer and its namespaces back, and holds a value's bytes until it is written whole. An element with no content is written `<name/>`: its start tag's `>` waits for what comes next. Its options are its exported fields, as `x/csv`'s writer's are, `Prefix` and `Indent`, which lay elements out on lines, where this note first gave a method. `Flush` writes the buffer out. It checks tokens, not the document: a program may write fragments, or several elements one after another, as a stream of records is written.

## Records and structs

`Decode<T>()` reads the next element into a struct `T`, `DecodeElement<T>()` the element whose start tag `Token` gave last, as a stream of records is read, and `Unmarshal<T>(text)` a document's root; `Encode(value)`, `EncodeElement(name, value)` and `Marshal(value)` write one. A field is:
- **an element**, by default, named as the field is or as `xml.Element("local")` names it, in the namespace `xml.Space("uri")` gives, none for `""`; without it, read by its local name in any namespace and written in its struct's element's, as the children of an element in a default namespace are;
- **an attribute**, named as `xml.Attribute("local")` says, or as the field is when it says `""`;
- **the element's character data**, marked `xml.Text`, its runs between child elements joined;
- **left out**, marked `xml.Skip`.

The element a struct is written as is named by `xml.Element` written on its type, since reflection at compile time gives a type's fields and not its name; `Encode` refuses a type without one where the program is compiled, and `EncodeElement` names the element itself.

**An element is read whole, then into the struct.** A struct is built in one expression, its fields in their declared order, and an element's children come in the document's: `Decode` reads the element into a tree of its elements, their names, attributes and text in one buffer the `Decoder` keeps from one `Decode` to the next, its children linked, built with a stack of the open elements and no recursion, and then builds the struct from it, each field looking for its element or attribute. A struct with a field that declares a default has no zero value, so a struct is not made empty and then filled.

**Nesting has a limit.** A nested struct is read and written by a call of the same generic function for its type, as `encoding/json` reads one, so a type that holds itself recurses as deep as the element, or the value, nests: an element nested deeper than 128 is refused, and so is a value whose structs nest deeper, the limit `encoding/json` keeps, since a task's stack does not grow.

A field's type is a string, a bool, a number, an option, empty for `None`, a type that implements `xml.Marshaler` and `xml.Unmarshaler`, a struct, an element of its own, or a slice of any of those, the element repeated. Any other type is refused where the program is compiled. An element or attribute the struct has no field for is passed over; a field with no element or attribute takes its default, `None`, `""` or an empty slice, or is refused.

## Memory

A `Decoder` holds a mut borrow of its input and owns its buffers, the token's, the tree `Decode` reads into, and the stack of entity inputs, whose texts are the entities' replacement texts it owns; a token is lent by `Token` as a `ref Token`, which the checker holds the program to, so no lent name or text outlives the next `Token`. An `Encoder` holds a mut borrow of its output and owns its buffer and a scratch buffer a number's text is made in. `Decode` builds values the caller owns. Nothing is shared between tasks, nothing needs a collector, and a recursion on the parse's path is none: elements nest on a stack of their names, entities on a stack of inputs, an attribute's entities on a stack of the texts being read, the internal subset's parameter entities likewise, so a deep document grows a slice, not the task's stack. The one recursion is a struct's, above, bounded by its limit.

## What is left out

- **Validation** against a DTD: element content models, ID and IDREF, required attributes; the reader is not a validating processor.
- **External entities**, the external DTD subset among them: never read, as above.
- **XML 1.1**, its line ends and its name characters; a document that declares version 1.1 is read as 1.0 would read it, as section 2.8 allows a 1.0 processor.
- **Encodings beyond the four**, refused.
- **XML Schema, XPath, XSLT and canonical XML**, subjects of their own.

## Tests

The W3C XML Conformance Test Suite, xmlts20130923, every case that applies to a non-validating processor of XML 1.0 fifth edition with namespaces that reads no external entity: 1,899 of its 2,585, one more in its catalogues standing inside a comment. The 951 cases that are not well formed are refused; the 948 that are, valid or not, are read, and the 250 of those whose output the suite gives in James Clark's first canonical form, and that refer to no external entity, are read to that output exactly: their character data, attribute values normalized and defaulted, entities expanded and names as written. The others are counted by why they do not apply: 274 test XML 1.1; 310 hold for editions before the fifth, whose name characters were others; 27 test optional errors a processor may report or not; 66 are not well formed only inside an external entity, which this reader does not read; 9 test documents without namespaces.

The suite is not kept in this repository: one of its collections, James Clark's `xmltest`, grants redistribution only as its own unmodified archive. `make xml-suite` fetches `https://www.w3.org/XML/Test/xmlts20130923.tar.gz`, 641,522 bytes, checks its SHA-256, `9b61db9f5dbffa545f4b8d78422167083a8568c59bd1129f94138f936cf6fc1f`, and unpacks it where the tests read it, `XML_SUITE`, and `make test` then runs it; CI does the same. Without it, the suite's test says it is skipped, and the package's own tests still run: namespaces by their specification's examples, every token kind, every refusal with its line and column, entity expansion and its limit, the encodings, the writer, and structs read and written, every kind of field.

## Measured

Beside Go's `encoding/xml`, the reference, in Go's standard library, on one machine named with its system and compilers, every row behind reported first: a document read as tokens, whole and in small reads, read into structs and written, copied token by token, and a large file read for its time and peak memory.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 82b2115 with Apple clang 21.0.0, and Go 1.27.4 with `encoding/xml`, the median of five runs (`xml/bench/`, `make bench BENCHED=xml COUNT=5`). Each row reads or writes the same document: a root in a default namespace holding 10,000 person elements, each with two attributes and four elements of text, a predefined entity in one of four and character references in one of five, 1,707,755 bytes.

**Behind first:** no row and no cell is behind.

| Row | `x/xml` | Go |
|---|---|---|
| `Token`, every token lent | 9.34 ms, 17 allocs, 34 KB | 28.46 ms, 460,015 allocs, 14.2 MB |
| `Token`, the input giving 1,500 bytes a read | 9.13 ms, 17 allocs, 34 KB | 29.04 ms, 460,017 allocs, 14.2 MB |
| `DecodeElement`, each person into a struct | 10.98 ms, 40,033 allocs, 0.50 MB | 36.39 ms, 620,016 allocs, 19.7 MB |
| `Encode`, each person from a struct | 4.78 ms, 12 allocs, 34 KB | 8.35 ms, 29,909 allocs, 1.48 MB |
| `Token` and `EncodeToken`, the document copied | 15.06 ms, 27 allocs, 68 KB | 35.80 ms, 460,023 allocs, 14.2 MB |

`DecodeElement`'s allocations are the struct's four strings a person, which the program owns.

**A file.** Reading a 102 MB file of 600,000 such persons as tokens took 0.58 s with a peak of 2.1 MB, where Go took 1.73 s with a peak of 11.3 MB, the median of five runs.
