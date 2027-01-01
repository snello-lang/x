#!/bin/sh
# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Fetches the test vectors that x/crypto's tests read and the repository
# does not hold, some 26 MB, into the directory given: the files that
# vectors.sha256 names, Wycheproof's and those of NIST's ACVP, each at the
# commit pinned here and checked by its SHA-256. A file that is there and
# right is not fetched again. Run it by make crypto-vectors.
#
#	sh .github/ci/crypto/vectors.sh DIRECTORY
set -eu

wycheproof=https://raw.githubusercontent.com/C2SP/wycheproof/cb2308fa39a7451e03405ef4796d62dc9924d82d/testvectors_v1
acvp=https://raw.githubusercontent.com/usnistgov/ACVP-Server/c719d09ba78c58c8a2083f0967c23fafb2e088bc/gen-val/json-files

sums="$(cd "$(dirname "$0")" && pwd)/vectors.sha256"
directory="$1"
mkdir -p "$directory/wycheproof" "$directory/acvp"
cd "$directory"

# right LINE says whether the file of a line of vectors.sha256 is the one.
right() {
	echo "$1" | shasum -a 256 -c - >/dev/null 2>&1
}

while read -r sum file; do
	line="$sum  $file"
	if [ -f "$file" ] && right "$line"; then
		continue
	fi

	name="$(basename "$file" .json)"
	case "$file" in
	wycheproof/*) url="$wycheproof/$name.json" ;;
	*) url="$acvp/$name/internalProjection.json" ;;
	esac

	curl -fsSL --retry 3 -o "$file" "$url"
	if ! right "$line"; then
		echo "$file is not the file pinned: $url" >&2
		exit 1
	fi
done <"$sums"

echo "the vectors of x/crypto are in $directory"
