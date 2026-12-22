# `x/log`: structured logging

Status: built. This note is the package's design, written before the code; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/log`; its measurements end this note.

## What it is for

A program that tells its operator what it did: a server that started, a request it served, a query that failed. A line of a structured log is a message and a set of fields, each a key and a typed value, written in a form a machine reads back, so that a log can be searched by field, `port=8080`, and not only by text.

Design note 05 of Snello keeps a logger with levels and sinks out of the standard library and sends it to `x`, as Rust keeps its `log` out of `std`. `x/log` is written as a package of a program's own: no function without a body, none of the standard library's privileges, no C.

## The shape: an event built field by field

A line is built as a chain, the shape of Go's zerolog:

```go
logger.Info().Str("dir", dir).Int("port", 8080).Msg("listening")
logger.Error().Err(ref e).Str("query", q).Msg("query failed")
logger.Debug().Msgf("cache holds %d entries", n)
```

`Info()` gives an `Event`; each field method formats its field into the event's line at once and gives the event back; `Msg` writes the line. Go's `log/slog` has the other shape in wide use, a message and a list of attributes, `logger.Info("listening", slog.Int("port", 8080))`. In Snello that shape costs more than it does in Go, for two reasons the language's rules give:

- **An attribute that lends its strings cannot be passed through a variadic parameter.** A variadic parameter holds no value that holds a borrow, `a variadic parameter cannot hold Attr: it holds a borrow`, so `slog`'s shape would copy every string into an owned attribute, an allocation each, where `slog` allocates nothing for up to five.
- **A borrowed value of any type cannot be stored as a trait value,** so an attribute could not carry an error or a value of the program's own to be formatted later: it would format it when the attribute is made, on a line the level then drops.

The chain needs neither. A field is formatted when its method is called, into the line, so nothing is stored and nothing is borrowed past the call; a value of any type is taken by a generic method, `Err<E: Error>`, so nothing is erased. And a line below the level is an event that is off: each method returns at once, so an error's text is never made for a line no one reads. zerolog is the fastest structured logger Go has, which is the bar this package is measured against.

## Levels

Four, as `slog` has them, each with the number OpenTelemetry's log data model gives its severity, so that a line keeps its level in OpenTelemetry's tools:

| Level | Text | JSON | Severity |
|---|---|---|---|
| `DebugLevel` | `DEBUG` | `"debug"` | 5 |
| `InfoLevel` | `INFO` | `"info"` | 9 |
| `WarnLevel` | `WARN` | `"warn"` | 13 |
| `ErrorLevel` | `ERROR` | `"error"` | 17 |

`Level` is an enum, its variants named as zerolog names its levels, `zerolog.InfoLevel`: a variant shares its package's scope, so `Info` could not be both a level and the function `log.Info()`, and `Error` would hide the predeclared trait; `l.Severity()` gives the number, and `l.String()` the text form. A logger writes the lines at its level and above; it is `InfoLevel` unless set.

**Left out:** zerolog's `Fatal`, which ends the program, and `Panic`, which panics. Ending the program is the program's decision, not its logger's, and nothing in Snello's libraries panics. `Trace`, below `Debug`, is left out as `slog` leaves it out.

## Making a logger

```go
logger := log.NewText(os.Stderr())               // time=… level=INFO msg=listening port=8080
logger := log.NewJSON(os.Stdout()).Level(log.DebugLevel)
```

- `NewText<W: io.Writer + Send>(w W) Logger` writes `slog`'s text form, `key=value` pairs, `logfmt`; `NewJSON<W: io.Writer + Send>(w W) Logger` writes one JSON object a line, zerolog's form. Each takes the writer, any type that writes bytes and can be sent to another task: a file, a connection, a buffer of the program's own.
- `logger.Level(level) Logger` gives a logger of the same writer and fields that writes from `level` up, as zerolog's `Level` does.
- `logger.Enabled(level) bool` reports whether a line at `level` would be written.
- A `Logger` is `Clone`: a clone shares the writer, so many tasks log through one writer, each with its own clone.
- **The default logger:** `log.Debug()`, `log.Info()`, `log.Warn()` and `log.Error()` log through a text logger to standard error at `InfoLevel`, as zerolog's `log` package and `slog`'s default do. It is a package variable, which Snello's package variables never let a program reassign, so a program that wants another makes its own and passes it.

## Fields

Each is a method of `Event`, and of `Context` below, named as zerolog names it:

| Method | Value | Text | JSON |
|---|---|---|---|
| `Str(key, s ref string)` | a string | `dir=public`, quoted when it must be | `"dir":"public"` |
| `Strs(key, ss ref []string)` | strings | `tags="[a b]"` | `"tags":["a","b"]` |
| `Bytes(key, b ref []byte)` | bytes, as a string | as `Str` | as `Str` |
| `Int(key, n int)` | an integer | `port=8080` | `"port":8080` |
| `Ints(key, ns ref []int)` | integers | `ids="[1 2]"` | `"ids":[1,2]` |
| `Uint(key, n uint)` | an unsigned integer | as `Int` | as `Int` |
| `Float64(key, f f64)` | a float | `ratio=0.5`; `NaN`, `+Inf`, `-Inf` | `"ratio":0.5`; NaN and the infinities as the strings `"NaN"`, `"+Inf"`, `"-Inf"` |
| `Bool(key, b bool)` | a bool | `ok=true` | `"ok":true` |
| `Dur(key, d time.Duration)` | a duration | `took=1.5s` | `"took":1500000000`, nanoseconds, as `slog` writes it |
| `Time(key, t time.Time)` | a time | `at=2026-12-12T15:04:05.123Z` | `"at":"2026-12-12T15:04:05.123Z"`, RFC 3339 in UTC to the millisecond |
| `Err<E: Error>(e ref E)` | an error, under the key `error` | `error="no such file"` | `"error":"no such file"` |
| `AnErr<E: Error>(key, e ref E)` | an error, under `key` | as `Err` | as `Err` |
| `Stringer<T: fmt.Stringer>(key, v ref T)` | `v.String()` | as `Str` | as `Str` |
| `Group(name ref string)` | every field after it, under `name` | `db.host=… db.port=…` | `"db":{"host":…,"port":…}` |

- **A key** is any string, written as it is in JSON, escaped, and in the text form quoted when a string value would be, as `slog`'s text handler quotes it.
- **A string value** in JSON is escaped as RFC 8259 says, a control character as `\u00XX` and a byte that is not UTF-8 as `�`; in the text form it is written bare unless it is empty or holds a space, `=`, a quote, a control character, a byte that is not UTF-8, or a character that is white space or does not print, and then it is quoted as `strconv.Quote` quotes it, which is what `slog`'s text handler does.
- **`Group`** opens a group that lasts to the end of the line, or of the context, as `slog`'s `WithGroup` and zap's `Namespace` do; groups nest. A group with no field after it writes nothing.
- **Duplicate keys** are written as they are given, as zerolog and `slog` write them; a reader takes the last.

## Messages

A line starts with the method of its level, `Debug()`, `Info()`, `Warn()` or `Error()`, or `WithLevel(level)` for a level the program holds, and is written by one of the three below; an event dropped before one of them writes nothing.

- `Msg(message ref string)` writes the line with its message.
- `Msgf(a fmt.Args)` writes the line with its message formatted as `fmt.Printf` formats, `Msgf("cache holds %d entries", n)`, through `fmt.Args`, so the format is checked when the program is compiled, as `Printf`'s is.
- `Send()` writes the line with no message, as zerolog's does.
- `e.Enabled()` reports whether the event is on, so that a program skips work that only a written line would need.

A line in the text form is `time=… level=INFO`, its fields, and `msg=…` last; in JSON, `{"level":"info","time":"…"`, its fields, and `"message":"…"}` last. The message comes last in both, as zerolog writes it, since the message is known only when `Msg` is called: written first, it would have to be put before fields already in the buffer, a second copy of the line. `slog`'s text handler writes `msg=` third; a reader of `key=value` text finds a key wherever it is. The time is when the event was made, `time.Now()`, in UTC with milliseconds, `2026-12-12T15:04:05.123Z`, as `slog` writes its record's time; UTC since a log is read across machines and zones, and OpenTelemetry keeps its times in UTC.

## Context: fields every line carries

```go
reqLog := logger.With().Str("request", id).Str("method", method).Logger()
reqLog.Info().Int("status", 200).Msg("served")    // … request=r1 method=GET status=200
```

`logger.With()` gives a `Context`, which has every field method and `Group`; its `Logger()` gives a logger of the same writer and level whose every line carries those fields first, as zerolog's `With` does. The fields are formatted once, into the new logger's prefix, and copied into each line, so a context costs a copy of its bytes per line and nothing more, as `slog`'s handlers preformat the attributes of `With`.

## Writing a line

- **One write a line.** A line is built in its event's own buffer and written with one call of the writer's `Write`, under the logger's lock, so lines from many tasks never interleave, and the lock is held for the write alone, never while a line is built.
- **A writer that fails** loses the line: a log has nowhere to report its own failure, and a program that must know writes to a writer that counts its errors. zerolog reports it to a global error handler and `slog`'s logger drops it; Snello has no global handler to set, since its package variables are never reassigned, so the line is dropped, which the package's documentation says.
- **The writer is erased.** A logger holds its writer as a trait value of the package's own, which refines `Send` and is implemented by a generic struct of the package's own over the writer's type, so that `Logger` is one type whatever it writes to, and is shared between tasks through an `Arc` and a `Mutex`. `io.Writer` itself is not `Send`, so a trait value of it could not be put under the lock.

## Memory

- **No borrow outlives its call.** A field method formats its value into the event's buffer before it returns, so an event holds no borrow of any field's value.
- **An event holds its own handle to the writer.** The design had an event borrow its logger. Building it showed two costs: every method returning a value that holds a borrow must mark its receiver `keep`, and `log.Info()` could not return an event borrowing the package's standard logger, since a borrow of a package variable cannot be returned. An event that is on holds a clone of the logger's `Arc` instead, one count up and one down a line, and an event that is off holds none; an event then holds no borrow at all.
- **The chain borrows the event, never moves it.** Each field method takes `mut Event` and returns it, `func (keep e mut Event) Str(...) mut Event`. The first version moved the event through each method, a copy of the whole struct per field: the measurement below gave 91 ns for a line below the level with five fields, behind `slog`'s 75. Borrowed, the event stays where `Info()` made it, a temporary that lives to the end of the statement, and the line below the level costs 14.5 ns.
- **A buffer per line, and no pool.** An event owns a buffer made with room for the context's fields and 256 bytes more, so that a line of a few fields is written with one allocation and no growth; it is given back to the allocator when the line is written. The first version grew its buffer from empty and cloned the empty lists of groups: eight allocations a line.
- **The pool was built, measured and taken out.** zerolog takes its buffers from a pool to allocate nothing per line, and the design named one, a buffer for each core in a `sync.Sharded`, each under a lock taken with `TryLock` so that a line never waits, given back emptied after the line is written, none kept past 16 KB. It allocated nothing on any row and made every line written slower, measured alternately against the version without it: 118 to 140 ns with no field, 213 to 241 with five fields, 124 to 143 with a context. Taking and giving back a core's lock costs more than an allocation and a free from Snello's allocator. And with no garbage collector, an allocation costs nothing past the time it takes, which the measurement already holds: in Go an allocation is also work for the collector later, which a benchmark's time does not show, and that is why zerolog pools and why a count of allocations is its bar. Here the time is the bar.
- **Nothing below the level.** An event that is off has no buffer and does nothing.

## What is left out

- The caller's file and line, zerolog's `Caller` and `slog`'s `AddSource`: Snello gives a program no way to read its caller's position today, a gap in the core to close before the package can add it.
- Sampling and hooks, zerolog's `Sample` and `Hook`: a program filters its own lines before it logs them.
- A handler a program writes for a format of its own, `slog`'s `Handler`: the two forms cover what the tools that read logs read, and a program that needs another writes a writer that reads the JSON form.
- `Any`, a value of any type written through reflection: a value of the program's own is logged by its fields, or by `Stringer`.

## How it is tested and measured

- **Every field method in both forms,** with a table test of the exact text each writes, quoting and escaping included; the JSON form's lines read back by `encoding/json`.
- **Levels:** a line at each level against a logger at each level, written or not.
- **Nothing below the level:** a field whose value is an error whose `Error` counts its calls is never called on a line below the level.
- **Context and groups,** nested, in both forms.
- **Many tasks** log through clones of one logger at once, and every line comes out whole.
- **Measured** against zerolog and `slog`'s JSON handler, on one machine named with its system and compilers, each row behind reported first, below: a line with no field; a line with five fields, a string, an integer, a float, a bool and a duration; a line with a context of five fields; and a line below the level with five fields. The bar is zerolog's time and allocations on each row.

## Measured

On an Apple M1, macOS 27.2, three processors, Snello built from main and Go 1.27, each line written to a writer that discards it, the JSON form, the median of three runs (`log/bench`):

| Row | `x/log` | `slog`'s JSON handler | zerolog 1.35.1 |
|---|---|---|---|
| a line with no field | 117 ns, 1 allocation | 375 ns, 0 | 114.5 ns, 0 |
| a line with five fields | **214 ns**, 1 | 860 ns, 7 | 245 ns, 0 |
| a line with a context of five fields | 123 ns, 1 | 380 ns, 0 | 116 ns, 0 |
| a line below the level with five fields | 14.7 ns, 0 | 75 ns, 5 | **7.5 ns**, 0 |

`x/log` and zerolog measured in the same session, `slog` in an earlier one; zerolog's lines carry a time, `With().Timestamp()`, as `x/log`'s do. `log/bench/snello` runs the rows with `snello test -bench . ./bench`, and `log/bench/go` the same rows for `slog` and zerolog with `go test -bench .`. `x/log` is ahead of `slog` on every row and of zerolog on a line with five fields. It is behind zerolog, the bar, on three counts, the largest first:

- **A line below the level, 14.7 ns against 7.5.** The fields cost nothing, inlined behind their one test: an event that is off spends its time being made and dropped, 12.5 ns of the 14.7, since it carries the whole line, three empty slices among it, where zerolog's is a nil pointer. One change was measured and taken out: an event holding its line and its writer as one option, `liveLine?`, so that one that is off is a bare `None`. It made the line below the level 9.3 ns, and every line written 13 ns slower, 116 to 130 with no field, measured alternately against the version before it, since the line is moved into the option when it starts and out of it when it is written.
- **One allocation a line,** the line's buffer, where zerolog takes its buffers from a pool. A pool was measured and taken out, as the section on memory says: it allocated nothing and made every line written 20 to 28 ns slower, and with no garbage collector an allocation costs nothing past the time the rows already hold.
- **A line with a context, and with no field,** 123 ns against 116 and 117 against 114.5, within the spread between runs.
