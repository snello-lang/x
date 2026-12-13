# x/xml

XML 1.0, fifth edition, with Namespaces in XML 1.0: a streaming reader of tokens, a writer of them, and elements read into a struct and written from one.

```go
import "x/xml"
```

```go
d := xml.NewDecoder(mut file)
for {
	token := d.Token()? ?? break                  // lent until the next read: nothing copied
	if token.Kind() == xml.StartElement {
		fmt.Println(token.Name().Local, token.Attr("", "id") ?? "")
	}
}

e := xml.NewEncoder(mut out)
e.StartElement(xml.Name{Local: "greeting"}, ref []xml.Attr{})?
e.CharData("hello & welcome")?                  // escaped: hello &amp; welcome
e.EndElement(xml.Name{Local: "greeting"})?
e.Flush()?

struct Person @xml.Element("person") {
	ID     int      @xml.Attribute("id")
	Name   string   @xml.Element("name")
	Phones []string @xml.Element("phone")
}

person := xml.Unmarshal<Person>("<person id=\"7\"><name>Ada</name></person>")?
text := xml.Marshal(ref person)?
```

## What is covered

- **Well-formedness, as a non-validating processor:** every production and well-formedness constraint of XML 1.0, fifth edition: one root element, elements nested and closed, attributes given once, the characters a document may hold, names of the fifth edition's characters, comments without `--`, character data without `]]>`, character and entity references, the XML declaration in its place and form. A document that breaks one is refused with its line and column.
- **The internal DTD subset:** every markup declaration read and checked; general entities expanded where they are referenced, an entity holding markup read as content of its own, whose elements end in it; parameter entities read between declarations; attribute defaults supplied and values normalized as declared; no entity referring to itself.
- **External entities are never read:** neither the external subset nor an external entity, so a document fetches and opens nothing; the declarations after a parameter entity not read are passed over, as section 5.1 says.
- **Entity expansion has a limit,** expat's: 8 MiB, then 100 times the bytes read, the attributes supplied from defaults counted, `MaxExpansion` and `ExpansionFactor` to change them; the billion laughs is refused before it is expanded. No input costs time quadratic in its size: many attributes or namespaces are looked up through a set or a map.
- **Encodings:** UTF-8, UTF-16 by its byte order mark, US-ASCII and ISO-8859-1 by the declaration, each read as UTF-8; line breaks normalized.
- **Namespaces:** names resolved to their namespace and kept with the prefix they were written with, every constraint of Namespaces in XML 1.0 checked.
- **Tokens lent:** `Token` lends each token until the next read, its name, attributes and text from buffers reused, so reading allocates nothing a token.
- **The writer:** each token checked before it is written, and nothing written of one refused; text and attribute values escaped, namespaces declared where they are not in scope, never rebinding a prefix in use; an empty element written `<name/>`, `Prefix` and `Indent` to lay elements out; `EncodeToken` writes a token read, so a document is copied token by token.
- **Structs:** `Decode`, `DecodeElement` and `Unmarshal` read an element into a struct; `Encode`, `EncodeElement` and `Marshal` write one. A field is an element, `xml.Element` naming it, an attribute, `xml.Attribute`, the element's character data, `xml.Text`, or left out, `xml.Skip`, in the namespace `xml.Space` names; of a string, a bool, a number, an option, a struct, a slice of them, or a type that implements `xml.Marshaler` and `xml.Unmarshaler`.

## What is left out

- **Validation** against a DTD: content models, ID and IDREF, required attributes.
- **External entities,** never read, the external DTD subset among them.
- **XML 1.1;** a document that declares it is read as 1.0 reads it.
- **Encodings beyond the four,** refused.
- **XML Schema, XPath, XSLT and canonical XML.**

## Conformance

The W3C XML Conformance Test Suite, `xmlts20130923`: all 1,899 of its 2,585 cases that apply to a non-validating processor of XML 1.0, fifth edition, with namespaces, that reads no external entity. The 951 cases not well formed are refused; the 948 well formed are read, and the 250 of those the suite gives an output for in James Clark's canonical form, that refer to no external entity, are read to that output exactly. `make xml-suite` fetches the suite, which is not kept here, and checks its SHA-256; `make test` then runs it.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 82b2115 with Apple clang 21.0.0, and Go 1.27.4 with `encoding/xml`, the median of five runs (`bench/`, `make bench BENCHED=xml COUNT=5`). Each row reads or writes the same document: a root in a default namespace holding 10,000 person elements, each with two attributes and four elements of text, a predefined entity in one of four and character references in one of five, 1,707,755 bytes.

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
