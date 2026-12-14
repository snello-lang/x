# `x/url`: URLs and query strings

Status: built. This note is the package's design, written before the code; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/url`; its measurements end this note.

## What it is for

A program that reads, builds or follows addresses: an HTTP server reading a request's target, a client following a redirect, a database driver reading `postgres://user:password@host:5432/db`, a form's fields read from a query string. `x/http` and `x/sql` read their addresses through it. It is written as a package of a program's own: no function without a body, none of the standard library's privileges, no C.

## The standard: RFC 3986, and the form encoding for queries

A URL is read and written as RFC 3986 defines a URI: `scheme ":" hier-part [ "?" query ] [ "#" fragment ]`, the hierarchical part an authority, `//userinfo@host:port`, and a path. HTTP (RFC 9110, section 4) and the database drivers refer to RFC 3986, and Go's `net/url` follows it.

The other standard in use is the WHATWG URL Standard, which browsers, Node and Rust's `url` follow. Its parser mends what RFC 3986 refuses: it reads a backslash as a slash, trims spaces, takes `http:example.com` as `http://example.com/`, and maps a host through IDNA. That is right for a browser, whose input is what a person typed; a server and a client of a protocol take an address as it is written and refuse what is not one. So this package follows RFC 3986 and leaves the WHATWG Standard's repairs out, which the package's documentation says. Within that, it reads what it is given as Go's `net/url` does: a control character is refused, and a character RFC 3986 does not allow in a path, a query or a fragment, a space among them, is read as it is and written back escaped, since such URLs are met and a refusal would only move the problem to the program; a query keeps every `%` it holds, since its meaning depends on where its escapes are; a host, a port and user information are held to the RFC's grammar. Where Go departs from RFC 3986, the RFC is followed: Go reads `///x` with no scheme as a path, and RFC 3986 section 4.2 reads `//` as the start of an authority, empty or not, which this package does, so that every URL it writes is read back as itself. One part of the WHATWG Standard is taken: the `application/x-www-form-urlencoded` encoding of a query string, a space as `+`, which is what HTML forms send and what Go reads too.

## The shape

The names are Go's `net/url`, so that a Go developer finds them where they look; the parts are methods, after Rust's `url`, for the reason under Memory:

```go
u := url.Parse("https://ada:secret@example.com:8443/a%20b/c?q=1&q=2#top")?
u.Scheme()            // "https"
u.Username()          // Some("ada")
u.Password()          // Some("secret")
u.Host()              // "example.com:8443"
u.Hostname()          // "example.com"
u.Port()              // "8443"
u.Path()              // "/a b/c", decoded
u.EscapedPath()       // "/a%20b/c"
u.RawQuery()          // "q=1&q=2"
u.Query().GetAll("q") // ["1", "2"]
u.Fragment()          // "top"
u.Text()              // the URL as written, lent
```

- **`URL`** holds one string, the URL as it is written and then the decoded forms of the parts that hold escapes; each part is a view into it, which its method lends: `Scheme`, `Opaque`, `Username`, `Password`, `Host`, `Hostname`, `Port`, `Path`, `EscapedPath`, `RawQuery`, `ForceQuery`, `Fragment`, `EscapedFragment`. A part written with escapes it did not need, `%41` for `A`, keeps them, so a URL parsed is written back as it was read; a part written with a character it may not hold, a space in a path, is escaped.
- **`Parse(ref s) Result<URL, Error>`** reads a URL or a relative reference; **`ParseRequestURI`** reads the target of an HTTP request, which has no fragment and is absolute or an absolute path.
- **`u.Text()`** lends the URL as it is written, with no copy; **`u.String()`** copies it.
- **`url.Parts{...}.URL()`** builds a URL from its parts, decoded but for the host, as written, and the query, raw: the settings struct Snello's libraries take options in, as `os.OpenOptions{...}.Open()` is; a part left out is empty.
- **The setters,** `SetScheme`, `SetHost`, `SetUser`, `SetPath`, `SetRawQuery` and `SetFragment`, after Rust `url`'s `set_scheme` and the rest, write the URL again with one part changed, every other part as it was written, its escapes kept; a review found the first version decoded the other parts and escaped them again, which turned a segment `a%2Fb` into two. A scheme or a host `Parse` would refuse is refused, an empty scheme among them, and the URL left as it was. A URL with an opaque part, `mailto:ada@example.com`, has no host or user information and refuses both, of the kind `AuthorityOnOpaque`, as Rust's `url` refuses a host on a URL that cannot be a base; `SetPath` puts the path in the opaque part's place. A password with no user name is none, as Go's `Userinfo` always has a name.
- **`u.ResolveReference(ref ref)`** resolves a reference against `u` as a base, by RFC 3986 section 5.2, the dot segments removed by section 5.2.4; **`u.Parse(ref s)`** parses `s` and resolves it. Against an opaque base, `mailto:ada@example.com`, a reference with an empty path keeps the opaque part, and one with a path is a path of the base's scheme, `mailto:x`; a review found the first version kept the opaque part for every reference, dropping the reference's path.
- **Every URL written is the URL `Parse` reads from its text,** whether `Parse`, `Parts` or a setter wrote it, which a test checks for every setter on a table of URLs and every shape of `Parts`. So `//` is written before an authority, `file:///etc/hosts` keeps its empty one, and a path that starts with `//` is written after an empty authority, `////evil.com/x`, never as a host; a rootless path after a scheme and no authority is the opaque part, `http:a`; a path after a host gets a `/` first, and a path whose first segment holds a colon `./` first, each part of the path `Path` gives; an empty fragment is a `#` kept, as `ForceQuery` keeps a `?`. A review found the first version wrote `//evil.com/x` for a path set to it, which reads back with the host `evil.com`.
- **`u.JoinPath(elements ...ref string)`** adds path segments, the dot segments removed; a path that ends with `/` keeps it, the last element's, or the URL's own when there are no elements, as Go's does.
- **`IsAbs`**, **`RequestURI`** and **`Redacted`**, which writes the URL with its password replaced by `xxxxx`, for a log.

## Escaping

Each component allows its own characters, as RFC 3986's grammar gives them; anything else is written `%XX`, the hexadecimal in upper case, as section 2.1 recommends:

| Component | Written as it is |
|---|---|
| a path | the unreserved characters, the sub-delimiters `!$&'()*+,;=`, `:`, `@` and `/` |
| a path segment, `PathEscape` | as a path, but `/` escaped |
| a query, a fragment | as a path, and `?` |
| user information | the unreserved characters, the sub-delimiters, and `:` in a password |
| a host | the unreserved characters and the sub-delimiters; a byte past ASCII escaped |
| a form value, `QueryEscape` | the letters, the digits, `*`, `-`, `.` and `_`; a space as `+` |

The unreserved characters are the letters, the digits, `-`, `.`, `_` and `~`. Go's `net/url` escapes some sub-delimiters in a path that RFC 3986 allows, `!` among them; this package follows the RFC.

**Reading an escape.** `%` must be followed by two hexadecimal digits, or the URL is refused, `invalid URL escape "%zz"`. `PathUnescape` decodes `%XX` alone; `QueryUnescape` decodes `+` as a space as well.

**Writing a part.** A part given decoded, by `Parts` or a setter, is escaped. A part given as written, by `Parse`, `JoinPath` or `ResolveReference`, keeps each escape where it is, and each byte its component may not hold is escaped where it is, a `%` with no two hexadecimal digits after it among them, but for a query, whose every `%` is kept. A review found the first version decoded such a part whole and escaped it again, so that `%2F` became `/` and `%2E%2E` a dot segment.

Which characters each component holds is a table of a byte per character, a bit per component, so that the test is one load.

## Queries

`Values` is a query's keys, each with its values in the order they came:

- **`ParseQuery(ref s) Result<Values, Error>`** reads `key=value` pairs separated by `&`, each key and value decoded as a form value; a pair with no `=` is a key with an empty value. A `;`, which Go took as a separator before 1.17 and refuses since, is refused, so that a server and the proxy before it never read one query two ways. **`u.Query()`** gives the well-formed pairs of `RawQuery` and passes over the rest, as Go's does.
- **`Get(key) (ref string)?`** gives the first value, **`GetAll(key) []ref string`** every value, the names of the WHATWG Standard's `URLSearchParams`, which Go reaches through its map; **`Set`**, **`Add`**, **`Del`**, **`Has`**, **`Keys`** and **`Len`**.
- **One buffer and one list.** `Values` holds its keys and values decoded in one buffer of bytes and its pairs, in the order they came, in one list of where each key and value is in it: a query is read in two allocations, whatever its pairs, where a map of strings would make one a key and one a value. A key's values are found by walking the pairs, which for a query's few keys is quicker than a map's hashing, and `Encode` sorts the pairs by key with a stable sort, so a key's values keep their order.
- **`Encode()`** writes the pairs back, sorted by key, each value of a key in its order, as Go's does, so that the same values always write the same text.

## Hosts and ports

- **A name** is RFC 3986's `reg-name`: the unreserved characters, the sub-delimiters and escapes. A character outside them is refused, `invalid character "!" in host name`. The name is kept as written; a program that compares hosts compares them without case, which `Hostname` does not do for it.
- **An IPv6 literal** is written between brackets, `[::1]`, its zone after `%25`, `[fe80::1%25en0]`, as RFC 6874 writes it, not empty, its escapes valid; `Hostname` gives it without the brackets and with the zone decoded, `fe80::1%en0`. The address before the zone is checked by `net`'s parser, with no copy.
- **A port** is digits after the last `:` outside brackets, or nothing: `host:` is a host with an empty port, as RFC 3986 allows. `Port` gives it as written.
- **`Hostname` and `Port` are found when the URL is written,** as views of it: the port after the last `:` outside brackets, the hostname before it, its brackets off, and its zone decoded after the URL when it has one.

## Errors

`Error` holds the operation, `parse`, the URL, and what was wrong, a `Kind` and the text it was wrong at, so that a program tells the cases apart and a person reads the message: `parse "http://[::1": missing ']' in host`. The kinds: an invalid escape, an invalid character in a host, an IPv6 literal that is no address, an invalid port, a missing `]`, a missing scheme (`:` first), a colon in the first segment of a relative path, which would read as a scheme, user information holding a character it cannot hold, a control character, an empty URL where one is required, a URL that is no request target, a `;` in a query, and a host or user information set on a URL with an opaque part.

## Memory

**One allocation a URL.** A URL holds its text once: the URL as it is written, then the decoded forms of the parts that hold escapes, each part a pair of offsets into it. `Parse` reads the input into views of it, checking every part with no allocation, then writes the URL into one buffer, which becomes the URL's text with no copy, since converting a buffer no code reads again to a string takes it. So a URL is one allocation, a part costs nothing to read, and `Text` lends the URL whole.

This is the second design. The first held a `URL` as Go's is, a struct of owned strings, which let a program assign a part: four allocations a URL, one a part, against Go's one and a third, whose parts share the memory of the text they were parsed from. Beating Go is on every measure, its allocations and its bytes as well as its time, so the parts became views of one string, Rust `url`'s layout, and a part is changed through a setter, which writes the URL again.

Building it changed these, each measured against Go's `net/url` on the rows below:

- **Escapes are written into the URL's buffer, not made as strings,** a part that needs no escape copied as it is.
- **No escape is made to learn there is none:** whether a part's written form is kept is decided by a scan with no allocation, and `%`, and `+` in a form value, are looked for in one pass.
- **The size of a URL is counted before it is written,** a written part by its length and one search for `%`, a decoded part by the escapes it needs, so that the buffer is allocated once and no larger than the URL; a written part that needs repair, which is no valid URL, grows it. Counting every written part byte by byte made `Parse` a third slower.
- **A string made from a buffer takes the buffer.** `string(out)` of a buffer no code reads again gives the buffer to the string with no copy, which Snello's compiler does since this package found the copy; before it, every URL was two allocations.

## What is left out

- The WHATWG URL Standard's repairs, IDNA, and the comparison of hosts without case.
- A URL's normal form by RFC 3986 section 6, beyond removing dot segments when a reference is resolved.
- The binary and text marshalling methods Go's `URL` has for its `encoding` interfaces.

## How it is tested and measured

- **RFC 3986 section 5.4:** every normal and abnormal example resolved against the RFC's base, as the RFC gives it.
- **Round trips:** a table of URLs parsed and written back; each part read as the table says.
- **Written to read back:** every setter on a table of URLs with escapes in every part, an opaque part, an empty host, a zone and a query that needs repair, and every shape of `Parts`, each giving the URL `Parse` reads from its text; a setter keeping the other parts byte for byte; the opaque refusals.
- **Escaping:** each component's escaping and unescaping, with a table test, and malformed escapes refused.
- **Hosts and ports:** IPv6 literals with and without a zone, names, ports and empty ports, and every refusal with its kind.
- **Queries:** parsing, a repeated key kept in order, `Encode` sorted, a `;` refused.
- **Measured** against Go's `net/url` on `Parse` and `String` of the same table and on `Query`, on one machine named, each row behind reported first, below.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from source with the conversion that takes a buffer into a string, and Go 1.27, in one session, the median of three runs (`url/bench`):

| Row | `x/url` | Go's `net/url` |
|---|---|---|
| `Parse` of six URLs: a bare host, an API path with a query, a database URL with a password, a search with a fragment, an IPv6 literal with a port, a relative path | **779 ns**, 6 allocations, 288 B | 1,027 ns, 8, 936 B |
| `String` of the same six | **53 ns**, 6, 256 B | 309 ns, 7, 352 B |
| `Query` of five pairs, a key repeated | **128 ns**, 2, 207 B | 373 ns, 8, 512 B |

Ahead of Go on every row, in time, allocations and bytes. A URL is one allocation, its text, each part a view into it; a query's pairs are two, one buffer of their text and one list of where each is. `Text` lends a URL with no allocation at all. Checking a query's characters, which the first build copied unchecked, costs `Parse` 23 ns of the 779.

`url/bench/snello` runs the rows with `snello test -bench . ./bench`, and `url/bench/go` the same rows for Go with `go test -bench .`.
