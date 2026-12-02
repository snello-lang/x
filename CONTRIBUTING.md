# Contributing to x

Snello's [contributing guide](https://github.com/snello-lang/snello/blob/main/CONTRIBUTING.md) holds here: how work is found and planned, what a pull request needs, Conventional Commits, being the author of what you submit, and the [code of conduct](https://github.com/snello-lang/snello/blob/main/CODE_OF_CONDUCT.md). This page says only what is particular to `x`.

## Finding work

The work on `x` is planned in Snello's repository: issues labeled [`x`](https://github.com/snello-lang/snello/issues?q=is%3Aissue+is%3Aopen+label%3Ax), in the [x libraries](https://github.com/snello-lang/snello/milestone/10) milestone, in the order the pinned [Roadmap](https://github.com/snello-lang/snello/issues/122) gives. Comment on an issue before starting it.

## Setting up

`x` is built and tested with Snello `0.1.0-alpha.3`, the release its CI installs:

```
curl -fsSL https://raw.githubusercontent.com/snello-lang/snello/main/release/install.sh | SNELLO_VERSION=0.1.0-alpha.3 sh
git clone https://github.com/snello-lang/x
cd x
make test
```

A build needs `clang`, which `snello doctor` checks. A change that needs a newer Snello raises `SNELLO_VERSION` in `.github/workflows/test.yml` and `release.yml` with it.

## Testing a change

```
make test     # snello test, over every package with tests
make check    # snello check over every package, and snello fmt's layout over every file
make fmt      # lay out every Snello file with snello fmt
```

`SNELLO` names the compiler when it is not `snello` on the path: `make test SNELLO=../snello/bin/snello`.

## A library

- **Design first.** A library starts as `docs/design.md` in its package: what it is for, its API, the algorithms it follows, each named after its source, how it keeps memory safety without a garbage collector, how it is tested and measured. The design is reviewed before any code.
- **A package of a program's own.** Snello alone: no function without a body, no C, nothing the standard library is privileged to. A capability the core lacks is a gap to close in Snello's repository, in an issue of its own, not a workaround here.
- **Never a panic** on what a program gives it: a value that may be missing is an option, an operation that may fail returns a `Result`.
- **Measured.** Against the industry's reference implementation and against Go, on the same machine, named with its system and compilers, every row behind reported first; the numbers go in the package's README.
- **The style** is Snello's: [chapter 27 of the book](https://github.com/snello-lang/snello/blob/main/_docs/book/27-writing-snello.md) and the [coding standards](https://github.com/snello-lang/snello/blob/main/CODING_STANDARDS.md), with a struct's methods directly after the struct. Every `.snello` file starts with the license header, and has its tests in a `_test.snello` file beside it.

## Releasing

The maintainers decide what is released and when. A release is prepared in a pull request, `make release-prepare VERSION=X.Y.Z`, which writes its changelog; after its merge and a dry run, a maintainer pushes the tag `vX.Y.Z`, and `.github/workflows/release.yml` checks it, proves that a program can require `x` at it, and publishes it. The steps, with the reason for each, are in [release/README.md](release/README.md).

Contributors working with AI tools also follow [AGENTS.md](AGENTS.md).
