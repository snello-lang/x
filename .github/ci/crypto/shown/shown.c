// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Loaded before a program under valgrind on Linux on arm64, it shows the
// program the instructions for SHA-512 and SHA-3, which Snello asks for
// together: valgrind runs them, and yet leaves them out of what it says the
// processor has.

#define _GNU_SOURCE
#include <dlfcn.h>
#include <sys/auxv.h>

unsigned long getauxval(unsigned long kind) {
    unsigned long (*real)(unsigned long) = (unsigned long (*)(unsigned long))dlsym(RTLD_NEXT, "getauxval");
    return kind == AT_HWCAP ? real(kind) | HWCAP_SHA512 | HWCAP_SHA3 : real(kind);
}
