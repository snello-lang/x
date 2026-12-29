# Contributing to x

Snello's [contributing guide](https://github.com/snello-lang/snello/blob/main/CONTRIBUTING.md) holds here: how work is found and planned, what a pull request needs, Conventional Commits, being the author of what you submit, and the [code of conduct](https://github.com/snello-lang/snello/blob/main/CODE_OF_CONDUCT.md). This page says only what is particular to `x`.

## Finding work

The work on `x` is planned in [this repository's issues](https://github.com/snello-lang/x/issues), one a library, in the order the roadmap of Snello's next release gives, a pinned issue named *Roadmap to X.Y.Z* in Snello's repository; a gap a library meets in the core is an issue in Snello's repository. Comment on an issue before starting it.

## Setting up

`x` is developed with Snello's `main` branch, which has what `x` uses before a release does, and every pull request is tested with its newest commit. Build the compiler from source, which needs [Go](https://go.dev/dl/):

```
git clone https://github.com/snello-lang/snello
git clone https://github.com/snello-lang/x
cd snello
go build -o bin/snello ./cmd/snello
cd ../x
make test SNELLO="$PWD/../snello/bin/snello"
```

Every command below takes `SNELLO` too, or finds the compiler as `snello` on the `PATH`. Pull and build Snello again when `x` does not build with the one you have: a compiler built from `main` carries the number of the last release, so its version does not tell an old one apart, and `snello version` shows the commit it was built from. A build needs `clang`, which `snello doctor` checks.

A release of `x` is built and tested with a release of Snello, the one `SNELLO_VERSION` names in `.github/workflows/release.yml`.

## Testing a change

```
make test     # snello test, over every package with tests
make check    # snello check over every package, and snello fmt's layout over every file
make fmt      # lay out every Snello file with snello fmt
make test-postgres POSTGRES_VERSION=17 # x/sql's tests against a real PostgreSQL, all in Docker
```

The tests of `sql/postgres` that need a server skip without one. `make test-postgres` runs them against the PostgreSQL version named, the server and the tests each in a container, the compiler built from Snello's checkout beside `x` (`SNELLO_SOURCE`, `../snello` by default) in Snello's development image, which `make image` in that checkout builds.

`SNELLO` names the compiler when it is not `snello` on the path: `make test SNELLO=../snello/bin/snello`.

## A library

- **Design first.** A library starts as its design note, `docs/<package>.md`: what it is for, its API, the algorithms it follows, each named after its source, how it keeps memory safety without a garbage collector, how it is tested and measured. The design is reviewed before any code.
- **Documented in the package.** Its overview is the package's doc comment, and its use is examples in `example_test.snello`, each ending in the output `snello test` checks; `snello doc` shows both. A package has no README.
- **A package of a program's own.** Snello alone: no function without a body, no C, nothing the standard library is privileged to. A capability the core lacks is a gap to close in Snello's repository, in an issue of its own, not a workaround here.
- **No library binds C.** The standard library and every library of `x` bind no C; a program may, through the binding [chapter 15 of the book](https://snello-lang.org/book/15-binding-c/) describes, as it is. What a library needs of the system becomes a primitive of the standard library instead, asked for in an issue in Snello's repository: one native that makes one call of the system, its logic in Snello, in the shape `os.Open` and `net.Listen` have, a `Result` for what can fail, an owned value with a `Drop` for what must be given back, and no descriptor, handle or address handed to the program.
- **Never a panic** on what a program gives it: a value that may be missing is an option, an operation that may fail returns a `Result`.
- **Measured.** Against the industry's reference implementation and against Go, on the same machine, named with its system and compilers, every row behind reported first; the numbers go in the package's design note.
- **The style** is Snello's: [chapter 27 of the book](https://snello-lang.org/book/27-writing-snello/) and the [coding standards](https://github.com/snello-lang/snello/blob/main/CODING_STANDARDS.md), with a struct's methods directly after the struct. Every `.snello` file starts with the license header, and has its tests in a `_test.snello` file beside it.

## Releasing

The maintainers decide what is released and when. A release is prepared in a pull request, `make release-prepare VERSION=X.Y.Z`, which writes its changelog; after its merge and a dry run, a maintainer pushes the tag `vX.Y.Z`, and `.github/workflows/release.yml` checks it, proves that a program can require `x` at it, and publishes it. The steps, with the reason for each, are in [scripts/README.md](scripts/README.md).

Contributors working with AI tools also follow [AGENTS.md](AGENTS.md).
