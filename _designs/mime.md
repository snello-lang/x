# `x/mime`: media types, multipart and quoted-printable

Status: built. This note is the packages' design; where building them changed a decision, the section says so and why. Their use is the packages' documentation and examples, `snello doc x/mime`, `x/mime/multipart` and `x/mime/quotedprintable`; their measurements end this note.

## What it is for

The formats of MIME a program meets on the web and in mail: the type of a body, `text/html; charset=utf-8`; the type of a file by its extension, to serve it; a form a browser posts with files, `multipart/form-data`; a body or a header that is quoted-printable or holds encoded words. `x/http` reads forms and serves files through it. The packages are written as packages of a program's own: no function without a body, none of the standard library's privileges, no C.

## The standards

- **Media types,** RFC 6838 and RFC 2045 section 5.1: a type and a subtype, case-insensitive, then parameters, each a name, case-insensitive, and a value, a token or a quoted string.
- **Parameter values,** RFC 2231: a value in a charset, `title*=utf-8''%E2%82%AC%20rates`, and a value split into pieces, `title*0=...; title*1=...`.
- **Multipart,** RFC 2046 section 5.1, and **forms,** RFC 7578: parts between boundaries, each with headers and a body; a form's part names its field, and a file's its file name, in `Content-Disposition`.
- **Quoted-printable,** RFC 2045 section 6.7: bytes as they are or `=XX`, lines of at most 76 characters joined by soft line breaks.
- **Encoded words,** RFC 2047: `=?utf-8?q?caf=C3=A9?=` in a header, Q or B encoded.

The packages follow these RFCs. Where clients break them in ways met in practice, a body with LF line breaks alone, a Windows path with its backslashes unescaped in a quoted file name, a soft line break of LF alone, the readers take the input, and each such case is named in the code and tested. The functions have the names programs in this domain know: `ParseMediaType`, `NextPart`, `ReadForm`.

## The shape

Three packages: `x/mime`, `x/mime/multipart` and `x/mime/quotedprintable`.

**`mime`:**

- **`ParseMediaType(ref s) Result<MediaType, Error>`** reads a media type or a `Content-Disposition`: the type, lower-cased, and its parameters, names lower-cased and values decoded, RFC 2231's charsets and pieces joined, a value in a charset other than UTF-8, US-ASCII and ISO-8859-1 left out. A `MediaType` is one buffer of text and a list of where each parameter is in it, as `x/url`'s `Values` is: **`Type()`** gives `"text/html"`, **`Param(name)`** a value or none, **`Params()`** every parameter in order. Three allocations for plain parameters, its text and two lists, one or two more for RFC 2231's pieces, and time that grows with the parameters: duplicates and pieces are found by sorting once, never by comparing every pair, so that a header of thousands of parameters cannot cost a server seconds; a review found the first version quadratic.
- **`FormatMediaType(type, params) string?`** writes one: the parameters sorted by name, so that a type is written the same way every time, a value quoted when it is no token, and written by RFC 2231 in UTF-8 when it is not ASCII; none for a type or a name that is no token.
- **`TypeByExtension(ext) string?`** and **`ExtensionsByType(type) Result<[]string, Error>`**, from a table of the common types of the web in the library, a text type with `charset=utf-8`; a type is a string literal, static, so a look-up allocates nothing, since a package variable cannot be lent. A program that adds to it holds its own **`Types`**, `NewTypes()` and `AddExtensionType`, which looks at its own types first, since the package's table is immutable, as every package variable in Snello is, and a table a program changes is the program's value.
- **`WordDecoder`**, `Decode` and `DecodeHeader`, decodes encoded words in UTF-8, US-ASCII and ISO-8859-1; **`BEncoding`** and **`QEncoding`**, `Encode(charset, s)`, write them, a word no longer than RFC 2047's 75 characters.

**`multipart`:**

- **`NewReader(r mut R, boundary ref string) Reader<R>`** borrows the reader under it. **`NextPart() Result<bool, io.Error>`** goes to the next part and reads its headers, false after the last; the Reader is then an `io.Reader` of the part's body, as gzip's reader is of its member, so no part value holds a borrow of the Reader. **`Header()`**, **`FormName()`** and **`FileName()`** describe the part, a file name its last path element alone.
- **`ReadForm(limit) Result<Form, io.Error>`** reads every part into memory: the fields into an `x/url` `Values`, which `x/http` gives a request's form as, and the files with their names, headers and bytes. A form past the limit, its values and files together with each part's headers, field name and file name, is refused, as is one of more than 1,000 parts: a server sets the limit it accepts, and nothing past it is kept, in memory or on disk.
- **`NewWriter(w mut W) Result<Writer<W>, io.Error>`**, its boundary 30 random bytes in hexadecimal, 240 bits no body repeats by chance, as RFC 2046 section 5.1.1 asks; a field's or a file's name written as the HTML standard's multipart/form-data encoding writes it, a `"` as `%22`, a CR as `%0D` and an LF as `%0A`, so that no name ends its string or its header line, and a part's header refused when a name is no token or a value holds a line break; a review found the first version let a file name inject headers: **`CreatePart`**, **`CreateFormField`**, **`CreateFormFile`** and **`WriteField`** start a part, the Writer an `io.Writer` of its body; **`Close`** writes the last boundary; **`FormDataContentType`** gives the `Content-Type`.
- **`Header`** holds a part's headers in one buffer, names in their canonical form, `Content-Type`, `Get` and `Values` reading them by any case.

**`quotedprintable`:** **`NewReader(r mut R)`** and **`NewWriter(w mut W)`**, a Reader and a Writer, the Writer's **`Binary`** keeping line breaks as data.

## Reading a multipart body

**One buffer, scanned.** The Reader reads the reader under it into a buffer of 4 KiB and the boundary's length, which measured no slower than 8 or 16 KiB, and finds the next delimiter, CRLF, two dashes and the boundary, by `IndexByte` of its first byte, which a body seldom holds, then a comparison: the bytes before it are the part's body, handed out with no copy past the one into the caller's buffer; the bytes that could begin a delimiter cut by the buffer's end are kept until more is read. A line ending of LF alone is taken as CRLF is, when a body's first boundary ends so.

**Headers,** read up to an empty line, each `Name: value` with folded lines joined, at most 64 KiB of them a part, a larger header refused; a long line of the preamble is passed over; a part with no closing boundary, or a body cut inside a boundary line, is cut short when the input ends.

**`Content-Transfer-Encoding`** is not decoded by the Reader: a part that is quoted-printable is read through `quotedprintable.NewReader` over the Reader, which is the part's reader. Forms from browsers and `curl` never send it, RFC 7578 section 4.7 deprecates it, and keeping it out keeps the Reader a reader of the bytes as sent.

## Memory

- **A media type** is three allocations for plain parameters, its text and two lists, and one or two more for RFC 2231's pieces.
- **A multipart Reader** is one buffer, and a part's headers one buffer and one list, reused from part to part; a line is read where it lies, and a part skipped unread is passed over, copying nothing. A header line longer than the buffer grows it, up to the 64 KiB a part's headers may take.
- **No large value on a task's stack,** no recursion, and every buffer a slice bounded by its length.

## Errors

Nothing panics. A media type that is not one is an `Error`, whose `Kind` says what was wrong: no type, a parameter with no value or no name, a duplicate parameter, an encoded word that is not one or is in an unknown charset. A multipart body or a quoted-printable text that is not one is an `io.Error` of the kind `Other`, and one cut short of the kind `UnexpectedEOF`, since the readers are `io.Reader`s.

## What is left out

- The system's `mime.types` files: the table is the library's, the same on every system, and a program adds to its own `Types`.
- Charsets of encoded words other than UTF-8, US-ASCII and ISO-8859-1.
- Temporary files for forms past their limit; such forms are refused.
- `Content-Transfer-Encoding` decoded by the multipart Reader, as said above.

## How it is tested and measured

- **The RFCs' examples:** media types, parameters, RFC 2231 values in a charset and in pieces, quoted-printable and encoded words, each in a table test.
- **Forms as clients send them:** bodies written by `curl -F` and by a browser, saved in `mime/testdata`, read back, files and fields; a form written here read back by Go's `mime/multipart`; this is checked outside the tests, which run Snello alone, when the writer changes.
- **Refusals:** a form past its limit, a part with no closing boundary, headers past their limit, a malformed media type of each kind.
- **Measured** against Go's `mime/multipart` on reading a form of fields and files, and on `ParseMediaType`, on one machine named, each row behind reported first, below.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from source and Go 1.27, in one session, the median of three runs (`mime/bench/`):

| Row | `x/mime` | Go's `mime` |
|---|---|---|
| `ParseMediaType` of a content type, a disposition and an RFC 2231 value | **772 ns, 13 allocations, 787 B** | 895 ns, 14, 1,656 B |
| `ReadForm` of ten fields and three files of 64 KiB | **34.9 µs, 94, 333,630 B** | 66.4 µs, 252, 419,010 B |
| The same form read part by part | **23.7 µs, 12, 4,580 B** | 28.2 µs, 113, 13,411 B |

Ahead of Go on every row, in time, allocations and bytes. A media type is three allocations for plain parameters, its text and two lists; a multipart reader one buffer of 4 KiB, a line read where it lies and a part skipped unread passed over with no copy, its delimiter found by searching for its first byte, which a body seldom holds, with the vector instructions of `memchr`.

`mime/bench/snello` runs the rows with `snello test -bench . ./bench`, and `mime/bench/go` the same rows for Go with `go test -bench .`.
