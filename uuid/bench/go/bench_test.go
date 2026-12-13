// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package uuidbench measures Google's uuid package on the rows of
// x/uuid's README; it has no form that appends to a buffer, so the
// AppendText row is x/uuid's alone.
package uuidbench

import (
	"testing"

	"github.com/google/uuid"
)

const text = "919108f7-52d1-4320-9bac-f847db4148a8"
const urn = "urn:uuid:919108f7-52d1-4320-9bac-f847db4148a8"

var (
	sinkUUID   uuid.UUID
	sinkString string
)

func BenchmarkNewRandom(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sinkUUID, _ = uuid.NewRandom()
	}
}

func BenchmarkNewV7(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sinkUUID, _ = uuid.NewV7()
	}
}

// The pool rows turn on the package's pool of random bytes, read 16
// UUIDs ahead, which its documentation says may improve throughput and
// may be a bad fit for security-sensitive programs; it is off by
// default, and turned off again after each row.
func BenchmarkNewRandomPool(b *testing.B) {
	uuid.EnableRandPool()
	b.Cleanup(uuid.DisableRandPool)
	b.ReportAllocs()
	for b.Loop() {
		sinkUUID, _ = uuid.NewRandom()
	}
}

func BenchmarkNewV7Pool(b *testing.B) {
	uuid.EnableRandPool()
	b.Cleanup(uuid.DisableRandPool)
	b.ReportAllocs()
	for b.Loop() {
		sinkUUID, _ = uuid.NewV7()
	}
}

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sinkUUID, _ = uuid.Parse(text)
	}
}

func BenchmarkParseURN(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sinkUUID, _ = uuid.Parse(urn)
	}
}

func BenchmarkString(b *testing.B) {
	id := uuid.MustParse(text)
	b.ReportAllocs()
	for b.Loop() {
		sinkString = id.String()
	}
}
