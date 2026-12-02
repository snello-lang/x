// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package regexpbench measures Go's regexp on the rows x/regexp is
// measured on, the text read from the file REGEXP_CORPUS names.
package regexpbench

import (
	"os"
	"regexp"
	"testing"
)

func corpus(b *testing.B) string {
	data, err := os.ReadFile(os.Getenv("REGEXP_CORPUS"))
	if err != nil {
		b.Fatal(err)
	}
	return string(data)
}

func findAll(b *testing.B, pattern string) {
	text := corpus(b)
	re := regexp.MustCompile(pattern)
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for b.Loop() {
		_ = len(re.FindAllStringIndex(text, -1))
	}
}

func matchOnce(b *testing.B, pattern string) {
	text := corpus(b)
	re := regexp.MustCompile(pattern)
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for b.Loop() {
		_ = re.MatchString(text)
	}
}

func BenchmarkLiteral(b *testing.B)        { findAll(b, `Sherlock Holmes`) }
func BenchmarkLiteralNoMatch(b *testing.B) { matchOnce(b, `Sherlock Holmesx`) }
func BenchmarkCaseless(b *testing.B)       { findAll(b, `(?i)sherlock holmes`) }
func BenchmarkAlternation(b *testing.B)    { findAll(b, `Sherlock|Holmes|example`) }
func BenchmarkSuffixWord(b *testing.B)     { findAll(b, `[a-zA-Z]+ing`) }
func BenchmarkEmail(b *testing.B)          { findAll(b, `\w+@\w+\.com`) }
func BenchmarkUnicode(b *testing.B)        { findAll(b, `\p{Greek}+`) }
func BenchmarkLineStart(b *testing.B)      { findAll(b, `(?m)^the`) }
func BenchmarkHard(b *testing.B)           { matchOnce(b, `[a-q][^u-z]{13}x`) }
func BenchmarkDates(b *testing.B) {
	text := corpus(b)
	re := regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for b.Loop() {
		_ = len(re.FindAllStringSubmatchIndex(text, -1))
	}
}
func BenchmarkReplace(b *testing.B) {
	text := corpus(b)
	re := regexp.MustCompile(`\d+`)
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for b.Loop() {
		_ = re.ReplaceAllString(text, "#")
	}
}
func BenchmarkCompile(b *testing.B) {
	for b.Loop() {
		_ = regexp.MustCompile(`(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})T\w+`)
	}
}

func BenchmarkCapturePairs(b *testing.B) {
	text := corpus(b)
	re := regexp.MustCompile(`(\w+)\s(\w+)`)
	for b.Loop() {
		_ = len(re.FindAllStringSubmatchIndex(text, -1))
	}
}

func BenchmarkLongCapture(b *testing.B) {
	text := corpus(b)
	re := regexp.MustCompile(`(?s)^(.*)$`)
	for b.Loop() {
		_ = re.FindStringSubmatchIndex(text)
	}
}

func BenchmarkShortCaptures(b *testing.B) {
	re := regexp.MustCompile(`(\w+)@(\w+)\.(\w+)`)
	for b.Loop() {
		_ = re.FindStringSubmatchIndex("contact: someone@example.com today")
	}
}

func BenchmarkShortMatch(b *testing.B) {
	re := regexp.MustCompile(`(\w+)@(\w+)\.(\w+)`)
	for b.Loop() {
		_ = re.MatchString("contact: someone@example.com today")
	}
}

func BenchmarkShortFind(b *testing.B) {
	re := regexp.MustCompile(`(\w+)@(\w+)\.(\w+)`)
	for b.Loop() {
		_ = re.FindStringIndex("contact: someone@example.com today")
	}
}
