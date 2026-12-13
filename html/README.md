# x/html

Escaping text for HTML and unescaping the character references in it, as the HTML Standard defines them: a program that writes what a user sent into a page escapes it, and one that reads text out of HTML unescapes it. It is not a parser and not a template engine.

```go
import "x/html"
```

```go
html.EscapeString("<a href=\"x\">Tom & Jerry's</a>")
// "&lt;a href=&#34;x&#34;&gt;Tom &amp; Jerry&#39;s&lt;/a&gt;"

html.UnescapeString("caf&eacute; &amp; cr&#232;me &copy 2026 &#x263A;")
// "café & crème © 2026 ☺"

page := []byte("<p>")
html.AppendEscape(mut page, ref comment) // into a buffer the program keeps, nothing allocated
page.Extend("</p>".Bytes())
```

## What is covered

- **`EscapeString` and `AppendEscape`** write `&`, `<`, `>`, `"` and `'` as `&amp;`, `&lt;`, `&gt;`, `&#34;` and `&#39;`, so that the text is safe in an element and in an attribute value quoted either way; every other byte, UTF-8 included, is written as it is. The output is byte for byte Go's `html.EscapeString`'s.
- **`UnescapeString` and `AppendUnescape`** decode every character reference as the HTML Standard's tokenizer decodes one in text:
  - all 2,231 named references of the Standard's table, the 106 legacy ones without their `;` too, by the longest name the text starts with, so `&notit;` is `¬it;`; 93 of them stand for two characters;
  - numeric references, decimal and hexadecimal, with or without `;`: 0, a surrogate and a value past U+10FFFF are U+FFFD, and 0x80 to 0x9F are read as Windows-1252, `&#128;` as `€`, as browsers do;
  - anything that is no reference stays as it is.
- **The table** is the Standard's own `entities.json`, pinned in `testdata/` with its licence, CC BY 4.0, and written into `table.snello` by `generate/`, a Snello program. The tests decode every entry of it.

## What is left out

- **The attribute rule** of the tokenizer, which leaves a reference without `;` followed by `=` or a letter as it is inside an attribute value. `UnescapeString` decodes text, as Go's does.
- **Parsing HTML** and templates: the subjects of packages of their own.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 685f9f8 with Apple clang 21.0.0, and Go 1.27.4, the median of five interleaved runs. Each row works on about a kilobyte of text, a paragraph repeated sixteen times (`bench/`, `make bench BENCHED=html`).

**Behind Go first.** When nothing in the text is to change, Go's functions give back the very string they were given; these borrow their argument and return a string of their own, which is a copy. The search for something to change is as fast as Go's; the copy is the difference. `AppendEscape` and `AppendUnescape` copy into the program's own buffer and allocate nothing.

| Row | `x/html` | Go |
|---|---|---|
| `EscapeString`, nothing to escape | 166 ns, 1 alloc, 1,088 B | 115.6 ns, 0 allocs |
| `UnescapeString`, no `&` | 70.0 ns, 1 alloc, 1,088 B | 16.2 ns, 0 allocs |
| `EscapeString`, a paragraph of markup | 1,616 ns, 1 alloc, 2,112 B | 1,741 ns, 2 allocs, 4,608 B |
| `UnescapeString`, named and numeric references | 2,416 ns, 1 alloc, 1,136 B | 2,645 ns, 2 allocs, 1,792 B |
| `AppendEscape`, a paragraph of markup, into a kept buffer | 1,281 ns, 0 allocs | |
| `AppendUnescape`, references, into a kept buffer | 2,379 ns, 0 allocs | |

A named reference is found by its hash in a table written into the program, so nothing is built when the program starts or at the first call, where Go builds two maps of 2,231 entries at its first unescape.

The design, and why each choice was made, is [docs/design.md](docs/design.md).
