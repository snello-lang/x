# mime

The formats of MIME a program meets on the web and in mail: media types, RFC 6838 and RFC 2045, with RFC 2231's parameter values; the type of a file by its extension; multipart bodies and forms, RFC 2046 and RFC 7578; quoted-printable, RFC 2045; and the encoded words of RFC 2047.

- `mime.ParseMediaType` reads a type and its parameters into one buffer, and `FormatMediaType` writes one; `TypeByExtension` gives the type of a file, from a table in the library a program adds to.
- `x/mime/multipart` reads a body part by part, streaming, or a form whole up to a limit, and writes one.
- `x/mime/quotedprintable` reads and writes quoted-printable; `mime.WordDecoder` and `mime.QEncoding` and `BEncoding` decode and write encoded words.
- Nothing panics: a type that is not one is an `Error`, whose `Kind` says what was wrong, and a body that is not multipart or not quoted-printable an `io.Error`.

## Using it

```go
import (
	"x/mime"
	"x/mime/multipart"
	"x/mime/quotedprintable"
)
```

### Media types

```go
t := mime.ParseMediaType("text/html; charset=UTF-8")?
t.Type()           // "text/html"
t.Param("charset") // Some("UTF-8")

d := mime.ParseMediaType("attachment; filename*=utf-8''caf%C3%A9.txt")?
d.Param("filename") // Some("café.txt"), RFC 2231 decoded

mime.FormatMediaType("text/plain", ref []mime.Param{mime.Param{Name: "charset", Value: "utf-8"}})
// Some("text/plain; charset=utf-8")
```

A type's parameters are read in order, a name given twice with two values refused, and a value split into RFC 2231's pieces joined. A value in a charset other than UTF-8, US-ASCII and ISO-8859-1 is left out.

### Types by extension

```go
mime.TypeByExtension(".css")        // Some("text/css; charset=utf-8")
mime.ExtensionsByType("image/jpeg")? // [".jpeg", ".jpg"]

types := mime.NewTypes()
types.AddExtensionType(".snello", "text/x-snello; charset=utf-8")?
types.TypeByExtension(".snello") // Some("text/x-snello; charset=utf-8")
```

The library's table holds the common types of the web; it is immutable, so a program that adds types holds its own `Types`, which looks at its own first.

### Forms and multipart bodies

```go
r := multipart.NewReader(mut body, ref boundary)
form := r.ReadForm(10 << 20)? // at most 10 MiB of fields and files
form.Value.Get("title")       // a field, an x/url Values
form.Files("upload")[0].Content()
```

or part by part, streaming:

```go
for r.NextPart()? {
	r.FormName() // Some("upload")
	r.FileName() // Some("notes.txt"), its last path element alone
	io.Copy(mut out, mut r)?
}
```

A form past its limit, counting its parts' headers and names with its fields and files, or of more than 1,000 parts, is refused; nothing past the limit is kept. A name written into a form is encoded as browsers encode it, a `"` as `%22` and a line break as `%0D%0A`, so no name can add a header. A body with LF line breaks alone, which some clients write, is read as one with CR LF. A part sent quoted-printable is read through `quotedprintable.NewReader(mut r)`.

```go
w := multipart.NewWriter(mut body)?
w.WriteField("title", "notes")?
w.CreateFormFile("upload", "notes.txt")?
w.Write(ref data)?
w.Close()?
w.FormDataContentType() // "multipart/form-data; boundary=..."
```

### Quoted-printable and encoded words

```go
r := quotedprintable.NewReader(mut body)
w := quotedprintable.NewWriter(mut out) // lines of at most 76 characters

mime.WordDecoder{}.DecodeHeader("=?utf-8?q?caf=C3=A9?= au lait")? // "café au lait"
mime.QEncoding.Encode("utf-8", "café") // "=?utf-8?q?caf=C3=A9?="
```

## What it covers, and what it leaves out

- **Covered:** media types and dispositions with RFC 2231's values, a table of the common types, multipart bodies and forms read and written, quoted-printable read and written, and encoded words in UTF-8, US-ASCII and ISO-8859-1.
- **Left out:** the system's `mime.types` files, encoded words in other charsets, temporary files for forms past their limit, and `Content-Transfer-Encoding` decoded by the multipart reader.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from source and Go 1.27, in one session, the median of three runs (`bench/`):

| Row | `x/mime` | Go's `mime` |
|---|---|---|
| `ParseMediaType` of a content type, a disposition and an RFC 2231 value | **772 ns, 13 allocations, 787 B** | 895 ns, 14, 1,656 B |
| `ReadForm` of ten fields and three files of 64 KiB | **34.9 µs, 94, 333,630 B** | 66.4 µs, 252, 419,010 B |
| The same form read part by part | **23.7 µs, 12, 4,580 B** | 28.2 µs, 113, 13,411 B |

Ahead of Go on every row, in time, allocations and bytes. A media type is three allocations for plain parameters, its text and two lists; a multipart reader one buffer of 4 KiB, a line read where it lies and a part skipped unread passed over with no copy, its delimiter found by searching for its first byte, which a body seldom holds, with the vector instructions of `memchr`.

`bench/snello` runs the rows with `snello test -bench . ./bench`, and `bench/go` the same rows for Go with `go test -bench .`.

The design, and why each choice was made, is [docs/design.md](docs/design.md).
