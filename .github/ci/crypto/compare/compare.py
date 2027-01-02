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
# NIST's curves: the bytes of a number, the order, and the curve's identifier in DER
CURVES = {
    "p256": (32, 0xffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551, bytes.fromhex("06082a8648ce3d030107")),
    "p384": (48, 0xffffffffffffffffffffffffffffffffffffffffffffffffc7634d81f4372ddf581a0db248b0a77aecec196accc52973, bytes.fromhex("06052b81040022")),
    "p521": (66, 0x01fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa51868783bf2f966b7fcc0148f709a5d03bb5c9b8899c47aebb6fb71e91386409, bytes.fromhex("06052b81040023"))}
SIGNED_WITH = ["sha256", "sha384", "sha512", "sha3_256", "sha3_384", "sha3_512"]  # the hashes ECDSA and RSA are asked with
RSA_BITS = [2048, 3072, 4096]
# OpenSSL's kinds of key in files, and what openssl genpkey is told for each
FILES = {"RSA": ["-pkeyopt", "rsa_keygen_bits:2048"], "ED25519": [], "X25519": [],
         "P-256": ["-pkeyopt", "ec_paramgen_curve:P-256"], "P-384": ["-pkeyopt", "ec_paramgen_curve:P-384"],
         "P-521": ["-pkeyopt", "ec_paramgen_curve:P-521"]}
# The sets of ML-KEM and ML-DSA: OpenSSL's name, the identifier in DER, and for ML-KEM the bytes of a ciphertext
KEMS = {"mlkem768": ("ML-KEM-768", bytes.fromhex("0609608648016503040402"), 1088),
        "mlkem1024": ("ML-KEM-1024", bytes.fromhex("0609608648016503040403"), 1568)}
LATTICE_SIGNATURES = {"mldsa44": ("ML-DSA-44", bytes.fromhex("0609608648016503040311")),
                      "mldsa65": ("ML-DSA-65", bytes.fromhex("0609608648016503040312")),
                      "mldsa87": ("ML-DSA-87", bytes.fromhex("0609608648016503040313"))}
SEED_ONLY = ["-provparam", "ml-kem.output_formats=seed-only", "-provparam", "ml-dsa.output_formats=seed-only"]
WITH_LATTICES = 0x30500000  # OpenSSL 3.5, the first that has the two
OCTET_STRING = 5  # OSSL_PARAM_OCTET_STRING
PSS, OAEP = 6, 4  # RSA_PKCS1_PSS_PADDING and RSA_PKCS1_OAEP_PADDING
SALT_AS_DIGEST = -1  # RSA_PSS_SALTLEN_DIGEST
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


class Setting(ctypes.Structure):
    """OpenSSL's OSSL_PARAM."""
    _fields_ = [("key", ctypes.c_char_p), ("kind", ctypes.c_uint), ("data", ctypes.c_char_p),
                ("size", ctypes.c_size_t), ("returned", ctypes.c_size_t)]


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
crypto.EVP_get_digestbyname.restype = pointer
crypto.EVP_get_digestbyname.argtypes = [text]
crypto.d2i_AutoPrivateKey.restype = pointer
crypto.d2i_AutoPrivateKey.argtypes = [pointer, ctypes.POINTER(text), ctypes.c_long]
crypto.d2i_PUBKEY.restype = pointer
crypto.d2i_PUBKEY.argtypes = [pointer, ctypes.POINTER(text), ctypes.c_long]
crypto.i2d_PublicKey.argtypes = [pointer, ctypes.POINTER(pointer)]
crypto.d2i_PublicKey.restype = pointer
crypto.d2i_PublicKey.argtypes = [integer, pointer, ctypes.POINTER(text), ctypes.c_long]
crypto.EVP_PKEY_encrypt_init.argtypes = [pointer]
crypto.EVP_PKEY_encrypt.argtypes = [pointer, text, ctypes.POINTER(ctypes.c_size_t), text, ctypes.c_size_t]
crypto.EVP_PKEY_decrypt_init.argtypes = [pointer]
crypto.EVP_PKEY_decrypt.argtypes = [pointer, text, ctypes.POINTER(ctypes.c_size_t), text, ctypes.c_size_t]
crypto.EVP_PKEY_CTX_set_rsa_padding.argtypes = [pointer, integer]
crypto.EVP_PKEY_CTX_set_rsa_pss_saltlen.argtypes = [pointer, integer]
crypto.EVP_PKEY_CTX_set_rsa_oaep_md.argtypes = [pointer, pointer]
crypto.EVP_PKEY_CTX_set_rsa_mgf1_md.argtypes = [pointer, pointer]
crypto.EVP_PKEY_CTX_set0_rsa_oaep_label.argtypes = [pointer, pointer, integer]
crypto.CRYPTO_malloc.restype = pointer
crypto.CRYPTO_malloc.argtypes = [ctypes.c_size_t, text, integer]
crypto.OpenSSL_version_num.restype = ctypes.c_ulong
has_lattices = crypto.OpenSSL_version_num() >= WITH_LATTICES
if has_lattices:
    sizes = ctypes.POINTER(ctypes.c_size_t)
    crypto.EVP_PKEY_new_raw_public_key_ex.restype = pointer
    crypto.EVP_PKEY_new_raw_public_key_ex.argtypes = [pointer, text, text, text, ctypes.c_size_t]
    crypto.EVP_PKEY_encapsulate_init.argtypes = [pointer, pointer]
    crypto.EVP_PKEY_encapsulate.argtypes = [pointer, text, sizes, text, sizes]
    crypto.EVP_PKEY_decapsulate_init.argtypes = [pointer, pointer]
    crypto.EVP_PKEY_decapsulate.argtypes = [pointer, text, sizes, text, ctypes.c_size_t]
    crypto.EVP_DigestSignInit_ex.argtypes = [pointer, pointer, text, pointer, text, pointer, pointer]
    crypto.EVP_DigestVerifyInit_ex.argtypes = [pointer, pointer, text, pointer, text, pointer, pointer]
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


def der(tag, *parts):
    """A value in DER."""
    content = b"".join(parts)
    size = len(content)
    return bytes([tag]) + (bytes([size]) if size < 128 else bytes([0x81, size]) if size < 256 else bytes([0x82, size >> 8, size & 255])) + content


def curve_private(curve, private):
    """OpenSSL's key of a private one of NIST's curves, read as RFC 5915 writes it."""
    written = der(0x30, der(2, b"\1"), der(4, private), der(0xa0, CURVES[curve][2]))
    return crypto.d2i_AutoPrivateKey(None, ctypes.byref(text(written)), len(written))


def curve_public(curve, public):
    """OpenSSL's key of a public one, read as RFC 5480 writes it, or None when it refuses it."""
    written = der(0x30, der(0x30, bytes.fromhex("06072a8648ce3d0201"), CURVES[curve][2]), der(3, b"\0", public))
    return crypto.d2i_PUBKEY(None, ctypes.byref(text(written)), len(written))


def curve_public_key(curve, private):
    """The public key OpenSSL makes of a private one."""
    key = curve_private(curve, private)
    output = ctypes.create_string_buffer(1 + 2 * CURVES[curve][0])
    assert crypto.i2d_PublicKey(key, ctypes.byref(pointer(ctypes.addressof(output)))) == len(output)
    crypto.EVP_PKEY_free(key)
    return output.raw


def curve_agree(curve, private, public):
    """What two keys share, or refused when the public one is no point of the curve."""
    theirs = curve_public(curve, public)
    if not theirs:
        return "refused"
    mine = curve_private(curve, private)
    context, size = crypto.EVP_PKEY_CTX_new(mine, None), CURVES[curve][0]
    output, length = ctypes.create_string_buffer(size), ctypes.c_size_t(size)
    assert crypto.EVP_PKEY_derive_init(context) == 1 and crypto.EVP_PKEY_derive_set_peer(context, theirs) == 1
    assert crypto.EVP_PKEY_derive(context, output, ctypes.byref(length)) == 1 and length.value == size
    crypto.EVP_PKEY_CTX_free(context)
    crypto.EVP_PKEY_free(mine)
    crypto.EVP_PKEY_free(theirs)
    return output.raw


def curve_sign(curve, name, private, message):
    """A signature OpenSSL makes, in DER."""
    key, context = curve_private(curve, private), crypto.EVP_MD_CTX_new()
    output, length = ctypes.create_string_buffer(200), ctypes.c_size_t(200)
    assert crypto.EVP_DigestSignInit(context, None, crypto.EVP_get_digestbyname(name.replace("_", "-").encode()), None, key) == 1
    assert crypto.EVP_DigestSign(context, output, ctypes.byref(length), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return output.raw[:length.value]


def curve_verify(curve, name, public, message, signature):
    """Whether OpenSSL takes a signature in DER."""
    key, context = curve_public(curve, public), crypto.EVP_MD_CTX_new()
    assert crypto.EVP_DigestVerifyInit(context, None, crypto.EVP_get_digestbyname(name.replace("_", "-").encode()), None, key) == 1
    right = crypto.EVP_DigestVerify(context, signature, len(signature), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return "true" if right else "false"


def lattice_private(identifier, seed):
    """OpenSSL's key of ML-KEM or ML-DSA, read as RFC 9935 and RFC 9881 write its seed."""
    written = der(0x30, der(2, b"\0"), der(0x30, identifier), der(4, der(0x80, seed)))
    return crypto.d2i_AutoPrivateKey(None, ctypes.byref(text(written)), len(written))


def lattice_public_key(identifier, seed):
    """The public key OpenSSL makes of a seed."""
    key, length = lattice_private(identifier, seed), ctypes.c_size_t()
    assert crypto.EVP_PKEY_get_raw_public_key(key, None, ctypes.byref(length)) == 1
    output = ctypes.create_string_buffer(length.value)
    assert crypto.EVP_PKEY_get_raw_public_key(key, output, ctypes.byref(length)) == 1
    crypto.EVP_PKEY_free(key)
    return output.raw


def encapsulate(kind, public):
    """A ciphertext OpenSSL makes for a public key of ML-KEM, and its secret."""
    name, _, size = KEMS[kind]
    key = crypto.EVP_PKEY_new_raw_public_key_ex(None, name.encode(), None, public, len(public))
    context = crypto.EVP_PKEY_CTX_new(key, None)
    ciphertext, length = ctypes.create_string_buffer(size), ctypes.c_size_t(size)
    shared, shared_length = ctypes.create_string_buffer(32), ctypes.c_size_t(32)
    assert crypto.EVP_PKEY_encapsulate_init(context, None) == 1
    assert crypto.EVP_PKEY_encapsulate(context, ciphertext, ctypes.byref(length), shared, ctypes.byref(shared_length)) == 1
    crypto.EVP_PKEY_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return ciphertext.raw, shared.raw


def decapsulate(kind, seed, ciphertext):
    """The secret OpenSSL has for a ciphertext, a wrong one as well."""
    key = lattice_private(KEMS[kind][1], seed)
    context = crypto.EVP_PKEY_CTX_new(key, None)
    shared, length = ctypes.create_string_buffer(32), ctypes.c_size_t(32)
    assert crypto.EVP_PKEY_decapsulate_init(context, None) == 1
    assert crypto.EVP_PKEY_decapsulate(context, shared, ctypes.byref(length), ciphertext, len(ciphertext)) == 1
    crypto.EVP_PKEY_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return shared.raw


def context_setting(given):
    """OpenSSL's settings that give ML-DSA a context."""
    return (Setting * 2)(Setting(b"context-string", OCTET_STRING, given, len(given), 0), Setting())


def lattice_sign(kind, seed, message, given):
    """A signature of ML-DSA that OpenSSL makes, with a context."""
    key, context = lattice_private(LATTICE_SIGNATURES[kind][1], seed), crypto.EVP_MD_CTX_new()
    output, length = ctypes.create_string_buffer(5000), ctypes.c_size_t(5000)
    assert crypto.EVP_DigestSignInit_ex(context, None, None, None, None, key, context_setting(given)) == 1
    assert crypto.EVP_DigestSign(context, output, ctypes.byref(length), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return output.raw[:length.value]


def lattice_verify(kind, public, message, given, signature):
    """Whether OpenSSL takes a signature of ML-DSA."""
    key = crypto.EVP_PKEY_new_raw_public_key_ex(None, LATTICE_SIGNATURES[kind][0].encode(), None, public, len(public))
    context = crypto.EVP_MD_CTX_new()
    assert crypto.EVP_DigestVerifyInit_ex(context, None, None, None, None, key, context_setting(given)) == 1
    right = crypto.EVP_DigestVerify(context, signature, len(signature), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return "true" if right else "false"


def openssl(*arguments, given=b""):
    """What the command openssl writes."""
    return subprocess.run(["openssl", *arguments], input=given, capture_output=True, check=True).stdout


def rsa_keys(bits):
    """A new key of OpenSSL's as RFC 8017 writes it in DER: the private one and the public one."""
    private = openssl("genpkey", "-quiet", "-algorithm", "RSA", "-pkeyopt", f"rsa_keygen_bits:{bits}")
    return (openssl("rsa", "-traditional", "-outform", "DER", given=private),
            openssl("rsa", "-RSAPublicKey_out", "-outform", "DER", given=private))


def rsa_hash(name):
    """OpenSSL's hash of that name."""
    return crypto.EVP_get_digestbyname(name.replace("_", "-").encode())


def rsa_key(written, is_private):
    """OpenSSL's key of one in DER."""
    if is_private:
        return crypto.d2i_AutoPrivateKey(None, ctypes.byref(text(written)), len(written))
    return crypto.d2i_PublicKey(6, None, ctypes.byref(text(written)), len(written))  # EVP_PKEY_RSA


def rsa_signature(kind, name, private, message):
    """A signature OpenSSL makes, whose salt is as long as the hash in PSS."""
    key, context, settings = rsa_key(private, True), crypto.EVP_MD_CTX_new(), pointer()
    output, length = ctypes.create_string_buffer(1024), ctypes.c_size_t(1024)
    assert crypto.EVP_DigestSignInit(context, ctypes.byref(settings), rsa_hash(name), None, key) == 1
    if kind == "pss":
        assert crypto.EVP_PKEY_CTX_set_rsa_padding(settings, PSS) == 1
        assert crypto.EVP_PKEY_CTX_set_rsa_pss_saltlen(settings, SALT_AS_DIGEST) == 1
    assert crypto.EVP_DigestSign(context, output, ctypes.byref(length), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return output.raw[:length.value]


def rsa_verify(kind, name, public, message, signature):
    """Whether OpenSSL takes a signature."""
    key, context, settings = rsa_key(public, False), crypto.EVP_MD_CTX_new(), pointer()
    assert crypto.EVP_DigestVerifyInit(context, ctypes.byref(settings), rsa_hash(name), None, key) == 1
    if kind == "pss":
        assert crypto.EVP_PKEY_CTX_set_rsa_padding(settings, PSS) == 1
        assert crypto.EVP_PKEY_CTX_set_rsa_pss_saltlen(settings, SALT_AS_DIGEST) == 1
    right = crypto.EVP_DigestVerify(context, signature, len(signature), message, len(message)) == 1
    crypto.EVP_MD_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return "true" if right else "false"


def oaep(is_private, name, written, given, label):
    """What OpenSSL encrypts to a public key, or decrypts with a private one, or refused."""
    key = rsa_key(written, is_private)
    context = crypto.EVP_PKEY_CTX_new(key, None)
    begin, run = (crypto.EVP_PKEY_decrypt_init, crypto.EVP_PKEY_decrypt) if is_private else (crypto.EVP_PKEY_encrypt_init, crypto.EVP_PKEY_encrypt)
    assert begin(context) == 1 and crypto.EVP_PKEY_CTX_set_rsa_padding(context, OAEP) == 1
    assert crypto.EVP_PKEY_CTX_set_rsa_oaep_md(context, rsa_hash(name)) == 1 and crypto.EVP_PKEY_CTX_set_rsa_mgf1_md(context, rsa_hash(name)) == 1
    if label:
        held = crypto.CRYPTO_malloc(len(label), None, 0)  # which the context frees
        ctypes.memmove(held, label, len(label))
        assert crypto.EVP_PKEY_CTX_set0_rsa_oaep_label(context, held, len(label)) == 1
    output, length = ctypes.create_string_buffer(1024), ctypes.c_size_t(1024)
    done = run(context, output, ctypes.byref(length), given, len(given)) == 1
    crypto.EVP_PKEY_CTX_free(context)
    crypto.EVP_PKEY_free(key)
    return output.raw[:length.value] if done else "refused"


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
    for bits in RSA_BITS:
        private, public = rsa_keys(bits)
        for _ in range(max(1, count // 10)):  # which take both longer
            for kind in ("pss", "pkcs1"):
                name, message = choose.choice(SIGNED_WITH), some(1000)
                signature = rsa_signature(kind, name, private, message)
                yield words("verify", kind, name, public, message, signature), "true"
                changed = bytearray(signature)
                changed[choose.randrange(len(signature))] ^= 1 << choose.randrange(8)
                yield words("verify", kind, name, public, message, bytes(changed)), rsa_verify(kind, name, public, message, bytes(changed))
                # A signature of PKCS #1 v1.5 is the same each time, and one of PSS another.
                yield (words("sign", kind, name, private, message),
                       signature if kind == "pkcs1" else
                       lambda got, asked=(kind, name, public, message): rsa_verify(*asked, bytes.fromhex(got)) == "true")
            name, label = choose.choice(SIGNED_WITH), some(100)
            message = some(bits // 8 - 2 * hashlib.new(name).digest_size - 2)
            sealed = oaep(False, name, public, message, label)
            yield words("open", "oaep", name, private, sealed, label), message
            yield words("open", "oaep", name, private, sealed, label + b"x"), "refused"
            changed = bytearray(sealed)
            changed[choose.randrange(1, len(sealed))] ^= 1 << choose.randrange(8)
            yield words("open", "oaep", name, private, bytes(changed), label), oaep(True, name, private, bytes(changed), label)
            yield (words("seal", "oaep", name, public, message, label),
                   lambda got, asked=(name, private), want=message, label=label: oaep(True, *asked, bytes.fromhex(got), label) == want)
    for kind, options in FILES.items():
        for _ in range(max(1, count // 100)):
            private = openssl("genpkey", "-quiet", "-algorithm", "EC" if kind.startswith("P-") else kind, *options)
            public = openssl("pkey", "-pubout", given=private)
            yield words("rewrite", "private", private), private + public
            yield words("rewrite", "public", public), public
            if kind == "RSA" or kind.startswith("P-"):  # the older forms of OpenSSL's
                older = openssl("pkey", "-traditional", given=private)
                yield words("rewrite", "private", older), private + public
    if not has_lattices:
        missing.add("ML-KEM and ML-DSA, which this OpenSSL, older than 3.5, does not have")
    for kind in [name for name, *_ in [*KEMS.values(), *LATTICE_SIGNATURES.values()]] if has_lattices else []:
        for _ in range(max(1, count // 100)):
            private = openssl("genpkey", "-quiet", "-algorithm", kind)  # the seed and the long form with it
            public, seed_only = openssl("pkey", "-pubout", given=private), openssl("pkey", *SEED_ONLY, given=private)
            yield words("rewrite", "private", private), seed_only + public
            yield words("rewrite", "private", seed_only), seed_only + public
            yield words("rewrite", "public", public), public
    for _ in range(count if has_lattices else 0):
        for kind, (_, identifier, _) in KEMS.items():
            seed = choose.randbytes(64)
            public = lattice_public_key(identifier, seed)
            yield words("public", kind, seed), public
            ciphertext, shared = encapsulate(kind, public)
            yield words("open", kind, seed, ciphertext), shared
            changed = bytearray(ciphertext)
            changed[choose.randrange(len(ciphertext))] ^= 1 << choose.randrange(8)
            yield words("open", kind, seed, bytes(changed)), decapsulate(kind, seed, bytes(changed))
            # What is sealed here is another each time, so OpenSSL is asked what it opens to.
            yield (words("seal", kind, public),
                   lambda got, asked=(kind, seed): decapsulate(*asked, bytes.fromhex(got)[:-32]) == bytes.fromhex(got)[-32:])
        for kind, (_, identifier) in LATTICE_SIGNATURES.items():
            seed, message, context = choose.randbytes(32), some(1000), some(255)
            public = lattice_public_key(identifier, seed)
            yield words("public", kind, seed), public
            signature = lattice_sign(kind, seed, message, context)
            yield words("verify", kind, public, message, context, signature), "true"
            changed = bytearray(signature)
            changed[choose.randrange(len(signature))] ^= 1 << choose.randrange(8)
            yield words("verify", kind, public, message, context, bytes(changed)), lattice_verify(kind, public, message, context, bytes(changed))
            yield (words("sign", kind, seed, message, context),
                   lambda got, asked=(kind, public, message, context): lattice_verify(*asked, bytes.fromhex(got)) == "true")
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
        for curve, (size, order, _) in CURVES.items():
            edges = [1, 2, 3, order - 1, order - 2, order // 2, 2 ** (8 * size - 8)]
            mine, other = ((choose.choice(edges) if choose.randrange(8) == 0 else choose.randrange(1, order)).to_bytes(size, "big") for _ in range(2))
            public = curve_public_key(curve, other)
            yield words("public", curve, other), public
            yield words("agree", curve, mine, public), curve_agree(curve, mine, public)
            changed = bytearray(public)
            changed[choose.randrange(1, len(public))] ^= 1 << choose.randrange(8)
            yield words("agree", curve, mine, bytes(changed)), curve_agree(curve, mine, bytes(changed))
            name, message = choose.choice(SIGNED_WITH), some(1000)
            signature = curve_sign(curve, name, other, message)
            yield words("verify", curve, name, public, message, signature), "true"
            changed = bytearray(signature)
            changed[choose.randrange(len(signature))] ^= 1 << choose.randrange(8)
            yield words("verify", curve, name, public, message, bytes(changed)), curve_verify(curve, name, public, message, bytes(changed))
            # What is signed here is another each time, so OpenSSL is asked of the answer.
            yield (words("sign", curve, name, other, message),
                   lambda got, asked=(curve, name, public, message): curve_verify(*asked, bytes.fromhex(got)) == "true")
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
        if callable(want):
            want = got if want(got) else "what OpenSSL takes"
        want = want if isinstance(want, str) else want.hex() or "-"
        if got != want:
            wrong += 1
            print(f"wrong: {question[:300]}\n  got  {got[:200]}\n  want {want[:200]}")
    print(f"{len(asked)} answers compared, {wrong} wrong")
    sys.exit(1 if wrong else 0)


main()
