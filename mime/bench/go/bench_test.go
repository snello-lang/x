// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package mimebench measures Go's mime packages on the rows
// _designs/mime.md lists.
package mimebench

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"strconv"
	"testing"
)

const boundary = "bench-boundary-7MA4YWxkTrZu0gW"

const fileSize = 65536

var mediaTypes = []string{
	"text/html; charset=utf-8",
	`form-data; name="upload"; filename="report.pdf"`,
	"application/x-stuff; title*=us-ascii'en-us'This%20is%20%2A%2A%2Afun%2A%2A%2A",
}

func BenchmarkParseMediaType(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for _, s := range mediaTypes {
			_, _, _ = mime.ParseMediaType(s)
		}
	}
}

func BenchmarkReadForm(b *testing.B) {
	body := form()
	b.ReportAllocs()
	for b.Loop() {
		r := multipart.NewReader(bytes.NewReader(body), boundary)
		f, err := r.ReadForm(1 << 24)
		if err != nil {
			b.Fatal(err)
		}
		f.RemoveAll()
	}
}

func BenchmarkParts(b *testing.B) {
	body := form()
	out := make([]byte, 32768)
	b.ReportAllocs()
	for b.Loop() {
		r := multipart.NewReader(bytes.NewReader(body), boundary)
		for {
			p, err := r.NextPart()
			if err == io.EOF {
				break
			}
			for {
				n, _ := p.Read(out)
				if n == 0 {
					break
				}
			}
		}
	}
}

func form() []byte {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	w.SetBoundary(boundary)
	for i := 0; i < 10; i++ {
		w.WriteField("field"+strconv.Itoa(i), "a value of some forty bytes, field text")
	}
	file := make([]byte, fileSize)
	for i := range file {
		file[i] = byte(i * 31 % 251)
	}
	for i := 0; i < 3; i++ {
		part, _ := w.CreateFormFile("file"+strconv.Itoa(i), "file"+strconv.Itoa(i)+".bin")
		part.Write(file)
	}
	w.Close()
	return body.Bytes()
}
