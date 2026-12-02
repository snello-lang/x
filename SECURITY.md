# Security policy

Snello's [security policy](https://github.com/snello-lang/snello/blob/main/SECURITY.md) holds here: how a vulnerability is reported, what the reporter can expect, and how a fix is disclosed. Report one in this repository privately, never in a public issue: on the **Security** tab, choose **Report a vulnerability**, or use [the form](https://github.com/snello-lang/x/security/advisories/new).

## What counts in x

- **A broken promise of a library**: a crash, a panic, a hang, or time or memory past the bound a library promises, that a program's input can cause. A pattern that makes `regexp` take more than linear time in its text, or memory past its limits, is one.
- **A memory-safety hole** is the compiler's, since `x` binds no C: report it to [Snello](https://github.com/snello-lang/snello/security/advisories/new), with the library code that shows it.

## Versions that get fixes

`x` has no release yet. Once it has, its latest minor release gets fixes, as Snello's policy sets out.
