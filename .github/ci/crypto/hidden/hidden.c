// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Loaded before a program on Linux on arm64, it hides the processor's
// cryptographic instructions: it answers the program's question of what
// the processor has with those left out, so that the code for a processor
// without them runs on one that has them.

#define _GNU_SOURCE
#include <dlfcn.h>
#include <sys/auxv.h>

unsigned long getauxval(unsigned long kind) {
    unsigned long (*real)(unsigned long) = (unsigned long (*)(unsigned long))dlsym(RTLD_NEXT, "getauxval");
    unsigned long hidden = HWCAP_AES | HWCAP_PMULL | HWCAP_SHA1 | HWCAP_SHA2 | HWCAP_SHA3 | HWCAP_SHA512;
    return kind == AT_HWCAP ? real(kind) & ~hidden : real(kind);
}
