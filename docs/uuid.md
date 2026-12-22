# x/uuid: the design

Status: built and measured. This note is the package's design; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/uuid`; its measurements end this note.

## What it is

UUIDs as RFC 9562 defines them: read from text and bytes, written to both, and made, version 4 from random bits and version 7 ordered by time. A UUID names a thing with no registry to ask, a row of a database, a request, a file, and is the key a program hands out and reads back.

The names are those of Google's `uuid` package for Go, which the Go programs reaching for UUIDs use, and of Rust's `uuid` crate where they agree: `Parse`, `ParseBytes`, `FromBytes`, `NewRandom`, `NewV7`, `Nil`, `Max`, `String`, `URN`, `Version`, `Variant`, `Time`. `AppendText` is named as the standard library names the form that appends to a program's buffer, `strconv.AppendInt`.

## The value

A `UUID` is a struct of two `u64` words, whose bytes, high to low, are the UUID's sixteen bytes in order. Two words, and not an array of sixteen bytes, for three reasons:

- **The traits are derived.** `Eq`, `Ord` and `Hash` are written by the compiler from the fields; an array is not `Eq` in Snello, so `[16]byte` would need them written by hand.
- **The order is the RFC's.** Comparing the first words, then the second, compares the bytes in order, which is the order of the text form and the one RFC 9562's section 6.11 names for sorting; version 7 UUIDs then order by the time they were made.
- **The work is on words.** Reading and writing the version and variant bits, and building a UUID from random words, is a shift and a mask on a register.

The value is `Copy`: 16 bytes, passed as two words, never allocated. Its zero value is the nil UUID, so a `var id uuid.UUID` is `Nil`.

## Reading

`Parse` reads the four forms a UUID is written in, told apart by length alone, so no form is tried and abandoned:

| Length | Form |
|---|---|
| 36 | the text form, `f81d4fae-7dec-11d0-a765-00a0c91e6bf6`, RFC 9562's |
| 45 | the URN form, `urn:uuid:` and the text form, RFC 9562's section 4 |
| 38 | the text form between braces, as Windows writes a GUID |
| 32 | the digits alone |

Digits are read in either case, as the RFC asks of a reader; `urn:uuid:` in any case too, since RFC 8141 makes a URN's `urn` and its namespace case-insensitive. Its colons are compared exactly: or-ing in the lower-case bit, as the letters are compared, would take the control character 0x1a for a colon.

The digits are read by a table of 256 values, each byte's digit or 0xff, as `encoding/hex` reads them. Every digit of the text is read first and the values or'ed together, and one comparison against 15 then says whether all were digits; only text that fails is gone over a second time, to find the first byte at fault. The common case, text that is a UUID, has no branch per digit.

`ParseBytes` reads the same forms from bytes, for a program holding a request's or a file's bytes. `FromBytes` takes the sixteen bytes of the binary form.

A refusal is an `Error` with a `Kind`, `InvalidLength` or `InvalidCharacter`, the offset and the byte at fault. It holds no copy of the text, so a refusal allocates nothing either; the message is made only when it is asked for.

## Writing

`String` writes the text form in lower case, as the RFC writes it, and `URN` the URN form. Each byte is written by two reads of a table of the 256 pairs of digits, into an array on the stack, which becomes the string: one allocation, the string's own. `AppendText` writes into the program's buffer and allocates nothing, for a program writing many UUIDs into one response or file.

A UUID is JSON as a string of its text form, through `encoding/json`'s `Marshaler` and `Unmarshaler`; any form `Parse` reads is read back. A refusal's offset counts from the string's opening quote, which `encoding/json` adds the value's place to: the byte at fault, or the quote for a length no form has. A string written with escapes, which no writer of UUIDs makes but JSON allows, is unescaped by `encoding/json` first, and a refusal of it is at the quote, since an offset in the unescaped text is none in the JSON.

## Making

**Version 4,** `NewRandom`, is 122 bits from `crypto/rand`, the system's secure generator, with the version and variant bits set. They are read as two `rand.Uint64` calls rather than one read of sixteen bytes. Measured from outside the package, by a C program calling the generator in a loop on an Apple M1 under macOS 27.2.1, macOS's `arc4random_buf` serves eight bytes or fewer in 37 ns and anything above in about 215 ns, so two reads take 74 ns where one takes 215; on the same machine in Docker's Linux, kernel 7.0.14 with glibc 2.41's `getrandom`, two take 68.5 ns and one 61 ns, which is level.

**A pool,** `NewRandPool`, makes both versions from random bits read ahead, for a program making many UUIDs that are names, a database's keys. Google's package has one, turned on for the whole program, which its documentation warns may be a bad fit for security-sensitive programs: the bits of UUIDs not yet made lie in the program's memory, where a leak of it, a core file or a read past a buffer, gives them away. So it is a program's choice, and three decisions shape it, each measured on the machine of the measurements below and in Docker's Linux on it with four cores, kernel 7.0.14 and glibc 2.41:

- **A value the program holds,** a `RandPool`, and no switch for the whole program. A switch is read by every call made with the pool off, and that read cost `NewRandom` 87.6 ns against 91.0 ns and `NewV7` 73.3 ns against 76.6 ns, in five interleaved runs. A held pool leaves `NewRandom` and `NewV7` as they are, and a task holding one takes its bits with no lock: reading 1 KiB at a time, a random UUID took 25.9 ns from one pool for each core behind its lock, and takes 15.0 ns from a held pool. Google's package reads a program's own source of bits through `NewRandomFromReader`, and Go's `math/rand` makes a generator a program holds with `rand.New`; a `RandPool` is the same shape. Tasks that make many UUIDs hold one each, and never wait on a lock: on Linux, whose `getrandom` serves threads at once, one pool behind one lock took 87.2 ns a UUID with four tasks against 70.4 ns with one.
- **1 KiB a read,** where Google's reads 256 bytes. A read of macOS's generator has a fixed cost, 221 ns for 64 bytes against 390 ns for 256, so a larger read spreads it over more UUIDs: behind a lock, a pool's random UUID went from 35.1 ns reading 256 bytes at a time to 25.9 ns reading 1 KiB, and on Linux from 75.6 ns to 53.9 ns. macOS's generator serves one caller at a time, four threads reading 256 bytes each taking 450 ns a read against 390 ns for one, so on macOS tasks making UUIDs at once wait on the generator whatever the pool.
- **The bytes on the heap, each word zeroed as it is handed out.** A `RandPool` holds its 1 KiB as a slice, so moving the pool, into a struct or a task, moves a pointer and leaves no copy of the bits behind, which an array held in the value would; its one allocation is that 1 KiB, when it is made, and none a UUID. `takeWord` zeroes each word as it reads it, so the bits of UUIDs handed out do not stay, and `Drop` zeroes the rest. The zeroing is plain stores, which the optimizer keeps because it cannot see into the runtime's free; Snello has no volatile store for a library to say more.

**Version 7,** `NewV7`, is RFC 9562's section 5.7: 48 bits of milliseconds since the start of 1970, the version, 12 bits, the variant, and 62 random bits. The 12 bits are the fraction of the millisecond in 4,096ths, the finer time section 6.2 allows as its method 3, so UUIDs made in one millisecond order by the time within it.

The order within the program is kept by a stamp: the 60 bits of milliseconds and fraction. A package `sync.Atomic<u64>` holds the last stamp taken, and each new UUID takes the clock's stamp when it is above the last and the last plus one otherwise, by a compare and swap. So:

- UUIDs made one after another order as they were made, in one task or across tasks, with no lock: a compare and swap that loses to another task's is tried again with the stamp that task took.
- A clock that steps back, or stands still between two calls, does not turn the order back; the stamps go on from the last.
- A program making more than 4,096 a millisecond runs its stamps ahead of the clock until it makes fewer. Section 6.2 allows a maker to do so, and the alternative, waiting for the clock, would stall a task.
- After the clock steps back by some time, the stamps go on from the last one, so for up to that time the time a UUID holds, which `Time` gives, is ahead of the clock. The order is kept over the time's accuracy, as section 6.2 allows: a key that sorted before one made earlier would break the order an index keeps.

The random bits are not a counter: two UUIDs differ in their stamps, made by one program, and in their 62 random bits, made by two.

**Versions 3 and 5** are the hash of a name in a namespace, `NewV3` and `NewV5`, named after Rust's `uuid`: MD5's and SHA-1's, `x/crypto`'s, its first 16 bytes with the version and the variant put in. They cannot fail, so they return the UUID and no `Result`. The four namespaces of section 6.6 are `NamespaceDNS`, `NamespaceURL`, `NamespaceOID` and `NamespaceX500`, and a program's own is any UUID.

`Time` gives back the milliseconds of a version 7 UUID. It does not read the 12 bits after them: the RFC lets a maker fill them with random bits, and a reader cannot tell which a UUID made elsewhere holds. Versions 1 and 6 hold 60 bits of 100-nanosecond ticks since the start of the Gregorian calendar, 15 October 1582, in two orders, which `Time` reads too, since a program reading UUIDs others made meets them.

## Memory

A `UUID` is a `Copy` value of two words, holding no borrow and owning nothing, so no lifetime reaches past a call. `Parse` borrows its text for the call and keeps nothing of it; a refusal holds an offset and a byte, never the text. `String`, `URN` and `MarshalJSON` write into an array on the stack and return the string made of it, which the caller owns; `AppendText` writes into a buffer the caller lends `mut`. The one value shared between tasks is the last stamp, a `sync.Atomic<u64>`, changed by compare and swap, which no task holds. A `RandPool` is the program's own value, used by the task that holds it, with its bytes on the heap and zeroed by its `Drop`. Nothing in the package needs a collector, and nothing is freed by anything but its owner going out of scope.

## What is left out

- **Making versions 1 and 6:** they hold a machine's address, which RFC 9562 advises against for new UUIDs; version 7 takes their place. They are read, as any version is, with their version, variant and time.
- **Version 8**, whose bits are each maker's own, has nothing for a package to make; it is read.

## Tests

- Every UUID RFC 9562's appendices give, versions 1, 3, 4, 5, 6, 7 and 8, and its section 4's, read in each case and written back in lower case, with their version, variant, URN and bytes; the time of the version 1, 6 and 7 examples, which the RFC made at one moment, 2022-02-22 19:22:22 UTC, and a version 1 time before 1970.
- Each form read alike; every kind of refusal at the byte at fault, the first of several, with a byte of UTF-8 and the control character a lower-case colon would take among them.
- The variant of each pattern of the ninth byte's high bits; the nil and max UUIDs below and above every example; a UUID as a map's key.
- From a pool, 10,000 version 4 UUIDs all different; version 7 UUIDs from a pool and from `NewV7` in turn, each after the one before; four tasks each holding a pool, each task's UUIDs in order and all 40,000 stamps and random bits different; the pool's words handed out in order and read again when it is empty; and every byte zeroed when it is cleared.
- 10,000 version 4 UUIDs all different; 10,000 version 7 UUIDs each after the one before; four tasks making 10,000 each, each task's in order and all 40,000 stamps different; a UUID made after one another task made and sent on a channel, after it; the stamp after a clock that stood still and one that stepped back.
- JSON written and read back, escapes included, and refused with its offset.

## Measured

Every row beside Google's `uuid`, the package Go programs reach for, 93,657 modules importing it on pkg.go.dev, with its pool of random bytes off, as a program gets it, and on beside a `RandPool`: the time of one operation, its allocations and their bytes. The rows are what a program does with UUIDs: make one of each version, parse the text form and the URN form, write the text form as a string and into a kept buffer. The package keeps nothing but the last stamp, and a `RandPool` its 1 KiB, so there is no memory to measure beyond each row's own.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; Snello at 685f9f8 with Apple clang 21.0.0, and Go 1.27.4 with Google's `uuid` v1.6.0, the reference UUID package for Go; the median of five runs, the two packages interleaved, and `x/uuid`'s rows measured again after its last change, to its pool (`uuid/bench/`, `make bench BENCHED=uuid COUNT=5`). No row is behind.

| Row | `x/uuid` | Google's `uuid` |
|---|---|---|
| `NewRandom` | 86.4 ns, 0 allocs | 264.3 ns, 1 alloc, 16 B |
| `NewV7` | 73.0 ns, 0 allocs | 310.2 ns, 1 alloc, 16 B |
| `NewRandom` from a pool | 15.0 ns, 0 allocs | 33.4 ns, 0 allocs, its pool on |
| `NewV7` from a pool | 38.5 ns, 0 allocs | 79.1 ns, 0 allocs, its pool on |
| `Parse`, the text form | 10.6 ns, 0 allocs | 21.6 ns, 0 allocs |
| `Parse`, the URN form | 10.7 ns, 0 allocs | 26.8 ns, 0 allocs |
| `String` | 10.7 ns, 1 alloc, 36 B | 29.1 ns, 1 alloc, 48 B |
| `AppendText`, into a kept buffer | 6.9 ns, 0 allocs | |

Making a UUID is mostly the system's random generator: `NewRandom` reads its bits as two words, since macOS's generator serves a read of eight bytes in about a sixth of the time of a read of sixteen, so that two take a third of one; `NewV7` reads one word. A `RandPool` reads 1 KiB at a time and hands out a word at a time with no lock, its one allocation the 1 KiB when it is made; Google's pool reads 256 bytes at a time under a lock the whole program shares, which is turned on for the program. A parse reads every digit through a table and checks them all at once; Google's checks each pair as it goes. Google's `NewV7` takes a lock around its clock, where `x/uuid` takes its stamp by one compare and swap.
