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
#                     valgrind, in a release build: on x86-64 by the
#                     instructions valgrind has of the processor's, which
#                     are not SHA's, and on arm64 by those the package
#                     uses on Linux and then without them
#   run.sh wiped      nothing of a key is left in the program's memory
#   run.sh timing     the time taken says nothing of a secret, on a quiet
#                     machine
#
# With no argument it runs the first three, as CI does.
set -eu

snello="${SNELLO:-snello}"
asked="${ASKED:-1000}"
loaded="" # what is loaded before memcheck, to show it or hide from it the processor's instructions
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

# reported runs memcheck over $1 and lists the places of the program it
# reports, a line for each with the function it is in: a branch on a
# secret or an address made of one. Its search for leaks is off, which
# would read all the memory the runtime reserves. What else it says is
# left out: crypto/secret's Do writes zeros below the stack pointer, where
# the secret was, which it reports as well.
reported() {
	: >"$programs/places"
	if ! LD_PRELOAD="$loaded" valgrind --quiet --leak-check=no "$programs/memcheck" "$1" >"$programs/out" 2>"$programs/report"; then
		echo "the program did not end as it should under $(valgrind --version):"
		grep -v 'Invalid write\|below stack pointer' "$programs/report" | tail -n 15
		return 1
	fi
	awk '
		/uninitialised value/ { wanted = 1; next }
		wanted { if (!seen[$3]++) print $3, $4; wanted = 0 }
	' "$programs/report" >"$programs/places"
}

# says prints whether the check $1 is as it must be, which $2, true or
# false, tells.
says() {
	if [ "$2" = true ]; then
		echo "ok   memcheck $1: $3"
		return 0
	fi
	echo "FAIL memcheck $1: $3"
	grep -A 3 'uninitialised value' "$programs/report" || true
	return 1
}

# silent holds $1 to have no place reported.
silent() {
	right=false
	if reported "$1" && [ ! -s "$programs/places" ]; then right=true; fi
	says "$1" $right "$(grep -c . "$programs/places" || true) places, of 0"
}

# answered holds $1 to have the one branch there may be, on whether the tag
# was right: once where decrypt asks it, and once more in what called it,
# where the compiler did not make the two one function.
answered() {
	right=false
	if reported "$1" && [ -s "$programs/places" ] &&
		awk '$2 !~ /(_decrypt|_OpenWithNonce)$/ || seen[$2]++ { exit 1 }' "$programs/places"; then
		right=true
	fi
	says "$1" $right "asked in $(awk '{ sub(/.*_/, "", $2); printf "%s%s", comma, $2; comma = ", " }' "$programs/places"), once each"
}

memcheck() {
	build memcheck || return 1
	if [ "$(uname -m)" != aarch64 ]; then
		memchecked
		return
	fi
	failed=0
	echo "-- by the processor's instructions"
	memcheck_with shown "aes true carryless true sha256 true sha512 true sha3 true" || failed=1
	echo "-- without the processor's instructions"
	memcheck_with hidden none || failed=1
	return $failed
}

# memcheck_with runs memchecked with the library $1 loaded, held to have
# the program find, under valgrind, the instructions $2 says.
memcheck_with() {
	"${CC:-clang}" -shared -fPIC -o "$programs/$1.so" "$1/$1.c" -ldl || return 1
	loaded="$programs/$1.so"
	found=$(LD_PRELOAD="$loaded" valgrind --quiet --leak-check=no "$programs/memcheck" instructions) || return 1
	if [ "$found" != "$2" ]; then
		echo "FAIL memcheck: the program finds $found, and not $2"
		return 1
	fi
	memchecked
}

# memchecked runs each part of memcheck once.
memchecked() {
	wrong=0
	right=false # a branch on a secret has to be found, or the checks below say nothing
	if reported branch && [ "$(grep -c . "$programs/places")" -eq 1 ]; then right=true; fi
	says branch $right "the branch on a secret that is there to be found" || wrong=1
	for what in hashes codes keys seal; do
		silent "$what" || wrong=1
	done
	for cipher in chacha20poly1305 aes128gcm aes256gcm; do
		answered "open-$cipher" || wrong=1
	done
	return $wrong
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
