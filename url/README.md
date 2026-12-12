# url

URLs as RFC 3986 defines them, read, built and written back, and query strings as HTML forms encode them.

- `url.Parse` reads a URL or a relative reference into a `URL`, its parts as fields; `String` writes it back, each part escaped as its component allows.
- `ResolveReference` resolves a reference against a base, as RFC 3986 section 5.2 says, every example of section 5.4 included.
- `Values` holds a query's keys, each with its values in order; `ParseQuery` reads one and `Encode` writes it.
- Nothing panics: a URL that is not one is an `Error`, whose `Kind` says what was wrong.

## Using it

```go
import "x/url"
```

### Reading a URL

```go
u := url.Parse("https://ada@example.com:8443/a%20b/c?q=1&q=2#top")?
u.Scheme              // "https"
u.User                // Some(Userinfo{Username: "ada", Password: None})
u.Host                // "example.com:8443"
u.Hostname()          // "example.com"
u.Port()              // "8443"
u.Path                // "/a b/c", decoded
u.EscapedPath()       // "/a%20b/c"
u.RawQuery            // "q=1&q=2", as written
u.Query().GetAll("q") // Some(["1", "2"])
u.Fragment            // "top"
u.String()            // "https://ada@example.com:8443/a%20b/c?q=1&q=2#top"
```

`ParseRequestURI` reads the target of an HTTP request, an absolute URL or an absolute path, with no fragment.

### Building one

A `URL` is a struct; a part left out of a literal is empty:

```go
u := url.URL{Scheme: "https", Host: "example.com", Path: "/search", RawQuery: "q=snello"}
u.String() // "https://example.com/search?q=snello"
```

`Path` and `Fragment` hold decoded text, which `String` escapes; `RawQuery` holds the query as written, which `Values.Encode` writes.

### Resolving a reference

```go
base := url.Parse("https://example.com/docs/guide/")?
base.Parse("../api?v=2")?.String() // "https://example.com/docs/api?v=2"
base.JoinPath("intro", "setup")    // https://example.com/docs/guide/intro/setup
```

### Queries

```go
v := url.NewValues()
v.Add("tag", "a")
v.Add("tag", "b")
v.Set("page", "2")
v.Encode()                        // "page=2&tag=a&tag=b"
url.ParseQuery("q=snello+lang")?  // q: "snello lang"
```

A key's values keep their order; `Encode` sorts the keys, so the same values always write the same text. A `;` in a query is refused, since it is no separator.

### Escaping

| Function | Escapes for | `"a b/c"` gives |
|---|---|---|
| `PathEscape` | one path segment | `a%20b%2Fc` |
| `QueryEscape` | one form value, a space as `+` | `a+b%2Fc` |

`PathUnescape` and `QueryUnescape` decode them, `QueryUnescape` reading `+` as a space.

A control character written in a URL is refused, but one escaped, `%0A`, is decoded into `Path`, `Fragment`, the user name or a query value, as RFC 3986 reads it. A program that writes a decoded part into a header or a log line writes it escaped, or checks it first.

### Errors

```go
url.Parse("http://[::1")  // Err: parse "http://[::1": missing ']' in host
```

An `Error` has the operation, the URL, its `Kind` and the text that was wrong. The kinds: `InvalidEscape`, `InvalidHostCharacter`, `InvalidAddress`, `InvalidPort`, `MissingBracket`, `MissingScheme`, `ColonInFirstSegment`, `InvalidUserinfo`, `ControlCharacter`, `EmptyURL`, `InvalidRequestTarget` and `SemicolonInQuery`.

## What it covers, and what it leaves out

- **RFC 3986 throughout,** the standard HTTP and the database protocols refer to; RFC 6874 for an IPv6 literal's zone, `[fe80::1%25en0]`; the form encoding of the WHATWG URL Standard for query strings.
- **Not the URL Standard browsers follow:** a backslash is not read as a slash, spaces are not trimmed, a host is not mapped through IDNA. A control character is refused; a character RFC 3986 does not allow in a path, a query or a fragment, a space among them, is read as it is and written back escaped.
- **Left out:** the normal form of RFC 3986 section 6 beyond removing dot segments, comparing hosts without case, and the binary and text marshalling of Go's `URL`.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from main and Go 1.27, in one session, the median of three runs (`bench/`):

| Row | `x/url` | Go's `net/url` |
|---|---|---|
| `Parse` of six URLs: a bare host, an API path with a query, a database URL with a password, a search with a fragment, an IPv6 literal with a port, a relative path | **799 ns**, 24 allocations | 1,016 ns, 8 |
| `String` of the same six | **294 ns**, 12 | 309 ns, 7 |
| `Query` of five pairs, a key repeated | **360 ns**, 17 | 372 ns, 8 |

Ahead of Go on every row. A `URL` owns its parts, a string each, where Go's share the memory of the text they were parsed from; with no garbage collector, an allocation costs nothing past the time the rows hold.

`bench/snello` runs the rows with `snello test -bench . ./bench`, and `bench/go` the same rows for Go with `go test -bench .`.

The design, and why each choice was made, is [docs/design.md](docs/design.md).
