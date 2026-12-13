# x/uuid

UUIDs as RFC 9562 defines them: read from text and bytes, written to both, and made, version 4 from random bits and version 7 ordered by time, the version the RFC recommends for a database's keys.

```go
import "x/uuid"
```

```go
id := uuid.NewV7()?          // ordered by time
token := uuid.NewRandom()?   // 122 random bits

id = uuid.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")?
id.String()    // "f81d4fae-7dec-11d0-a765-00a0c91e6bf6"
id.URN()       // "urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6"
id.Version()   // 1
id.Variant()   // uuid.RFC4122

line := []byte("id=")
id.AppendText(mut line)   // into a buffer the program keeps, nothing allocated
```

A `UUID` is a value of 16 bytes: copied as an int is, never allocated, equal, ordered and hashed by its bytes, so it is a map's key and sorts as its text does. Its zero value is `uuid.Nil`.

## What is covered

- **Reading:** `Parse` and `ParseBytes` read the text form, `f81d4fae-7dec-11d0-a765-00a0c91e6bf6`, the URN form, `urn:uuid:` and the text form, the text form between braces, and the 32 digits alone, in either case; `FromBytes` reads the 16 bytes. Anything else is an `Error` that says what was wrong, `InvalidLength` or `InvalidCharacter`, and the offset and the byte at fault.
- **Writing:** `String` and `URN` in lower case, as the RFC writes a UUID; `AppendText` into a program's buffer; `Bytes` the 16 bytes; JSON as a string of the text form, read back from any form `Parse` reads, escapes included.
- **Making:** `NewRandom`, version 4, from `crypto/rand`; `NewV7`, version 7: the milliseconds since 1970, then the millisecond's fraction in its next 12 bits, as section 6.2 allows, then 62 random bits. The version 7 UUIDs a program makes order as it made them, in every task, even when the clock stands still or steps back.
- **Reading a UUID's parts:** `Version`, `Variant`, and `Time`, the moment a version 7 UUID holds to the millisecond, and a version 1 or 6 UUID to 100 nanoseconds.
- **The nil and the max UUID,** `uuid.Nil` and `uuid.Max`.
- **Tested** on every UUID RFC 9562 gives: versions 1, 3, 4, 5, 6, 7 and 8.

## What is left out

- **Making versions 3 and 5,** which hash a name with MD5 and SHA-1: they wait for `x/crypto`.
- **Making versions 1 and 6,** which hold a machine's address: RFC 9562 advises version 7 in their place. Every version is read, and its version and variant given.

## Measurements

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 685f9f8 with Apple clang 21.0.0, and Go 1.27.4 with Google's `uuid` v1.6.0, the reference UUID package for Go; the median of five runs, the two packages interleaved (`bench/`, `make bench BENCHED=uuid COUNT=5`).

**Behind first.** Google's package has a pool of random bytes, off unless a program turns it on: it reads 256 bytes from the system at a time and hands out 16 a UUID, and its documentation says it may be a bad fit for security-sensitive programs. With it on, a random UUID costs a copy out of the pool, and Google's `NewRandom` is faster than `x/uuid`'s, which asks the system for its bits each time and keeps none ahead in the program's memory:

| Row | `x/uuid` | Google's `uuid`, pool on |
|---|---|---|
| `NewRandom` | 88.4 ns, 0 allocs | 34.2 ns, 0 allocs |
| `NewV7` | 74.8 ns, 0 allocs | 79.0 ns, 0 allocs |

Every row with Google's package as a program gets it, the pool off:

| Row | `x/uuid` | Google's `uuid` |
|---|---|---|
| `NewRandom` | 88.4 ns, 0 allocs | 266.9 ns, 1 alloc, 16 B |
| `NewV7` | 74.8 ns, 0 allocs | 312.9 ns, 1 alloc, 16 B |
| `Parse`, the text form | 10.8 ns, 0 allocs | 21.9 ns, 0 allocs |
| `Parse`, the URN form | 10.7 ns, 0 allocs | 27.0 ns, 0 allocs |
| `String` | 10.7 ns, 1 alloc, 36 B | 29.5 ns, 1 alloc, 48 B |
| `AppendText`, into a kept buffer | 6.9 ns, 0 allocs | |

One core makes about 11 million random UUIDs a second, or 13 million ordered by time, and parses about 93 million. Making one is mostly the system's random generator: `NewRandom` reads its bits as two words, since macOS's generator serves a read of eight bytes in about a sixth of the time of a read of sixteen, so that two take a third of one; `NewV7` reads one word. A parse reads every digit through a table and checks them all at once; Google's checks each pair as it goes. Google's `NewV7` takes a lock around its clock, where `x/uuid` takes its stamp by one compare and swap.

The design, and why each choice was made, is [docs/design.md](docs/design.md).
