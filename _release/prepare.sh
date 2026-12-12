#!/bin/sh
# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Prepares a release in the working tree, for the pull request a
# maintainer opens: the release's changelog into a file of its own,
# changelogs/VERSION.md, from the commits since the last release
# through changelog.sh, and a line for it at the top of the index,
# CHANGELOG.md. A module has no version written in it: its version is
# the tag a program requires it at, so the changelog is all a release
# prepares. It refuses a version that is not Semantic Versioning's
# MAJOR.MINOR.PATCH, with a pre-release after a hyphen allowed,
# 0.1.0-alpha.1, one that is tagged already, here or at origin, and one
# that has a changelog file or an index line already; it commits
# nothing and pushes nothing, writes nothing when a step fails, and
# ends by saying what the maintainer does next.
#
#	sh _release/prepare.sh 0.1.0
set -eu

index=CHANGELOG.md
logs=changelogs

fail() {
    echo "_release/prepare.sh: $*" >&2
    exit 1
}

[ $# -eq 1 ] && [ -n "$1" ] || fail "usage: sh _release/prepare.sh MAJOR.MINOR.PATCH, or MAJOR.MINOR.PATCH-PRERELEASE"
version=$1
echo "$version" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*)?$' || fail "$version is not MAJOR.MINOR.PATCH, each number in decimal with no leading zero, with a pre-release after a hyphen at most, 0.1.0-alpha.1"
git fetch --tags --quiet origin 2>/dev/null || echo "_release/prepare.sh: could not fetch the tags of origin; the tags known here are checked" >&2
if git rev-parse -q --verify "refs/tags/v$version" >/dev/null; then
    fail "v$version is tagged already: a version is never reused"
fi
log=$logs/$version.md
[ ! -e "$log" ] || fail "$log exists already"
if grep -q "^- \[$version\]" "$index"; then
    fail "$index lists $version already"
fi

mkdir -p "$logs"
VERSION="$version" sh _release/changelog.sh > "$log" || { rm -f "$log"; rmdir "$logs" 2>/dev/null; fail "could not write $log"; }
line="- [$version]($log) - $(sed -n '1s/^## \[.*\] - //p' "$log")"
if grep -q '^- \[' "$index"; then
    LINE="$line" awk '!done && /^- \[/ { print ENVIRON["LINE"]; done = 1 } { print }' "$index" > "$index.new"
else
    { cat "$index"; printf '%s\n' "$line"; } > "$index.new"
fi
grep -q "^- \[$version\]" "$index.new" || { rm -f "$index.new" "$log"; fail "could not write the line into $index"; }
mv "$index.new" "$index"

echo "_release/prepare.sh: the changelog of $version written into $log and its line into $index"
echo "next: read $log and keep what reads well; open the pull request, chore(release): prepare $version;"
echo "after its merge and a dry run: git tag -a v$version -m 'x $version' && git push origin v$version"
