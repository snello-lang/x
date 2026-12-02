// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The rules every commit message is held to, those of commitlint's
// config-conventional, which .github/workflows/commitlint.yml applies.
// Dependabot's commits are let through: their subject is a Conventional
// Commit, ci(deps): bump ..., and their body lists links longer than a
// body's lines may be, which no one writes by hand.
export default {
  extends: ["@commitlint/config-conventional"],
  ignores: [(message) => message.includes("Signed-off-by: dependabot[bot]")],
};
