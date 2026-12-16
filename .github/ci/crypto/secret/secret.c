// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "secret.snello.h"
#include <valgrind/memcheck.h>

uint64_t snm_secret_Hide(uint64_t word) {
    (void)VALGRIND_MAKE_MEM_UNDEFINED(&word, sizeof word);
    return word;
}

uint64_t snm_secret_Show(uint64_t word) {
    (void)VALGRIND_MAKE_MEM_DEFINED(&word, sizeof word);
    return word;
}
