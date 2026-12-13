# url

URLs as RFC 3986 defines them, read, built and written back, and query strings as HTML forms encode them.

- `url.Parse` reads a URL or a relative reference into a `URL`: one string, the URL as written, each part a view into it, so a URL is one allocation and reading a part costs nothing.
- `Parts{...}.URL()` builds one, and the setters change a part, each part written escaped as its component allows.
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
u.Scheme()            // "https"
u.Username()          // Some("ada")
u.Password()          // None
u.Host()              // "example.com:8443"
u.Hostname()          // "example.com"
u.Port()              // "8443"
u.Path()              // "/a b/c", decoded
u.EscapedPath()       // "/a%20b/c"
u.RawQuery()          // "q=1&q=2", as written
u.Query().GetAll("q") // ["1", "2"]
u.Fragment()          // "top"
u.Text()              // "https://ada@example.com:8443/a%20b/c?q=1&q=2#top", lent
u.String()            // the same, a copy
```

`ParseRequestURI` reads the target of an HTTP request, an absolute URL or an absolute path, with no fragment.

### Building one

`Parts` holds a URL's parts; a part left out of a literal is empty, and `URL` builds the URL in one allocation:

```go
u := url.Parts{Scheme: "https", Host: "example.com", Path: "/a b", RawQuery: "q=snello"}.URL()
u.Text() // "https://example.com/a%20b?q=snello"
```

`Path`, `Fragment`, `Username` and `Password` are decoded text, which the URL writes escaped; `Host` is as written, and `RawQuery` the query as written, which `Values.Encode` writes.

### Changing one

Each setter writes the URL again with one part changed, every other part as it was written, its escapes kept:

```go
u.SetPath("/docs/guide")
u.SetRawQuery(Some("page=2"))
u.SetFragment(None)
u.SetHost("example.org:8443")? // refused, and the URL left as it was, when Parse would refuse it
u.SetUser(Some("ada"), None)?
```

A URL with an opaque part, `mailto:ada@example.com`, has no host or user information, and `SetHost` and `SetUser` refuse one; `SetPath` puts a path in the opaque part's place. Every URL the package writes, by `Parse`, `Parts` or a setter, is the URL `Parse` reads back from its text: a path set to `//evil.com/x` is written `////evil.com/x`, after an empty host, never as a host.

### Resolving a reference

```go
base := url.Parse("https://example.com/docs/guide/")?
base.Parse("../api?v=2")?.Text()   // "https://example.com/docs/api?v=2"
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

A control character written in a URL is refused, but one escaped, `%0A`, is decoded into `Path()`, `Fragment()`, the user name or a query value, as RFC 3986 reads it. A program that writes a decoded part into a header or a log line writes it escaped, or checks it first.

### Errors

```go
url.Parse("http://[::1")  // Err: parse "http://[::1": missing ']' in host
```

An `Error` has the operation, the URL, its `Kind` and the text that was wrong. The kinds: `InvalidEscape`, `InvalidHostCharacter`, `InvalidAddress`, `InvalidPort`, `MissingBracket`, `MissingScheme`, `ColonInFirstSegment`, `InvalidUserinfo`, `ControlCharacter`, `EmptyURL`, `InvalidRequestTarget`, `SemicolonInQuery` and `AuthorityOnOpaque`.

## What it covers, and what it leaves out

- **RFC 3986 throughout,** the standard HTTP and the database protocols refer to; RFC 6874 for an IPv6 literal's zone, `[fe80::1%25en0]`; the form encoding of the WHATWG URL Standard for query strings.
- **Not the URL Standard browsers follow:** a backslash is not read as a slash, spaces are not trimmed, a host is not mapped through IDNA. A control character is refused; a character RFC 3986 does not allow in a path, a query or a fragment, a space among them, is read as it is and written back escaped, a query keeping every `%` it holds. `//` with no scheme starts an authority, as RFC 3986 reads it, where Go reads `///x` as a path.
- **Left out:** the normal form of RFC 3986 section 6 beyond removing dot segments, comparing hosts without case, and the binary and text marshalling of Go's `URL`.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from source with the conversion that takes a buffer into a string, and Go 1.27, in one session, the median of three runs (`bench/`):

| Row | `x/url` | Go's `net/url` |
|---|---|---|
| `Parse` of six URLs: a bare host, an API path with a query, a database URL with a password, a search with a fragment, an IPv6 literal with a port, a relative path | **779 ns**, 6 allocations, 288 B | 1,027 ns, 8, 936 B |
| `String` of the same six | **53 ns**, 6, 256 B | 309 ns, 7, 352 B |
| `Query` of five pairs, a key repeated | **128 ns**, 2, 207 B | 373 ns, 8, 512 B |

Ahead of Go on every row, in time, allocations and bytes. A URL is one allocation, its text, each part a view into it; a query's pairs are two, one buffer of their text and one list of where each is. `Text` lends a URL with no allocation at all.

`bench/snello` runs the rows with `snello test -bench . ./bench`, and `bench/go` the same rows for Go with `go test -bench .`.

The design, and why each choice was made, is [docs/design.md](docs/design.md).
