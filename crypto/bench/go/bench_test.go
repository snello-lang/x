// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package bench measures Go's standard library on the same rows. With
// -tags purego it runs the library's own code, with none of the
// processor's instructions for SHA-2, as x/crypto does.
package bench

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"testing"
)

const (
	short      = 32
	long       = 8192
	iterations = 4096
)

func BenchmarkSHA256Short(b *testing.B) {
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = sha256.Sum256(message)[0]
	}
}

func BenchmarkSHA256Long(b *testing.B) {
	message := make([]byte, long)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = sha256.Sum256(message)[0]
	}
}

func BenchmarkSHA512Short(b *testing.B) {
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = sha512.Sum512(message)[0]
	}
}

func BenchmarkSHA512Long(b *testing.B) {
	message := make([]byte, long)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = sha512.Sum512(message)[0]
	}
}

func BenchmarkHMACSHA256(b *testing.B) {
	key, message := make([]byte, short), make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		mac := hmac.New(sha256.New, key)
		mac.Write(message)
		message[0] = mac.Sum(nil)[0]
	}
}

func BenchmarkPBKDF2SHA256(b *testing.B) {
	password := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		key, err := pbkdf2.Key(sha256.New, string(password), []byte("salt and salt and"), iterations, short)
		if err != nil {
			b.Fatal(err)
		}

		password[0] = key[0]
	}
}

func BenchmarkMD5Long(b *testing.B) {
	message := make([]byte, long)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = md5.Sum(message)[0]
	}
}

func BenchmarkSHA1Long(b *testing.B) {
	message := make([]byte, long)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = sha1.Sum(message)[0]
	}
}

func BenchmarkSHA3Long(b *testing.B) {
	message := make([]byte, long)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = sha3.Sum256(message)[0]
	}
}
