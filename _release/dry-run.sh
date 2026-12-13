#!/bin/sh
# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Does what the release workflow does on a tag, publishing nothing:
# every package checked and tested, then verify.sh proving that a
# program can require the tree as it stands at VERSION and build
# against it, and the release's notes written to stdout. VERSION is the
# newest in CHANGELOG.md when none is given; a version with no
# changelog file is refused, as the workflow refuses its tag.
#
#	sh _release/dry-run.sh
#	sh _release/dry-run.sh 0.1.0
set -eu

version=${1:-$(sed -n 's/^- \[\([^]]*\)\].*/\1/p' CHANGELOG.md | head -1)}
[ -n "$version" ] || { echo "_release/dry-run.sh: no version given and none in CHANGELOG.md: run make release-prepare first" >&2; exit 1; }
[ -f "changelogs/$version.md" ] || { echo "_release/dry-run.sh: changelogs/$version.md does not exist: run make release-prepare VERSION=$version first" >&2; exit 1; }

make check
make test
lock=$(sh _release/verify.sh "$version" | tail -1)
echo "_release/dry-run.sh: x $version is ready to tag; its notes:"
echo
sh _release/notes.sh "$version" "$lock"
