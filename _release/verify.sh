#!/bin/sh
# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Proves that a program can require x at a version and build against
# it, the way a program outside this repository does: the grep of
# regexp/examples/grep, in a module of its own, runs snello add x URL
# VERSION, which fetches x at the tag vVERSION and records it in
# snello.lock, then is built and run, and what it prints is checked.
# Then it holds the release to what a build needs, snello.mod, LICENSE
# and the packages' Snello files, nothing else in the module cache's
# copy; and builds and runs every program of _examples against it, each
# printing what it prints against this checkout. It prints the lock's
# line for x, its commit and the hash of its files, for the release's
# notes.
#
# Without URL it proves the files the release would hold: the files of
# this checkout that git tracks or would track, in a repository of its
# own made for the run, tagged vVERSION; so a dry run checks the tree
# as it stands, commits or not. With URL, the release's own tag at
# that repository is fetched. The module cache is one made for the run
# and removed with the rest when it ends.
#
#	sh _release/verify.sh 0.1.0
#	sh _release/verify.sh 0.1.0 https://github.com/snello-lang/x
set -eu

SNELLO=${SNELLO:-snello}
root=$(git rev-parse --show-toplevel)
fail() {
    echo "_release/verify.sh: $*" >&2
    exit 1
}

[ $# -ge 1 ] && [ -n "$1" ] || fail "usage: sh _release/verify.sh VERSION [URL]"
version=$1
url=${2:-}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export SNELLO_MODCACHE="$work/modules"

if [ -z "$url" ]; then
    # The release's files: those git tracks or would track, ignored ones
    # left out, copied into a repository of their own and tagged.
    mkdir "$work/x"
    # One tar reads the whole list: xargs would split a long one across
    # several, each writing an archive of its own, and the tar reading
    # them stops at the first one's end.
    (cd "$(git rev-parse --show-toplevel)" && git ls-files --cached --others --exclude-standard -z | tar --null -cf - -T -) | tar -xf - -C "$work/x"
    (
        cd "$work/x"
        git init --quiet
        git add -A
        git -c user.name=release -c user.email=release@localhost commit --quiet -m "x $version"
        git -c user.name=release -c user.email=release@localhost tag -a "v$version" -m "x $version"
    )
    url="file://$work/x"
fi

# The program is the grep of regexp/examples/grep, in a module of its
# own that requires x by version, run on its notes; what it prints is
# held to what the system's grep prints for the same lines.
mkdir "$work/program"
cp "$(git rev-parse --show-toplevel)/regexp/examples/grep/main.snello" "$(git rev-parse --show-toplevel)/regexp/examples/grep/notes.txt" "$work/program/"
cd "$work/program"
printf 'module program\n\nsnello 0.1.0-beta.1\n' > snello.mod
"$SNELLO" add x "$url" "$version" >/dev/null || fail "snello add x $url $version failed"
printed=$("$SNELLO" run . '\d{4}-\d{2}-\d{2}' notes.txt) || fail "the grep that requires x $version did not build or run"
wanted=$(grep -E '[0-9]{4}-[0-9]{2}-[0-9]{2}' notes.txt)
[ "$printed" = "$wanted" ] || fail "the grep printed $printed, not $wanted"
grep -q "^require x $url $version\$" snello.mod || fail "snello.mod does not require x $url $version"
lock=$(grep " $version " snello.lock) || fail "snello.lock has no line for x $version"
echo "_release/verify.sh: the grep requires x $version from $url, builds and runs"

# What the release holds is what a build reads: snello.mod, LICENSE and
# the packages' Snello files, and no benchmark or example of their own.
tree=$(find "$SNELLO_MODCACHE" -type d -name tree | head -n 1)
[ -n "$tree" ] || fail "the module cache holds no copy of x"
extra=$(cd "$tree" && find . -type f ! -name '*.snello' ! -path ./snello.mod ! -path ./LICENSE)
[ -z "$extra" ] || fail "the release holds files a build does not read: $extra"
modules=$(cd "$tree" && find . -type f \( -path '*/bench/*' -o -path '*/examples/*' -o -path './_examples/*' -o -path '*/generate/*' -o -path '*/testdata/*' \))
[ -z "$modules" ] || fail "the release holds benchmarks, examples, generators or test data: $modules"
held=$(cd "$tree" && find . -type f | wc -l | tr -d ' ')
echo "_release/verify.sh: the release holds snello.mod, LICENSE and the packages' Snello files alone, $held files"

# Every program of _examples, built against the release as against this
# checkout, prints what its expected.txt holds.
cp -R "$root/_examples" "$work/examples"
cd "$work/examples"
grep -v '^require x ' snello.mod > snello.mod.release
mv snello.mod.release snello.mod
"$SNELLO" add x "$url" "$version" >/dev/null || fail "the examples cannot require x $url $version"
for dir in */; do
    name=${dir%/}
    printed=$("$SNELLO" run "./$name" 2>&1) || fail "_examples/$name does not build or run against x $version: $printed"
    [ "$printed" = "$(cat "$name/expected.txt")" ] || fail "_examples/$name printed, against x $version: $printed"
done
echo "_release/verify.sh: every program of _examples builds and runs against x $version"
echo "$lock"
