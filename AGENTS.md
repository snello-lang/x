# Instructions for AI agents

This file is read by coding agents working in this repository. `x` is Snello's libraries beyond the standard library, one module, each library a directory imported under `x/`.

Snello's own [AGENTS.md](https://github.com/snello-lang/snello/blob/main/AGENTS.md) holds here in full: what Snello is, how work is done, Snello's own reasons and never another language's, planning on GitHub, the definition of done, the constraints that need a human to change, and **no AI authorship**: no tool, model or bot credited as an author anywhere, no `Co-Authored-By` trailer, no "Generated with" footer. Read it first. What follows is particular to `x`.

## Read first

1. Snello's [AGENTS.md](https://github.com/snello-lang/snello/blob/main/AGENTS.md), and the design notes it lists, `05-standard-library.md` and `08-packages.md` above all.
2. [Chapter 27 of the book](https://github.com/snello-lang/snello/blob/main/_docs/book/27-writing-snello.md): how Snello code is written.
3. [CONTRIBUTING.md](CONTRIBUTING.md): what a library of `x` must be.
4. The package's `docs/design.md`: its design, which the code follows.
5. The issue of the task, in this repository; a gap a library meets in the core is an issue in Snello's repository.

## How work is done here

- **The design wins.** A library's `docs/design.md` is reviewed before its code, and the code follows it; when they disagree, report it, do not silently change either.
- **One slice at a time.** Land one small, runnable, tested piece, explain it, and stop so the owner can read it.
- **A package of a program's own.** Snello alone, no C, no function without a body, nothing the standard library is privileged to. A gap in the core is reported to the owner, to be closed in Snello's repository.
- **Never a panic** on a caller's input, and no recursion on a path a task runs, since one recursive function gives every task a large stack: walk a tree with a stack of indices.
- **Measured** against the reference implementation and Go before any claim of speed, the machine named.
- **Layout.** Constants at the top of a file, then each struct followed directly by its methods, exported first, then the free functions. Full words for names. A test file beside every implementation file. `snello fmt` on every file touched.
- **Do not commit or push**, and do not open an issue or a pull request, without the owner's word for that step.

## Commands

```
make test     # snello test over every package with tests
make check    # snello check over every package, and snello fmt -l
make fmt      # snello fmt over every Snello file
make examples # build and run each program of _examples, held to its expected.txt
make generate # each package's generate program, which writes its table.snello
make bench    # every package's benchmark rows in Snello and in Go, COUNT runs each; BENCHED picks packages
make bench-http                      # x/http, fasthttp and net/http under wrk
make bench-silesia SILESIA=DIRECTORY # x/compress and Go on the Silesia corpus, a download
make xml-suite                       # the W3C XML Conformance Test Suite, a download, which make test then runs
make release-prepare VERSION=X.Y.Z   # a release's changelog, for its pull request
make release-dry-run                 # what the release workflow does on a tag, publishing nothing
```

## Layout

| Path | Contents |
|---|---|
| `snello.mod` | The module's file: its name, `x`, and the version of Snello it is written for |
| `compress/` | DEFLATE, gzip and zlib, `flate/`, `gzip/` and `zlib/`: `docs/design.md` their design, `README.md` their use and measurements, `testdata/` the inputs and the streams Python's zlib and gzip wrote of them, with the script that writes them, `bench/` Snello's rows and their Go twins, and `bench/silesia` the harness of the Silesia corpus in both |
| `csv/` | Comma-separated values: `docs/design.md` its design, `README.md` its use and measurements, `bench/` Snello's rows and their Go twins, Go's `encoding/csv` |
| `html/` | Escaping and unescaping for HTML: `docs/design.md` its design, `README.md` its use and measurements, `testdata/entities.json` the HTML Standard's table of named references with its licence, `generate/` the program that writes `table.snello` from it, `bench/` Snello's rows and their Go twins |
| `http/` | HTTP/1.1, the server and the client, `httptest/` and `cookiejar/`: `docs/design.md` their design, `README.md` their use and measurements, `testdata/public` the files the file server's tests serve, `bench/` the same server in `x/http`, fasthttp and net/http, and `bench/snello/measure`, the harness that loads each with wrk; `cookiejar/generate/` writes `table.snello` from `public_suffix_list.dat`, publicsuffix.org's list, pinned; to update it, replace the file and run `snello run ./generate` in `http/cookiejar/` |
| `log/` | Structured logging, text and JSON lines: `docs/design.md` its design, `README.md` its use and measurements, `bench/` Snello's rows and their Go twins, zerolog's and `slog`'s |
| `mime/` | Media types, types by extension, `multipart/` and `quotedprintable/`: `docs/design.md` their design, `README.md` their use and measurements, `testdata/` forms curl and a browser send, with `testdata/capture`, the program that writes them, `bench/` Snello's rows and their Go twins |
| `regexp/` | Regular expressions in linear time: `docs/design.md` its design, `README.md` its use and measurements, `testdata/` RE2's and AT&T's conformance tests with their licences, `examples/grep` a module of its own that requires `x`, `bench/` the measurements, Snello's rows and their Go twins |
| `toml/` | TOML 1.0.0, read and written: `docs/design.md` its design, `README.md` its use, its conformance and its measurements, `testdata/toml-test` the cases of the official `toml-test` suite with its licence, `bench/` Snello's rows and their Go twins, `BurntSushi/toml` |
| `url/` | URLs as RFC 3986 defines them, and query strings: `docs/design.md` its design, `README.md` its use and measurements, `bench/` Snello's rows and their Go twins |
| `uuid/` | UUIDs as RFC 9562 defines them: `docs/design.md` its design, `README.md` its use and measurements, `bench/` Snello's rows and their Go twins, Google's `uuid` |
| `xml/` | XML 1.0 and its namespaces, read and written: `docs/design.md` its design, `README.md` its use, its conformance and its measurements, `bench/` Snello's rows and their Go twins, Go's `encoding/xml`; the W3C XML Conformance Test Suite its tests read is not kept here: `make xml-suite` fetches it, its archive checked by its SHA-256 |
| `yaml/` | YAML 1.2.2, read and written: `docs/design.md` its design, `README.md` its use, its conformance and its measurements, `testdata/yaml-test-suite` the cases of the official `yaml-test-suite`, `bench/` Snello's rows and their Go twins, `gopkg.in/yaml.v3` |
| `_examples/` | A program for each package, a module of its own that uses the packages as a program does, each with the output it must print in `expected.txt`; `make examples` runs them against this checkout, and `_release/verify.sh` against a release fetched by version |
| `Makefile` | The commands above, over every package |
| `.gitattributes` | LF line endings everywhere, the bytes of `mime/testdata` kept as they are, GitHub's highlighting of Snello, and `export-ignore` on all a program fetching `x` does not need to build: a release holds `snello.mod`, `LICENSE` and the packages' Snello files, and nothing else, no README, design note, script, `testdata` directory, benchmark or example |
| `_assets/` | Snello's logo, light and dark, which the README shows |
| `_release/`, `CHANGELOG.md`, `changelogs/` | How a release is made, `_release/README.md` the procedure: the changelog a release is prepared with, the proof that a program can require `x` by version, the notes and the dry run |
| `.github/workflows/` | `test.yml` builds Snello from the main branch of its repository, until Snello 0.1.0 is released, and runs `make check`, `make test`, `make examples`, the check that each table is what its generator writes, and `_release/verify.sh`; `release.yml` checks and publishes a release on its tag, and is a dry run when started by hand; `commitlint.yml` and `pr-title-checker.yml` hold commits and titles to Conventional Commits |
