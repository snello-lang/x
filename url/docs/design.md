# `x/url`: URLs and query strings

Status: built. This note is the package's design, written before the code; where building it changed a decision, the section says so and why. The issue is snello-lang/x#4; the package's README holds its use and its measurements.

## What it is for

A program that reads, builds or follows addresses: an HTTP server reading a request's target, a client following a redirect, a database driver reading `postgres://user:password@host:5432/db`, a form's fields read from a query string. `x/http` and `x/sql` read their addresses through it. It is written as a package of a program's own: no function without a body, none of the standard library's privileges, no C.

## The standard: RFC 3986, and the form encoding for queries

A URL is read and written as RFC 3986 defines a URI: `scheme ":" hier-part [ "?" query ] [ "#" fragment ]`, the hierarchical part an authority, `//userinfo@host:port`, and a path. HTTP (RFC 9110, section 4) and the database drivers refer to RFC 3986, and Go's `net/url` follows it.

The other standard in use is the WHATWG URL Standard, which browsers, Node and Rust's `url` follow. Its parser mends what RFC 3986 refuses: it reads a backslash as a slash, trims spaces, takes `http:example.com` as `http://example.com/`, and maps a host through IDNA. That is right for a browser, whose input is what a person typed; a server and a client of a protocol take an address as it is written and refuse what is not one. So this package follows RFC 3986 and leaves the WHATWG Standard's repairs out, which the README says. Within that, it reads what it is given as Go's `net/url` does: a control character is refused, and a character RFC 3986 does not allow in a path, a query or a fragment, a space among them, is read as it is and written back escaped, since such URLs are met and a refusal would only move the problem to the program; a host, a port and user information are held to the RFC's grammar. One part of the WHATWG Standard is taken: the `application/x-www-form-urlencoded` encoding of a query string, a space as `+`, which is what HTML forms send and what Go reads too.

## The shape

The names are Go's `net/url`, so that a Go developer finds them where they look:

```go
u := url.Parse("https://ada:secret@example.com:8443/a%20b/c?q=1&q=2#top")?
u.Scheme          // "https"
u.User            // Some(Userinfo{Username: "ada", Password: Some("secret")})
u.Host            // "example.com:8443"
u.Hostname()      // "example.com"
u.Port()          // "8443"
u.Path            // "/a b/c", decoded
u.EscapedPath()   // "/a%20b/c"
u.RawQuery        // "q=1&q=2"
u.Query().GetAll("q") // ["1", "2"]
u.Fragment        // "top"
u.String()        // the URL written back
```

- **`URL`** is a struct of owned strings, its parts as fields, as Go's is, so that a program builds one with a literal and changes a part by assigning it; a part left out of a literal is empty, its zero value, which needs no declared default: `Scheme`, `Opaque`, `User` (an option of `Userinfo`), `Host` (with its port), `Path` (decoded), `RawPath` (the path as written, kept only when it differs from what `Path` would be written as), `ForceQuery`, `RawQuery` (encoded), `Fragment` (decoded) and `RawFragment`.
- **`Parse(ref s) Result<URL, Error>`** reads a URL or a relative reference; **`ParseRequestURI`** reads the target of an HTTP request, which has no fragment and is absolute or an absolute path.
- **`u.String()`** writes the URL back, each part escaped as its component requires; a URL parsed and written back is the same text, but for the escapes RFC 3986 calls equivalent.
- **`u.ResolveReference(ref ref)`** resolves a reference against `u` as a base, by RFC 3986 section 5.2, the dot segments removed by section 5.2.4; **`u.Parse(ref s)`** parses `s` and resolves it. Against an opaque base, `mailto:ada@example.com`, a reference with an empty path keeps the opaque part, and one with a path is a path of the base's scheme, `mailto:x`; a review found the first version kept the opaque part for every reference, dropping the reference's path.
- **`//` is written before an authority, or a path that starts with `/`,** so `file:///etc/hosts` writes back as it was read and `mailto:x`, a scheme with a rootless path, is not written `mailto://x`, which would read as a host.
- **`u.JoinPath(elements ...ref string)`** adds path segments, the dot segments removed.
- **`Hostname`**, **`Port`**, **`IsAbs`**, **`RequestURI`**, **`EscapedPath`**, **`EscapedFragment`** and **`Redacted`**, which writes the URL with its password replaced by `xxxxx`, for a log.
- **`Userinfo`**: `Username` and `Password`, an option, since a URL with `ada:@host` has an empty password and one with `ada@host` none; `User(name)` and `UserPassword(name, password)` make one.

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

## Queries

`Values` is a query's keys, each with its values in the order they came:

- **`ParseQuery(ref s) Result<Values, Error>`** reads `key=value` pairs separated by `&`, each key and value decoded as a form value; a pair with no `=` is a key with an empty value. A `;`, which Go took as a separator before 1.17 and refuses since, is refused, so that a server and the proxy before it never read one query two ways. **`u.Query()`** gives the well-formed pairs of `RawQuery` and passes over the rest, as Go's does.
- **`Get(key) ref string?`** gives the first value, **`GetAll(key) ref []string`** every value, the names of the WHATWG Standard's `URLSearchParams`, which Go reaches through its map; **`Set`**, **`Add`**, **`Del`**, **`Has`**.
- **`Encode()`** writes the pairs back, sorted by key, each value of a key in its order, as Go's does, so that the same values always write the same text.

## Hosts and ports

- **A name** is RFC 3986's `reg-name`: the unreserved characters, the sub-delimiters and escapes. A character outside them is refused, `invalid character "!" in host name`. The name is kept as written; a program that compares hosts compares them without case, which `Hostname` does not do for it.
- **An IPv6 literal** is written between brackets, `[::1]`, its zone after `%25`, `[fe80::1%25en0]`, as RFC 6874 writes it; `Hostname` gives it without the brackets and with the zone decoded, `fe80::1%en0`. The address itself is checked by `net`'s parser.
- **A port** is digits after the last `:` outside brackets, or nothing: `host:` is a host with an empty port, as RFC 3986 allows. `Port` gives it as written.
- **`Hostname` and `Port` split the host through `net.SplitHostPort`,** which takes an IPv6 literal's brackets off; it refuses a host with no port, which for a host the parser has checked means all of it is the name, and `url` adds that case and the decoding of a zone's `%25`.

## Errors

`Error` holds the operation, `parse`, the URL, and what was wrong, a `Kind` and the text it was wrong at, so that a program tells the cases apart and a person reads the message: `parse "http://[::1": missing ']' in host`. The kinds: an invalid escape, an invalid character in a host, an invalid port, a missing `]`, a missing scheme (`:` first), a colon in the first segment of a relative path, which would read as a scheme, a control character, an empty URL where one is required, a URL that is no request target, and a `;` in a query.

## Memory

A `URL` owns its strings, so it outlives the text it was parsed from and a program changes its parts freely. Parsing copies each part once into its own string; a part that needs no decoding is copied as it is, and one that does is decoded into its copy, in one pass.

Building it changed three things, each measured against Go's `net/url` on the rows below:

- **Escapes are written into the line, not made as strings.** The first `String` escaped each part into a string of its own and joined them: 760 ns and 49 allocations for six URLs, against Go's 310. Each part is now escaped into the one buffer the URL is written in, a part that needs no escape copied as it is: 294 ns.
- **The parser fills one `URL`.** The first parser returned the URL, ten strings, inside a `Result`, which `Parse` wrapped again, a copy of the struct at each step: 1,300 ns, against Go's 1,015. The parser now fills the `URL` its caller made and returns only whether it failed: 799 ns.
- **No escape is made to learn there is none.** Whether a path's or a fragment's written form is kept, `RawPath`, is decided by a scan with no allocation when it holds no `%` and no byte its component escapes, and `unescape` looks for `%`, and `+` in a form value, in one pass.

## What is left out

- The WHATWG URL Standard's repairs, IDNA, and the comparison of hosts without case.
- A URL's normal form by RFC 3986 section 6, beyond removing dot segments when a reference is resolved.
- The binary and text marshalling methods Go's `URL` has for its `encoding` interfaces.

## How it is tested and measured

- **RFC 3986 section 5.4:** every normal and abnormal example resolved against the RFC's base, as the RFC gives it.
- **Round trips:** a table of URLs parsed and written back; each part read as the table says.
- **Escaping:** each component's escaping and unescaping, with a table test, and malformed escapes refused.
- **Hosts and ports:** IPv6 literals with and without a zone, names, ports and empty ports, and every refusal with its kind.
- **Queries:** parsing, a repeated key kept in order, `Encode` sorted, a `;` refused.
- **Measured** against Go's `net/url` on `Parse` and `String` of the same table and on `Query`, on one machine named, each row behind reported first, in the README.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from main and Go 1.27, in one session, the median of three runs (`url/bench`):

| Row | `x/url` | Go's `net/url` |
|---|---|---|
| `Parse` of six URLs | 799 ns, 24 allocations | 1,016 ns, 8 |
| `String` of the same six | 294 ns, 12 | 309 ns, 7 |
| `Query` of five pairs | 360 ns, 17 | 372 ns, 8 |

Ahead of Go on every row. Go's parts share the memory of the text they were parsed from, which is why it allocates less; with no garbage collector, an allocation here costs nothing past the time the rows hold.
