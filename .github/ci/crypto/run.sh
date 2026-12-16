#!/bin/sh
# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Checks x/crypto from outside, on Linux, with the snello SNELLO names:
#
#   run.sh compare    random questions, ASKED of each function, held to
#                     the answers of OpenSSL, Python and crypt; SEED
#                     repeats a run
#   run.sh memcheck   no branch and no address depends on a secret, under
#                     valgrind, in a release build
#   run.sh wiped      nothing of a key is left in the program's memory
#   run.sh timing     the time taken says nothing of a secret, on a quiet
#                     machine
#
# With no argument it runs the first three, as CI does.
set -eu

snello="${SNELLO:-snello}"
asked="${ASKED:-1000}"
programs=$(mktemp -d)
trap 'rm -rf "$programs"' EXIT
cd "$(dirname "$0")"

build() {
	"$snello" build -o "$programs/$1" "./$1"
}

compare() {
	build compare || return 1
	# shellcheck disable=SC2086 # SEED is one word or none
	python3 compare/compare.py "$programs/compare" "$asked" ${SEED:-}
}

# reported runs memcheck over $1 and holds how many places of the program
# it reports to $2: each is a branch on a secret or an address made of one.
# Its search for leaks is off, which would read all the memory the
# runtime reserves. What else it says is left out: crypto/secret's Do writes zeros
# below the stack pointer, where the secret was, which it reports as well.
reported() {
	status=0
	valgrind --quiet --leak-check=no "$programs/memcheck" "$1" >"$programs/out" 2>"$programs/report" || status=$?
	places=$(awk '
		/uninitialised value/ { wanted = 1; next }
		wanted { if (!seen[$3]++) count++; wanted = 0 }
		END { print count + 0 }
	' "$programs/report")
	if [ "$status" -ne 0 ] || [ "$places" -ne "$2" ]; then
		echo "FAIL memcheck $1: ended with $status, $places places reported, not $2"
		grep -A 3 'uninitialised value' "$programs/report" || true
		return 1
	fi
	echo "ok   memcheck $1: $places places reported"
}

memcheck() {
	build memcheck || return 1
	failed=0
	reported branch 1 || failed=1 # a branch on a secret, or the checks below say nothing
	reported hashes 0 || failed=1
	reported codes 0 || failed=1
	reported keys 0 || failed=1
	reported seal 0 || failed=1
	for cipher in chacha20poly1305 aes128gcm aes256gcm; do
		reported "open-$cipher" 1 || failed=1 # whether the message opens, which is the answer
	done
	return $failed
}

wiped() {
	build wiped || return 1
	failed=0
	"$programs/wiped" held key || failed=1
	for what in chacha20poly1305 aes128gcm aes256gcm hmac blake2b hashes hkdf pbkdf2 scrypt argon2; do
		"$programs/wiped" after "$what" || failed=1
	done
	return $failed
}

timing() {
	build timing || return 1
	"$programs/timing"
}

status=0
for check in ${*:-compare memcheck wiped}; do
	case $check in
	compare | memcheck | wiped | timing)
		echo "== $check"
		"$check" || status=1
		;;
	*)
		echo "usage: run.sh [compare|memcheck|wiped|timing]..."
		exit 2
		;;
	esac
done
exit $status
