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
# reports, a line for each with the function it is in, what it is, a branch on
# a secret or an address made of one, and the function that called it. Its search for leaks is off, which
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
		/uninitialised value/ { wanted = /Conditional jump or move/ ? "branch" : "address"; next }
		wanted { at = $3; name = $4; what = wanted; wanted = ""; held = 1; next }
		held { caller = $2 == "by" ? $4 : "-"; if (!seen[at, caller]++) print at, name, what, caller; held = 0 }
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

# answered holds $1 to have no branches but those there may be, on what it
# answers: whether the tag was right, say, or whether an agreement made a
# secret. Each is asked where the answer is made and once more in what
# called that, in functions whose names are as $2 says, an expression of
# awk's. $3 is how many may be in one function, and $4 in all, 2 if it is
# not given. An address made of a secret is never one of them. What is in the
# functions that $5 names is counted apart where one of $2 calls them: they
# copy what was answered by its length, or count what they draw. $6 and $7
# are how many branches and addresses may be in one of them for each that
# calls it, any number if they are not given.
answered() {
	right=false
	if reported "$1" && [ -s "$programs/places" ] &&
		awk -v names="$2" -v most="$3" -v all="${4:-2}" -v copying="${5:-^$}" \
			-v branches="${6:-1000}" -v addresses="${7:-1000}" '
			$2 ~ copying && $4 ~ names {
				if (!copied[$1, $3, $4]++ && ++copies[$2, $3, $4] > ($3 == "branch" ? branches : addresses)) exit 1
				next
			}
			$3 != "branch" || $2 !~ names { exit 1 }
			!counted[$1]++ && (++seen[$2] > most || ++places > all) { exit 1 }' "$programs/places"; then
		right=true
	fi
	says "$1" $right "asked in $(awk '{ sub(/.*_/, "", $2); printf "%s%s", comma, $2; comma = ", " }' "$programs/places"), of ${4:-2} places at most"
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
	for what in hashes codes keys seal sign x25519 scalars files-write; do
		silent "$what" || wrong=1
	done
	for cipher in chacha20poly1305 aes128gcm aes256gcm; do
		answered "open-$cipher" '(_decrypt|_OpenWithNonce)$' 1 || wrong=1
	done
	answered agree '(_ecdh_X25519_Agree|^sn__shareSecret)$' 2 || wrong=1
	# Writing a point asks whether it is the neutral one: twice for each curve.
	answered points '_nistec_Point_.*_WriteX?$' 1 6 || wrong=1
	# Signing asks whether the key and the number used once are in range, and
	# whether either number of the signature is 0, and what calls it asks for
	# the answer again: 13 places for each curve, 9 of them in the function
	# that signing is compiled into. The arithmetic is in functions of its
	# own, which are not among these.
	answered ecdsa '_ecdsa_(scalarOf|publicPoint|ReadPrivateKey)_|_ecdsa_PrivateKey_.*_signed_|^sn__signCurve_|_nistec_Point_.*_WriteX?$' 9 39 || wrong=1
	# RSA asks whether the numbers of a key belong together as it is read, and
	# whether the power was taken without a fault. Decrypting asks whether the
	# padding is right, and then how long what was in it is, by which it is
	# copied.
	answered rsa-read '_rsa_(readPrivate|ReadPrivateKey)$|^sn__main$' 1 || wrong=1
	answered rsa-sign '_rsa_(readPrivate|ReadPrivateKey|PrivateKey_(raise|Sign.*))$|^sn__signRSA$' 2 4 || wrong=1
	answered rsa-decrypt '_rsa_(readPrivate|ReadPrivateKey|unpadOAEP_.*|PrivateKey_(raise|Decrypt_.*))$|^sn__decryptRSA$' 4 9 '^(sn_alloc|mem(cpy|move|set)|sn__tell)$' || wrong=1
	# ML-KEM and ML-DSA draw a matrix from a part of the public key, and ask
	# of each number whether it is below the modulus. ML-KEM draws two at a
	# time, and a question may be compiled into two places.
	answered mlkem '_mlkem_sampleUniform$' 4 4 || wrong=1
	# Of its secrets ML-DSA asks, as FIPS 204 has it, which halves of bytes
	# are drawn and which thrown away, which tells nothing of those drawn.
	# They are counted, so what is asked is the count, and where it is
	# written to. What calls what is as the compiler puts one function into
	# another, which is not the same on both processors.
	answered mldsa-read '_mldsa_(sampleUniform|(makeKey|ReadPrivateKey)_.*)$' 2 2 '_mldsa_sampleSecret$' 2 1 || wrong=1
	# Signing asks whether the answer, the low part and what the public key
	# leaves out are too large, and of the hints, which are in the signature,
	# where they are, whether there are too many, and that once more where it
	# is answered: 6 places for each set. The challenge is in the signature
	# as well.
	answered mldsa-sign '_mldsa_(sampleUniform|(makeKey|ReadPrivateKey|expandedKey_try)_.*)$|^sn__signLattice_' 6 20 '_mldsa_sample(Secret|Challenge)$' 2 1 || wrong=1
	# A file's base64 is asked where it has a dash, white space and padding,
	# and whether it is right.
	answered files-read '_keys_(isSpace|decode|readContents|readPEM|ReadPrivateKeyPEM)$|^sn__readFiles$' 4 6 || wrong=1
	return $wrong
}

wiped() {
	build wiped || return 1
	failed=0
	for what in key ed25519 rsa mlkem mldsa files; do
		"$programs/wiped" held "$what" || failed=1
	done
	for what in x25519 ed25519 p256 ecdsa rsa mlkem mldsa files chacha20poly1305 aes128gcm aes256gcm hmac blake2b hashes hkdf pbkdf2 scrypt argon2; do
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
