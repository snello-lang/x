# Wycheproof's test vectors

The files here are those of [C2SP/wycheproof](https://github.com/C2SP/wycheproof), `testvectors_v1/`, for the algorithms of `x/crypto`, at commit `cb2308fa39a7451e03405ef4796d62dc9924d82d`, unchanged. They are licensed under the Apache License 2.0, in `LICENSE`.

Each holds messages and keys on which implementations have failed: numbers about a modulus or the end of a counter, tags with one bit changed, nonces and keys of lengths that are not taken. The tests of `aead`, `ecdh`, `ed25519`, `hmac`, `hkdf` and `pbkdf2` run every case their interface can express, and hold how many that is.

To update them, replace each file with the one of the same name at a newer commit, and change the commit above and the counts in the tests.
