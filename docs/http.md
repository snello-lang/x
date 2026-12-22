# `x/http`: HTTP/1.1, the server and the client

Status: built and measured. This note is the packages' design; where building them changed a decision, the section says so and why. Their use is the packages' documentation and examples, `snello doc x/http`; their measurements end this note.

## What it is for

A program that serves HTTP or calls a service over it: a server of handlers behind a router, files served with ranges and conditional requests, forms and cookies, responses compressed; a client that keeps its connections, follows redirects and goes through a proxy. Three packages, `x/http`, `x/http/httptest` and `x/http/cookiejar`, written as packages of a program's own: no function without a body, none of the standard library's privileges, no C.

## The standards

- **Semantics,** RFC 9110: methods, status codes, fields, content negotiation of the coding, conditional requests (section 13) and ranges (section 14).
- **Messages,** RFC 9112: the request and status lines, fields, a body's framing by `Content-Length` or `chunked`, persistent connections.
- **Cookies,** RFC 6265, with the `SameSite` attribute every browser sends.
- **Basic authentication,** RFC 7617; **status 431,** RFC 6585; **gzip,** RFC 1952, through `x/compress`; **URLs,** RFC 3986, through `x/url`; **forms,** the HTML standard's `application/x-www-form-urlencoded` and RFC 7578's `multipart/form-data`, through `x/url` and `x/mime/multipart`.
- **The public suffix list,** publicsuffix.org's, pinned with its licence, and **IDNA's punycode,** RFC 3492, for the cookie jar's domains.
- **A proxy from the environment,** `HTTP_PROXY` and `NO_PROXY`, read as curl reads them.

HTTP is old and much implemented, so every part has an implementation to follow, and the code follows the RFC first:

| Part | Follows |
|---|---|
| Parsing a request | picohttpparser and httparse: one pass over the bytes, fields as offsets into the buffer, nothing copied |
| The server's memory | fasthttp: a connection's buffers and request state reused from one request to the next, none allocated per request |
| The router's templates | RFC 6570's URI templates, `/items/{id}` and `/static/{+path}`, read in the subset RFC 6570 section 1.4 leaves unambiguous for matching |
| A response the handler owes | WAI's `ResponseReceived`: the response is sent through a value whose last step gives back a token, which the handler returns |
| Errors | RFC 9457's problem details |
| Files, ranges, conditions | nginx: its `ETag`, its answer to a directory without an index, its default type |
| Compression | nginx's level and per-request state, gzhttp's minimum size and the types it leaves alone |
| Limits and timeouts | nginx's timeouts, Node's header limit, fasthttp's body limit |

HTTP keeps evolving: HTTP/2 and HTTP/3 carry the same semantics over other framings. So the packages keep RFC 9110's semantics, the `Request`, the `Responder`, the `Handler` and the router, apart from RFC 9112's framing, the connection loop and the parser. A later framing then serves the same handlers.

## The bar

**The bar is fasthttp, not net/http.** net/http allocates for every request: the request, a map of fields, each field's name made canonical, a buffered reader and writer per connection. fasthttp exists to avoid that, and it allocates nothing per request in its steady state. `x/http` aims at that steady state too: a connection's buffers, its fields and its response state are kept and reused, and a request costs no allocation unless the handler asks for one (a form, a value it keeps). The measurements put Snello beside fasthttp and net/http.

## Where Snello goes further

Every HTTP library this design compares, net/http, fasthttp, hyper, axum, Vapor, reqwest and Ky, leaves these to the program's care. Snello's ownership and its `?` close each:

- **A response that is forgotten, sent twice, or given a field after its body began.** A handler writes through a value it owns and uses up, step by step: a status, fields, then a body, and the last step gives back a `Sent`, which the handler must return. A second response, a field after the body, or a return with no response does not compile. The steps write the connection's buffers as a writer would, so the guarantee costs nothing when the program runs.
- **A failure with nowhere to go.** A handler returns `Result<Sent, Problem>`: `?` passes a failure up, and the server answers it with RFC 9457's problem details, so an API's errors have one form without code of the program's own. A failure the client is to know nothing of, as RFC 9457 section 5 warns, is put behind the problem with `WithCause`: `Source`, the `Error` trait's own method, and `%+v` say it, for the program's log, and no response holds it. The client's own problems are made so, since the reason of one names the host it asked.
- **Routes as strings of the library's own syntax.** A route's path is an RFC 6570 URI template, the syntax OpenAPI and link relations already use, and its method a call, `router.Get`, which a typo cannot turn into another method.
- **A client that is verbose, leaks connections and fails in types of its own.** A request is a chain whose `Send` takes it, its response closes itself, and its failures are the server's `Problem`, so services pass failures on with `?`.
- **Middleware that costs a call through a pointer per layer.** A layer is a generic type around the handler it wraps, `Compressed(StripPrefix("/api", router))`, so each call is direct.

## The shape

### The server

```
trait Handler: Send {
	func (h ref Self) Serve(request mut Request, respond Responder) Result<Sent, Problem>
}

func ListenAndServe<H: Handler>(host ref string, port int, handler H) Result<(), io.Error>
func NewServer<H: Handler>(host ref string, port int, handler H, settings Settings) Server<H>
```

- **`Server<H>`** is a handle: a clone is the same server, so one task serves while another shuts it down. **`ListenAndServe()`** and **`Serve(l net.Listener)`** serve until the server ends; **`Port()`** gives the port, the system's choice when 0 was asked; **`Shutdown(d time.Duration)`** stops accepting, closes idle connections at once, lets the requests under way finish, each answered with `Connection: close`, and cancels what is left after `d`; **`Close()`** cancels at once.
- **`Settings`**, each with a default, so `Settings{IdleTimeout: 5 * time.Second}` writes only what differs:

| Setting | Default | Follows |
|---|---|---|
| `ReadHeaderTimeout` | 30 s | hyper's and Kestrel's; nginx's and Node's 60 s let a client that sends a byte at a time hold a connection twice as long |
| `ReadTimeout` (the body) | 60 s | nginx's `client_body_timeout` |
| `WriteTimeout` | 60 s | nginx's `send_timeout` |
| `IdleTimeout` | 75 s | nginx's `keepalive_timeout` |
| `MaxConns` | none | Node's `maxConnections` and Kestrel's `MaxConcurrentConnections`; a connection takes some 18 KB, so a program with a bound on its memory sets one |
| `MaxHeaderBytes` | 16 KiB | Node's `maxHeaderSize`; 431 past it, 414 for a request line past it |
| `MaxBodyBytes` | 4 MiB | fasthttp's `MaxRequestBodySize`; 413 past it; a handler raises it per request |

- **A deadline is left standing while it is near the one wanted.** Each read and write of the socket is bounded by its timeout from when it starts, which would set a deadline, and arm a timer, for each. The connection keeps the deadline its socket has for each direction and sets one again only when that one is later than the one wanted, or short of it by a quarter of the timeout or by 300 ms, whichever is less: nginx's rule for its timers, which keeps one that is within 300 ms of the new one. A wait so ends no later than its timeout and no earlier than the timeout less that slack, and a connection that serves request after request sets a deadline a few times a second at most. Measured at one connection, 41,999 requests a second against 40,706 with a deadline set for each read and write.
- **Each connection is a task** in a group of its own, which the server keeps, so `Shutdown` cancels the idle ones and `Close` every one, and a handler's failure stays in its task. Groups nest under the task that makes them, so the accept loop hands each socket to the serving task over a channel, and stopping the loop leaves the connections running.
- **At the most connections** a server takes, it closes one that waits for a request, as RFC 9112 section 9.5 lets it at any time, and serves the new one in its place; when every one serves a request, the next waits, and those after it wait in the system's queue. A client so waits rather than being refused, and an idle one, whose next request opens a connection anew, gives way to one with a request.
- **A bug in a handler** that stops it, an index past a slice's end for one, is answered 500, RFC 9110 section 15.6.1's unexpected condition, as any problem is, with its layers' fields and no body for a `HEAD`, and the connection closes. The connection is a value its task holds, and its `Drop`, which runs however the task ends, answers the request left without a response and takes the connection out of the server's state. The answers to the requests before it on the connection are sent; a response that had begun is cut short, so that its client sees it is not whole. It costs a request nothing.

### A request

**`Request`** is lent to the handler for the request's life. Its head lives in the connection's buffer, the field names made canonical in place as they are parsed. Its accessors lend that buffer: **`Method()`**, **`Target()`**, **`Path()`** (decoded once into the connection's path buffer), **`EscapedPath()`**, **`RawQuery()`**, **`Host()`**, **`Proto()`**, **`Header()`**, **`Param(name)`**, **`Cookie(name)`**, **`RemoteAddr()`**. **`Query()`**, **`Form()`**, **`FormValue(name)`** and **`MultipartForm(limit)`** read a form through `x/url` and `x/mime/multipart`, and keep it for the rest of the request.

**The body is a reader.** **`Body()`** is an `io.Reader` of the body, decoded from `Content-Length` or `chunked`; it serves first what the connection read past the head, then reads the socket straight into the caller's slice, and never past the body's end. **`Bytes()`**, **`Text()`** and **`JSON<T>()`** read all of it, up to the limit, as the client's response reads its own, its failure a `Problem` (413 past the limit, 400 for a malformed body). **`SetBodyLimit(n)`** sets the limit for this request.

**`Expect: 100-continue`** is answered before the handler runs, once the request passes the server's checks, 413 for a declared body past the limit: RFC 9110 section 10.1.1 asks a server for "an immediate response with a final status code" or "an immediate 100 (Continue)". The answer cannot wait for the handler's first read, since the body's reader holds the connection's read half and the response its write half.

### A response

A handler answers through **`Responder`**, which it owns and uses up:

```
return Ok(respond.With(StatusOK).Header("Content-Type", "text/plain").Text("hello"))

body := respond.With(StatusOK).Header("Content-Type", "application/x-ndjson").Stream()
body.Write(ref line)?
return Ok(body.End())
```

- **`respond.With(status)`** gives a **`ResponseHead`**; **`Header(name, value)`** adds a field and gives it back; **`Length(n)`** declares the body's length.
- **`Text`**, **`Bytes`**, **`JSON(value)`** and **`Empty`** send the whole body and give the `Sent`; `JSON` writes the value with `encoding/json`, its type `application/json` unless the handler set one, and answers a value JSON cannot hold, a NaN, with a 500 problem, no byte of the response having gone. **`Stream()`** gives a **`BodyWriter`**, an `io.Writer` with `Flush()`, whose **`End()`** gives the `Sent`.
- **`respond.Inform(status, fields)`** sends an informational response, 103 Early Hints, and leaves the `Responder` for the final one.
- **`respond.Redirect(status, location)`** and **`respond.Problem(problem)`** answer in one step.

Each step takes the value and gives the next, so the compiler refuses a field after the body began, a second response and a handler that returns without one. A `Sent` has no constructor outside the package; the server also checks its own record of the response, so a `Sent` kept from another request answers nothing.

How the body is framed follows from what the handler wrote. A body sent whole, or streamed and ended within the output buffer, gets a `Content-Length`, and its head and body go out in one write. A longer streamed body is sent as it is written: chunked to an HTTP/1.1 client, ended by the connection's close for HTTP/1.0, or as declared by `Length`. A `HEAD` request's body is counted for its length, not sent; a status that carries no body, 204, 304 or 1xx, sends none. The server writes the `Date` field. No `Content-Type` is guessed, as RFC 9110 section 8.3 lets a sender that does not know the type omit it.

**`Header`** is one buffer of text and a list of where each field is in it, as `x/mime/multipart`'s is. Names are canonical (`Content-Type`), and **`Get`**, **`Values`**, **`Has`**, **`Add`**, **`Set`**, **`Del`** and **`Fields`** find a name by any case. Fields are few, about ten, so a lookup is a scan, which beats a map at that size and allocates nothing. A value's CR, LF and NUL become spaces, as RFC 9110 section 5.5 allows, so no value starts a field of its own.

### Problems

**`Problem`** is RFC 9457's problem details: a status, a title, which is the status's reason unless set, a detail, and a type, `about:blank` unless set. **`BadRequest(detail)`**, **`NotFound(detail)`**, **`Conflict(detail)`** and the rest make the common ones, and **`ProblemOf(status, detail)`** any other. A handler that returns `Err(problem)` before a byte of its response was sent is answered with it, what it had buffered dropped, as `application/problem+json`, or as plain text to a client whose `Accept` takes neither JSON nor anything. One that fails after its response began to go out cannot be answered, so the connection is closed.

### The router

**`Router`**, **`NewRouter()`**, implements `Handler`. **`Get`**, **`Post`**, **`Put`**, **`Patch`**, **`Delete`** and **`Options`** add a route for a method, **`Route(method, template, handler)`** one for any other, and **`Any(template, handler)`** one for every method; each returns `Result<(), RouteError>`. A route serving `GET` serves `HEAD` too.

A route's path is an RFC 6570 URI template in the subset whose matching is unambiguous, since section 1.4 says templates in general are not:

- each expression is a whole segment;
- `{name}` matches one segment, decoded;
- `{+name}`, last, matches the rest of the path, slashes included, as reserved expansion writes them;
- everything else is literal, percent-encoding decoded, so `/docs/` is that path alone, and `/docs/{+page}` the tree under it.

The most specific route wins: one wins over another when the requests it matches are a strict subset of the other's, so a literal segment beats `{name}`, `{name}` beats `{+rest}`, a method beats every method, and `GET` beats `Any` but not `HEAD`. Two routes that match a request in common, neither more specific, conflict, and the second is refused with both named. Matching walks a tree of segments, a literal child, then a wildcard, then a rest, with a stack of choices instead of recursion. **`Param("id")`** gives a segment, decoded into the connection's buffer of parameters. A path matched under other methods only is answered 405 with `Allow` (RFC 9110 section 15.5.6). A path with `.` or `..` segments or empty ones is redirected to its form with them removed (RFC 3986 section 5.2.4), and a path with no route but whose form with a trailing slash has one to that form, with 301.

The routes are trait values, built once: one allocation per route when the router is built, one call through a pointer per request. **`Func(f)`** makes a function a `Handler`, since a function's type implements no trait. A handler that needs more than the request, a pool of connections or a configuration, is a struct that holds it and has `Serve`: a closure cannot be one, since it borrows what it mentions and the router keeps it after the call.

### Middleware and handlers the package gives

- **`Compressed(handler)`** lets a response be compressed with gzip when the request accepts it (`Accept-Encoding` with a q-value above 0, RFC 9110 section 12.5.3), its status carries a body, it set no `Content-Encoding`, its type is not one already compressed (images other than SVG, audio, video, archives: gzhttp's list), and it reaches 1,024 bytes; below that it is sent as it is. It adds `Vary: Accept-Encoding`. A struct's borrows share one region, so a layer cannot lend a compressor of its own frame into the `Responder` its caller made. The server therefore makes the compressor, in the request's frame, over a sink the connection keeps, when the request accepts gzip, and the layer lets the response use it. `x/compress`'s writer allocates nothing until its first write, a change to `x/compress` in a commit of its own, so a response sent as it is costs the struct and nothing more. The compressor's state lives for the request, as nginx's does, so an idle connection holds none. A compressed body's strong `ETag` is made weak, since RFC 9110 section 8.8.3 forbids two representations one strong tag. A HEAD carries the fields its GET would, sized by the length it declares; a 304 carries those of the 200 it stands for, RFC 9110 section 15.4.5, when that 200 would have been compressed, which its type and length show or, for `ServeDir`, the file's type and size. A layer of the program's own around `Compressed` passes the compressor on untouched, there being nothing for it to forward.
- **A layer's own fields** go on the `Responder`, with `Header(name, value)`: they are in whatever response is sent, the handler's or the problem answered for it, as a field like RFC 6797's `Strict-Transport-Security` must be. A field given to a `ResponseHead` is in that response alone.
- **`ServeDir(root)`** and **`ServeFile(request, respond, path)`**, tower-http's names:
  - the type comes from `x/mime` by extension, `application/octet-stream` when unknown, as nginx's `default_type`;
  - `Last-Modified`, and nginx's strong `ETag`, `"mtime-size"` in hexadecimal;
  - conditional requests in RFC 9110 section 13.2.2's order: `If-Match`, `If-Unmodified-Since` (412), `If-None-Match`, `If-Modified-Since` (304);
  - `Range` with `If-Range`: one range as 206 with `Content-Range`, several as `multipart/byteranges`, an unsatisfiable one as 416 with `bytes */size`. A set of ranges larger than the file is answered with the whole file, as section 14.2 allows, so a request of many overlapping ranges cannot multiply the work;
  - a directory serves its `index.html`, a directory's path without its slash is redirected to it, and one without an index is 403, as nginx answers with `autoindex` off. No listing is written, so the package needs no HTML escaping;
  - nothing outside `root` is reached: the path is cleaned first, and a `..` that remains is refused.
- **`StripPrefix(prefix, handler)`** serves its handler the request with the prefix taken off its path.

### The client

A request is a chain, as reqwest, Ky and OkHttp make one, and each step takes the request and gives it back, so a request sent twice does not compile:

```
text := http.Get("http://api.test/items/7").Send()?.Text()?

created := http.Post("http://api.test/items")
	.Header("Authorization", ref token)
	.JSON(ref item)
	.Send()?
	.ErrorForStatus()?
```

- **Starting:** `http.Get`, `Head`, `Post`, `Put`, `Patch` and `Delete` start a request on the default client, made the first time one is called; `client.Get(...)` and the rest on a client of the program's own, `NewClient(ClientSettings{...})` or `NewClientWithJar(settings, jar)`.
- **Steps:** `Header`, `Query` (added to the URL's query, encoded), `BasicAuth` (RFC 7617), `Cookie`, `Timeout`, and a body: `Body(type, bytes)`, `Text`, `Form` (urlencoded through `x/url`), `JSON` (through `encoding/json`). `Send` sends it.
- **Failures are problems.** `Send` returns `Result<Response, Problem>`, the server's type:
  - a request the client cannot send (a URL it cannot read, one not `http://`) is 500;
  - a connection refused, reset or answered wrong is 502, RFC 9110 section 15.6.3;
  - a timeout is 504, section 15.6.5;
  - a cancelled task is 503;
  - each with its reason as the detail.

  `ErrorForStatus` turns a status that is no 2xx into the server's own problem, read from its `application/problem+json`, or one of the status with the body's first bytes. So a handler that calls another service passes that service's failure on with `?`, nothing written to map it, and a Snello server's problem reaches a Snello client as it was.
- **`Response`:** `StatusCode()`, `Status()`, `Header()`, `Cookies()`, `URL()` (after redirects), and the body: `Text()`, `Bytes()`, `JSON<T>()` whole, or `Body()`, a reader, in pieces. The body is decoded from its framing (a length, chunks, or the connection's close) and from gzip when the client asked for gzip itself, which it does unless the request names its own `Accept-Encoding` or a `Range`. Nothing is closed by hand: a response read to its end gives its connection back to the pool as it is dropped, and one dropped before its end closes it.
- **`ClientSettings`:**
  - `Timeout` for a whole request, redirects and body included, 30 seconds by default, since a client that waits for ever is the commonest failure of clients with none;
  - `MaxConnsPerHost` (512, fasthttp's), `IdleTimeout` (10 s, fasthttp's `MaxIdleConnDuration`; the pool closes the connections idle past it each time a request takes or gives back a connection, with no task of its own), `Redirects` (10), `Compression`, `MaxHeaderBytes`.
- **Redirects:** 301, 302 and 303 become `GET` without a body (but HEAD); 307 and 308 keep the method and body; at most 10. `Authorization` and `Cookie` are dropped when a redirect leaves the host.
- **A pooled connection the server closed** while it waited is dropped, and a request that changes nothing (RFC 9110 section 9.2.2) is sent once more on a new one, as RFC 9112 section 9.3.1 allows: only when the connection ended, was reset or broke before any byte of the response; any other failure says the server answered, and the request is not sent again.
- **Cancellation** is the task's: a request made in a cancelled scope, or past a `task.Within` deadline, stops, since every socket call does; no context is passed along.
- **The proxy:**
  - `HTTP_PROXY` (or `http_proxy`) for `http://` requests, which go to the proxy in absolute form (RFC 9112 section 3.2.2), with `Proxy-Authorization` from the proxy URL's user;
  - `NO_PROXY` as curl reads it: `*`, host names and domain suffixes, IP addresses and CIDR prefixes, an optional port;
  - loopback is never proxied, and `HTTP_PROXY` is ignored when `REQUEST_METHOD` is set, since a CGI program's environment takes it from a request's `Proxy` field ("httpoxy").
- **`https://`** is a 500 problem that says HTTPS is not built yet.

### `x/http/httptest`

- **`NewRequest(method, target)`** is a request in memory, its **`Header()`** and **`SetBody(bytes)`** set before it is served; **`Serve(handler, request)`** runs the handler on it with no network, and gives a **`Recorder`**: its **`Code()`**, its **`Header()`**, its **`Body()`**. It is built on `http.MemoryExchange`, a request read from its bytes and a response kept as its status, its fields and its body, which the body's reader and the `Responder` reach in memory where the server's reach a socket: one branch on the server's path, nothing else.
- **`NewServer(handler)`** starts a `Server` on a loopback port in a task and gives its URL. It implements `Drop`: it shuts down, letting the requests under way finish, when it goes out of scope, so a test writes nothing to stop it, and a block ends it sooner; there is no `Close`, one way being enough. `http.Server` has no `Drop`, since it is a handle its clones share, and dropping one clone must not stop the server another task serves with. The package's own tests use both.

### `x/http/cookiejar`

**`New(suffixes)`** returns a `Jar` that implements the client's `CookieJar`, given a `PublicSuffixList`, a trait with one method, `PublicSuffix(domain)`. It keeps cookies by domain and path and enforces RFC 6265's rules: domain matching, path matching, expiry, `Secure`, host-only cookies, and refusing a cookie set for a public suffix. **`PublicSuffixes()`** is publicsuffix.org's list, its ICANN and private sections, pinned beside the package as `public_suffix_list.dat` with its licence notice (MPL 2.0) and turned by `http/cookiejar/generate/`, a Snello program, into `table.snello`; it is read at its first use, decided by the list's algorithm, and shared by every jar made with it. A program may pass a `PublicSuffixList` of its own. Domains are compared in ASCII, through punycode.

## Parsing and errors

A request's head is parsed in one pass over the buffer, as picohttpparser does. Malformed requests are refused with the status RFC 9112 gives, and the connection is closed after the answer:

| Request | Answer |
|---|---|
| A field name with whitespace before the colon (section 5.1) | 400 |
| A line folded with `obs-fold` (section 5.2) | 400 |
| A bare CR, or a control character in a field value | 400 |
| HTTP/1.1 without `Host`, or with two (section 3.2) | 400 |
| `Transfer-Encoding` and `Content-Length` together, or two `Content-Length`s that differ (section 6.3) | 400, refused rather than guessed, as hyper and h11 refuse it |
| A transfer coding other than a final `chunked` (section 6.1) | 501 |
| A version other than 1.0 or 1.1 | 505 |
| A request line longer than the header limit | 414 |
| A head longer than the limit | 431 |
| A declared body longer than the limit | 413, sent before the body is read, and before any 100 Continue |

What the RFC lets a recipient accept is accepted: a line ending in LF alone (section 2.2), empty lines before the request line, and chunk extensions, which are skipped. A trailer section is read and dropped (section 7.1.2). Field values are trimmed of surrounding whitespace.

Every failure is a `Result` or an `Option`; nothing panics.

## Memory

The design rests on these:

- **One task per connection** holds a read buffer: 4 KiB, growing to the header limit only for a large head. It also holds an output buffer of 4 KiB, a list of field offsets, a path buffer, a `Header` for the response, and a cached `Date` line, rewritten once a second. All of it is reused from request to request, so a steady stream of requests on a kept connection allocates nothing.
- **The head stays where it was read.** Bytes past it, the start of a body or of the next pipelined request, are moved to the front of the buffer once the request ends.
- **Pipelined requests** are answered in order. The output is flushed when no complete request is left in the buffer, so a batch of requests costs one write, as Larder writes a batch of replies.
- **A response is one write:** head and body together when they fit.
- **A client's connection** keeps the 4 KiB buffer its responses' heads are read into, from one response to the next and while it waits in the pool; one that grew for a large head is not kept. The first bytes of a body, read with the head, are served from it.
- **A body read whole** by `Bytes`, `Text` or `JSON` goes straight into the result when its length is known and at most 64 KiB. A longer one, or one of no known length, is read into blocks that are joined once at the end, so a server that gives a false length makes the client allocate for the bytes it sends, not for those it announces.
- **Dates are written from Unix seconds** by Hinnant's civil-from-days algorithm, straight into the buffer, not through a formatted string. The three forms RFC 9110 section 5.6.7 lets a recipient receive are parsed the same way.
- **Borrows** keep it safe without a collector. The `Request` lends the connection's buffer and reader; the `Responder` lends its output buffer and writer, the two halves `net.Split` gives. Neither outlives the call to the handler, and the checker proves it. No buffer is shared between tasks.

## What is left out

- **HTTPS, HTTP/2, HTTP/3 and WebSocket**, until `x/tls`. The split between semantics and framing is kept so they fit.
- **Sniffing a content type.** A handler sets the type or there is none.
- **Directory listings.**
- **`sendfile`:** files are read and written through the buffer, since the standard library has no such call.
- **Hosts in routes.** A handler of the program's own routes by `request.Host()`.
- **What no standard defines, and frameworks add:** a log of requests, an id for each, values handed from a layer to a handler, limits on rates. They are the program's, as Go's `net/http` and Node leave them: a layer that logs is a handler around another, which reads the `Sent`'s `Status`, `Length` and `Source`, or the `Problem`, and whose deferred call writes a line for a request whose handler a bug stopped too. A handler that needs the user calls a function of the program's that reads the request and returns one, `user := authenticate(request)?`, which the compiler checks, where a value under a name is found or not as the program runs.

## How it is tested and measured

- **RFC 9112's examples of message syntax**, and the malformed requests above with their statuses, as a table test of the parser and of a live server.
- **The router:** every kind of pattern, precedence, 405 with `Allow`, redirects, and conflicts refused.
- **Connections:** keep-alive, pipelining, chunked bodies both ways, `100-continue`, each limit and each timeout. A shutdown under load finishes the requests under way and refuses new ones.
- **`ServeDir`** is driven by `curl` in the tests: ranges, conditions, types, a directory, a `..`.
- **The client** against a server of the tests' own: pooling, redirects, timeouts, cancellation, the proxy, gzip, cookies through the jar. `httptest` is used throughout.
- **Measured** on one machine, with the machine, its system, the compilers and the load generator named: `http/bench/` holds the harness, `http/bench/snello/measure`, a Snello program, and the same server in `x/http`, fasthttp and net/http, each with the same timeouts, loaded by wrk over kept connections with a GET and with a POST of 1 KiB, one request at a time, and with the GET pipelined sixteen to a write, and `make bench-http` runs it. It gives each server's requests per second, its latency at the 50th and 99th percentile and its peak memory; the tables are below. A connection for each request, the client's own rate and the allocations of a request are not measured.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello built from source with Apple clang 21, Go 1.27.5, fasthttp 1.82.0, and wrk 4.2.0 on the same machine with four threads. Each server answers the same two requests with the same timeouts set, over kept connections, one request at a time, and then the GET again pipelined, sixteen requests to a write; the median of three interleaved rounds of 5 s after 2 s of warm-up (`http/bench/`, `make bench-http`).

**Ahead of fasthttp.** On one connection `x/http` serves 6% more GETs a second than fasthttp and 2% more POSTs. Pipelined, it serves 21% more on one connection, 12% more on 64 and 15% more on 256, over 2.2 million requests a second.

`GET /hello`, which answers `hello`:

| Server | Connections | Requests a second | Median | 99th percentile | Peak memory |
|---|---|---|---|---|---|
| `x/http` | 1 | 44,891 | 0.022 ms | 0.037 ms | 2.6 MB |
| fasthttp | 1 | 42,504 | 0.023 ms | 0.045 ms | 10.6 MB |
| net/http | 1 | 32,693 | 0.028 ms | 0.064 ms | 18.5 MB |
| `x/http` | 64 | 175,532 | 0.205 ms | 1.980 ms | 6.7 MB |
| fasthttp | 64 | 175,978 | 0.212 ms | 2.660 ms | 13.3 MB |
| net/http | 64 | 156,780 | 0.220 ms | 5.230 ms | 21.2 MB |
| `x/http` | 256 | 179,558 | 0.756 ms | 4.740 ms | 17.4 MB |
| fasthttp | 256 | 177,289 | 0.747 ms | 4.850 ms | 16.9 MB |
| net/http | 256 | 160,088 | 0.789 ms | 8.570 ms | 26.5 MB |

`POST /echo`, which reads a body of 1 KiB whole and sends it back:

| Server | Connections | Requests a second | Median | 99th percentile | Peak memory |
|---|---|---|---|---|---|
| `x/http` | 1 | 42,637 | 0.023 ms | 0.046 ms | 2.6 MB |
| fasthttp | 1 | 41,805 | 0.023 ms | 0.048 ms | 10.8 MB |
| net/http | 1 | 29,714 | 0.030 ms | 0.405 ms | 18.2 MB |
| `x/http` | 64 | 176,604 | 0.212 ms | 1.950 ms | 6.8 MB |
| fasthttp | 64 | 178,685 | 0.212 ms | 2.970 ms | 13.3 MB |
| net/http | 64 | 140,888 | 0.252 ms | 2.740 ms | 21.7 MB |
| `x/http` | 256 | 180,045 | 0.769 ms | 5.180 ms | 16.8 MB |
| fasthttp | 256 | 171,345 | 0.747 ms | 10.520 ms | 17.6 MB |
| net/http | 256 | 146,576 | 0.930 ms | 10.070 ms | 30.0 MB |

`GET /hello` pipelined, sixteen requests in each write, the next write sent once all sixteen are answered:

| Server | Connections | Requests a second | Peak memory |
|---|---|---|---|
| `x/http` | 1 | 483,778 | 2.6 MB |
| fasthttp | 1 | 400,937 | 10.7 MB |
| net/http | 1 | 103,906 | 19.2 MB |
| `x/http` | 64 | 2,268,552 | 7.5 MB |
| fasthttp | 64 | 2,017,198 | 13.2 MB |
| net/http | 64 | 312,220 | 24.6 MB |
| `x/http` | 256 | 2,307,901 | 18.5 MB |
| fasthttp | 256 | 2,003,334 | 17.0 MB |
| net/http | 256 | 304,213 | 37.0 MB |

What the rows do and do not say:
- **One connection** is a request's own cost, and the row to read for it.
- **At 64 and 256 connections, one request at a time,** wrk shares the eight cores with the server and every request is a round trip through the kernel; every server stops near 180,000 requests a second. Those rows show that none falls away under load, and how much memory each takes, more than which is faster.
- **Pipelined,** sixteen requests share each round trip, so what is left is mostly the server's own work, and the rows show which server is faster under load. fasthttp's README gives figures of over two million requests a second; those come from its benchmarks in memory, through a connection with no socket and no client, and none of the rows here is comparable with them.
- **Latency is left out of the pipelined rows:** on one connection wrk reads every percentile as zero where its mean is 10 µs, so its percentiles under pipelining are not a measure.
- **Memory** is the server's peak resident memory under the load: `x/http` takes a quarter of fasthttp's on one connection and about half on 64; on 256 it is level with fasthttp one request at a time, and takes 9% more pipelined.
- **Not measured:** a connection for each request, the client's own rate, and what a request allocates.
