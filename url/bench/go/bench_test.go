// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package urlbench measures Go's net/url on the rows of _designs/url.md.
package urlbench

import (
	"net/url"
	"testing"
)

var urls = []string{
	"https://example.com/",
	"https://api.example.com/v1/items/42?expand=owner&fields=name,price",
	"http://ada:secret@db.internal:5432/app?sslmode=disable",
	"https://example.com/search?q=snello+language&page=2#results",
	"http://[2001:db8::1]:8080/metrics",
	"/static/css/site.css?v=7",
}

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for _, s := range urls {
			_, _ = url.Parse(s)
		}
	}
}

func BenchmarkString(b *testing.B) {
	parsed := []*url.URL{}
	for _, s := range urls {
		u, _ := url.Parse(s)
		parsed = append(parsed, u)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, u := range parsed {
			_ = u.String()
		}
	}
}

func BenchmarkQuery(b *testing.B) {
	u, _ := url.Parse("https://example.com/search?q=snello+language&page=2&tag=a&tag=b&sort=price")
	b.ReportAllocs()
	for b.Loop() {
		_ = u.Query()
	}
}
