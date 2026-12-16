# x/crypto: the design

Status: the hashes of SHA-2, HMAC and PBKDF2 are built and measured. This note is their design. The rest of `x/crypto`, the other hashes and password functions, encryption, key agreement and signatures, is designed in its issue and joins this note as it is built.

## What it is for

A program that keeps a password, proves a message came from one who holds a key, or names a file by what it holds. These are the parts nearly every program that meets another needs, and the parts the rest of cryptography stands on.

The packages are the functions their standards define, and nothing of any use of them: no token, no webhook, no format a password is kept in. Each of those is a few lines over them, and is the program's or a library's of its own.

| Package | What it is | Standard |
|---|---|---|
| `x/crypto/sha256` | SHA-256, SHA-224 | FIPS 180-4; RFC 6234 |
| `x/crypto/sha512` | SHA-512, SHA-384, SHA-512/256, SHA-512/224 | FIPS 180-4; RFC 6234 |
| `x/crypto/hmac` | HMAC over any of them | RFC 2104, FIPS 198-1 |
| `x/crypto/pbkdf2` | a key made of a password | RFC 8018 section 5.2, NIST SP 800-132 |
| `x/crypto/digest` | what a hash offers those built on it | |

SHA-2 is whole: the six hashes of FIPS 180-4 but SHA-1, which is broken and comes with MD5 for the formats that name them.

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

## Secrets

- **Constant time.** No function takes a branch or reads an address by a byte of what it is given: SHA-2 is additions, rotations and bitwise operations, its constants read by the round's number. It was checked through the machine code of a release build on arm64, with the key, the password and the message marked as undefined memory under valgrind's memcheck (ctgrind's method): SHA-256, SHA-512, HMAC with a short and a long key, `Verify` and PBKDF2 reported nothing, and a branch on a byte of the key, beside them, was reported. How long a message, a key or a password is, is not hidden. Some arm64 processors take less time to add some numbers than others; `subtle.WithDataIndependentTiming`, around a program's own work on a secret, asks them not to, and costs too much to ask for each short code.
- **Wiped.** A hash's state is wiped as it is dropped, the key as HMAC pads it, and the code `Verify` expected. PBKDF2 runs in `secret.Do`, which wipes the stack and the registers after it. What HMAC and a hash leave on the stack is wiped where a program calls them in `secret.Do`, which costs about a microsecond, more than a short code does.

## Memory safety

Nothing here is outside the rules of any Snello package: every index is checked, the key and the message are lent, and a number a standard does not allow is refused with a `Result` before anything is done with it. RFC 8018 allows a key longer than a machine's memory, so a length that comes from outside is the program's to bound.

## Not here

- **SHA-3, BLAKE2b, HKDF, scrypt, Argon2id, bcrypt,** and encryption, key agreement and signatures: the stages of `x/crypto` after this one. Argon2id, which needs memory as well as time, is the better choice for a password where no standard asks for PBKDF2, and takes its place in the documentation when it is built.
- **The processor's instructions for SHA-2.** Snello has no way to use them yet (snello-lang/snello#305). The measurements say what that costs.
- **A validation under FIPS 140-3.** The functions follow the standards, and no laboratory has tested them. They have had no independent audit.

## How it is tested

- **The standards' vectors:** FIPS 180-4's examples for each hash, the empty message and a million letters; every case of RFC 4231 for four hashes; RFC 7914's for PBKDF2.
- **Another implementation's answers,** Python's `hashlib` over OpenSSL, for messages of every length from none to past two blocks, keys of every length to past two, and derived keys of every length to past three hashes, where padding goes wrong.
- **Numbers out of range,** the first past RFC 8018's limit and the largest there is among them, are refused before memory is taken.
- **`Verify`** refuses a code with any one bit changed, of any other length, under another key and of another message.
- **The PostgreSQL driver** logs in by SCRAM-SHA-256 with these packages, against PostgreSQL itself.

The constants are made from their definition, the roots of the first primes, and not copied.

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

**Behind:** everything where Go uses the processor's instructions, SHA-256 of a long message the most, eight times; and, with none, SHA-256 by 5 to 9%, HMAC by 19% and PBKDF2 by 40%, which make and wipe copies of the hash's state for each code beside the hashing. SHA-512 is ahead of Go's own code. A password kept by 600,000 iterations takes about 0.45 s here and 0.17 s in Go. The instructions close most of this.

**What building it changed.** The message schedule, made whole before the rounds at first, is made beside them, which took SHA-256 of 8 KiB from 40 µs to 28.7; eight rounds are written at a time; and `Finish` was added for what HMAC ends and reads no more.

## References

**The standards the packages follow:**

- NIST, [FIPS 180-4, Secure Hash Standard](https://csrc.nist.gov/pubs/fips/180-4/upd1/final): SHA-2, its constants and its examples.
- [RFC 6234](https://www.rfc-editor.org/rfc/rfc6234), US Secure Hash Algorithms: the same hashes, as the IETF describes them.
- [RFC 2104](https://www.rfc-editor.org/rfc/rfc2104), HMAC, and NIST, [FIPS 198-1](https://csrc.nist.gov/pubs/fips/198-1/final), which makes it a standard of NIST's.
- [RFC 8018](https://www.rfc-editor.org/rfc/rfc8018), PKCS #5 version 2.1: PBKDF2, section 5.2, and its salt and iterations, section 4.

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
