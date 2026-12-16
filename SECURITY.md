# Security policy

Snello's [security policy](https://github.com/snello-lang/snello/blob/main/SECURITY.md) holds here: how a vulnerability is reported, what the reporter can expect, and how a fix is disclosed. Report one in this repository privately, never in a public issue: on the **Security** tab, choose **Report a vulnerability**, or use [the form](https://github.com/snello-lang/x/security/advisories/new).

## What counts in x

- **A broken promise of a library**: a crash, a panic, a hang, or time or memory past the bound a library promises, that a program's input can cause. A pattern that makes `regexp` take more than linear time in its text, or memory past its limits, is one.
- **A secret that `crypto` lets out:** a branch, an address or a time that depends on a key, a password or a message, where the package's documentation says none does; a key left in memory where it says it is wiped; a wrong answer, however rare the input; or a forged message or code that is taken.
- **A memory-safety hole** is the compiler's, since `x` binds no C: report it to [Snello](https://github.com/snello-lang/snello/security/advisories/new), with the library code that shows it.

## Cryptography

**`crypto` has had no independent audit,** and is not a module validated under FIPS 140-3. It is written from the standards its [design note](_designs/crypto.md) names, which also has its threat model: who a secret is protected from, and who it is not. CI holds it to the standards' test vectors, to Wycheproof's and NIST's, to OpenSSL's answers on random input, and to machine code with no branch and no address that depends on a secret, on x86-64 and arm64. These find mistakes and do not show there are none. When it is audited, the report is published here, with the version that was read.

## Versions that get fixes

The latest minor release of `x` gets fixes, as Snello's policy sets out. The releases so far are pre-releases, and a fix comes in the next one.
