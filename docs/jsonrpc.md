# x/jsonrpc: JSON-RPC 2.0

A program that calls methods of another process, or serves its own: the protocol beneath the Language Server Protocol and the Model Context Protocol. `x/jsonrpc` is JSON-RPC 2.0, the [specification](https://www.jsonrpc.org/specification) whole, over any stream; `x/jsonrpc/httprpc` carries it over HTTP with `x/http`. It is apart so that a program on a pipe compiles no HTTP.

## API

```snello
methods := jsonrpc.NewMethods()
methods.Add("subtract", jsonrpc.Method(subtract))       // func(Args) Result<int, jsonrpc.Error>

conn := jsonrpc.NewConn(writer, jsonrpc.Headers, jsonrpc.Settings{})
spawn serve(conn.Clone(), reader, methods)              // conn.Serve reads until the stream ends
result := conn.Call("subtract", ref Args{42, 23})?      // the result's JSON text
difference := json.Unmarshal<int>(ref result)?
conn.Notify("update", ref []int{1, 2})?
```

- **A method** is a function from its parameters to a result or a `jsonrpc.Error`. `jsonrpc.Method` reads the parameters into the function's type and writes its result, through `encoding/json` and reflection at compile time.
- **A method with state,** such as a connection to call back on, is `jsonrpc.MethodWith(state, function)`: the function is lent the state, since a closure that is kept cannot capture one.
- **A method over raw JSON** takes or returns a `json.Text`, read as it came and written compacted. `jsonrpc.Handler` is sealed: every result is written by `encoding/json`, so none can break the framing or be no JSON. An error's `Data` is a `json.Text` for the same reason.
- **Parameters** come by name, an object read as `encoding/json` reads it, or by position: an array fills a struct's fields in the order they are declared, the missing ones taking their default or `None`. A slice reads an array as it is.
- **A connection** is a handle, cloned for each task that uses it. Both sides call and serve on it, so a handler may hold a clone and call the other side.
- **Failures** of a call are a `Failure`: the other side's `Error`, the connection closed, the task cancelled, the transport, or a message that is not the protocol's.
- **A batch** a peer sends is answered whole, one response for each request in it and none for a notification. Its calls run one after another, in its order. This package sends its calls one by one.

## Framing

The specification gives none, so the program chooses:

- `Lines`: one message a line, the framing of the Model Context Protocol's stdio transport.
- `Headers`: `Content-Length` and a blank line before each message, the framing of the Language Server Protocol's base protocol.

## Tasks

`Serve` reads in the task that calls it, and does nothing that waits on the other side, so that a reply is delivered even while every handler waits for one.

- A second task takes requests and notifications in the order they came. It runs a notification's handler to its end before it takes the next message, so that a document changed by a notification is changed for the request after it. It starts a task for each request, so requests run at once.
- A handler runs in a task of its own, over a stream, over HTTP and for each call of a batch: a bug that stops it is answered -32603 for that call and ends nothing else.
- A call stops with its task's scope or at a deadline of `task.Within`; a reply that comes later is dropped.
- Messages written at once share one write: each task adds its own to those handed over, and the first whose turn comes writes them all. A write returns once its message is sent, so nothing piles up behind a slow reader but one message for each task that waits.
- A write that fails ends the connection, since anything after half a message would be read as its rest. Waiting calls fail as closed, and `Serve` ends at the next message. A task cancelled before the stream took any of its write ends nothing, and the next writer sends what it left.
- A reply, or an array of replies, is never answered, so two connections cannot answer each other for ever. In an array of both, the replies are delivered and the requests served.
- A request holds its place under `MaxInFlight` until its reply's turn to be written, so a caller that keeps to the bound is not refused, and replies to a side that does not read still count.
- When the stream ends, waiting calls fail as closed, and `Serve` returns once the handlers have.

A notification's handler that calls the other side holds back the messages behind it. Once `MaxInFlight` of them wait, reading stops, and the reply it waits for is not read: a handler of notifications should not wait on a call.

## Memory

A text is parsed once, into messages that own their method, their id and the text of their parameters, and those are handed from the reading task to the one that serves them. What is shared is behind a lock each: the stream, the messages waiting to be written, and the table of waiting calls. The two buffers a connection writes from are kept, up to 64 KiB each. There is no `unsafe` and no garbage collector.

## Bounds

| `Settings` | Default | Past it |
|---|---|---|
| `MaxMessageBytes` | 4 MiB | the message is not read and the connection ends |
| `MaxBatch` | 100 | the batch is answered -32600 |
| `MaxInFlight` | 64 | a request is answered -32000, the server is busy |

`encoding/json` bounds the nesting at 128. A connection holds at most `MaxInFlight` messages waiting and as many being served, so 512 MiB of text at the defaults if every one is of the largest size: a program that serves strangers lowers `MaxMessageBytes`.

Over HTTP the server's own settings bound a body and the requests at once, and a body that is not `application/json` is answered 415: a browser sends other types to another site without asking it, so a web page could otherwise call a server on the user's machine. The client reads an error object whatever the response's status, since some servers send one with a 4xx or a 500.

## Left out

Sending a batch; JSON-RPC 1.0; the methods of any one protocol, such as the Language Server Protocol's messages and its `$/cancelRequest`; WebSocket, which `x` does not have.

## Testing

Every example of section 7 of the specification, answered as it shows; each framing with messages split across reads and past their limit; both sides of a connection calling and serving at once; cancellation, deadlines, a closed stream and a handler's bug; HTTP against an `x/http` server.

## Measurements

On an Apple M1, eight cores, in a Linux container of four processors (Debian 13, arm64); Snello 0.1.0-rc.3 with clang 19.1.7, and Go 1.27.2 with `github.com/sourcegraph/jsonrpc2` 0.2.5, the usual JSON-RPC 2.0 of Go; the median of five interleaved runs (`jsonrpc/bench/`, `make bench BENCHED=jsonrpc`). A call subtracts two numbers given by name and reads the result into a number, both sides in one process over loopback.

| Row | Snello | `sourcegraph/jsonrpc2` |
|---|---|---|
| Call, one caller | 16.2 µs, 3.4 KB, 36 allocations | 53.2 µs, 4.1 KB, 106 allocations |
| Calls64, 64 callers, 6,400 calls | 26.3 ms, 22.3 MB, 230,570 allocations | 53.6 ms, 26.0 MB, 678,487 allocations |
| Answer, no stream | 1.14 µs, 1.8 KB, 13 allocations | |

Of a call's 3.4 KB, 1.1 KB is the index `json.Parse` grows for the request, 0.6 KB the channel its reply comes by and 0.6 KB the task that contains its handler. HTTP has no row: four fifths of such a call is `x/http`, which [http.md](http.md) measures.
