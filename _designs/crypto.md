# x/crypto: the design

Status: the hashes, message authentication and the functions that make keys are built and measured. This note is their design. The rest of `x/crypto`, encryption, key agreement and signatures, is designed in its issue and joins this note as it is built.

## What it is for

A program that keeps a password, proves a message came from one who holds a key, or names a file by what it holds. These are the parts nearly every program that meets another needs, and the parts the rest of cryptography stands on.

The packages are the functions their standards define, and nothing of any use of them: no token, no webhook, no format a password is kept in. Each of those is a few lines over them, and is the program's or a library's of its own.

| Package | What it is | Standard |
|---|---|---|
| `x/crypto/sha256` | SHA-256, SHA-224 | FIPS 180-4; RFC 6234 |
| `x/crypto/sha512` | SHA-512, SHA-384, SHA-512/256, SHA-512/224 | FIPS 180-4; RFC 6234 |
| `x/crypto/sha3` | SHA3-224, SHA3-256, SHA3-384, SHA3-512, SHAKE128, SHAKE256 | FIPS 202 |
| `x/crypto/blake2b` | BLAKE2b of any length, with a key or none | RFC 7693 |
| `x/crypto/sha1`, `md5` | broken, for the formats that name them | FIPS 180-4; RFC 1321 |
| `x/crypto/hmac` | HMAC over any of them but the broken two | RFC 2104, FIPS 198-1 |
| `x/crypto/hkdf` | keys made of a secret | RFC 5869 |
| `x/crypto/argon2` | a key made of a password, by Argon2id: the one for a password kept today | RFC 9106 |
| `x/crypto/scrypt` | the same, for what names it | RFC 7914 |
| `x/crypto/pbkdf2` | the same, for what names it or must be NIST's | RFC 8018 section 5.2, NIST SP 800-132 |
| `x/crypto/bcrypt` | checks a password against a bcrypt hash already kept; makes none | Provos and Mazières; no standards body's |
| `x/crypto/digest` | what a hash offers those built on it | |

## The shape

```go
sum := sha256.Sum256(ref data)                  // [32]byte

hash := sha256.New()                            // a Hash256, an io.Writer
io.Copy(mut hash, mut file)?
sum := hash.Sum256()

code := hmac.Sum<sha256.Hash256>(ref key, ref message)
if !hmac.Verify<sha256.Hash256>(ref key, ref message, ref code) { ... }

key := pbkdf2.Key<sha256.Hash256>(password.Bytes(), ref salt, 600000, sha256.Size)?
```

- **A hash is a type of its own,** `sha256.Hash256` or `sha512.Hash384`, and its hash an array of its own length, so one is not taken for another. The names are the standard library's for the checksums, `fnv.New32` and `Hash32`, and `Sum256`, `New384` and `Sum512_256` are those Go's `crypto/sha256` and `sha512` use.
- **`digest.Digest`** is the trait HMAC and PBKDF2 take a hash by, named after RustCrypto's `digest`. The hash is a type parameter, `hmac.Sum<sha256.Hash256>`, so each call is direct, the compiler writes the code for that hash alone, and a code of one hash is never made with another by a value chosen as the program runs, which is how tokens have been forged.
- **A hash is read without being ended,** `Sum256`, or ended in place, `Finish`, which saves a copy.
- **`hmac.Verify` is the way to check a code.** A comparison that stops at the first wrong byte tells how much of a guess is right; Verify looks at every byte, through `crypto/subtle`. It takes the whole code alone: RFC 2104 section 5 lets a protocol cut one short, and a caller that let the sender choose how short would take an empty one.
- **`pbkdf2` refuses only what RFC 8018 does,** fewer than one iteration and a length out of range. How many iterations are enough is the program's and grows with the years; the documentation gives the figures, RFC 8018's least, and OWASP's. A protocol that names its own count, as PostgreSQL's login does, is followed.
- **`KeyInto`** writes the key where it is to be, a `crypto/secret` `Box`, so that no copy is left.
- **SHA-1 and MD5 are no `digest.Digest`,** so `hmac.Sum<sha1.Hash>` does not compile, and no code and no key is made with either. Their first line says they are broken.
- **A SHAKE ends once.** `Output` takes the SHAKE and gives an `io.Reader`, so writing to one that has been read from does not compile, where Go's panics and others give an answer no standard defines.
- **The password functions take their costs as a struct,** `Parameters`, named after RustCrypto's `Params`, so that three numbers in a row are not put in the wrong order. The defaults are RFC 9106's second recommended option for Argon2id and OWASP's for scrypt; both take at most 4 GiB in all, past which a system is likelier to end the program than to give it.
- **`bcrypt.Verify` takes no cost above 16,** some seconds, since the stored text names it. It reads 72 bytes of a password, as OpenBSD's does, and says so.

## Secrets

- **Constant time.** No hash, no code and no key derivation but those of passwords takes a branch or reads an address by a byte of what it is given: they are additions, rotations and bitwise operations, their constants read by the round's number. It was checked through the machine code of a release build on arm64, with the key, the password and the message marked as undefined memory under valgrind's memcheck (ctgrind's method): SHA-256, SHA-512, HMAC with a short and a long key, `Verify`, PBKDF2, SHA-1, MD5, SHA-3, SHAKE256, BLAKE2b with a key and its `Verify`, and HKDF reported nothing, and a branch on a byte of the key, beside them, was reported. How long a message, a key or a password is, is not hidden. Some arm64 processors take less time to add some numbers than others; `subtle.WithDataIndependentTiming`, around a program's own work on a secret, asks them not to, and costs too much to ask for each short code.
- **Where a password chooses the memory read,** one who shares the processor's cache may learn of it: in scrypt, in Argon2id after the first half of its first pass, as RFC 9106 has it, so that a guess may be told wrong there however many passes there are, and in bcrypt, whose tables are read by the password's own bytes. The algorithms are so, and each package says so.
- **Wiped.** A hash's state is wiped as it is dropped, the key as HMAC pads it, and the code `Verify` expected. The password functions run in `secret.Do`, which wipes the stack and the registers after them, those of Argon2id's tasks too, and the memory they filled is wiped. What HMAC and a hash leave on the stack is wiped where a program calls them in `secret.Do`, which costs about a microsecond, more than a short code does.

## Memory safety

Nothing here is outside the rules of any Snello package: every index is checked, the key and the message are lent, and a number a standard does not allow is refused with a `Result` before anything is done with it. RFC 8018 allows a key longer than a machine's memory, so a length that comes from outside is the program's to bound.

**Argon2id's lanes** are filled each by a task of its own, with no unsafe sharing. The memory is in segments, a lane's fourth each, under a `sync.RwLock` each: in a slice, the task of a lane holds its own segment to write and reads those of the other three slices, which no one writes meanwhile, so the rules of RFC 9106 section 3.4 and those of the borrow checker are the same rule, and no lock is ever waited for. A lane's own segments are held throughout, and another lane's for the block that refers to it, so the locks taken are as many as the blocks, whatever the lanes.

## Not here

- **Encryption, key agreement and signatures:** the stages of `x/crypto` after this one.
- **Argon2i and Argon2d,** which RFC 9106 section 4 finds no use for where Argon2id is; and Argon2's secret and associated data, which the code has for the RFC's test vector and the API leaves out until a program asks.
- **A text form for a kept password,** `$argon2id$v=19$…`: no standard defines it. The salt, the parameters and the key are the program's to keep.
- **BLAKE2s, BLAKE3, KMAC, cSHAKE:** added when a program or a protocol asks.
- **The processor's instructions for SHA-1, SHA-2 and SHA-3.** Snello has no way to use them yet (snello-lang/snello#305). The measurements say what that costs.
- **A validation under FIPS 140-3.** The functions follow the standards, and no laboratory has tested them. They have had no independent audit.

## How it is tested

- **The standards' vectors:** FIPS 180-4's examples for each hash, the empty message and a million letters; every case of RFC 4231 for four hashes; RFC 7914's for PBKDF2 and, but for the one that takes a gibibyte, for scrypt; RFC 5869's three for HKDF with SHA-256; RFC 9106's for Argon2id; RFC 1321's test suite for MD5; FIPS 202's and RFC 7693's examples; and RFC 9562's for a UUID of a name.
- **Another implementation's answers,** OpenSSL's, Python's `hashlib`'s and, for bcrypt, the system's `crypt`'s, for messages of every length from none to past two blocks, HMAC's keys of every length to past two, over each hash it takes, derived keys of every length to past three hashes, and 40 sets of parameters each for scrypt and Argon2id, where padding and indexing go wrong.
- **Numbers out of range,** the first past RFC 8018's limit and the largest there is among them, are refused before memory is taken.
- **`Verify`** refuses a code with any one bit changed, of any other length, under another key and of another message.
- **The PostgreSQL driver** logs in by SCRAM-SHA-256 with these packages, against PostgreSQL itself.

The constants are made from their definitions, the roots of the first primes, the sines of MD5, the shift register of SHA-3 and the digits of pi, and not copied.

## Measurements

On an Apple M1, in Docker's Linux on arm64, clang 19.1.7 and Go 1.27.2 (`crypto/bench`). Go is measured twice: with `-tags purego`, its own code and no instruction for SHA-2, as here; and as it comes, with them.

| | x/crypto | Go, no instructions | Go, with them |
|---|---|---|---|
| SHA-256 of 32 bytes | 270 ns | 257 ns | 133 ns |
| SHA-256 of 8 KiB | 28.3 µs | 26.1 µs | 3.6 µs |
| SHA-512 of 32 bytes | 334 ns | 382 ns | 249 ns |
| SHA-512 of 8 KiB | 16.5 µs | 18.0 µs | 6.1 µs |
| HMAC-SHA-256 of 32 bytes | 1.32 µs, 2 allocations | 1.11 µs, 6 | 0.58 µs, 6 |
| PBKDF2-HMAC-SHA-256, 4,096 iterations | 3.07 ms | 2.19 ms | 1.14 ms |
| SHA3-256 of 8 KiB | 14.7 µs | 20.4 µs | 23.7 µs |
| SHA-1 of 8 KiB | 16.5 µs | 19.4 µs | 3.4 µs |
| MD5 of 8 KiB | 15.8 µs | 18.9 µs | 12.4 µs |

What Go's standard library does not have is measured beside OpenSSL 3.5.10 and, for bcrypt, the system's `crypt`, both C, OpenSSL's with assembly for some:

| | x/crypto | C |
|---|---|---|
| BLAKE2b-512 of 8 KiB | 12.9 µs | 11.7 µs |
| Argon2id, 64 MiB, 3 passes, 4 lanes | **63 ms**, a task for each lane | 195 ms, one thread |
| Argon2id, the same, 1 lane | 206 ms | 193 ms |
| scrypt, N 131,072, R 8, P 1 | 419 ms | 386 ms |
| bcrypt, cost 10 | 53 ms | 55 ms |

**Behind:** everything where Go uses the processor's instructions, SHA-256 of a long message the most, eight times; and, with none, SHA-256 by 5 to 9%, HMAC by 19% and PBKDF2 by 40%, which make and wipe copies of the hash's state for each code beside the hashing. SHA-512, SHA-1 and MD5 are ahead of Go's own code, and SHA-3 ahead of both. Beside C, BLAKE2b is behind by 10%, scrypt by 9% and one lane of Argon2id by 7%. A password kept by 600,000 iterations takes about 0.45 s here and 0.17 s in Go. The instructions close most of this.

**What building it changed.** SHA-1's schedule was moved beside its rounds too, from 29 µs to 16.5; scrypt reads a block and the one it is combined with at once; and Argon2id multiplies as 32 bits by 32, which took a lane from 246 ms to 206. The message schedule, made whole before the rounds at first, is made beside them, which took SHA-256 of 8 KiB from 40 µs to 28.7; eight rounds are written at a time; and `Finish` was added for what HMAC ends and reads no more.

## References

**The standards the packages follow:**

- NIST, [FIPS 180-4, Secure Hash Standard](https://csrc.nist.gov/pubs/fips/180-4/upd1/final): SHA-2, its constants and its examples.
- [RFC 6234](https://www.rfc-editor.org/rfc/rfc6234), US Secure Hash Algorithms: the same hashes, as the IETF describes them.
- [RFC 2104](https://www.rfc-editor.org/rfc/rfc2104), HMAC, and NIST, [FIPS 198-1](https://csrc.nist.gov/pubs/fips/198-1/final), which makes it a standard of NIST's.
- [RFC 8018](https://www.rfc-editor.org/rfc/rfc8018), PKCS #5 version 2.1: PBKDF2, section 5.2, and its salt and iterations, section 4.
- NIST, [FIPS 202](https://csrc.nist.gov/pubs/fips/202/final): SHA-3 and the SHAKEs.
- [RFC 7693](https://www.rfc-editor.org/rfc/rfc7693), BLAKE2; [RFC 5869](https://www.rfc-editor.org/rfc/rfc5869), HKDF; [RFC 7914](https://www.rfc-editor.org/rfc/rfc7914), scrypt; [RFC 9106](https://www.rfc-editor.org/rfc/rfc9106), Argon2, with its recommended parameters, section 4.
- [RFC 1321](https://www.rfc-editor.org/rfc/rfc1321), MD5, and [RFC 6151](https://www.rfc-editor.org/rfc/rfc6151), which says where it may not be used; [RFC 9562](https://www.rfc-editor.org/rfc/rfc9562), the UUIDs of names.
- Provos and Mazières, [A Future-Adaptable Password Scheme](https://www.usenix.org/legacy/events/usenix99/provos.html), USENIX 1999: bcrypt.
- Stevens, Bursztein, Karpman, Albertini and Markov, [The first collision for full SHA-1](https://shattered.io/), 2017; and NIST's [retirement of SHA-1](https://www.nist.gov/news-events/news/2022/12/nist-retires-sha-1-cryptographic-algorithm) by the end of 2030.

**The vectors the tests hold them to,** beside FIPS 180-4's:

- [RFC 4231](https://www.rfc-editor.org/rfc/rfc4231), for HMAC with SHA-224, SHA-256, SHA-384 and SHA-512.
- [RFC 7914](https://www.rfc-editor.org/rfc/rfc7914), section 11, for PBKDF2 with HMAC-SHA-256.
- Python's [`hashlib`](https://docs.python.org/3/library/hashlib.html) and `hmac`, for what the standards give no vector of.

**The figures and the advice in the documentation:**

- OWASP, [Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html): 600,000 iterations with SHA-256 and 220,000 with SHA-512, and Argon2id before PBKDF2 where no standard asks for it.
- NIST, [SP 800-132](https://csrc.nist.gov/pubs/sp/800/132/final), a key made of a password for what is stored: a salt of 128 bits or more.
- NIST, [SP 800-63B](https://pages.nist.gov/800-63-4/sp800-63b.html), a password kept to be checked: salted, and hashed by a function whose cost can be raised, PBKDF2 its example.

**The names and the method:**

- RustCrypto's [`digest`](https://docs.rs/digest): a hash as a trait, and ending one in place.
- Go's [`crypto/sha256`](https://pkg.go.dev/crypto/sha256), [`crypto/sha512`](https://pkg.go.dev/crypto/sha512) and [`crypto/pbkdf2`](https://pkg.go.dev/crypto/pbkdf2): the names of the functions, and what the measurements stand beside.
- Adam Langley's [ctgrind](https://github.com/agl/ctgrind): secrets marked as undefined memory, for valgrind to report a branch or an address made of one.
