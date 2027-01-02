// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package bench measures Go's standard library on the same rows. With
// -tags purego it runs the library's own code, with none of the
// processor's instructions.
package bench

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/md5"
	"crypto/mldsa"
	"crypto/mlkem"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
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

func BenchmarkP256Generate(b *testing.B) {
	generate(b, ecdh.P256())
}

func BenchmarkP256Agree(b *testing.B) {
	agree(b, ecdh.P256())
}

func BenchmarkP256Sign(b *testing.B) {
	sign(b, elliptic.P256(), func(message []byte) []byte {
		hash := sha256.Sum256(message)
		return hash[:]
	})
}

func BenchmarkP256Verify(b *testing.B) {
	verify(b, elliptic.P256(), func(message []byte) []byte {
		hash := sha256.Sum256(message)
		return hash[:]
	})
}

func BenchmarkP384Generate(b *testing.B) {
	generate(b, ecdh.P384())
}

func BenchmarkP384Agree(b *testing.B) {
	agree(b, ecdh.P384())
}

func BenchmarkP384Sign(b *testing.B) {
	sign(b, elliptic.P384(), func(message []byte) []byte {
		hash := sha512.Sum384(message)
		return hash[:]
	})
}

func BenchmarkP384Verify(b *testing.B) {
	verify(b, elliptic.P384(), func(message []byte) []byte {
		hash := sha512.Sum384(message)
		return hash[:]
	})
}

func BenchmarkP521Generate(b *testing.B) {
	generate(b, ecdh.P521())
}

func BenchmarkP521Agree(b *testing.B) {
	agree(b, ecdh.P521())
}

func BenchmarkP521Sign(b *testing.B) {
	sign(b, elliptic.P521(), func(message []byte) []byte {
		hash := sha512.Sum512(message)
		return hash[:]
	})
}

func BenchmarkP521Verify(b *testing.B) {
	verify(b, elliptic.P521(), func(message []byte) []byte {
		hash := sha512.Sum512(message)
		return hash[:]
	})
}

func BenchmarkRSA2048SignPSS(b *testing.B) {
	signPSS(b, 2048)
}

func BenchmarkRSA2048VerifyPSS(b *testing.B) {
	verifyPSS(b, 2048)
}

func BenchmarkRSA2048SignPKCS1(b *testing.B) {
	signPKCS1(b, 2048)
}

func BenchmarkRSA2048VerifyPKCS1(b *testing.B) {
	verifyPKCS1(b, 2048)
}

func BenchmarkRSA2048Encrypt(b *testing.B) {
	encryptRSA(b, 2048)
}

func BenchmarkRSA2048Decrypt(b *testing.B) {
	decryptRSA(b, 2048)
}

func BenchmarkRSA2048Generate(b *testing.B) {
	generateRSA(b, 2048)
}

func BenchmarkRSA3072SignPSS(b *testing.B) {
	signPSS(b, 3072)
}

func BenchmarkRSA3072VerifyPSS(b *testing.B) {
	verifyPSS(b, 3072)
}

func BenchmarkRSA3072Encrypt(b *testing.B) {
	encryptRSA(b, 3072)
}

func BenchmarkRSA3072Decrypt(b *testing.B) {
	decryptRSA(b, 3072)
}

func BenchmarkRSA3072Generate(b *testing.B) {
	generateRSA(b, 3072)
}

func BenchmarkRSA4096SignPSS(b *testing.B) {
	signPSS(b, 4096)
}

func BenchmarkRSA4096VerifyPSS(b *testing.B) {
	verifyPSS(b, 4096)
}

func BenchmarkRSA4096Encrypt(b *testing.B) {
	encryptRSA(b, 4096)
}

func BenchmarkRSA4096Decrypt(b *testing.B) {
	decryptRSA(b, 4096)
}

func BenchmarkRSA4096Generate(b *testing.B) {
	generateRSA(b, 4096)
}

func BenchmarkMLKEM768Generate(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		key, _ := mlkem.GenerateKey768()
		_ = key.EncapsulationKey()
	}
}

func BenchmarkMLKEM768Encapsulate(b *testing.B) {
	key, _ := mlkem.GenerateKey768()
	bytes := key.EncapsulationKey().Bytes()
	b.ReportAllocs()
	for b.Loop() {
		public, _ := mlkem.NewEncapsulationKey768(bytes)
		_, _ = public.Encapsulate()
	}
}

func BenchmarkMLKEM768Decapsulate(b *testing.B) {
	key, _ := mlkem.GenerateKey768()
	_, ciphertext := key.EncapsulationKey().Encapsulate()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = key.Decapsulate(ciphertext)
	}
}

func BenchmarkMLKEM1024Generate(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		key, _ := mlkem.GenerateKey1024()
		_ = key.EncapsulationKey()
	}
}

func BenchmarkMLKEM1024Encapsulate(b *testing.B) {
	key, _ := mlkem.GenerateKey1024()
	bytes := key.EncapsulationKey().Bytes()
	b.ReportAllocs()
	for b.Loop() {
		public, _ := mlkem.NewEncapsulationKey1024(bytes)
		_, _ = public.Encapsulate()
	}
}

func BenchmarkMLKEM1024Decapsulate(b *testing.B) {
	key, _ := mlkem.GenerateKey1024()
	_, ciphertext := key.EncapsulationKey().Encapsulate()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = key.Decapsulate(ciphertext)
	}
}

func BenchmarkMLDSA44Generate(b *testing.B) {
	generateMLDSA(b, mldsa.MLDSA44())
}

func BenchmarkMLDSA44Sign(b *testing.B) {
	signMLDSA(b, mldsa.MLDSA44())
}

func BenchmarkMLDSA44Verify(b *testing.B) {
	verifyMLDSA(b, mldsa.MLDSA44())
}

func BenchmarkMLDSA65Generate(b *testing.B) {
	generateMLDSA(b, mldsa.MLDSA65())
}

func BenchmarkMLDSA65Sign(b *testing.B) {
	signMLDSA(b, mldsa.MLDSA65())
}

func BenchmarkMLDSA65Verify(b *testing.B) {
	verifyMLDSA(b, mldsa.MLDSA65())
}

func BenchmarkMLDSA87Generate(b *testing.B) {
	generateMLDSA(b, mldsa.MLDSA87())
}

func BenchmarkMLDSA87Sign(b *testing.B) {
	signMLDSA(b, mldsa.MLDSA87())
}

func BenchmarkMLDSA87Verify(b *testing.B) {
	verifyMLDSA(b, mldsa.MLDSA87())
}

func BenchmarkKeysReadRSA(b *testing.B) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	readKey(b, key)
}

func BenchmarkKeysReadP256(b *testing.B) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	readKey(b, key)
}

func BenchmarkKeysReadEd25519(b *testing.B) {
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	readKey(b, key)
}

func BenchmarkKeysReadMLDSA65(b *testing.B) {
	key, _ := mldsa.GenerateKey(mldsa.MLDSA65())
	readKey(b, key)
}

func BenchmarkKeysWriteRSA(b *testing.B) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	writeKey(b, key)
}

func BenchmarkKeysWriteEd25519(b *testing.B) {
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	writeKey(b, key)
}

// generate measures making a key and its public key.
func generate(b *testing.B, curve ecdh.Curve) {
	b.ReportAllocs()
	for b.Loop() {
		key, _ := curve.GenerateKey(rand.Reader)
		_ = key.PublicKey()
	}
}

// agree measures an agreement.
func agree(b *testing.B, curve ecdh.Curve) {
	mine, _ := curve.GenerateKey(rand.Reader)
	other, _ := curve.GenerateKey(rand.Reader)
	theirs := other.PublicKey()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = mine.ECDH(theirs)
	}
}

// sign measures a signature of a short message, hashed and in DER.
func sign(b *testing.B, curve elliptic.Curve, hash func([]byte) []byte) {
	key, _ := ecdsa.GenerateKey(curve, rand.Reader)
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		signature, _ := ecdsa.SignASN1(rand.Reader, key, hash(message))
		message[0] = signature[8]
	}
}

// verify measures the check of a short message's signature, read from DER.
func verify(b *testing.B, curve elliptic.Curve, hash func([]byte) []byte) {
	key, _ := ecdsa.GenerateKey(curve, rand.Reader)
	message := make([]byte, short)
	signature, _ := ecdsa.SignASN1(rand.Reader, key, hash(message))
	b.ReportAllocs()
	for b.Loop() {
		_ = ecdsa.VerifyASN1(&key.PublicKey, hash(message), signature)
	}
}

// salted is the salt of x/crypto's signatures, as long as the hash.
var salted = &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash}

// signPSS measures a signature by RSASSA-PSS of a short message.
func signPSS(b *testing.B, bits int) {
	key, _ := rsa.GenerateKey(rand.Reader, bits)
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		hash := sha256.Sum256(message)
		signature, _ := rsa.SignPSS(rand.Reader, key, crypto.SHA256, hash[:], salted)
		message[0] = signature[8]
	}
}

// verifyPSS measures the check of one.
func verifyPSS(b *testing.B, bits int) {
	key, _ := rsa.GenerateKey(rand.Reader, bits)
	message := make([]byte, short)
	hash := sha256.Sum256(message)
	signature, _ := rsa.SignPSS(rand.Reader, key, crypto.SHA256, hash[:], salted)
	b.ReportAllocs()
	for b.Loop() {
		hash := sha256.Sum256(message)
		_ = rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, hash[:], signature, salted)
	}
}

// signPKCS1 measures a signature by RSASSA-PKCS1-v1_5 of a short message.
func signPKCS1(b *testing.B, bits int) {
	key, _ := rsa.GenerateKey(rand.Reader, bits)
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		hash := sha256.Sum256(message)
		signature, _ := rsa.SignPKCS1v15(nil, key, crypto.SHA256, hash[:])
		message[0] = signature[8]
	}
}

// verifyPKCS1 measures the check of one.
func verifyPKCS1(b *testing.B, bits int) {
	key, _ := rsa.GenerateKey(rand.Reader, bits)
	message := make([]byte, short)
	hash := sha256.Sum256(message)
	signature, _ := rsa.SignPKCS1v15(nil, key, crypto.SHA256, hash[:])
	b.ReportAllocs()
	for b.Loop() {
		hash := sha256.Sum256(message)
		_ = rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, hash[:], signature)
	}
}

// encryptRSA measures encrypting a key by RSAES-OAEP.
func encryptRSA(b *testing.B, bits int) {
	key, _ := rsa.GenerateKey(rand.Reader, bits)
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		sealed, _ := rsa.EncryptOAEP(sha256.New(), rand.Reader, &key.PublicKey, message, nil)
		message[0] = sealed[8]
	}
}

// decryptRSA measures decrypting one.
func decryptRSA(b *testing.B, bits int) {
	key, _ := rsa.GenerateKey(rand.Reader, bits)
	sealed, _ := rsa.EncryptOAEP(sha256.New(), rand.Reader, &key.PublicKey, make([]byte, short), nil)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = rsa.DecryptOAEP(sha256.New(), nil, key, sealed, nil)
	}
}

// generateRSA measures making a key, which takes another time for each.
func generateRSA(b *testing.B, bits int) {
	b.ReportAllocs()
	for b.Loop() {
		_, _ = rsa.GenerateKey(rand.Reader, bits)
	}
}

// generateMLDSA measures making a key of ML-DSA and its public key.
func generateMLDSA(b *testing.B, parameters mldsa.Parameters) {
	b.ReportAllocs()
	for b.Loop() {
		key, _ := mldsa.GenerateKey(parameters)
		_ = key.PublicKey()
	}
}

// signMLDSA measures a signature of a short message. Each takes as many
// tries as it happens to, so the row is the mean of those of many messages.
func signMLDSA(b *testing.B, parameters mldsa.Parameters) {
	key, _ := mldsa.GenerateKey(parameters)
	message := make([]byte, short)
	b.ReportAllocs()
	for b.Loop() {
		signature, _ := key.Sign(rand.Reader, message, nil)
		message[0] = signature[8]
	}
}

// verifyMLDSA measures the check of one, with a public key that was just
// received, and so is read.
func verifyMLDSA(b *testing.B, parameters mldsa.Parameters) {
	key, _ := mldsa.GenerateKey(parameters)
	message := make([]byte, short)
	signature, _ := key.Sign(rand.Reader, message, nil)
	bytes := key.PublicKey().Bytes()
	b.ReportAllocs()
	for b.Loop() {
		public, _ := mldsa.NewPublicKey(parameters, bytes)
		if mldsa.Verify(public, message, signature, nil) != nil {
			b.Fatal("refused")
		}
	}
}

// readKey measures reading a private key from PEM.
func readKey(b *testing.B, key any) {
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	text := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	b.ReportAllocs()
	for b.Loop() {
		block, _ := pem.Decode(text)
		_, _ = x509.ParsePKCS8PrivateKey(block.Bytes)
	}
}

// writeKey measures writing one.
func writeKey(b *testing.B, key any) {
	b.ReportAllocs()
	for b.Loop() {
		der, _ := x509.MarshalPKCS8PrivateKey(key)
		_ = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	}
}
