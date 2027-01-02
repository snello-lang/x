# Instructions for AI agents

This file is read by coding agents working in this repository. `x` is Snello's libraries beyond the standard library, one module, each library a directory imported under `x/`.

Snello's own [AGENTS.md](https://github.com/snello-lang/snello/blob/main/AGENTS.md) holds here in full: what Snello is, how work is done, Snello's own reasons and never another language's, planning on GitHub, the definition of done, the constraints that need a human to change, and **no AI authorship**: no tool, model or bot credited as an author anywhere, no `Co-Authored-By` trailer, no "Generated with" footer. Read it first. What follows is particular to `x`.

## Read first

1. Snello's [AGENTS.md](https://github.com/snello-lang/snello/blob/main/AGENTS.md), and the design notes it lists, `05-standard-library.md` and `08-packages.md` above all.
2. [Chapter 27 of the book](https://snello-lang.org/book/27-writing-snello/): how Snello code is written.
3. [CONTRIBUTING.md](CONTRIBUTING.md): what a library of `x` must be.
4. The package's design note, `docs/<package>.md`: its design, which the code follows.
5. The issue of the task, in this repository; a gap a library meets in the core is an issue in Snello's repository.

## How work is done here

- **The design wins.** A library's design note, `docs/<package>.md`, is reviewed before its code, and the code follows it; when they disagree, report it, do not silently change either.
- **One slice at a time.** Land one small, runnable, tested piece, explain it, and stop so the owner can read it.
- **A package of a program's own.** Snello alone, no C, no function without a body, nothing the standard library is privileged to. A gap in the core is reported to the owner, to be closed in Snello's repository.
- **Never a panic** on a caller's input, and no recursion on a path a task runs, since one recursive function gives every task a large stack: walk a tree with a stack of indices.
- **Measured** against the reference implementation and Go before any claim of speed, the machine named.
- **Layout.** Constants at the top of a file, then each struct followed directly by its methods, exported first, then the free functions. One concept to a file, named for it. A struct whose methods do several jobs, as `sql/postgres`'s `Conn` does, has a file for each job, the struct in the one of its own name. Full words for names. A test file beside every implementation file. `snello fmt` on every file touched.
- **Do not commit or push**, and do not open an issue or a pull request, without the owner's word for that step.

## Commands

```
make test     # snello test over every package with tests
make check    # snello check over every package, and snello fmt -l
make fmt      # snello fmt over every Snello file
make examples # build and run each program of examples, held to its expected.txt
make test-postgres POSTGRES_VERSION=17 # x/sql's tests against a real PostgreSQL, the server and the tests in Docker
make test-crypto # x/crypto against OpenSSL, under valgrind, and its memory searched for keys, in Docker; CHECKS=timing measures its timing
make generate # each package's generate program, which writes its table.snello
make bench    # every package's benchmark rows in Snello and in Go, COUNT runs each; BENCHED picks packages
make bench-http                      # x/http, fasthttp and net/http under wrk
make bench-silesia SILESIA=DIRECTORY # x/compress and Go on the Silesia corpus, a download
make xml-suite                       # the W3C XML Conformance Test Suite, a download, which make test then runs
make crypto-vectors                  # Wycheproof's and NIST's vectors for x/crypto, a download, which make test then runs
make release-prepare VERSION=X.Y.Z   # a release's changelog, for its pull request
make release-dry-run                 # what the release workflow does on a tag, publishing nothing
```

## Layout

| Path | Contents |
|---|---|
| `snello.mod` | The module's file: its name, `x`, and the version of Snello it is written for |
| `compress/` | DEFLATE, gzip and zlib, `flate/`, `gzip/` and `zlib/`: `example_test.snello` their use, `testdata/` the inputs and the streams Python's zlib and gzip wrote of them, with the script that writes them, `bench/` Snello's rows and their Go twins, and `bench/silesia` the harness of the Silesia corpus in both |
| `crypto/` | Cryptography: authenticated encryption, `aead/`; key agreement, `ecdh/`, and signatures, `ed25519/` and `ecdsa/`, on the arithmetic of two public packages, `edwards25519/` for X25519 and Ed25519 and `nistec/` for NIST's curves, whose `generate/` writes its `table.snello` from the curves' constants; `rsa/`, signatures and encryption with arithmetic of its own; `mlkem/` and `mldsa/`, a shared secret and signatures that no quantum computer is known to break, each with its arithmetic; `keys/`, every kind of key in DER and PEM; `der/` and `divsteps/`, which those and `nistec/` share; the hashes, `sha256/`, `sha512/`, `sha3/`, `blake2b/` and, broken, `sha1/` and `md5/`; `hmac/` and `hkdf/` over any of the first four by the trait of `digest/`; and the keys of passwords, `argon2/`, `scrypt/`, `pbkdf2/` and `bcrypt/`, which only checks: each one's `example_test.snello` its use, `testdata/wycheproof` and `testdata/acvp` Wycheproof's cases for them and NIST's, with their licences, and the larger files of both, which `make crypto-vectors` fetches and without which their tests skip, `bench/` Snello's rows and their Go twins, Go's `crypto`, with the processor's instructions and without |
| `csv/` | Comma-separated values: `example_test.snello` its use, `bench/` Snello's rows and their Go twins, Go's `encoding/csv` |
| `html/` | Escaping and unescaping for HTML: `example_test.snello` its use, `testdata/entities.json` the HTML Standard's table of named references with its licence, `generate/` the program that writes `table.snello` from it, `bench/` Snello's rows and their Go twins |
| `http/` | HTTP/1.1, the server and the client, `httptest/` and `cookiejar/`: `example_test.snello` their use, `testdata/public` the files the file server's tests serve, `bench/` the same server in `x/http`, fasthttp and net/http, and `bench/snello/measure`, the harness that loads each with wrk; `cookiejar/generate/` writes `table.snello` from `public_suffix_list.dat`, publicsuffix.org's list, pinned; to update it, replace the file and run `snello run ./generate` in `http/cookiejar/` |
| `jsonrpc/` | JSON-RPC 2.0 over a stream, `httprpc/` over HTTP: `example_test.snello` its use, `testdata/specification.txt` the examples of the specification's section 7, which the tests send over each framing and over HTTP, `bench/` Snello's rows and their Go twins, `sourcegraph/jsonrpc2` |
| `log/` | Structured logging, text and JSON lines: `example_test.snello` its use, `bench/` Snello's rows and their Go twins, zerolog's and `slog`'s |
| `mime/` | Media types, types by extension, `multipart/` and `quotedprintable/`: `example_test.snello` their use, `testdata/` forms curl and a browser send, with `testdata/capture`, the program that writes them, `bench/` Snello's rows and their Go twins |
| `regexp/` | Regular expressions in linear time: `example_test.snello` its use, `testdata/` RE2's and AT&T's conformance tests with their licences, `examples/grep` a module of its own that requires `x`, `bench/` the measurements, Snello's rows and their Go twins |
| `sql/` | SQL databases, the interface every driver implements, `sqltest/`, a driver in memory scripted with each statement's result and the conformance suite every driver is held to, and `postgres/`, the driver of PostgreSQL: `example_test.snello` their use, `bench/` the interface's rows through a driver that does nothing and `postgres/bench/` the driver's against a server, each with its Go twins, Go's `database/sql` and pgx's; `postgres/`'s tests that need a server skip without `POSTGRES_TEST_DATABASE`, which `.github/ci/postgres` sets in CI |
| `toml/` | TOML 1.0.0, read and written: `example_test.snello` its use, `testdata/toml-test` the cases of the official `toml-test` suite with its licence, `bench/` Snello's rows and their Go twins, `BurntSushi/toml` |
| `url/` | URLs as RFC 3986 defines them, and query strings: `example_test.snello` its use, `bench/` Snello's rows and their Go twins |
| `uuid/` | UUIDs as RFC 9562 defines them: `example_test.snello` its use, `bench/` Snello's rows and their Go twins, Google's `uuid` |
| `xml/` | XML 1.0 and its namespaces, read and written: `example_test.snello` its use, `bench/` Snello's rows and their Go twins, Go's `encoding/xml`; the W3C XML Conformance Test Suite its tests read is not kept here: `make xml-suite` fetches it, its archive checked by its SHA-256 |
| `yaml/` | YAML 1.2.2, read and written: `example_test.snello` its use, `testdata/yaml-test-suite` the cases of the official `yaml-test-suite`, `bench/` Snello's rows and their Go twins, `gopkg.in/yaml.v3` |
| `docs/` | Each package's design note, `<package>.md`: what it is for, its API and the algorithms it follows, what it covers and leaves out, its conformance, how it is tested, and its measurements, reviewed before the code |
| `examples/` | A program for each package, a module of its own that uses the packages as a program does, each with the output it must print in `expected.txt`; `make examples` runs them against this checkout, and `scripts/verify.sh` against a release fetched by version |
| `Makefile` | The commands above, over every package |
| `.gitattributes` | LF line endings everywhere, the bytes of `mime/testdata` kept as they are, GitHub's highlighting of Snello, and `export-ignore` on all a program fetching `x` does not need to build: a release holds `snello.mod`, `LICENSE` and the packages' Snello files, and nothing else, no README, design note, script, `testdata` directory, benchmark or example |
| `.github/assets/` | Snello's logo, light and dark, which the README shows |
| `scripts/`, `CHANGELOG.md`, `changelogs/` | How a release is made, `scripts/README.md` the procedure: the changelog a release is prepared with, the proof that a program can require `x` by version, the notes and the dry run |
| `.github/ci/` | The services a package's tests run against in CI, a directory each, `postgres/` the first: its `setup.sh` provisions the service on the runner and writes the variables the tests read; and `crypto/`, the programs that check `x/crypto` from outside; its README lists them |
| `.github/workflows/` | `test.yml` builds Snello from the newest commit of its `main` branch, by `.github/actions/snello`, and runs `make check`, `make test`, `make examples`, the check that each table is what its generator writes, and `scripts/verify.sh`; the `postgres` job runs `x/sql`'s tests against each supported major version of PostgreSQL, provisioned by `.github/ci/postgres`, and fails on a test that skips; `release.yml` checks a release on its tag with the Snello release `SNELLO_VERSION` names, and publishes it, and is a dry run when started by hand; `commitlint.yml` and `pr-title-checker.yml` hold commits and titles to Conventional Commits |
