// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package htmlbench measures Go's html package on the rows
// _designs/html.md lists; Go has no form that appends to a buffer, so
// the Append rows are x/html's alone.
package htmlbench

import (
	"html"
	"strings"
	"testing"
)

const markup = "<p class=\"note\">Tom & Jerry's \"chase\" isn't <em>over</em>; 3 < 4 > 2.</p>\n"
const prose = "The quick brown fox jumps over the lazy dog, and the dog sleeps on.\n"
const escaped = "caf&eacute; &amp; cr&#232;me &lt;b&gt; &copy 2026 &#x263A; &rarr; done\n"

var sink string

func BenchmarkEscapeMarkup(b *testing.B) {
	page := strings.Repeat(markup, 16)
	b.ReportAllocs()
	for b.Loop() {
		sink = html.EscapeString(page)
	}
}

func BenchmarkEscapeProse(b *testing.B) {
	page := strings.Repeat(prose, 16)
	b.ReportAllocs()
	for b.Loop() {
		sink = html.EscapeString(page)
	}
}

func BenchmarkUnescapeReferences(b *testing.B) {
	page := strings.Repeat(escaped, 16)
	html.UnescapeString("&amp;") // the tables Go builds at the first unescape, outside the rows
	b.ReportAllocs()
	for b.Loop() {
		sink = html.UnescapeString(page)
	}
}

func BenchmarkUnescapeProse(b *testing.B) {
	page := strings.Repeat(prose, 16)
	b.ReportAllocs()
	for b.Loop() {
		sink = html.UnescapeString(page)
	}
}
