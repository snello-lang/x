# log

Structured logging: each line a level, a time, a message and fields, each field a key and a typed value, written in a form a machine reads back, `key=value` text or JSON, so that a log can be searched by field and not only by its text.

- A line is a chain: `logger.Info().Str("dir", dir).Int("port", 8080).Msg("listening")`.
- A line below the logger's level costs almost nothing: it formats nothing, and calls nothing on the values it is given.
- A logger is cloned for each task; every clone shares one writer, and each line is written whole, in one write, so lines from many tasks never interleave.
- Nothing panics, and nothing ends the program.

## Using it

### Adding it to a module

`log` is a package of the module `x`. A module requires `x` in its `snello.mod` and imports the package by its path:

```go
import "x/log"
```

`x` has no release yet. Until it has, require a clone of it by its directory, in `snello.mod`, and build with Snello from its main branch:

```
module app

snello 0.1.0

require x ../x
```

### Making a logger

```go
logger := log.NewText(os.Stderr())                        // key=value text, from InfoLevel up
logger := log.NewJSON(os.Stdout()).Level(log.DebugLevel)   // one JSON object a line, from DebugLevel up
```

A logger takes any writer that can be sent to another task: a file, a connection, a writer of the program's own. For a program that needs no other, `log.Info()` and the other levels log through a standard logger, the text form to standard error from `InfoLevel`.

### Writing a line

```go
logger.Info().Str("dir", "public").Int("port", 8080).Msg("listening")
```

writes, in the text form and the JSON form,

```
time=2026-12-12T15:04:05.123Z level=INFO dir=public port=8080 msg=listening
{"level":"info","time":"2026-12-12T15:04:05.123Z","dir":"public","port":8080,"message":"listening"}
```

A line starts with the method of its level, `Debug()`, `Info()`, `Warn()`, `Error()` or `WithLevel(level)`, and ends with `Msg(message)`, `Msgf(format, args...)`, which formats as `fmt.Printf` does and is checked when the program is compiled, or `Send()`, which writes no message. An event dropped before one of them writes nothing.

### Fields

| Method | Text | JSON |
|---|---|---|
| `Str("dir", "public")` | `dir=public` | `"dir":"public"` |
| `Strs("tags", ref tags)` | `tags="[a b]"` | `"tags":["a","b"]` |
| `Bytes("body", ref body)` | `body=ok` | `"body":"ok"` |
| `Int("port", 8080)` | `port=8080` | `"port":8080` |
| `Ints("ids", ref ids)` | `ids="[1 2]"` | `"ids":[1,2]` |
| `Uint("size", 4096)` | `size=4096` | `"size":4096` |
| `Float64("ratio", 0.5)` | `ratio=0.5` | `"ratio":0.5` |
| `Bool("cached", true)` | `cached=true` | `"cached":true` |
| `Dur("took", 1500 * time.Millisecond)` | `took=1.5s` | `"took":1500000000`, nanoseconds |
| `Time("at", t)` | `at=2026-12-12T15:04:05.123Z` | `"at":"2026-12-12T15:04:05.123Z"` |
| `Err(ref e)` | `error="no such file"` | `"error":"no such file"` |
| `AnErr("cause", ref e)` | `cause=timeout` | `"cause":"timeout"` |
| `Stringer("user", ref user)` | `user=ada` | `"user":"ada"` |

`Err`, `AnErr` and `Stringer` take a value of any type that is an `Error` or a `fmt.Stringer`, and call its method only when the line is written.

**Quoting.** In the text form a key or a value is written as it is, unless it is empty or holds a space, `=`, `"`, a control character, a byte that is not UTF-8, or a character that is white space or does not print; then it is quoted as `strconv.Quote` quotes it. In the JSON form every string is escaped as RFC 8259 asks, a byte that is not UTF-8 written `�`.

**Floats** that are not a number or are infinite are written `NaN`, `+Inf` and `-Inf`, as strings in JSON, which has no number for them. **Times** are written in UTC to the millisecond.

### Groups

`Group(name)` puts every field after it, to the end of the line, under `name`; groups nest:

```go
logger.Info().Str("user", "ada").Group("db").Str("host", "h1").Int("port", 5432).Msg("connected")
```

```
time=… level=INFO user=ada db.host=h1 db.port=5432 msg=connected
{"level":"info","time":"…","user":"ada","db":{"host":"h1","port":5432},"message":"connected"}
```

### Fields every line carries

```go
requestLog := logger.With().Str("request", id).Str("method", "GET").Logger()
requestLog.Info().Int("status", 200).Msg("served")
// time=… level=INFO request=r1 method=GET status=200 msg=served
```

A context's fields are formatted once, when `Logger()` is called, and copied into each line.

### Levels

`DebugLevel`, `InfoLevel`, `WarnLevel` and `ErrorLevel`, in that order; a logger writes a line whose level is its own or above. `level.Severity()` gives the number OpenTelemetry's log data model gives the level, 5, 9, 13 and 17.

To skip work that only a written line needs:

```go
event := logger.Debug()
if event.Enabled() {
	event.Int("entries", cache.Count()).Msg("cache")
}
```

### Many tasks

Clone the logger for each task: `logger.Clone()`. Every clone, and every logger made from it by `Level` or `With`, shares the writer. A line is built in memory of its own and given to the writer in one write, under a lock held for that write alone.

### When the writer fails

A line the writer fails to take is dropped: a log has nowhere to report its own failure. A program that must know gives the logger a writer of its own that records its errors.

## What it leaves out

- Levels that end the program or panic: ending the program is the program's decision.
- The caller's file and line: Snello gives a program no way to read its caller's position yet.
- Sampling, hooks, and forms of a program's own beyond the text and JSON forms.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from main and Go 1.27, each line written as JSON to a writer that discards it, the median of three runs (`bench/`):

| Row | `x/log` | Go's `slog`, JSON | Go's zerolog 1.35.1 |
|---|---|---|---|
| a line with no field | 117 ns, 1 allocation | 375 ns, 0 | 114.5 ns, 0 |
| a line with five fields | **214 ns**, 1 | 860 ns, 7 | 245 ns, 0 |
| a line with a context of five fields | 123 ns, 1 | 380 ns, 0 | 116 ns, 0 |
| a line below the level with five fields | 14.7 ns, 0 | 75 ns, 5 | **7.5 ns**, 0 |

Ahead of `slog` on every row, and ahead of zerolog on a line with five fields. Behind zerolog, the rows first:

- **a line below the level:** 14.7 ns against 7.5;
- **allocations:** one a line, the line's buffer, where zerolog allocates none. With no garbage collector, an allocation costs nothing past the time the rows show; a pool of buffers was measured, allocated nothing, and made every line 20 to 28 ns slower, so it was taken out;
- **a line with a context, and with no field:** 123 ns against 116, and 117 against 114.5, within the spread between runs.

zerolog's lines carry a time, `With().Timestamp()`, as `x/log`'s do. `bench/snello` runs the rows with `snello test -bench . ./bench`, and `bench/go` the same rows for `slog` and zerolog with `go test -bench .`.

The design, and why each choice was made, is [docs/design.md](docs/design.md).
