# x/crypto: the design

Status: the hashes, message authentication, the functions that make keys, authenticated encryption, X25519 and Ed25519, ECDH and ECDSA on NIST's curves, RSA, ML-KEM and ML-DSA, and keys in files are built and measured. This note is their design.

## What it is for

A program that keeps a password, encrypts what it stores or sends, proves a message came from one who holds a key, or names a file by what it holds. These are the parts nearly every program that meets another needs, and the parts the rest of cryptography stands on.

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
| `x/crypto/aead` | authenticated encryption: ChaCha20-Poly1305, AES-128-GCM and AES-256-GCM | RFC 5116; RFC 8439; FIPS 197 and NIST SP 800-38D |
| `x/crypto/ecdh` | key agreement, by X25519 or over P-256, P-384 and P-521 | RFC 7748; NIST SP 800-56A |
| `x/crypto/ed25519` | signatures | RFC 8032; FIPS 186-5 |
| `x/crypto/ecdsa` | signatures over P-256, P-384 and P-521 | FIPS 186-5; RFC 6979 |
| `x/crypto/rsa` | signatures and the encryption of a short secret, for what names it | RFC 8017; FIPS 186-5 |
| `x/crypto/mlkem` | a secret made for a public key, by ML-KEM-768 or ML-KEM-1024, which no quantum computer is known to break | FIPS 203 |
| `x/crypto/mldsa` | signatures, by ML-DSA-44, ML-DSA-65 or ML-DSA-87, of which the same is so | FIPS 204 |
| `x/crypto/keys` | keys read and written as files have them, in DER and in PEM | RFC 5958; RFC 5280; RFC 7468 |
| `x/crypto/edwards25519` | the arithmetic of X25519 and Ed25519 | RFC 7748; RFC 8032 |
| `x/crypto/nistec` | the arithmetic of NIST's curves, for a protocol that `ecdh` and `ecdsa` are not | NIST SP 800-186 |
| `x/crypto/divsteps` | the step by which `nistec` and `rsa` divide a secret | Bernstein and Yang; no standards body's |
| `x/crypto/der` | the few forms of DER that keys and signatures take | ITU-T X.690 |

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

```go
cipher := aead.ChaCha20Poly1305.New(ref key.Expose()[:])?
sealed := cipher.Seal(ref message, "order 7".Bytes())?
opened := cipher.Open(ref sealed, "order 7".Bytes())?
```

- **Encryption is authenticated or it is not offered.** There is no block cipher, no mode and no bare key stream in the API: a message that was changed does not open, and a program cannot leave that out.
- **`Seal` makes the nonce** at random, as SP 800-38D section 8.2.2 allows, and puts it before the message, the form of Go's `NewGCMWithRandomNonce` and of CryptoKit's `combined`. `SealWithNonce` takes the program's, for a protocol that counts its messages, and its documentation says what using one twice gives away. How long a message may be is each standard's limit, and a longer one is refused. How many messages one key may seal with random nonces is SP 800-38D's limit for GCM, and is held to for ChaCha20-Poly1305 too, whose nonce is as long: only a program can count them, so it is written down.
- **One failure for every message that does not open,** `Authentication`, with no reason given, since the reason helps one who tries. Nothing of a message is given before the tag is known to be right, and the output is as it was: a program cannot use what was not checked. AES-GCM by the processor's instructions hashes and decrypts in one pass, as SP 800-38D allows, and when the tag is wrong encrypts again what it decrypted before it answers; the others decrypt nothing before then.
- **A nonce is an array,** `[12]byte`, so one of another length does not compile. A key is a slice, as HKDF and a key agreement give, and its length is checked once, in `New`.
- **`aead.AEAD`** is the trait the three are used by where the cipher is chosen as the program runs or by a type parameter, named as RFC 5116 names them. Its steps inside are unexported, so no other package adds a cipher to it.
- **A cipher is not copied:** it has no `Clone`, tasks share one under an `Arc`, and it prints without its key.

## Threat model

**What is protected:** keys, passwords, the messages that are encrypted, and the codes and tags that prove a message.

**Who it is protected from:**

- **One who chooses what the program is given:** messages, sealed messages, codes, nonces, salts and stored hashes. Nothing given makes a function stop the program, read past a slice or use more time and memory than its parameters say. What does not check out is refused with one answer that says nothing of why.
- **One who measures how long an answer takes,** over a network or on the same machine, as many times as they like.
- **One who runs on the same processor** and sees through its caches which memory is read, but for scrypt, Argon2id past its first half pass and bcrypt, whose algorithms read memory by the password.
- **One who reads the program's memory afterwards,** from a core file, a swapped page or a fault in another part of the program: what was used in `secret.Do` and dropped is gone.

**Who it is not protected from:**

- **One who reads the program's memory while the key is in use,** or who runs code in it.
- **One with the machine in hand:** power, radiation and heat that tell of a secret, and faults caused on purpose.
- **A processor that runs ahead of itself** (Spectre and its kin): a branch on a length or on whether a tag was right may be guessed wrong, as in any program.
- **A quantum computer,** which would break X25519, Ed25519, ECDH and ECDSA, and nothing here that has a secret key of 32 bytes for a cipher or a code. What is sent today under a key agreed by `ecdh` can be kept until there is one.
- **The program's own use:** a nonce used twice with `SealWithNonce`, a key kept in a file, parameters from outside that are not bounded, a password that is easy to guess.

**What is trusted:** the processor, the system and its random bytes, `crypto/subtle`, `crypto/secret` and `crypto/rand` of the standard library, and the compiler, which is the part to watch, since an optimizer may turn constant-time code into a branch. The checks of the machine code below are for that.

## Secrets

- **Constant time.** No hash, no code and no key derivation but those of passwords takes a branch or reads an address by a byte of what it is given: they are additions, rotations and bitwise operations, their constants read by the round's number, and, for SHA-2 and SHA-3, the processor's own instructions where it has them, which take the same time whatever is in them. CI checks it on every change, through the machine code of a release build on x86-64 and arm64, with the key, the password and the message marked as undefined memory under valgrind's memcheck (ctgrind's method): SHA-256, SHA-512, HMAC with a short and a long key, `Verify`, PBKDF2, SHA-1, MD5, SHA-3, SHAKE256, BLAKE2b with a key and its `Verify`, and HKDF reported nothing, and a branch on a byte of the key, beside them, was reported. On arm64 both ways of SHA-256, SHA-512 and AES-GCM are run so, by the instructions and with them hidden from the program, which is asked each time what it finds; on x86-64 SHA-256 without them alone and AES-GCM with them alone, since those for AES are what valgrind has of that processor's. SHA-3 by the instructions, which is for macOS alone, is not run so: its time was measured. How long a message, a key or a password is, is not hidden. Some arm64 processors take less time to add some numbers than others; `subtle.WithDataIndependentTiming`, around a program's own work on a secret, asks them not to, and costs too much to ask for each short code.
- **Where a password chooses the memory read,** one who shares the processor's cache may learn of it: in scrypt, in Argon2id after the first half of its first pass, as RFC 9106 has it, so that a guess may be told wrong there however many passes there are, and in bcrypt, whose tables are read by the password's own bytes. The algorithms are so, and each package says so.
- **Encryption reads no table by a secret.** ChaCha20 and Poly1305 need none. AES and GHASH are the processor's own instructions where it has them, which take the same time whatever is in them. Where it has not, AES is bitsliced, eight blocks at once with the S-box as a circuit of 115 operations on bits, and GHASH multiplies by the processor's multiplication with the carries masked out, so it is constant-time where that multiplication is, as it is on the processors Snello builds for with their data-independent timing on. The usual AES without the processor's instructions looks bytes up in a table, which tells one who shares the cache of the key, Go's own code among them. Under memcheck, with the key, the message and the associated data marked, sealing reported nothing for any of the three, and opening one branch: whether the tag was right, which `Open` answers. Making a key of X25519 or Ed25519 and signing reported nothing, and agreeing one question: whether the secret is zero, which `Agree` answers. On NIST's curves, adding, doubling, multiplying and dividing reported nothing. Writing a point asks whether it is the neutral one; and signing whether the key and the number used once are in range, and whether either number of the signature is 0, in which case another is used.
- **Wiped.** A cipher's key is in a `secret.Box` and is wiped as it is dropped; what `New`, a seal or an opening leaves on the stack is wiped where a program calls them in `secret.Do`. A hash's state is wiped as it is dropped, the key as HMAC pads it, and the code `Verify` expected. The password functions run in `secret.Do`, which wipes the stack and the registers after them, those of Argon2id's tasks too, and the memory they filled is wiped. What HMAC and a hash leave on the stack is wiped where a program calls them in `secret.Do`, which costs about a microsecond, more than a short code does.

## Memory safety

Nothing here is outside the rules of any Snello package: every index is checked, the key and the message are lent, and a number a standard does not allow is refused with a `Result` before anything is done with it. RFC 8018 allows a key longer than a machine's memory, so a length that comes from outside is the program's to bound.

**Argon2id's lanes** are filled each by a task of its own, with no unsafe sharing. The memory is in segments, a lane's fourth each, under a `sync.RwLock` each: in a slice, the task of a lane holds its own segment to write and reads those of the other three slices, which no one writes meanwhile, so the rules of RFC 9106 section 3.4 and those of the borrow checker are the same rule, and no lock is ever waited for. A lane's own segments are held throughout, and another lane's for the block that refers to it, so the locks taken are as many as the blocks, whatever the lanes.

## Key agreement and signatures: X25519 and Ed25519

A program makes a key with another over an open line, or proves who a message is from. Both stand on one curve, Curve25519, and are what a new protocol should choose. The curves of NIST's standards come after, in the shape set here.

| Package | What it is | Standard |
|---|---|---|
| `x/crypto/ecdh` | key agreement over a curve, X25519 the first | RFC 7748 |
| `x/crypto/ed25519` | signatures | RFC 8032, FIPS 186-5 |
| `x/crypto/edwards25519` | the arithmetic the two share; a program uses the two above | RFC 7748, RFC 8032 |

### The shape of the two

```go
mine := ecdh.Generate<ecdh.X25519>()?              // a PrivateKey<X25519>
send(mine.Public().Bytes())                        // 32 bytes

theirs := ecdh.ReadPublicKey<ecdh.X25519>(ref received)?
shared := mine.Agree(ref theirs)?                  // a SharedSecret, wiped as it is dropped
key := hkdf.Key<sha256.Hash256>(shared.Expose(), ref salt, ref info, 32)?
```

```go
key := ed25519.Generate()?                         // a PrivateKey
signature := key.Sign(ref message)                 // [64]byte

public := ed25519.ReadPublicKey(ref received)?
if !public.Verify(ref message, ref signature[:]) { ... }
```

- **A curve is a type parameter,** as a hash is of `hmac.Sum`: `PrivateKey<X25519>`, `PublicKey<X25519>`. A public key of another curve does not compile, each call is direct, and a program holds the code of the curves it names alone. `ecdh.Curve` is the trait, and its steps are unexported, so no other package adds a curve.
- **A private key is one type in each package,** in a `secret.Box`: it is moved and not copied, has no `Clone` and no `==`, prints as its type's name, and is wiped as it is dropped. Two are told apart by their public keys. The keys of later parts of `x/crypto` hold to the same.
- **A private key is read and given back** by `ReadPrivateKey` and `Expose`, as the 32 bytes its RFC defines. For Ed25519 these are the seed, and not the 64 bytes with the public key behind it that some libraries keep: a key whose two halves do not belong together, can give the private one away when it signs. The public key is made from the seed, once, as the key is read.
- **A public key is a plain value,** copied and compared freely, and it prints as its bytes in hexadecimal.
- **`Agree` gives a `SharedSecret` and not bytes,** since it is no key yet: it is a number with a pattern, and two different public keys can give the same one. It goes through `hkdf` with both public keys in `info`, as RFC 7748 section 6.1 has it, and the documentation's first example does so.
- **`Agree` fails when all the bytes are zero,** which happens when the other side sent one of a few weak points on purpose. RFC 7748 allows the check and TLS 1.3 demands it. It is always made, since a program that needed it would not know to ask.
- **`Verify` answers yes or no,** as `hmac.Verify` does, with no reason. It takes the signature as a slice and refuses another length.
- **A message is signed and checked whole.** RFC 8032 section 8.7 warns of an interface that takes a message in pieces: the program would act on the first before the signature is known to be right.
- **Signing never fails and asks for no randomness:** Ed25519 makes the number it uses once from the key and the message, so a weak generator cannot give the key away.

### Which signatures are right

RFC 8032 leaves one choice, and libraries differ on a few signatures made on purpose. Ours:

| Check | Rule | Why |
|---|---|---|
| S, the signature's number | below the group's order | both standards ask; without it a signature can be changed into another that is right |
| The public key | written in its one form, on the curve | RFC 8032 section 5.1.3 |
| R, the signature's point | the bytes are compared with those computed | refuses every other form of R, and saves decoding it |
| The equation | `[S]B = R + [k]A`, not multiplied by 8 | RFC 8032 section 5.1.7 names it as sufficient; it is what Go and OpenSSL check |

An ordinary signature is right here when it is in Go and OpenSSL. The one difference is a public key written in a form RFC 8032 refuses, which a [survey of 2020](https://hdevalence.ca/blog/2020-10-04-its-25519am) found both to take. No generator makes such a key.

A public key of small order is taken, as the standards have it. One who makes such a key on purpose can make a signature that is right for many messages, so a signature proves nothing against the one who chose the key. The documentation says so.

### The arithmetic

- **The field** is numbers modulo 2^255 - 19, in five words of 51 bits, multiplied by `bits.Mul64`: fiat-crypto's method for 64-bit processors, whose bounds on each word are proved. **The scalars,** modulo the group's order, are in four words by Montgomery's multiplication, by fiat-crypto's method too. The proof is of fiat-crypto's own output and not of ours, so ours is held to big-number arithmetic besides, at the bounds and at random. An element is passed by value, and each word's carry is added to the next as it is made, so that a compiler keeps them in registers.
- **X25519** is RFC 7748's ladder: the same steps for every key, its swaps by `subtle`.
- **A public key** of X25519 is made on the Edwards form of the curve, by the table below, and taken over to the other form. It is the same number, for less work than a ladder.
- **Adding points** is by RFC 8032 section 5.1.4's formulas, which hold for every pair of points, so none is a special case.
- **Signing** multiplies the base point by a table of 256 of its multiples, about 30 KB, in programs that sign or make a key. Every entry of a row is read each time, so the address tells nothing. The table is written by a `generate` program from the base point, and not copied.
- **Checking** works on nothing secret, so it may branch: both products are made in one pass, skipping zeros.

`edwards25519` is a package because the language has none that only its own module may import. The alternative is the field written twice. It exports what the two need, and its documentation begins by sending a program to them.

### Secrets

The threat model above holds, with these besides:

- **One who sends public keys and signatures** gets nothing but a yes, a no or a failure, whatever the bytes.
- **Constant time:** making a key, agreeing and signing take no branch and read no address by the key. One bit is told: whether an agreement was all zeros, which `Agree` answers.
- **Wiped:** the key, what signing makes of it, and the shared secret, as each is dropped. An Ed25519 key holds its seed and what the seed is hashed to in one `secret.Box`. What the arithmetic leaves on the stack is wiped where a program calls it in `secret.Do`, as for the ciphers.
- **Not protected from:** a fault caused while signing, which can give the key away in any Ed25519 that follows the standard, since it signs a message the same way each time; and a quantum computer, which breaks both.

### How they are tested

- RFC 7748's vectors, and RFC 8032's five for Ed25519. The RFC's million rounds of X25519 take half a minute, so they were run by hand and gave its `7c3911e0…5f665424`; the tests run a thousand.
- Every case of Wycheproof's files, 518 for X25519 and 210 for Ed25519, and NIST's 54 ACVP cases of Ed25519: 3 that make a key, 4 that read one, 42 that sign and 5 that verify.
- Against OpenSSL on random input, both ways, on every change: a key agreed here and there, a signature made here held to OpenSSL's byte by byte, and OpenSSL's verified here, as it is and changed.
- The field and the scalars against Python's integers, at the bounds of each word and at random.
- Every form of the points of small order, S at the order and past it, and any one bit changed of a signature, a message or a key.
- Under valgrind, as the rest, on x86-64 and arm64, and the memory searched for the key after it is dropped, and for what Ed25519 hashes it to.
- By the time taken, on an Apple M1: the largest t of making a key, agreeing and signing was 1.5, where 10 is a leak.

### Measured

On an Apple M1 (`crypto/bench`): on macOS, clang 22.1.8 and Go 1.27.5; and in Docker's Linux on arm64, clang 19.1.7 and Go 1.27.2. Go's rows are its standard library's, as it comes.

| | macOS | Go | Linux | Go |
|---|---|---|---|---|
| X25519: a key made, with its public key | 11.9 µs, 1 allocation | 36.4 µs, 5 | 13.4 µs | 36.7 µs |
| X25519: an agreement | 31.1 µs, 1 | 37.5 µs, 1 | 33.9 µs | 36.3 µs |
| Ed25519: a key made | 12.1 µs, 1 | 16.2 µs, 2 | 13.6 µs | 17.2 µs |
| Ed25519: 32 bytes signed | 12.2 µs, 0 | 19.7 µs, 0 | 13.8 µs | 20.7 µs |
| Ed25519: 32 bytes verified, the public key read first | 35.2 µs, 0 | 42.3 µs, 0 | 37.2 µs | 43.2 µs |

Each row is ahead of Go. A public key of X25519 is made from the table, where Go climbs the ladder a second time. Go's `Verify` reads the public key at each call; here it is read once, by `ReadPublicKey`, and each signature after the first takes 32.1 µs on macOS and 34.0 on Linux.

### Left out

- **Ed25519ph and Ed25519ctx:** RFC 8032 section 8.5 advises against the first, and few protocols name the second.
- **Many signatures checked at once:** faster, but by an equation that may differ from the one above on signatures made on purpose, so the two could disagree.
- **X448 and Ed448:** added when a protocol asks.

## Key agreement and signatures: NIST's curves

Most certificates, hardware keys and services that must follow NIST name these curves, P-256 above all. A program that may choose uses X25519 and Ed25519: they are quicker here, and have fewer ways to be used wrongly.

| Package | What it is | Standard |
|---|---|---|
| `x/crypto/ecdh` | key agreement over P-256, P-384 and P-521, beside X25519 | SP 800-56A, SP 800-186 |
| `x/crypto/ecdsa` | signatures over the same curves | FIPS 186-5, RFC 6979 |
| `x/crypto/nistec` | the arithmetic the two share, public, for another protocol on the same curves; a program that agrees or signs uses the two above | SP 800-186, SEC 1 |

### The shape of the two

```go
mine := ecdh.Generate<ecdh.P256>()?
theirs := ecdh.ReadPublicKey<ecdh.P256>(ref received)?      // 65 bytes, a point of the curve
shared := mine.Agree(ref theirs)?
```

```go
key := ecdsa.Generate<ecdsa.P256>()?
signature := key.Sign<sha256.Hash256>(ref message)?         // a Signature<P256>
send(signature.DER())                                       // or signature.Bytes(), 64 bytes

public := ecdsa.ReadPublicKey<ecdsa.P256>(ref known)?
signature := ecdsa.ReadDER<ecdsa.P256>(ref received)?       // or ReadSignature, of the 64 bytes
if !public.Verify<sha256.Hash256>(ref message, ref signature) { ... }
```

- **`ecdh` keeps its shape.** P-256, P-384 and P-521 are three more types that are an `ecdh.Curve`. `Error` gains `InvalidPrivateKey` and `InvalidPublicKey`, so a program that matches on every case of it has two more to write.
- **A public key is checked as it is read:** its first byte 4, both numbers below the modulus, the point on the curve. The point at infinity has no such form. These curves have no points of small order, so that is the whole of SP 800-56A's check, and `Agree` then never fails on them.
- **The compressed form of a point is refused.** TLS 1.3 does not allow it, RFC 5480 makes it optional, and reading it takes a square root. It is added when a protocol asks.
- **A private key is the number in the curve's length,** most significant byte first: 32, 48 or 66 bytes. Zero, and what is not below the order, are refused. A new one is drawn again until it is in range, FIPS 186-5's appendix A.2.2, so that no key is likelier than another.
- **The hash is a type parameter,** as it is of `hmac.Sum`, so a message is not signed unhashed by mistake. `SignHash` and `VerifyHash` take a hash already made, and refuse one of another length than the type's.
- **A signature is a type,** since protocols write it in two ways. `ReadDER` takes one form for each number and nothing after it; both readers refuse zero and what is not below the order.
- **`Sign` can fail,** since it asks for randomness. Ed25519's does not.
- **A signature has a twin:** who sees `(r, s)` can write `(r, n - s)`, which is right too. The standard has it so. The documentation says not to use a signature as the name of a message.

### The number used once

A signature is made with a number that must never be told or used twice: two signatures with the same one give the key away, and so do a few of its bits over many signatures. It is made by RFC 6979's generator, HMAC over the message's hash, from three things together: the key, the hash, and 32 to 66 fresh random bytes. They are put in as the IRTF's draft on hedged signatures has it, which Go's library follows too.

- With a generator that always gives the same bytes, it is RFC 6979's kind of signature, still safe.
- With a fault caused while signing, two signatures of one message do not share the number, which is what such an attack needs.

RFC 6979's own form, with no randomness, is unexported. The tests hold it to the RFC's vectors.

### The arithmetic

- **The fields.** P-256 in four words and P-384 in six, by Montgomery's multiplication as Koç, Acar and Kaliski give it, P-256's with the steps its modulus makes short; P-521 in nine words of 58 bits by fiat-crypto's method, since its modulus is 2^521 - 1. All are held to big-number arithmetic, as Curve25519's is.
- **The scalars,** modulo each curve's order, by Montgomery's multiplication over an array whose length is a parameter, one piece of code for the three.
- **Adding points** is by Renes, Costello and Batina's complete formulas for these curves, which hold for every pair.
- **Doubling** is in Jacobian coordinates, which cost less: the first of a run by the Explicit-Formulas Database's dbl-2007-bl-2, the others by Algorithm 3.21 of Hankerson, Menezes and Vanstone. Doubling there fails only for a point of order two, and a curve of odd order has none, so it is complete as well, but for the neutral point, which comes out as three zeros and has its Y put back to 1. Going between the two forms is a few multiplications, once for each five doublings.
- **Agreeing** takes the key five bits at a time, from a table of the other side's point that is read whole each time.
- **Signing and making a key** use a table of multiples of the base point, written by a `generate` program. A program holds the tables of the curves it names and no others.
- **Dividing** is by the division steps of Bernstein and Yang, one piece of code for the three fields and the three orders. Their Theorem 11.2 says how many steps are enough for every number, 741 for P-256. They are made 62 at a time on the lowest words, as libsecp256k1 makes them, so 744 are taken, whatever the number is.
- **Checking** works on nothing secret, so it skips zeros, and compares without leaving the coordinates it computes in.

### How they are tested

- RFC 6979's 18 vectors for the three curves, which hold the form with no randomness, and five of the draft's form, with randomness, made by a program in Python from the draft's text.
- NIST's ACVP cases: 27 keys made and read; 330 signatures made without randomness, equal byte by byte; and 105 checked. Left out are its 42 checks over SHAKE, and its signatures over a hash made random as SP 800-106 has it, which is another function. It has no cases of agreeing for these curves in its repository.
- Wycheproof's: 1,806 agreements and 7,212 signatures, in both forms and over SHA-2 and SHA-3. Its points in the compressed form are among them, and are refused. Left out: its keys as JSON, and signatures over SHAKE.
- The fields, the orders and the points against Python's integers, at the bounds of each word and at random.
- Against OpenSSL, both ways, on every change: a public key and an agreement equal to its own, a signature made here checked there and one made there checked here, as it is and changed.
- Points off the curve, numbers at the modulus and the order and past them, and any one bit changed of a signature, a message or a key.
- By the time taken, on an Apple M1: over 20,000 measurements of each, the largest t of making a key, agreeing and signing, over each of the three curves, was 1.9, where 10 is a leak.

### Measured

On an Apple M1, on macOS, clang 22.1.8 and Go 1.27.5 (`crypto/bench`), the median of three rounds, ours and Go's in turn. Go's rows are its standard library's, as it comes, with assembly for P-256 and none for the other two.

| | P-256 | Go | P-384 | Go | P-521 | Go |
|---|---|---|---|---|---|---|
| A key made, with its public key | 11.1 µs | 12.0 µs | 41.0 µs | 107.9 µs | 100.6 µs | 286.8 µs |
| An agreement | 40.2 µs | 42.0 µs | 178 µs | 342 µs | 393 µs | 971 µs |
| 32 bytes signed | 15.0 µs | 24.0 µs | 49.8 µs | 167 µs | 112 µs | 413 µs |
| The same verified | 44.7 µs | 57.8 µs | 205 µs | 487 µs | 458 µs | 1,341 µs |

Each row is ahead of Go: over P-256 by 4% for an agreement, which is the least, 8% for a key made, and 1.3 and 1.6 times for checking and signing; over P-384 and P-521 by 1.9 to 3.7 times. A key made, an agreement and a check are one allocation each, where Go's are 2 to 18, and a signature is 15 or 16, where Go's are about 60.

### Left out

- **P-224, secp256k1 and the Brainpool curves:** added when a protocol asks.
- **The public key worked out from a signature:** for what few protocols do.

## RSA

RSA is for what names it: certificates, older services, hardware that has nothing else. Its public keys are at least eight times as long as Ed25519's and its signatures four, and signing takes about sixty times as long.

### The shape

```go
key := rsa.Generate(3072)?
signature := key.SignPSS<sha256.Hash256>(ref message)?
if !key.Public().VerifyPSS<sha256.Hash256>(ref message, ref signature) { ... }

sealed := public.Encrypt<sha256.Hash256>(ref secret, ref label)?
opened := key.Decrypt<sha256.Hash256>(ref sealed, ref label)?
```

- **`SignPSS` is the one to choose.** `SignPKCS1` and `VerifyPKCS1` are for what names the older form.
- **Encryption is OAEP alone.** Opening PKCS #1 v1.5 encryption safely has failed in one library after another since 1998, so it is not offered.
- **The salt of PSS is as long as the hash,** what TLS and FIPS 186-5 take. `VerifyPSSWithSalt` names another length. A length found from the signature is not taken, since the signer would then choose it.
- **One hash for all of a scheme:** the message's, and that of the mask inside PSS and OAEP. SHA-1 cannot be named, which leaves out OAEP as some old programs have it. The older form writes the hash's name into what it signs, so it takes a `digest.Identified`, a hash that has an identifier: SHA-2's and SHA-3's.
- **Keys are 2,048 to 8,192 bits,** and a public exponent is odd, from 65,537 to 2^32 - 1: a public key comes from outside, and the work grows with both. `Generate` makes those of a multiple of 1,024 bits. `ReadLegacyPublicKey` takes 1,024 bits and an exponent of 3, to check old signatures and nothing else.
- **A private key is of two primes,** and its numbers are checked to belong together as it is read.

### Secrets

- **Constant time.** The power is taken five bits at a time from a table read whole. How many bits the key has is not hidden.
- **Blinded.** The message is multiplied by a random number before the private step and divided by it after, so that what is measured is of a number nobody knows. That is why signing can fail.
- **Checked.** The two primes are used apart, which is three to four times as quick, and a fault in one half would then give the key away. Each result is raised to the public exponent and compared before it is given.
- **OAEP opens or fails in one way,** the padding read whole whatever is wrong with it, and its one branch is whether it was right.
- **What is asked of a key** is, by valgrind's report, two things: whether its numbers belong together, as it is read, and whether a power came out right. Decrypting asks a third, whether the padding is right, and then uses how long the message in it is.
- **A prime that is thrown away is not hidden.** How many numbers are tried before one is prime is told by the time, and each is drawn apart from the next. That is asked of random numbers as they are drawn, which the program under valgrind cannot mark from outside, so making a key is not run there; what it leaves in memory is searched for.

### The arithmetic

Nearly all of the work is one function: a word times a number, added to another, eight words at a time. The eight products of a block are made first and then added, so that there is one chain of carries at a time, which the compiler keeps in the processor's flag. Montgomery's multiplication stands on it, with squaring written apart, which works each product of two different blocks out once and doubles it.

A number is divided by another modulo a third, which making a key and the blinding do, by the division steps that `nistec` divides by, as many as Bernstein and Yang's Theorem 11.2 says are enough for the key's length. What is left of a division, which making and reading a key need, is found bit by bit, in the same steps for every number.

Primes are made by FIPS 186-5's appendix A.1.3: drawn at random, divided by the primes below 10,000, and then tested by Miller and Rabin's test as many times as its table B.1 says. They are 7 modulo 8, which the appendix allows, so that a round is one power.

### How it is tested

- Wycheproof's: 1,304 signatures of PSS and 6,202 of the older form, 142 more from its files of signatures to make, 80 of them made here to the same bytes and 62 checked, whose keys are too short to sign with or have an exponent of 3; and 416 messages in OAEP. Left out: SHA-1, SHAKE, a mask by another hash than the message's, and keys that are too short. What it leaves open is held to this note: a name of a hash without its parameters, and a message encrypted to 0 or 1, are refused.
- NIST's ACVP cases: 21 signatures it made and 126 to check; the bare private step, 90 cases of signing and 90 of decrypting; and 15 keys. Left out: SHAKE, and messages made random as SP 800-106 has it, which is another function.
- Against OpenSSL, both ways, on every change, with new keys of 2,048, 3,072 and 4,096 bits: both forms of signature and OAEP, as they are and with a bit changed.
- The arithmetic against a plain way of each step: at the bounds of each word, and at random, at lengths from 17 bits to 8,192. Keys whose length is no multiple of a word's, of 2,050 and 1,025 bits, are OpenSSL's.
- A key with a byte changed in any of its numbers is refused, and one whose numbers are changed in memory gives nothing.
- Under valgrind, on x86-64 and arm64.
- The memory is searched after a key was made, read and used, for its private numbers and for what the multiplication makes of its primes, which gives them away as well. Parts of both are found while a key is held, and when a modulus is not wiped as it is dropped. What the search cannot tell is whether a buffer was wiped that something else was then written over, so each secret number on the heap is of a type that wipes it. Those on the stack are wiped where a program calls `rsa` in `secret.Do`.
- By the time taken, on an Apple M1: over 10,000 measurements, t was 0.7 for the hash to sign and 0.8 for what is wrong with a padding of OAEP, where 10 is a leak.

### Measured

On an Apple M1, on macOS 27.3, Apple clang 21.0.0 and Go 1.27.5 (`crypto/bench`), the median of three rounds, ours and Go's in turn; for a key made, which takes another time for each, the mean processor time of 900 keys, 300 and 180. Go's rows are its standard library's, as it comes, with assembly for the multiplication.

| | 2,048 bits | Go | 3,072 bits | Go | 4,096 bits | Go |
|---|---|---|---|---|---|---|
| A key made | 35 ms | 73 ms | 118 ms | 216 ms | 372 ms | 633 ms |
| 32 bytes signed, PSS | 0.71 ms | 0.96 ms | 1.98 ms | 2.71 ms | 4.22 ms | 5.91 ms |
| The same verified | 25 µs | 30 µs | 40 µs | 85 µs | 64 µs | 147 µs |
| 32 bytes encrypted, OAEP | 16 µs | 31 µs | 33 µs | 84 µs | 57 µs | 145 µs |
| The same decrypted | 0.78 ms | 0.95 ms | 1.99 ms | 2.62 ms | 4.23 ms | 5.75 ms |
| 32 bytes signed, the older form | 0.72 ms | 0.98 ms | | | | |
| The same verified | 18 µs | 31 µs | | | | |

Each row is ahead of Go, by 1.2 times at the least, and the blinding and the check are in ours. A signature is 5 allocations of 384 bytes in all at 2,048 bits, where Go's is 8 of 752, and 5 of 640 at 4,096, where Go's is 59 of 38 KB. No row takes more memory or more allocations than Go's.

**Behind OpenSSL,** whose multiplication is assembly written for each processor, which `x` has none of. OpenSSL 4.1.1 on the same machine, the least of five rounds of its own `speed`, signs in 0.57 ms, 1.63 and 3.66 at the three lengths, and verifies in 15 µs, 31 and 54, a padding not counted: 1.15 to 1.3 times as quick as the rows above.

### Left out

- **Keys of more than two primes,** which RFC 8017 allows and hardly anything makes.
- **A salt of no fixed length,** and PSS or OAEP with two hashes.
- **Encryption by PKCS #1 v1.5,** for the reason above.

## Keys in files

```go
key := keys.ReadPrivateKeyPEM(ref text)?
match key {
	keys.Ed25519(key) => serve(key),
	keys.P256(key)    => serveOld(key),
	_                 => return Err(WrongKind),
}

text := keys.WritePrivateKeyPEM(ref key)            // wiped as it is dropped
```

- **What is read is an enum,** a case for each kind of key, holding that package's own type. Those of a public key are `PublicRSA`, `PublicP256` and so on.
- **A key of NIST's curves is read as `ecdsa`'s,** since a file does not say what it is for. `ecdh.ReadPrivateKey` makes one for agreeing from what it exposes.
- **DER is read strictly:** one form for each value, each length held to what is there, nothing after the end. The reader goes down a fixed number of levels with no recursion, and takes 64 KiB at most. It knows these forms and is no library for ASN.1.
- **A public key inside a private one** is held to the private one's own.
- **PEM holds one key.** Text around it is passed over, as RFC 7468 has it, and a second key is refused, not ignored.
- **PEM is taken as bytes,** so that the program can wipe what it read.
- **Base64 is worked out and not looked up,** both ways. The usual table is read by the key's own bytes, which tells one who shares the cache.
- **The older forms are read and not written:** `EC PRIVATE KEY`, `RSA PRIVATE KEY` and `RSA PUBLIC KEY`, which OpenSSL has written for years. They are the inner part of the newer ones, so they cost a few lines.
- **A key under a password is left out.** RFC 8018's form is in practice AES-CBC, which does not tell a wrong password or a changed file from a right one, and `aead` has no CBC on purpose. Such a file is turned into a plain one by OpenSSL, or a program seals the key with `aead` and `argon2`.

### How they are tested

- The keys of RFC 8410's section 10, read, and written to the same text.
- Against OpenSSL, on every change, with new keys of each kind: what it writes, in the newer forms and the older, is read here and written again to the same bytes.
- Wycheproof's agreements with their keys in DER and PEM, 3,630. Of those it leaves open, the keys on NIST's curves that write out their curve, a compressed point, or DER in another form than its one are refused. Its keys of ML-DSA in DER are read and written to the same bytes, but for public ones of a wrong length, which are refused.
- Each bit of a key changed, of one byte in eleven for RSA's private key, whose every byte `rsa`'s own tests change: it is refused, or is another key, and is written again as it was read. A key cut short at any length or with a byte after it, and random elements in one another, are refused.
- Under valgrind, which finds nothing asked as a key of X25519 and of Ed25519 is written, and as one of X25519 is read whether each character is white space, a dash or padding, and whether all are base64. The memory is searched for a key of X25519 and for its base64, after it was written and read; both are found while its file is held.

### Measured

On the machine and by the way of RSA's table, in PEM and PKCS #8, beside Go's `encoding/pem` and `crypto/x509`:

| | Time | Go | Allocations | Go |
|---|---|---|---|---|
| A key of RSA read, 2,048 bits | 72 µs | 129 µs | 20, 4.6 KB | 80, 12.2 KB |
| A key on P-256 read | 12.2 µs | 13.8 µs | 3, 215 bytes | 32, 1.7 KB |
| A key of Ed25519 read | 12.7 µs | 17.2 µs | 3, 155 bytes | 13, 560 bytes |
| A key of ML-DSA-65 read | 73 µs | 157 µs | 4, 48 KB | 10, 197 KB |
| A key of RSA written | 4.7 µs | 12.4 µs | 3, 2.9 KB | 122, 18.2 KB |
| A key of Ed25519 written | 0.26 µs | 1.31 µs | 4, 202 bytes | 31, 2.4 KB |

Most of reading a key on a curve or of ML-DSA is its public half, which is worked out again, and of reading one of RSA the check that its numbers belong together.

## The post-quantum pair: ML-KEM and ML-DSA

A quantum computer would break every curve above, and RSA. None is known that can. But what is sent today can be kept until there is one, so a program that agrees on a key has reason to use ML-KEM now. A forged signature is of use only once there is one, so ML-DSA is for what has to be trusted for many years or cannot be changed later, as a key that is built into a device and checks its updates.

Both are young. ML-KEM is used beside X25519 and not in its place, and the key is made of both secrets, so that breaking one is not enough; `examples/postquantum` is such a program.

### The shape of the two

```go
mine := mlkem.Generate<mlkem.MLKEM768>()?
send(mine.Public().Bytes())                                     // 1,184 bytes

theirs := mlkem.ReadPublicKey<mlkem.MLKEM768>(ref received)?    // the other side
ciphertext, shared := theirs.Encapsulate()?                     // 1,088 bytes to send, and the secret
shared := mine.Decapsulate(ref ciphertext)?                     // the same secret
```

```go
key := mldsa.Generate<mldsa.MLDSA65>()?
signature := key.Sign(ref message)?                             // 3,309 bytes
if !key.Public().Verify(ref message, ref signature) { ... }
```

- **The names are `ecdh`'s and `ed25519`'s,** `PrivateKey` and `PublicKey`, where FIPS 203 says decapsulation and encapsulation key. Each set of parameters is a type, so a key of one is not taken for another's.
- **A private key is its seed,** 64 bytes for ML-KEM and 32 for ML-DSA. Both standards allow it, and the long form can hold parts that do not belong together. The long form is not read; `ExpandsTo` tells whether one is the key's own.
- **A wrong ciphertext gives a secret all the same,** another one that tells nothing, as FIPS 203 has it. `Decapsulate` fails only on a wrong length. The documentation says so first: the two sides find out when what they seal does not open.
- **A secret here is a key already,** unlike `ecdh`'s, and is wiped as it is dropped.
- **Signing mixes in randomness,** FIPS 204's hedged form, so it can fail. The form without is unexported, for the vectors.
- **`SignWithContext` and `VerifyWithContext`** take FIPS 204's context, 255 bytes at most, which keeps a signature made for one use from another.

### Secrets

- **No division.** A remainder is taken by multiplying: a division by the modulus takes a time that depends on the number, which gave keys away in early versions of ML-KEM's kind (KyberSlash).
- **What is compared and chosen in `Decapsulate`** is by `subtle`, so that nothing tells a wrong ciphertext from a right one.
- **ML-DSA tries until a signature may be given,** four to five times on average. How many times is told by the time taken, and tells nothing of the key: each try is with masks of its own. What a try is thrown away for is told as well, which the specification of Dilithium, section 5.5, has as safe. Whether the answer is too large is asked first, and is as likely with any secrets. All that is asked after it can be worked out from the answer, the challenge and the whole of t; the low part of t is not in the public key, but the scheme does not rely on its being secret (appendix B).
- **What is asked of a secret** is, by valgrind's report: of ML-KEM, nothing. Of ML-DSA, which halves of bytes its secrets are drawn from, which tells nothing of those that are taken; what a try is thrown away for; and what is in the signature, its challenge and its hints. Both also ask about the numbers of their matrix, which are drawn from a part of the public key.

### The arithmetic

Both multiply polynomials of 256 coefficients by the number-theoretic transform, with the signed reductions of Montgomery for products, and for sums of Barrett in ML-KEM and a shift in ML-DSA, as the reference implementations of Kyber and Dilithium have them. Each layer of the transform is a function of its own length, which the compiler knows, and so works on as many coefficients at once as a vector holds. `simd` is not used: the compiler's own vectors are ahead of everything measured beside them.

Much of the time is SHAKE's, by which the matrix is drawn. ML-DSA keeps the matrix with a private key, since each signature needs it. ML-KEM draws it again each time, which takes less memory and is less to read, and is ahead all the same.

### In files

`keys` reads and writes them by RFC 9935 for ML-KEM and RFC 9881 for ML-DSA, in the form that holds the seed. The form with the seed and the long key together, which OpenSSL writes when it is not told otherwise, is read, and the two are checked to belong together. The form with the long key alone is refused, `NoSeed`, since no seed can be made of it.

### How they are tested

- NIST's ACVP cases for each set of parameters. For ML-KEM, 50 keys, 50 secrets made, 20 opened and 20 public keys to take or refuse; left out are 20 checks of a private key in its long form. For ML-DSA, 75 keys, 270 signatures, with randomness and without, and 135 to check. Left out: those of a message that is hashed already.
- Wycheproof's, 1,137 for ML-KEM and 918 for ML-DSA, of which the signatures to make are made to the same bytes. Left out: those that give a private key in its long form alone.
- 10,000 keys, secrets and ciphertexts of each set of ML-KEM, wrong ones among them, and 100 keys and signatures of each of ML-DSA, each hashed to one value. Those of C2SP's [CCTV](https://github.com/C2SP/CCTV) are the values to have, and for ML-KEM-1024, which it has none for, the one that Go comes to.
- The arithmetic against the definition of each step: the reductions, the rounding and the compressing for every number they can be given, or every one modulo the prime; the transform against the standard's formula; products against multiplying term by term.
- Against OpenSSL 3.5 and later, both ways, on every change: keys, secrets made there and opened here and the other way, signatures with contexts, each with a bit changed as well; and its files in both forms. Of the two systems of CI one has an OpenSSL that new, and the other says that it has not.
- Every long key of NIST's above is read by `keys` with its seed, and refused with a bit changed, and alone.
- Under valgrind, on x86-64 and arm64, held to the questions above and no other.
- The memory is searched after a key was made, read and used: for the seeds, for each secret as it is drawn and transformed, for what the two sides share, and for the masks of a signature, which with the signature give the key away. They are worked out apart from the packages. What a key holds is found while it is held, and the seeds and the masks are found when the work is not done in `secret.Do`, and nothing when it is.
- By the time taken, on an Apple M1: over 200,000 measurements, t was 1.2 for whether a ciphertext is right, where 10 is a leak. How long a key and a signature take to make depends on what is public, so they are not measured so.

### Measured

On an Apple M1, on macOS 27.3, Apple clang 21.0.0 and Go 1.27.5 (`crypto/bench`), the median of five rounds, ours and Go's in turn. Go's rows are its standard library's, as it comes, which has no assembly for either but for SHAKE. OpenSSL's are of its own `speed`, version 4.1.1, on the same machine. A public key is read each time where it is used, here and in Go; OpenSSL has it read already.

| | ML-KEM-768 | Go | OpenSSL | ML-KEM-1024 | Go | OpenSSL |
|---|---|---|---|---|---|---|
| A key made | 18 µs | 42 µs | 34 µs | 29 µs | 65 µs | 52 µs |
| A secret made for one | 16 µs | 45 µs | 23 µs | 25 µs | 71 µs | 32 µs |
| The same opened | 18 µs | 51 µs | 36 µs | 26 µs | 80 µs | 49 µs |

| | ML-DSA-44 | Go | OpenSSL | ML-DSA-65 | Go | OpenSSL | ML-DSA-87 | Go | OpenSSL |
|---|---|---|---|---|---|---|---|---|---|
| A key made | 43 µs | 96 µs | 60 µs | 72 µs | 167 µs | 112 µs | 116 µs | 226 µs | 157 µs |
| 32 bytes signed | 0.10 ms | 0.27 ms | 0.32 ms | 0.16 ms | 0.44 ms | 0.51 ms | 0.17 ms | 0.49 ms | 0.60 ms |
| The same verified | 35 µs | 75 µs | 63 µs | 56 µs | 117 µs | 99 µs | 94 µs | 186 µs | 159 µs |

Each row is ahead of both, and of Go by 1.9 times at the least. A key of ML-KEM-768 takes one allocation of 1.6 KB where Go's takes two of 8.2, a secret made for it two of 1.1 KB where Go's takes four of 7.8, and one opened one of 32 bytes where Go's takes two of 64. A key of ML-DSA takes two, of 29 KB, 48 and 81, where Go's takes two of 197 KB; a signature is one allocation, its own bytes, where Go's takes two; and verifying takes none in either.

An ML-DSA-87 public key is 2,592 bytes, which the enum of `keys` has to have room for, so reading a key of any kind takes 0.2 µs longer than it did without.

### Left out

- **ML-KEM-512, and ML-DSA over a hash already made:** until a protocol asks.
- **A function for the hybrid with X25519:** the order of the two secrets and what goes in beside them are a protocol's, TLS's for one, so it is made there of this and `ecdh`.

## The vectors of these parts

Wycheproof's and NIST's files for NIST's curves, RSA and keys in files come to some 26 MB, and those for ML-KEM and ML-DSA to some 31, where those kept in the repository are 3. They are not added to the repository: `make crypto-vectors` fetches them at a pinned commit, each checked by its SHA-256, as `make xml-suite` does for XML. The tests that read them skip without them, and CI fetches them and fails on a skip. The RFCs' vectors stay in the tests.

## Not here

- **Argon2i and Argon2d,** which RFC 9106 section 4 finds no use for where Argon2id is; and Argon2's secret and associated data, which the code has for the RFC's test vector and the API leaves out until a program asks.
- **A text form for a kept password,** `$argon2id$v=19$…`: no standard defines it. The salt, the parameters and the key are the program's to keep.
- **XChaCha20-Poly1305,** whose longer nonce is safer at random and which no standards body has published; **AES-GCM-SIV** (RFC 8452), which forgives a nonce used twice: added when a program or a protocol asks. **AES-CBC, CTR and ECB:** not authenticated.
- **BLAKE2s, BLAKE3, KMAC, cSHAKE:** added when a program or a protocol asks.
- **The processor's instructions for SHA-1.** The other hashes with instructions, AES and GHASH have theirs, by the standard library's `simd`. The measurements say what it costs. `simd` has those for SHA-512 and SHA-3 on arm64 alone, and SHA-3's are used on macOS alone: Apple's processors do them four at a time, and most arm64 servers one, where by a model of them (llvm-mca, of Neoverse N2, V1 and V2) a hash would take twice as long as without them. None is known to gain.
- **A validation under FIPS 140-3.** The functions follow the standards, and no laboratory has tested them. They have had no independent audit.

## How it is tested

- **The standards' vectors:** FIPS 180-4's examples for each hash, the empty message and a million letters; every case of RFC 4231 for four hashes; RFC 7914's for PBKDF2 and, but for the one that takes a gibibyte, for scrypt; RFC 5869's three for HKDF with SHA-256; RFC 9106's for Argon2id; RFC 1321's test suite for MD5; FIPS 202's and RFC 7693's examples; RFC 8439's for ChaCha20, for Poly1305 about its modulus and for both as an AEAD; FIPS 197's for AES-128 and AES-256, in each of the eight places; McGrew and Viega's for GCM; and RFC 9562's for a UUID of a name.
- **Another implementation's answers,** OpenSSL's, Python's `hashlib`'s and, for bcrypt, the system's `crypt`'s, for messages of every length from none to past two blocks, HMAC's keys of every length to past two, over each hash it takes, derived keys of every length to past three hashes, and 40 sets of parameters each for scrypt and Argon2id, where padding and indexing go wrong.
- **Encryption,** against OpenSSL: messages of every length from none to past two batches of the key stream, each with its own key, nonce and associated data, for each cipher, and messages of 70,001 and 17,000,003 bytes, whose counters go past their first byte and their second. A message with any one bit changed, of it, the nonce or the associated data, cut short at any length, or under another key, does not open, and leaves the output as it was. The S-box's circuit is checked for all 256 bytes against its definition, and one carry of Poly1305 that random messages all but never have, by a message made to have it.
- **Both ways of SHA-256 and SHA-512,** by the processor's instructions and without, are run on one processor and held to each other, over messages of none to 20 blocks, and **both ways of SHA-3** over one to five, of the size of each function. **Both ways of AES-GCM** are too, over every length to past two runs of eight blocks and one of 1.1 MB, under keys of both lengths, and a wrong tag leaves what was given as it was.
- **Numbers out of range,** the first past RFC 8018's limit and the largest there is among them, are refused before memory is taken.
- **Wycheproof's vectors,** which hold what implementations have failed on: every case our interface can express, 3,399 of them beside those of NIST's curves, of RSA and of keys in files, for the ciphers, HMAC over ten hashes, HKDF, PBKDF2, X25519 and Ed25519, with those that are invalid refused. The cases left out are nonces of another length than 12 bytes, which do not compile, keys of 24 bytes, which are refused, and functions over SHA-1.
- **NIST's ACVP cases,** those its validation program asks: HMAC over ten hashes, 150 each; PBKDF2 over SHA-224, 50; AES-128-GCM, 30, all of an empty message, since the rest of its file has nonces and tags of other lengths; and Ed25519, 54. Its files for SHA-2 and SHA-3 are 26 MB and left out: HMAC's cases run those hashes. Running them is no validation.
- **From outside, on every change** (`.github/ci/crypto`, and `make test-crypto`): random questions about every function, new in each run and favouring the ends of blocks, held to the answers of OpenSSL, Python and the system's `crypt`; every function but the three whose memory the password chooses run under valgrind; and the program's whole memory searched for the key, and for the forms HMAC, ChaCha20 and AES keep it in, after each function ended in `secret.Do`, where none of it is found. Ed25519's form of the key is found too while a key of it is held. What a function wipes of its own stack before it returns is not checked apart, since `secret.Do` erases the stack after it. Each check is held to find what is planted for it.
- **The time taken,** by dudect's method, on a quiet machine and not in CI (`make test-crypto CHECKS=timing`): over 200,000 measurements of each on an Apple M1, no function but the three told a fixed secret from random ones, the largest t 2.0 where 10 is a leak, and a comparison that stops early, beside them, gave 197. SHA-512 and SHA-3 by the instructions were measured so on macOS, with a largest t of 1.6.
- **`Verify`** refuses a code with any one bit changed, of any other length, under another key and of another message.
- **The PostgreSQL driver** logs in by SCRAM-SHA-256 with these packages, against PostgreSQL itself.

The constants are made from their definitions, the roots of the first primes, the sines of MD5, the shift register of SHA-3 and the digits of pi, and not copied.

## Measurements

On an Apple M1, in Docker's Linux on arm64, clang 19.1.7 and Go 1.27.2 (`crypto/bench`). Go is measured twice: with `-tags purego`, its own code and none of the processor's instructions; and as it comes, with them. Here SHA-256, SHA-512, and what is built on them, have them, and the others of this table do not.

| | x/crypto | Go, no instructions | Go, with them |
|---|---|---|---|
| SHA-256 of 32 bytes | 61 ns | 259 ns | 133 ns |
| SHA-256 of 8 KiB | 3.4 µs | 26.3 µs | 3.6 µs |
| SHA-512 of 32 bytes | 141 ns | 382 ns | 249 ns |
| SHA-512 of 8 KiB | 5.9 µs | 18.3 µs | 6.0 µs |
| HMAC-SHA-256 of 32 bytes | 0.56 µs, 2 allocations | 1.10 µs, 6 | 0.58 µs, 6 |
| PBKDF2-HMAC-SHA-256, 4,096 iterations | 0.89 ms | 2.21 ms | 1.15 ms |
| SHA3-256 of 8 KiB | 13.4 µs | 20.8 µs | 24.1 µs |
| SHA-1 of 8 KiB | 14.3 µs | 19.5 µs | 3.4 µs |
| MD5 of 8 KiB | 12.5 µs | 19.0 µs | 12.6 µs, assembly |
| ChaCha20-Poly1305 of 32 bytes, sealed | 0.26 µs | 0.32 µs | 0.32 µs, assembly |
| ChaCha20-Poly1305 of 8 KiB, sealed | 10.7 µs | 15.9 µs | 10.8 µs, assembly |

Go's ChaCha20-Poly1305 is `golang.org/x/crypto`'s, the copy its standard library carries. What Go does not have, and that cipher again, is measured beside OpenSSL 3.5.10 and, for bcrypt, the system's `crypt`, both C, OpenSSL's with assembly for some:

| | x/crypto | C |
|---|---|---|
| BLAKE2b-512 of 8 KiB | 12.9 µs | 11.7 µs |
| ChaCha20-Poly1305 of 8 KiB, sealed | 10.7 µs | 5.8 µs, assembly |
| Argon2id, 64 MiB, 3 passes, 4 lanes | **63 ms**, a task for each lane | 195 ms, one thread |
| Argon2id, the same, 1 lane | 206 ms | 193 ms |
| scrypt, N 131,072, R 8, P 1 | 419 ms | 386 ms |
| bcrypt, cost 10 | 53 ms | 55 ms |

AES-GCM and SHA-3, on the same Apple M1 but on macOS itself, clang 22.1.8 and Go 1.27.5, since AES-GCM of a long message takes about four times as long in Docker's virtual machine there, here and in Go, and the instructions for SHA-3 are used on macOS alone, here and in Go:

| | x/crypto | Go, no instructions | Go, with them |
|---|---|---|---|
| AES-128-GCM of 32 bytes, sealed | 45 ns | 798 ns, reading tables | 72 ns |
| AES-128-GCM of 32 bytes, opened | 37 ns | 684 ns, reading tables | 76 ns |
| AES-128-GCM of 8 KiB, sealed | 1.24 µs | 84 µs, reading tables | 1.29 µs |
| AES-128-GCM of 8 KiB, opened | 1.14 µs | 84 µs, reading tables | 1.17 µs |
| AES-256-GCM of 32 bytes, sealed | 58 ns | 746 ns, reading tables | 72 ns |
| AES-256-GCM of 32 bytes, opened | 45 ns | 757 ns, reading tables | 77 ns |
| AES-256-GCM of 8 KiB, sealed | 1.49 µs | 92 µs, reading tables | 1.57 µs |
| AES-256-GCM of 8 KiB, opened | 1.41 µs | 93 µs, reading tables | 1.41 µs |
| SHA3-256 of 8 KiB | 9.9 µs | 20.6 µs | 9.7 µs |

**AES-GCM** is ahead of Go's assembly on each row, and level where a long message is opened under a key of 32 bytes. In that virtual machine it is ahead on the short messages and behind on the long, 5.8 µs to 4.6 for 8 KiB sealed. Why both are so much slower there is not known: the instructions for AES alone run there at close to their full speed. Without the instructions, there, it takes 0.40 µs for 32 bytes and 31 µs for 8 KiB.

**SHA-256** is ahead of Go's assembly on each row, both by the processor's instructions. Without them, on the same processor, it takes 224 ns for 32 bytes and 26.5 µs for 8 KiB, HMAC 1.18 µs and PBKDF2 2.25 ms: within 2% of Go's own code, and ahead of it on the short message, but for HMAC, behind by 7%. A password kept by 600,000 iterations takes about 0.13 s here and 0.17 s in Go.

**SHA-512** is ahead of Go's assembly on both rows, by the instructions. Without them it takes 276 ns for 32 bytes and 16.7 µs for 8 KiB, ahead of Go's own code. **SHA-3** is ahead on Linux, where Go's assembly is behind its own code, and level on macOS: 1% ahead on a short message and 2 to 3% behind on a long one.

**Behind:** SHA-1, by four times, since Go uses the processor's instructions for it and this does not yet; it is ahead of Go's own code. MD5 and ChaCha20-Poly1305 are level with Go's assembly, and AES-GCM without the instructions is 2.7 times as quick as Go's own code, which reads tables by the key. Beside C, ChaCha20-Poly1305 takes 1.8 times as long as OpenSSL's assembly, and BLAKE2b is behind by 10%, scrypt by 9% and one lane of Argon2id by 7%.

**What building it changed.** ChaCha20 turns words by 16 and 8 bits with a shuffle, Poly1305 brings the part of its product past bit 128 down at once, and both hash values stay in registers over a message, which took ChaCha20-Poly1305 of 8 KiB from 13.1 µs to 10.7. SHA-1's schedule was moved beside its rounds too, from 29 µs to 16.5 then; MD5's second round adds the two halves of its function apart, so that only one waits for the step before, which took 8 KiB from 13.1 µs to 12.5; scrypt reads a block and the one it is combined with at once; and Argon2id multiplies as 32 bits by 32, which took a lane from 246 ms to 206. The message schedule, made whole before the rounds at first, is made beside them, which took SHA-256 of 8 KiB from 40 µs to 28.7; eight rounds are written at a time; and `Finish` was added for what HMAC ends and reads no more. The instructions took SHA-256 of 8 KiB from 26.5 µs to 3.4, and left the work around a block as most of a short hash: a message is padded by one copy and its hash written a word at a time, HMAC reads its inner hash in place, and PBKDF2 mixes a whole code at once, which made a short hash, HMAC and PBKDF2 quicker without them too. AES-GCM by the instructions keeps eight blocks in registers, its rounds written out; a loop for each processor hashes them, after the rounds on arm64 and between them on x86-64, where the multiplication would else wait. What was learnt from SHA-256 was done for SHA-512 at once, and its instructions took 8 KiB from 16.7 µs to 5.9. SHA-3 mixes in whole blocks, and by the instructions keeps the state in registers over a message, its rotations in the order that each frees the register the next one needs, which took 8 KiB on macOS from 15.4 µs to 9.9; by the plain code, on Linux, whole blocks alone took off 4 to 10%, and a message written eight bytes at a time takes 2% longer.

## References

**The standards the packages follow:**

- NIST, [FIPS 180-4, Secure Hash Standard](https://csrc.nist.gov/pubs/fips/180-4/upd1/final): SHA-2, its constants and its examples.
- [RFC 6234](https://www.rfc-editor.org/rfc/rfc6234), US Secure Hash Algorithms: the same hashes, as the IETF describes them.
- [RFC 2104](https://www.rfc-editor.org/rfc/rfc2104), HMAC, and NIST, [FIPS 198-1](https://csrc.nist.gov/pubs/fips/198-1/final), which makes it a standard of NIST's.
- [RFC 8018](https://www.rfc-editor.org/rfc/rfc8018), PKCS #5 version 2.1: PBKDF2, section 5.2, and its salt and iterations, section 4.
- NIST, [FIPS 202](https://csrc.nist.gov/pubs/fips/202/final): SHA-3 and the SHAKEs.
- [RFC 7693](https://www.rfc-editor.org/rfc/rfc7693), BLAKE2; [RFC 5869](https://www.rfc-editor.org/rfc/rfc5869), HKDF; [RFC 7914](https://www.rfc-editor.org/rfc/rfc7914), scrypt; [RFC 9106](https://www.rfc-editor.org/rfc/rfc9106), Argon2, with its recommended parameters, section 4.
- [RFC 1321](https://www.rfc-editor.org/rfc/rfc1321), MD5, and [RFC 6151](https://www.rfc-editor.org/rfc/rfc6151), which says where it may not be used; [RFC 9562](https://www.rfc-editor.org/rfc/rfc9562), the UUIDs of names.
- [RFC 7748](https://www.rfc-editor.org/rfc/rfc7748), X25519; [RFC 8032](https://www.rfc-editor.org/rfc/rfc8032), Ed25519, and NIST, [FIPS 186-5](https://csrc.nist.gov/pubs/fips/186-5/final), which makes it a standard of NIST's.
- [RFC 8017](https://www.rfc-editor.org/rfc/rfc8017), PKCS #1 version 2.2: RSA, its keys and its paddings; FIPS 186-5 again, for its primes and how many times they are tested, appendices A.1 and B; NIST, [SP 800-56B](https://csrc.nist.gov/pubs/sp/800/56/b/r2/final), what may be decrypted, section 7.1.2.1; [RFC 9688](https://www.rfc-editor.org/rfc/rfc9688), the names of SHA-3's hashes.
- [RFC 5958](https://www.rfc-editor.org/rfc/rfc5958), a private key in a file, PKCS #8; [RFC 5280](https://www.rfc-editor.org/rfc/rfc5280), a public one, section 4.1; [RFC 7468](https://www.rfc-editor.org/rfc/rfc7468), both as text; [RFC 5915](https://www.rfc-editor.org/rfc/rfc5915), [RFC 5480](https://www.rfc-editor.org/rfc/rfc5480), [RFC 8410](https://www.rfc-editor.org/rfc/rfc8410) and [RFC 3279](https://www.rfc-editor.org/rfc/rfc3279), section 2.3.1: the keys of each kind; [RFC 4648](https://www.rfc-editor.org/rfc/rfc4648), base64; ITU-T, [X.690](https://www.itu.int/rec/T-REC-X.690), DER.
- NIST, [SP 800-186](https://csrc.nist.gov/pubs/sp/800/186/final), the curves P-256, P-384 and P-521 and their constants, and [SP 800-56A](https://csrc.nist.gov/pubs/sp/800/56/a/r3/final), agreeing over them and checking a public key; SECG, [SEC 1](https://www.secg.org/sec1-v2.pdf), a point as bytes; [RFC 6979](https://www.rfc-editor.org/rfc/rfc6979), the number used once made of the key and the hash, and the IRTF's draft, [Hedged ECDSA and EdDSA Signatures](https://datatracker.ietf.org/doc/draft-irtf-cfrg-det-sigs-with-noise/), which adds randomness; [RFC 3279](https://www.rfc-editor.org/rfc/rfc3279), section 2.2.3, a signature in DER.
- [RFC 5116](https://www.rfc-editor.org/rfc/rfc5116), an interface for authenticated encryption; [RFC 8439](https://www.rfc-editor.org/rfc/rfc8439), ChaCha20 and Poly1305; NIST, [FIPS 197](https://csrc.nist.gov/pubs/fips/197/final), AES, and [SP 800-38D](https://csrc.nist.gov/pubs/sp/800/38/d/final), GCM, with its limits on nonces, section 8.
- Provos and Mazières, [A Future-Adaptable Password Scheme](https://www.usenix.org/legacy/events/usenix99/provos.html), USENIX 1999: bcrypt.
- Stevens, Bursztein, Karpman, Albertini and Markov, [The first collision for full SHA-1](https://shattered.io/), 2017; and NIST's [retirement of SHA-1](https://www.nist.gov/news-events/news/2022/12/nist-retires-sha-1-cryptographic-algorithm) by the end of 2030.
- NIST, [FIPS 203](https://csrc.nist.gov/pubs/fips/203/final), ML-KEM, and [FIPS 204](https://csrc.nist.gov/pubs/fips/204/final), ML-DSA; [RFC 9935](https://www.rfc-editor.org/rfc/rfc9935) and [RFC 9881](https://www.rfc-editor.org/rfc/rfc9881), their keys in files.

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
- Käsper and Schwabe, [Faster and timing-attack resistant AES-GCM](https://eprint.iacr.org/2009/129), 2009: AES bitsliced, eight blocks at once. Boyar, Matthews and Peralta, [Logic Minimization Techniques with Applications to Cryptology](https://csrc.nist.gov/pubs/journal/2013/04/logic-minimization-techniques-with-applications-to/final), Journal of Cryptology, 2013: the circuit, of 32 ANDs and 83 XORs. Thomas Pornin's [BearSSL](https://www.bearssl.org/constanttime.html): GHASH by masked multiplications.
- Erbsen, Philipoom, Gross, Sloan and Chlipala, [Simple High-Level Code for Cryptographic Arithmetic, With Proofs, Without Compromises](https://jasongross.github.io/papers/2019-fiat-crypto-ieee-sp.pdf), IEEE S&P 2019: [fiat-crypto](https://github.com/mit-plv/fiat-crypto), whose method and bounds the field and the scalars of Curve25519 follow.
- Renes, Costello and Batina, [Complete addition formulas for prime order elliptic curves](https://eprint.iacr.org/2015/1060), EUROCRYPT 2016; Bernstein and Lange's [Explicit-Formulas Database](https://hyperelliptic.org/EFD/); Hankerson, Menezes and Vanstone, Guide to Elliptic Curve Cryptography, 2004: adding, doubling and multiplying on NIST's curves. Koç, Acar and Kaliski, Analyzing and Comparing Montgomery Multiplication Algorithms, IEEE Micro, 1996: their numbers. Bernstein and Yang, [Fast constant-time gcd computation and modular inversion](https://eprint.iacr.org/2019/266), TCHES 2019(3): dividing. [libsecp256k1's account of it](https://github.com/bitcoin-core/secp256k1/blob/master/doc/safegcd_implementation.md): the steps made 62 at a time.
- Montgomery, [Modular multiplication without trial division](https://www.ams.org/journals/mcom/1985-44-170/S0025-5718-1985-0777282-X/), Mathematics of Computation, 1985. Kocher, [Timing attacks on implementations of Diffie-Hellman, RSA, DSS, and other systems](https://link.springer.com/chapter/10.1007/3-540-68697-5_9), CRYPTO 1996: the blinding. Boneh, DeMillo and Lipton, [On the importance of checking cryptographic protocols for faults](https://link.springer.com/chapter/10.1007/3-540-69053-0_4), EUROCRYPT 1997: the check. Bleichenbacher, [Chosen ciphertext attacks against protocols based on the RSA encryption standard PKCS #1](https://link.springer.com/chapter/10.1007/BFb0055716), CRYPTO 1998, and Manger, [A chosen ciphertext attack on RSA optimal asymmetric encryption padding](https://link.springer.com/chapter/10.1007/3-540-44647-8_14), CRYPTO 2001: why the one is left out and the other fails in one way.
- Bos and others, [CRYSTALS-Kyber: a CCA-secure module-lattice-based KEM](https://eprint.iacr.org/2017/634), EuroS&P 2018, and Ducas and others, [CRYSTALS-Dilithium: a lattice-based digital signature scheme](https://eprint.iacr.org/2017/633), TCHES 2018(1), with [Dilithium's specification](https://pq-crystals.org/dilithium/data/dilithium-specification-round3-20210208.pdf) of 2021, section 5.5 and appendix B of which say what signing may tell: what the two standards were made of, and whose reference implementations the reductions follow. Bernstein and others, [KyberSlash](https://eprint.iacr.org/2024/1049), 2024: why there is no division.
- [Wycheproof](https://github.com/C2SP/wycheproof), begun at Google and kept by C2SP: test vectors for what implementations get wrong. NIST's [ACVP-Server](https://github.com/usnistgov/ACVP-Server): the cases of its validation program.
- Reparaz, Balasch and Verbauwhede, [Dude, is my code constant time?](https://eprint.iacr.org/2016/1123), 2017: the method of the timing test. [dudect](https://github.com/oreparaz/dudect), their program, takes a t past 10 for a leak.
- Adam Langley's [ctgrind](https://github.com/agl/ctgrind): secrets marked as undefined memory, for valgrind to report a branch or an address made of one.
