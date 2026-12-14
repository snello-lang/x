// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package compressbench measures Go's compress packages on the rows
// _designs/compress.md lists.
package compressbench

import (
	"bytes"
	"compress/flate"
	"os"
	"testing"
)

const readSize = 32768

func BenchmarkInflate(b *testing.B) {
	stream, err := os.ReadFile("../../testdata/text-6.deflate")
	if err != nil {
		b.Fatal(err)
	}

	out := make([]byte, readSize)
	b.ReportAllocs()
	for b.Loop() {
		z := flate.NewReader(bytes.NewReader(stream))
		for {
			n, err := z.Read(out)
			if n == 0 || err != nil {
				break
			}
		}
	}
}

func BenchmarkDeflate1(b *testing.B) { deflateText(b, 1) }
func BenchmarkDeflate6(b *testing.B) { deflateText(b, 6) }
func BenchmarkDeflate9(b *testing.B) { deflateText(b, 9) }

func deflateText(b *testing.B, level int) {
	text, err := os.ReadFile("../../testdata/text.in")
	if err != nil {
		b.Fatal(err)
	}

	var out bytes.Buffer
	out.Grow(len(text))
	b.ReportAllocs()
	for b.Loop() {
		out.Reset()
		z, _ := flate.NewWriter(&out, level)
		z.Write(text)
		z.Close()
	}
}
