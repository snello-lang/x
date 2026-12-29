// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package bench measures Go's standard library on the same rows. With
// -tags purego it runs the library's own code, with none of the
// processor's instructions.
package bench

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/rand"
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

// sealing measures AES-GCM under a key of keySize bytes.
func sealing(b *testing.B, keySize, length int) {
	block, err := aes.NewCipher(make([]byte, keySize))
	if err != nil {
		b.Fatal(err)
	}

	sealer, err := cipher.NewGCM(block)
	if err != nil {
		b.Fatal(err)
	}

	nonce, message, output := make([]byte, sealer.NonceSize()), make([]byte, length), []byte{}
	b.ReportAllocs()
	for b.Loop() {
		output = sealer.Seal(output[:0], nonce, message, nonce)
	}
}

func BenchmarkSealAES128GCMShort(b *testing.B) { sealing(b, 16, short) }

func BenchmarkSealAES128GCMLong(b *testing.B) { sealing(b, 16, long) }

func BenchmarkSealAES256GCMShort(b *testing.B) { sealing(b, 32, short) }

func BenchmarkSealAES256GCMLong(b *testing.B) { sealing(b, 32, long) }

// opening measures opening what AES-GCM sealed under a key of keySize
// bytes.
func opening(b *testing.B, keySize, length int) {
	block, err := aes.NewCipher(make([]byte, keySize))
	if err != nil {
		b.Fatal(err)
	}

	sealer, err := cipher.NewGCM(block)
	if err != nil {
		b.Fatal(err)
	}

	nonce, output := make([]byte, sealer.NonceSize()), []byte{}
	sealed := sealer.Seal(nil, nonce, make([]byte, length), nonce)
	b.ReportAllocs()
	for b.Loop() {
		output, err = sealer.Open(output[:0], nonce, sealed, nonce)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOpenAES128GCMShort(b *testing.B) { opening(b, 16, short) }

func BenchmarkOpenAES128GCMLong(b *testing.B) { opening(b, 16, long) }

func BenchmarkOpenAES256GCMShort(b *testing.B) { opening(b, 32, short) }

func BenchmarkOpenAES256GCMLong(b *testing.B) { opening(b, 32, long) }

func BenchmarkX25519Generate(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		key, _ := ecdh.X25519().GenerateKey(rand.Reader)
		_ = key.PublicKey()
	}
}

func BenchmarkX25519Agree(b *testing.B) {
	mine, _ := ecdh.X25519().GenerateKey(rand.Reader)
	other, _ := ecdh.X25519().GenerateKey(rand.Reader)
	theirs := other.PublicKey()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = mine.ECDH(theirs)
	}
}

func BenchmarkEd25519Generate(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_, _, _ = ed25519.GenerateKey(rand.Reader)
	}
}

func BenchmarkEd25519Sign(b *testing.B) {
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		message[0] = ed25519.Sign(key, message)[0]
	}
}

func BenchmarkEd25519Verify(b *testing.B) {
	public, key, _ := ed25519.GenerateKey(rand.Reader)
	message := make([]byte, short)
	signature := ed25519.Sign(key, message)
	b.ReportAllocs()
	for b.Loop() {
		_ = ed25519.Verify(public, message, signature)
	}
}
