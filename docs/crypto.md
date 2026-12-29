# x/crypto: the design

Status: the hashes, message authentication, the functions that make keys and authenticated encryption are built and measured. This note is their design. The rest of `x/crypto`, key agreement and signatures, is designed in its issue and joins this note as it is built.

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
- **A quantum computer,** which breaks nothing here that has a key of 32 bytes: the parts it does break, key agreement and signatures, are not built yet.
- **The program's own use:** a nonce used twice with `SealWithNonce`, a key kept in a file, parameters from outside that are not bounded, a password that is easy to guess.

**What is trusted:** the processor, the system and its random bytes, `crypto/subtle`, `crypto/secret` and `crypto/rand` of the standard library, and the compiler, which is the part to watch, since an optimizer may turn constant-time code into a branch. The checks of the machine code below are for that.

## Secrets

- **Constant time.** No hash, no code and no key derivation but those of passwords takes a branch or reads an address by a byte of what it is given: they are additions, rotations and bitwise operations, their constants read by the round's number, and, for SHA-2 and SHA-3, the processor's own instructions where it has them, which take the same time whatever is in them. CI checks it on every change, through the machine code of a release build on x86-64 and arm64, with the key, the password and the message marked as undefined memory under valgrind's memcheck (ctgrind's method): SHA-256, SHA-512, HMAC with a short and a long key, `Verify`, PBKDF2, SHA-1, MD5, SHA-3, SHAKE256, BLAKE2b with a key and its `Verify`, and HKDF reported nothing, and a branch on a byte of the key, beside them, was reported. On arm64 both ways of SHA-256, SHA-512 and AES-GCM are run so, by the instructions and with them hidden from the program, which is asked each time what it finds; on x86-64 SHA-256 without them alone and AES-GCM with them alone, since those for AES are what valgrind has of that processor's. SHA-3 by the instructions, which is for macOS alone, is not run so: its time was measured. How long a message, a key or a password is, is not hidden. Some arm64 processors take less time to add some numbers than others; `subtle.WithDataIndependentTiming`, around a program's own work on a secret, asks them not to, and costs too much to ask for each short code.
- **Where a password chooses the memory read,** one who shares the processor's cache may learn of it: in scrypt, in Argon2id after the first half of its first pass, as RFC 9106 has it, so that a guess may be told wrong there however many passes there are, and in bcrypt, whose tables are read by the password's own bytes. The algorithms are so, and each package says so.
- **Encryption reads no table by a secret.** ChaCha20 and Poly1305 need none. AES and GHASH are the processor's own instructions where it has them, which take the same time whatever is in them. Where it has not, AES is bitsliced, eight blocks at once with the S-box as a circuit of 115 operations on bits, and GHASH multiplies by the processor's multiplication with the carries masked out, so it is constant-time where that multiplication is, as it is on the processors Snello builds for with their data-independent timing on. The usual AES without the processor's instructions looks bytes up in a table, which tells one who shares the cache of the key, Go's own code among them. Under memcheck, with the key, the message and the associated data marked, sealing reported nothing for any of the three, and opening one branch: whether the tag was right, which `Open` answers.
- **Wiped.** A cipher's key is in a `secret.Box` and is wiped as it is dropped; what `New`, a seal or an opening leaves on the stack is wiped where a program calls them in `secret.Do`. A hash's state is wiped as it is dropped, the key as HMAC pads it, and the code `Verify` expected. The password functions run in `secret.Do`, which wipes the stack and the registers after them, those of Argon2id's tasks too, and the memory they filled is wiped. What HMAC and a hash leave on the stack is wiped where a program calls them in `secret.Do`, which costs about a microsecond, more than a short code does.

## Memory safety

Nothing here is outside the rules of any Snello package: every index is checked, the key and the message are lent, and a number a standard does not allow is refused with a `Result` before anything is done with it. RFC 8018 allows a key longer than a machine's memory, so a length that comes from outside is the program's to bound.

**Argon2id's lanes** are filled each by a task of its own, with no unsafe sharing. The memory is in segments, a lane's fourth each, under a `sync.RwLock` each: in a slice, the task of a lane holds its own segment to write and reads those of the other three slices, which no one writes meanwhile, so the rules of RFC 9106 section 3.4 and those of the borrow checker are the same rule, and no lock is ever waited for. A lane's own segments are held throughout, and another lane's for the block that refers to it, so the locks taken are as many as the blocks, whatever the lanes.

## Not here

- **Key agreement and signatures:** the stages of `x/crypto` after this one.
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
- **Wycheproof's vectors,** which hold what implementations have failed on: every case our interface can express, 2,671 of them, for the ciphers, HMAC over ten hashes, HKDF and PBKDF2, with those that are invalid refused. The cases left out are nonces of another length than 12 bytes, which do not compile, keys of 24 bytes, which are refused, and functions over SHA-1.
- **NIST's ACVP cases,** those its validation program asks: HMAC over ten hashes, 150 each; PBKDF2 over SHA-224, 50; and AES-128-GCM, 30, all of an empty message, since the rest of its file has nonces and tags of other lengths. Its files for SHA-2 and SHA-3 are 26 MB and left out: HMAC's cases run those hashes. Running them is no validation.
- **From outside, on every change** (`.github/ci/crypto`, and `make test-crypto`): random questions about every function, new in each run and favouring the ends of blocks, held to the answers of OpenSSL, Python and the system's `crypt`; every function but the three whose memory the password chooses run under valgrind; and the program's whole memory searched for the key, and for the forms HMAC, ChaCha20 and AES keep it in, after each function ended in `secret.Do`, where none of it is found. Each check is held to find what is planted for it.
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
- [RFC 5116](https://www.rfc-editor.org/rfc/rfc5116), an interface for authenticated encryption; [RFC 8439](https://www.rfc-editor.org/rfc/rfc8439), ChaCha20 and Poly1305; NIST, [FIPS 197](https://csrc.nist.gov/pubs/fips/197/final), AES, and [SP 800-38D](https://csrc.nist.gov/pubs/sp/800/38/d/final), GCM, with its limits on nonces, section 8.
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
- Käsper and Schwabe, [Faster and timing-attack resistant AES-GCM](https://eprint.iacr.org/2009/129), 2009: AES bitsliced, eight blocks at once. Boyar, Matthews and Peralta, [Logic Minimization Techniques with Applications to Cryptology](https://csrc.nist.gov/pubs/journal/2013/04/logic-minimization-techniques-with-applications-to/final), Journal of Cryptology, 2013: the circuit, of 32 ANDs and 83 XORs. Thomas Pornin's [BearSSL](https://www.bearssl.org/constanttime.html): GHASH by masked multiplications.
- [Wycheproof](https://github.com/C2SP/wycheproof), begun at Google and kept by C2SP: test vectors for what implementations get wrong. NIST's [ACVP-Server](https://github.com/usnistgov/ACVP-Server): the cases of its validation program.
- Reparaz, Balasch and Verbauwhede, [Dude, is my code constant time?](https://eprint.iacr.org/2016/1123), 2017: the method of the timing test. [dudect](https://github.com/oreparaz/dudect), their program, takes a t past 10 for a leak.
- Adam Langley's [ctgrind](https://github.com/agl/ctgrind): secrets marked as undefined memory, for valgrind to report a branch or an address made of one.
