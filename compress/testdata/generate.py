# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Writes the inputs the compress packages are tested on, and the
# streams and files Python's zlib and gzip write of them, which the
# readers must read. Run from this directory with a Python whose zlib is
# zlib's own: python3 generate.py.
#
# It is Python and not Snello, as x's programs are otherwise, because
# the streams must come from a DEFLATE other than x's own, or the tests
# would hold x/compress to itself: zlib, the reference, which Python
# reaches through its zlib module with all of zlib's options, raw
# streams, levels 0 to 9, the fixed and Huffman-only strategies and a
# preset dictionary. A Snello program reaches zlib only through C,
# which x's packages take no part of, and the gzip and pigz commands
# offer levels and gzip's framing alone.

import random
import zlib

WORDS = ("the of and to in is that for it as was with be by on not he this are or his "
         "from at which but have an they you were her she there been one all we their "
         "has would more if no when will so up out about into than them can only other "
         "new some could time these two may then do first any my now such like our over").split()


def text(size, seed):
    generator = random.Random(seed)
    out = []
    length = 0
    while length < size:
        word = generator.choice(WORDS)
        separator = "\n" if generator.random() < 0.08 else " "
        out.append(word + separator)
        length += len(word) + 1
    return "".join(out).encode()[:size]


def deflate(data, level, strategy=zlib.Z_DEFAULT_STRATEGY, dictionary=None):
    if dictionary is None:
        compressor = zlib.compressobj(level, zlib.DEFLATED, -15, 8, strategy)
    else:
        compressor = zlib.compressobj(level, zlib.DEFLATED, -15, 8, strategy, dictionary)
    return compressor.compress(data) + compressor.flush()


def write(name, data):
    with open(name, "wb") as f:
        f.write(data)


samples = {
    "text": text(100000, 1),
    "random": random.Random(2).randbytes(50000),
}

for name, data in samples.items():
    write(name + ".in", data)
    for level in (0, 1, 6, 9):
        write("%s-%d.deflate" % (name, level), deflate(data, level))
    write(name + "-huffman.deflate", deflate(data, 6, zlib.Z_HUFFMAN_ONLY))
    write(name + "-fixed.deflate", deflate(data, 6, zlib.Z_FIXED))

# A small stream, which the tests cut short and corrupt byte by byte,
# and zlib's verdict on each change: a byte of 1 where zlib refuses the
# stream with that byte's bits flipped by 0x01, 0x80 and 0xff in turn.
small = deflate(samples["text"][:2000], 6)
write("small-6.deflate", small)


def refuses(stream):
    decompressor = zlib.decompressobj(-15)
    try:
        decompressor.decompress(stream)
        decompressor.flush()
    except zlib.error:
        return True
    return not decompressor.eof


verdicts = bytearray()
for at in range(len(small)):
    for flip in (0x01, 0x80, 0xFF):
        changed = bytearray(small)
        changed[at] ^= flip
        verdicts.append(1 if refuses(bytes(changed)) else 0)
write("small-6.refused", bytes(verdicts))

# Zeros, which the tests make themselves, coded as matches of a distance
# of one that overlap what they copy.
write("zeros-6.deflate", deflate(bytes(70000), 6))

dictionary = samples["text"][:2000]
write("text-dict.deflate", deflate(samples["text"][2000:12000], 6, dictionary=dictionary))

# zlib streams, RFC 1950, at three levels and with a dictionary.
import gzip
import struct

text = samples["text"]
for level in (1, 6, 9):
    write("text-%d.zlib" % level, zlib.compress(text, level))
zcompressor = zlib.compressobj(6, zlib.DEFLATED, 15, 8, zlib.Z_DEFAULT_STRATEGY, dictionary)
write("text-dict.zlib", zcompressor.compress(text[2000:12000]) + zcompressor.flush())
write("text.adler32", struct.pack(">I", zlib.adler32(text)))

# gzip files, RFC 1952: Python's, with a name and a time; a member with
# every field of the header, a Latin-1 name, a comment, extra fields and
# the header's CRC; and a file of two members.
modified = 1700000000
with open("text.gz", "wb") as raw:
    with gzip.GzipFile(filename="text.in", mode="wb", compresslevel=6, fileobj=raw, mtime=modified) as member:
        member.write(text)

small = text[:2000]
flags = 0x02 | 0x04 | 0x08 | 0x10
extra = b"AB\x02\x00hi"
header = bytes([0x1F, 0x8B, 8, flags]) + struct.pack("<I", modified) + bytes([0, 3])
header += struct.pack("<H", len(extra)) + extra
header += "notes-é.txt".encode("latin-1") + b"\x00"
header += b"a comment\x00"
header += struct.pack("<H", zlib.crc32(header) & 0xFFFF)
trailer = struct.pack("<II", zlib.crc32(small), len(small))
write("fields.gz", header + deflate(small, 6) + trailer)

write("two.gz", gzip.compress(text[:5000], mtime=modified) + gzip.compress(text[5000:9000], mtime=modified))
