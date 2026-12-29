# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Asks the program compare, which its first argument names, random
# questions about every function of x/crypto, and holds its answers to
# those of Python's hashlib and hmac, OpenSSL and the system's crypt. The
# second argument is how many of each to ask, and the third the seed, a
# new one when it is not given, which is printed so that a failure can be
# run again. What the system's OpenSSL or crypt does not have is said.

import ctypes
import ctypes.util
import hashlib
import hmac
import random
import subprocess
import sys

HASHES = ["sha224", "sha256", "sha384", "sha512", "sha512_224", "sha512_256",
          "sha3_224", "sha3_256", "sha3_384", "sha3_512"]
X25519, ED25519 = 1034, 1087  # OpenSSL's NIDs
CIPHERS = {"chacha20poly1305": ("EVP_chacha20_poly1305", 32),
           "aes128gcm": ("EVP_aes_128_gcm", 16),
           "aes256gcm": ("EVP_aes_256_gcm", 32)}
GET_TAG = 16  # EVP_CTRL_AEAD_GET_TAG
TAG_SIZE = 16
BLOCKS = [16, 64, 72, 104, 128, 136, 144, 168, 256]  # of the ciphers and the hashes


def library(name):
    """The C library of that name, or None."""
    path = ctypes.util.find_library(name)
    return ctypes.CDLL(path) if path else None


crypto = library("crypto")
system_crypt = library("crypt")
pointer, integer, text = ctypes.c_void_p, ctypes.c_int, ctypes.c_char_p
crypto.EVP_CIPHER_CTX_new.restype = pointer
crypto.EVP_CIPHER_CTX_free.argtypes = [pointer]
crypto.EVP_EncryptInit_ex.argtypes = [pointer, pointer, pointer, text, text]
crypto.EVP_EncryptUpdate.argtypes = [pointer, text, ctypes.POINTER(integer), text, integer]
crypto.EVP_EncryptFinal_ex.argtypes = [pointer, text, ctypes.POINTER(integer)]
crypto.EVP_CIPHER_CTX_ctrl.argtypes = [pointer, integer, integer, text]
crypto.EVP_PKEY_new_raw_private_key.restype = pointer
crypto.EVP_PKEY_new_raw_private_key.argtypes = [integer, pointer, text, ctypes.c_size_t]
crypto.EVP_PKEY_new_raw_public_key.restype = pointer
crypto.EVP_PKEY_new_raw_public_key.argtypes = [integer, pointer, text, ctypes.c_size_t]
crypto.EVP_PKEY_get_raw_public_key.argtypes = [pointer, text, ctypes.POINTER(ctypes.c_size_t)]
crypto.EVP_PKEY_free.argtypes = [pointer]
crypto.EVP_PKEY_CTX_new.restype = pointer
crypto.EVP_PKEY_CTX_new.argtypes = [pointer, pointer]
crypto.EVP_PKEY_CTX_free.argtypes = [pointer]
crypto.EVP_PKEY_derive_init.argtypes = [pointer]
crypto.EVP_PKEY_derive_set_peer.argtypes = [pointer, pointer]
crypto.EVP_PKEY_derive.argtypes = [pointer, text, ctypes.POINTER(ctypes.c_size_t)]
crypto.EVP_MD_CTX_new.restype = pointer
crypto.EVP_MD_CTX_free.argtypes = [pointer]
crypto.EVP_DigestSignInit.argtypes = [pointer, pointer, pointer, pointer, pointer]
crypto.EVP_DigestSign.argtypes = [pointer, text, ctypes.POINTER(ctypes.c_size_t), text, ctypes.c_size_t]
crypto.EVP_DigestVerifyInit.argtypes = [pointer, pointer, pointer, pointer, pointer]
crypto.EVP_DigestVerify.argtypes = [pointer, text, ctypes.c_size_t, text, ctypes.c_size_t]
for evp, _ in CIPHERS.values():
    getattr(crypto, evp).restype = pointer
if system_crypt:
    system_crypt.crypt.restype = text
    system_crypt.crypt.argtypes = [text, text]


def seal(cipher, key, nonce, additional, message):
    """What OpenSSL seals message as."""
    context, count = crypto.EVP_CIPHER_CTX_new(), integer()
    assert crypto.EVP_EncryptInit_ex(context, getattr(crypto, CIPHERS[cipher][0])(), None, key, nonce) == 1
    if additional:
        assert crypto.EVP_EncryptUpdate(context, None, ctypes.byref(count), additional, len(additional)) == 1
    output = ctypes.create_string_buffer(len(message) + TAG_SIZE)
    if message:
        assert crypto.EVP_EncryptUpdate(context, output, ctypes.byref(count), message, len(message)) == 1
    tag = ctypes.create_string_buffer(TAG_SIZE)
    assert crypto.EVP_EncryptFinal_ex(context, tag, ctypes.byref(count)) == 1
    assert crypto.EVP_CIPHER_CTX_ctrl(context, GET_TAG, TAG_SIZE, tag) == 1
    crypto.EVP_CIPHER_CTX_free(context)
    return output.raw[:len(message)] + tag.raw


def public_key(kind, private):
    """The public key OpenSSL makes of a private one."""
    key, output, length = crypto.EVP_PKEY_new_raw_private_key(kind, None, private, 32), ctypes.create_string_buffer(32), ctypes.c_size_t(32)
    assert crypto.EVP_PKEY_get_raw_public_key(key, output, ctypes.byref(length)) == 1
    crypto.EVP_PKEY_free(key)
    return output.raw


def agree(private, public):
    """What the two keys of X25519 share, or refused when OpenSSL has it so."""
    mine, theirs = crypto.EVP_PKEY_new_raw_private_key(X25519, None, private, 32), crypto.EVP_PKEY_new_raw_public_key(X25519, None, public, 32)
    context, output, length = crypto.EVP_PKEY_CTX_new(mine, None), ctypes.create_string_buffer(32), ctypes.c_size_t(32)
    assert crypto.EVP_PKEY_derive_init(context) == 1 and crypto.EVP_PKEY_derive_set_peer(context, theirs) == 1
    done = crypto.EVP_PKEY_derive(context, output, ctypes.byref(length)) == 1
    crypto.EVP_PKEY_CTX_free(context)
    crypto.EVP_PKEY_free(mine)
    crypto.EVP_PKEY_free(theirs)
    return output.raw if done else "refused"


def sign(private, message):
    """The Ed25519 signature OpenSSL makes."""
    key, context = crypto.EVP_PKEY_new_raw_private_key(ED25519, None, private, 32), crypto.EVP_MD_CTX_new()
    output, length = ctypes.create_string_buffer(64), ctypes.c_size_t(64)
    assert crypto.EVP_DigestSignInit(context, None, None, None, key) == 1
    assert crypto.EVP_DigestSign(context, output, ctypes.byref(length), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return output.raw


def verify(public, message, signature):
    """Whether OpenSSL takes an Ed25519 signature."""
    key, context = crypto.EVP_PKEY_new_raw_public_key(ED25519, None, public, 32), crypto.EVP_MD_CTX_new()
    assert crypto.EVP_DigestVerifyInit(context, None, None, None, key) == 1
    right = crypto.EVP_DigestVerify(context, signature, len(signature), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return "true" if right else "false"


def digest(name):
    """The hash of that name, as hmac takes one."""
    return lambda data=b"": hashlib.new(name, data)


def hkdf(name, shared, salt, info, length):
    """RFC 5869, over Python's hmac."""
    size = hashlib.new(name).digest_size
    key, output, block = hmac.new(salt or bytes(size), shared, digest(name)).digest(), b"", b""
    for number in range(1, 256):
        if len(output) >= length:
            break
        block = hmac.new(key, block + info + bytes([number]), digest(name)).digest()
        output += block
    return output[:length]


def argon2id(password, salt, memory, iterations, lanes, length):
    """What the command openssl makes, or None when it has no Argon2id."""
    options = [f"hexpass:{password.hex()}", f"hexsalt:{salt.hex()}", f"memcost:{memory}", f"iter:{iterations}", f"lanes:{lanes}"]
    command = ["openssl", "kdf", "-keylen", str(length), "-binary"]
    for option in options:
        command += ["-kdfopt", option]
    run = subprocess.run(command + ["ARGON2ID"], capture_output=True)
    return run.stdout if run.returncode == 0 and len(run.stdout) == length else None


def questions(choose, count):
    """Each question and its answer, count of each function."""
    def some(most, least=0):
        length = choose.randint(least, most)
        if choose.random() < 0.5:  # about the end of a block, where padding goes wrong
            block = choose.choice(BLOCKS)
            length = min(most, max(least, length // block * block + choose.randint(-1, 1)))
        return choose.randbytes(length)

    def words(*parts):
        return " ".join(part if isinstance(part, str) else str(part) if isinstance(part, int) else part.hex() or "-" for part in parts)

    missing = set()
    for _ in range(count):
        for name in HASHES + ["sha1", "md5"]:
            message = some(1000)
            yield words("hash", name, message), hashlib.new(name, message).digest()
        for name in ("shake128", "shake256"):
            message, length = some(1000), choose.randint(0, 1000)
            yield words("hash", name, message, length), hashlib.new(name.replace("shake", "shake_"), message).digest(length)
        size, key, message = choose.randint(1, 64), some(64), some(1000)
        yield words("blake2b", size, key, message), hashlib.blake2b(message, digest_size=size, key=key).digest()
        for name in HASHES:
            key, message = some(400), some(1000)
            yield words("hmac", name, key, message), hmac.new(key, message, digest(name)).digest()
            shared, salt, info, length = some(300), some(300), some(300), choose.randint(1, 600)
            yield words("hkdf", name, shared, salt, info, length), hkdf(name, shared, salt, info, length)
            password, salt, iterations, length = some(300), some(100), choose.randint(1, 50), choose.randint(1, 300)
            yield words("pbkdf2", name, password, salt, iterations, length), hashlib.pbkdf2_hmac(name, password, salt, iterations, length)
        for name, (_, size) in CIPHERS.items():
            key, nonce, additional, message = some(size, size), some(12, 12), some(300), some(2000)
            sealed = seal(name, key, nonce, additional, message)
            yield words("seal", name, key, nonce, additional, message), sealed
            yield words("open", name, key, nonce, additional, sealed), message
            changed = bytearray(sealed)
            changed[choose.randrange(len(sealed))] ^= 1 << choose.randrange(8)
            yield words("open", name, key, nonce, additional, bytes(changed)), "refused"
        private, public = choose.randbytes(32), choose.randbytes(32)
        yield words("public", "x25519", private), public_key(X25519, private)
        yield words("agree", "x25519", private, public), agree(private, public)
        message = some(1000)
        signature, signer = sign(private, message), public_key(ED25519, private)
        yield words("public", "ed25519", private), signer
        yield words("sign", "ed25519", private, message), signature
        yield words("verify", "ed25519", signer, message, signature), verify(signer, message, signature)
        changed = bytearray(signature)
        changed[choose.randrange(64)] ^= 1 << choose.randrange(8)
        yield words("verify", "ed25519", signer, message, bytes(changed)), verify(signer, message, bytes(changed))
        password, salt, cost = some(100), some(40), 2 ** choose.randint(1, 9)
        block, parallel, length = choose.randint(1, 9), choose.randint(1, 4), choose.randint(1, 200)
        yield (words("scrypt", password, salt, cost, block, parallel, length),
               hashlib.scrypt(password, salt=salt, n=cost, r=block, p=parallel, dklen=length, maxmem=2 ** 28))

    for _ in range(max(1, count // 10)):  # which take the judge longer
        password, salt, lanes = some(100, 1), some(40, 8), choose.randint(1, 5)
        memory, iterations, length = 8 * lanes + choose.randint(0, 2000), choose.randint(1, 4), choose.randint(4, 200)
        key = argon2id(password, salt, memory, iterations, lanes, length)
        if key is None:
            missing.add("Argon2id, which this openssl does not have")
        else:
            yield words("argon2", password, salt, memory, iterations, lanes, length), key
        password = bytes(choose.randint(1, 254) for _ in range(choose.randint(0, 80)))
        salt = "".join(choose.choice("./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789") for _ in range(21))
        setting = f"$2{choose.choice('by')}$0{choose.randint(4, 6)}${salt}{choose.choice('.Oeu')}"
        stored = system_crypt.crypt(password, setting.encode()) if system_crypt else None
        if not stored or len(stored) != 60:
            missing.add("bcrypt, which this system's crypt does not have")
        else:
            yield words("bcrypt", stored.decode(), password), "true"
            other = bytes([password[0] % 254 + 1]) + password[1:] if password else b"x"
            yield words("bcrypt", stored.decode(), other), "false"

    for what in sorted(missing):
        print("not compared:", what)


def main():
    program, count = sys.argv[1], int(sys.argv[2])
    seed = int(sys.argv[3]) if len(sys.argv) > 3 else random.SystemRandom().getrandbits(32)
    print("seed", seed)
    asked = list(questions(random.Random(seed), count))
    run = subprocess.run([program], input="\n".join(question for question, _ in asked) + "\n", capture_output=True, text=True)
    answers = run.stdout.splitlines()
    if run.returncode != 0 or len(answers) != len(asked):
        sys.exit(f"the program ended with {run.returncode} after {len(answers)} of {len(asked)} answers: {run.stderr[:500]}")
    wrong = 0
    for (question, want), got in zip(asked, answers):
        want = want if isinstance(want, str) else want.hex() or "-"
        if got != want:
            wrong += 1
            print(f"wrong: {question[:300]}\n  got  {got[:200]}\n  want {want[:200]}")
    print(f"{len(asked)} answers compared, {wrong} wrong")
    sys.exit(1 if wrong else 0)


main()
