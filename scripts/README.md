# How a release of x happens

This directory holds everything a release of `x` is made with. This page is the procedure, step by step, with the reason for each step.

## What a release is

A release is a tag `vX.Y.Z` on `main` and a GitHub release under it whose notes are the release's changelog. It holds no archive: a program fetches `x` from this repository by the tag, `snello add x https://github.com/snello-lang/x X.Y.Z`, as its `snello.mod` names it, and its `snello.lock` records the tag's commit and the hash of the module's files. The release's notes carry that line, so anyone can check that what they fetched is what was released.

`x` is one module, so one version covers every library in it. Its versions are [Semantic Versioning](https://semver.org): a `feat` raises the minor, a `fix` the patch, a breaking change the major once `x` is past 1.0, and the minor before it, as Snello's own selection of versions reads a `0.x`.

The maintainers decide what is released and when. **Nothing is released by a push, a pull request or a schedule.** One act releases: a maintainer pushing a tag.

## The pieces

| Piece | What it is |
|---|---|
| `CHANGELOG.md`, `changelogs/` | the index of every release, newest first, and one file per release in the Keep a Changelog form, which is the release's notes |
| `prepare.sh` | `make release-prepare VERSION=X.Y.Z`: writes the release's changelog into `changelogs/X.Y.Z.md` through `changelog.sh`, and its line into the index |
| `changelog.sh` | writes a release's changelog from the Conventional Commits since the last release, each under the library it changed |
| `verify.sh` | the proof a release is usable: the grep of `regexp/examples/grep`, in a module of its own, requires `x` at the version, is built and run, and prints what the system's `grep` prints; the module cache's copy of the release holds `snello.mod`, `LICENSE` and the packages' Snello files and nothing else; and every program of `examples` is built and run against the release and prints its `expected.txt`; it gives the line `snello.lock` records |
| `notes.sh` | writes the release's notes: its changelog, how to require it, and its lock line |
| `dry-run.sh` | `make release-dry-run`: what the workflow does on a tag, on the tree as it stands, publishing nothing |
| `.github/workflows/release.yml` | on a tag, checks and publishes the release; started by hand, a dry run |

## Every release, step by step

1. **Decide.** A maintainer decides that `main` is a release: a minor when it has something to ship, a patch when a fix cannot wait, or a pre-release, `0.1.0-alpha.1`, to put a version in people's hands before the one it leads to. A pre-release is published marked as one and is never the latest. *Why no calendar:* a release that is a decision is one someone stands behind.
2. **Prepare it in a pull request.** On a branch from `main`: `make release-prepare VERSION=0.1.0`, which writes the release's changelog, from the commits since the last release, into `changelogs/0.1.0.md`, and its line at the top of `CHANGELOG.md`. Read the file and keep what reads well; open the pull request, `chore(release): prepare 0.1.0`, and merge it like any other. *Why a pull request:* the changelog is reviewed under the branch rule before it is published. *Why no version in the code:* a module's version is the tag it is required at, and nothing in it says otherwise.
3. **Dry-run it.** From the Actions page, start `Release` by hand on `main`, or run `make release-dry-run` locally: every package is checked and tested, and the grep requires the tree, tagged at the version in a repository made for the run, by version, builds and runs. Nothing is published. *Why:* it fails before anything is public.
4. **Push the tag** on the merge commit: `git tag -a v0.1.0 -m 'x 0.1.0' && git push origin v0.1.0`. This is the release. *Why by hand:* it needs no maintainer's token in a workflow, and it is how Go and most Go projects release.
5. **The tag starts `release.yml`.** It refuses a version that is not `MAJOR.MINOR.PATCH`, one with no changelog file, and a tag that is not on `main`; installs the Snello release it is checked with; runs `make check` and `make test`; and runs `verify.sh` against the tag on this repository itself, so the grep fetches `x` exactly as a program will. *Why fetch the tag itself:* the lock line in the notes is then the one every program will record.
6. **It publishes the release**, titled `x 0.1.0`, the notes the changelog file, how to require it and its lock line; a pre-release marked as one.
7. **Done.** `snello add x https://github.com/snello-lang/x` now takes this release as the latest, unless it is a pre-release.

A maintainer's part is steps 1 to 4; the rest is the workflow's, in a few minutes.

## When something fails

- **The workflow refuses the tag**, a version with no changelog or a tag not on `main`: nothing is published. Prepare the release properly and tag the right commit under the next version; the refused tag stays as a record and its version is never reused.
- **A check fails**, `make test` or the grep: nothing is published. Fix the cause on `main` through a pull request, prepare the next patch version, and tag it.
- **The workflow fails for a reason outside the code**, a runner down or a network error: re-run the failed jobs from the Actions page. The tag is unchanged, and a release a failed run left behind is replaced.
- **A release is found broken after it is published.** Change nothing of it: a version names one tree for good, and a program's `snello.lock` holds its hash, so a tag moved to other files would fail every build that recorded it. Fix the cause on `main`, release a patch, and add a line at the top of the broken release's notes saying what is wrong and which release fixes it. A vulnerability goes through a private security advisory, as [SECURITY.md](../SECURITY.md) says.

## The compiler a release is checked with

A release of `x` is checked with the Snello release `SNELLO_VERSION` names in `release.yml`, `0.1.0` today, installed by that release's own install script, so that it is checked against a compiler its users can install. Pull requests are tested with Snello's `main` branch instead, so `main` of `x` may use what no release of Snello has yet, and its next release then waits for the release of Snello that has it. That one is taken by raising `SNELLO_VERSION`, and the `snello` line of `snello.mod`, in a pull request of its own before the release of `x` that needs it; the release's notes say which Snello it needs.
