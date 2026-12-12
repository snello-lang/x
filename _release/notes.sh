#!/bin/sh
# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Writes a release's notes to stdout: its changelog file, then the
# Snello release it was checked with, which a program builds it with,
# since a pre-release of Snello compiles a module written for a later
# pre-release of the same version and only fails on what is missing;
# then how a module requires it and the line snello.lock records for
# it, which a program's lock file must hold, so that anyone can check
# what they fetched against what was released. The Snello release is
# the one SNELLO_VERSION names in .github/workflows/release.yml.
#
#	sh _release/notes.sh 0.1.0 "LOCK LINE"
set -eu

[ $# -eq 2 ] || { echo "usage: sh _release/notes.sh VERSION LOCK-LINE" >&2; exit 1; }
version=$1
lock=$2
snello=$(sed -n 's/^  SNELLO_VERSION: \([^ ]*\).*/\1/p' .github/workflows/release.yml)
[ -n "$snello" ] || { echo "_release/notes.sh: no SNELLO_VERSION in .github/workflows/release.yml" >&2; exit 1; }
sed '1d' "changelogs/$version.md"
cat <<NOTES

### Using it

Needs Snello $snello or later: it was checked with $snello.

\`\`\`sh
snello add x https://github.com/snello-lang/x $version
\`\`\`

A program's \`snello.lock\` records x $version as its commit and the hash of its files:

\`\`\`
$lock
\`\`\`
NOTES
