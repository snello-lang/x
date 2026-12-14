# http

HTTP/1.1 for a server and a client, as RFC 9110 gives its semantics and RFC 9112 its messages, with cookies (RFC 6265), problem details for errors (RFC 9457), and routes written as URI templates (RFC 6570).

- **Handlers.** A handler answers through a `Responder` it uses up, so a response sent twice, a field set after the body began, or no response at all fails to compile.
- **Errors.** A handler returns `Result<Sent, Problem>`, so `?` passes a failure to the server, which answers it as `application/problem+json`. The client's failures are the same `Problem`, so a service passes another's failure on with `?`.
- **Routes.** A route is a method and an RFC 6570 template, `router.Get("/items/{id}", items)`, the most specific route winning and a conflict refused when the route is added.
- **The client.** A chain, `http.Get(url).Send()?.Text()?`, with a pool of kept connections, redirects, a proxy from the environment, gzip, cookies through `x/http/cookiejar`, and a timeout by default. Nothing is closed by hand.
- **Memory.** A connection reuses its buffers, its request's and its response's state from one request to the next; what a request allocates is measured with the rest, under Measurements.
- **Panics.** Nothing panics: every failure is a `Result` or an `Option`.

## Using it

```go
import (
	"x/http"
	"x/http/cookiejar"
	"x/http/httptest"
)
```

### A server

```go
struct Items impl http.Handler {
	store Store
}

func (h ref Items) Serve(request mut http.Request, respond http.Responder) Result<http.Sent, http.Problem> {
	id := request.Param("id") ?? return Err(http.BadRequest("no id"))
	item := h.store.Find(id) ?? return Err(http.NotFound("no item " + id))
	return Ok(respond.With(http.StatusOK).Header("Content-Type", "application/json").Text(ref item.JSON()))
}

func main() {
	router := http.NewRouter()
	router.Get("/items/{id}", Items{store: openStore()})?
	router.Post("/items", http.Func(create))?
	router.Get("/static/{+path}", http.StripPrefix("/static", http.ServeDir("./public")))?
	http.ListenAndServe("127.0.0.1", 8080, http.Compressed(http.Logged(router, log.NewText(os.Stderr()))))?
}
```

A handler reads the request through borrows of the connection's buffer: `Method()`, `Path()`, `Param(name)`, `Header()`, `Cookie(name)`, `Query()`, `Form()`, `MultipartForm(limit)`, and the body whole with `Bytes()`, `Text()` or `JSON<T>()`, or as a reader with `Body()`. It answers in steps:

```go
return Ok(respond.With(http.StatusCreated).Header("Location", ref location).Text("created"))

return Ok(respond.With(http.StatusOK).JSON(ref item)) // application/json; a value JSON cannot hold is a 500 problem

body := respond.With(http.StatusOK).Header("Content-Type", "application/x-ndjson").Stream()
for _, row := range ref rows {
	body.Write(ref row.Line()).Ok()
}
return Ok(body.End())
```

`NewServer(host, port, handler, http.Settings{...})` gives a `Server` with the timeouts and limits of the table below; `Shutdown(grace)` closes the idle connections, lets the requests under way finish, and cancels what is left after `grace`.

| Setting | Default | Past it |
|---|---|---|
| `ReadHeaderTimeout` | 60 s, from the head's first byte | 408 |
| `ReadTimeout` | 60 s, the body | the body's read fails |
| `WriteTimeout` | 60 s | the connection closes |
| `IdleTimeout` | 75 s | the connection closes |
| `MaxHeaderBytes` | 16 KiB | 414 for the request line, 431 for the head |
| `MaxBodyBytes` | 4 MiB, a handler sets its own | 413 |

### A client

```go
text := http.Get("http://api.test/items/7").Send()?.Text()?

item := http.Post("http://api.test/items")
	.Header("Authorization", ref token)
	.JSON(ref draft)
	.Send()?
	.ErrorForStatus()?
	.JSON<Item>()?

jar := cookiejar.New(cookiejar.PublicSuffixes())
client := http.NewClientWithJar(http.ClientSettings{Timeout: 5 * time.Second}, jar)
client.Delete("http://api.test/items/7").Send()?
```

`cookiejar.PublicSuffixes()` is publicsuffix.org's Public Suffix List, pinned with the package. It names the public suffix of a domain, `co.uk` for `shop.co.uk` and `github.io` for `someone.github.io`, so that no site sets a cookie for every other.

A failure is a `Problem`:
- 500 for a request the client cannot send, a URL it cannot read or one not `http://`;
- 502 for a connection refused, reset or answered wrong;
- 504 for a timeout;
- 503 for a cancelled task.

`ErrorForStatus` turns a status that is no 2xx into the server's own problem. A request made in a cancelled scope, or past a `task.Within` deadline, stops.

### Testing a handler

```go
request := httptest.NewRequest("POST", "/items")
request.SetBodyText("{\"name\":\"ada\"}")
recorder := httptest.Serve(ref router, ref request)
expect.Equal(recorder.Code(), http.StatusCreated)

server := httptest.NewServer(router)?   // shuts down when it goes out of scope
text := http.Get(ref (server.URL() + "/items/7")).Send()?.Text()?
```

## What is covered

- **Messages, RFC 9112:**
  - the request line in its four target forms and the fields, read in one pass, with every malformed request answered with RFC 9112's status (400, 414, 431, 501, 505);
  - a body framed by its length or chunked, both ways, a request never read past its body's end;
  - responses to HTTP/1.0;
  - kept connections, pipelining, and `Expect: 100-continue`.
- **Request smuggling refused:**
  - a body framed both ways;
  - two lengths that differ;
  - `obs-fold`;
  - a bare CR;
  - a chunk line that does not end in CR LF.
- **Semantics, RFC 9110:**
  - `ServeDir` and `ServeFile`: conditional requests in section 13.2.2's order, ranges (one as 206, several as `multipart/byteranges`, an unsatisfiable one as 416), nginx's `ETag`, and types through `x/mime`;
  - 405 with `Allow`;
  - redirects of paths that are not clean.
- **Compression:** gzip through `x/compress`, by `Compressed`, for clients that accept it and bodies worth it.
- **Cookies:** RFC 6265, read, set and kept by `x/http/cookiejar` by domain and path, with the public suffixes of publicsuffix.org's list, or of the list the jar is given.
- **A proxy for `http://`:** from `HTTP_PROXY` and `NO_PROXY`; `HTTP_PROXY` is ignored under CGI.

## What is left out

- **HTTPS, HTTP/2, HTTP/3 and WebSocket.** These wait for `x/tls`. A request to `https://` is a problem that says so.
- **Content-type sniffing.** A handler sets the type, or there is none.
- **Directory listings.**
- **`sendfile`.** Files are read through the buffer.
- **Hosts in routes.** A handler of the program's own routes by `request.Host()`.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello built from source with Apple clang 21, Go 1.27.5, fasthttp 1.82.0, and wrk 4.2.0 on the same machine with four threads. Each server answers the same two requests with the same timeouts set, over kept connections, one request at a time, and then the GET again pipelined, sixteen requests to a write; the median of three interleaved rounds of 5 s after 2 s of warm-up (`bench/`, `make bench-http`).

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
