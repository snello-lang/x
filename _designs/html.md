# x/html: the design

Status: built and measured. This note is the package's design; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/html`; its measurements end this note.

## What it is

The escaping and unescaping of text for HTML: a program that writes user text into a page escapes it, and one that reads text out of HTML unescapes its character references. It is not a parser and not a template engine; those are the subjects of their own packages.

| | Go | Rust | `x/html` |
|---|---|---|---|
| Escape the special characters | `html.EscapeString` | `html_escape::encode_text` and its siblings | `EscapeString`, `AppendEscape` |
| Unescape every character reference | `html.UnescapeString` | `html_escape::decode_html_entities` | `UnescapeString`, `AppendUnescape` |

The names are Go's `html` package's; the two forms that append to a buffer the program keeps are named as `strconv.AppendQuote` names its, the form a program reaches for when it writes into one buffer, as `x/http` does, and allocates nothing.

## Escaping

`EscapeString(s)` writes the five characters that are special somewhere in HTML as character references, and every other byte as it is:

| Character | Written | Why |
|---|---|---|
| `&` | `&amp;` | starts a character reference |
| `<` | `&lt;` | starts a tag |
| `>` | `&gt;` | ends a tag; escaped so that text never closes a tag by accident |
| `"` | `&#34;` | ends a double-quoted attribute value |
| `'` | `&#39;` | ends a single-quoted attribute value |

So one escaped string is safe in text and in an attribute value quoted either way, the use the HTML Standard's "escaping a string" algorithm and every template engine's default escaper serve. The quotes are written as numeric references, shorter than `&quot;` and `&apos;` and the second not in HTML 4, and the output is byte for byte Go's, so that a program moving to Snello writes the same pages.

A string with nothing to escape is copied, as every function of the standard library that returns a string does. `AppendEscape(output, s)` appends to the program's buffer and allocates nothing.

## Unescaping

`UnescapeString(s)` decodes every character reference as the HTML Standard's tokenizer decodes one in text, section 13.2.5.72, "character reference state", and the states it goes to:

- **Named references:** `&` followed by the longest name in the Standard's table of named character references that the text starts with. The table names 2,231 references; 106 of them, the legacy names, are also listed without their `;`, and are decoded without it, so `&amp` and `&copy` decode where a `;` is missing, and `&notit;` decodes as `¬it;`, `&not` being the longest name it starts with. 93 names stand for two code points, `&NotEqualTilde;` for U+2242 U+0338.
- **Numeric references:** `&#` and decimal digits, or `&#x` or `&#X` and hexadecimal digits, the `;` after them taken when there is one. The value is decoded by the Standard's "numeric character reference end state": 0, a value past U+10FFFF and a surrogate are U+FFFD; a value from 0x80 to 0x9F that Windows-1252 gives a character is that character, as browsers decode it, 0x80 as `€`; every other value is its code point. Digits past U+10FFFF keep the value there, so a long run of them cannot overflow it.
- **What is no reference** stays as it is: `&` followed by no name in the table, `&#` or `&#x` followed by no digit, an `&` at the end.

The attribute rule of the tokenizer, which leaves a reference without `;` followed by `=` or a letter as it is in an attribute value, is not applied: `UnescapeString` decodes text, as Go's does. A string with no `&` is copied whole, its bytes searched once.

Where Go's `html` package and the Standard part, the Standard decides: Go leaves `&#1` at the very end of a string as it is, having asked for one character more, and its value overflows on a long run of digits; the Standard decodes the first as U+0001 and keeps the second at U+FFFD, and so does `x/html`. Its tests hold both.

### The table

The HTML Standard publishes its table as `entities.json`, the authority every conforming parser takes its names from. `html/testdata/entities.json` pins it, under the Standard's licence, Creative Commons Attribution 4.0, which `html/testdata/README.md` names with the file's source. `html/generate/`, a Snello program run in the package's directory, writes `table.snello` from it:
- `entityNames`, every name without its `&`, sorted by byte, and `entityValues`, the text each stands for in UTF-8, the two in step;
- `entitySlots`, 8,192 slots that find a name by its hash, FNV-1a of 32 bits masked to the slot, the next slot while the slot holds another name: each holds the index of a name plus one, 0 where it holds none; the generator takes the least power of two at least three times the count of names, so that the slots are never full;
- the length of the longest name and of the longest name without `;`, which bound the search.

A lookup hashes the name and compares 1.2 names on the average, 11 at most for a name that is there, until the name or an empty slot; it reads no clock and allocates nothing. The table is static data in the program: nothing is built at its start or at the first call, where Go's package builds two maps of 2,231 entries at its first unescape. It is 19 KB of names, 6 KB of their text and 16 KB of slots. A binary search over the names of the first letter, at most eight names compared, was built first and spent 62% of an unescape in the search; the hash made unescaping text full of references twice as fast.

The name of a reference is looked up as the tokenizer looks for it: the run of letters and digits after `&`, with the `;` after it when there is one, then the run without it, then its prefixes down to two letters, the shortest name, no longer than the longest name without `;`, 6, since only those can match a prefix.

## What the package keeps

- **Memory safety and no garbage collector:** both functions read the text through a borrow and write into a buffer of their own or the program's.
- **No panics:** every input has an output; nothing fails.
- **No recursion,** and one pass over the text.

## Tests

- **Every entry of `entities.json`**, the name decoded alone, in text, and, for a name without `;`, followed by a letter.
- **The tokenizer's corners:** the longest match, a reference without `;`, an unknown name, numeric references in both bases with and without `;`, no digits, the values the end state replaces, the Windows-1252 range, an overflowing run of digits, an `&` at the end, `&#1` at the end.
- **Escaping** of each special character and of none, and every string of the five special characters, a letter and a space round trip through `EscapeString` and `UnescapeString`.

## Measured

Against Go's `html` package on the same machine, the machine and the versions named: escaping and unescaping a page's worth of text with references and without, and the forms that append to a kept buffer. `html/bench/` holds the rows, in Snello and in Go; `make bench BENCHED=html` runs them.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 685f9f8 with Apple clang 21.0.0, and Go 1.27.4, the median of five interleaved runs. Each row works on about a kilobyte of text, a paragraph repeated sixteen times (`html/bench/`, `make bench BENCHED=html`).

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
