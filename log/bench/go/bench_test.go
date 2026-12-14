// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package logbench measures Go's slog on the rows _designs/log.md
// lists, each line written as JSON to a writer that discards it.
package logbench

import (
	"io"
	"log/slog"
	"testing"
	"time"
)

func logger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

func BenchmarkSlogNoField(b *testing.B) {
	l := logger()
	b.ReportAllocs()
	for b.Loop() {
		l.Info("request served")
	}
}

func BenchmarkSlogFiveFields(b *testing.B) {
	l := logger()
	b.ReportAllocs()
	for b.Loop() {
		l.Info("request served", slog.String("path", "/api/items"), slog.Int("status", 200), slog.Float64("ratio", 0.75), slog.Bool("cached", true), slog.Duration("took", 1500*time.Microsecond))
	}
}

func BenchmarkSlogContextFiveFields(b *testing.B) {
	l := logger().With(slog.String("service", "items"), slog.Int("pid", 4242), slog.Float64("version", 1.5), slog.Bool("primary", true), slog.String("region", "eu-west-1"))
	b.ReportAllocs()
	for b.Loop() {
		l.Info("request served")
	}
}

func BenchmarkSlogDisabledFiveFields(b *testing.B) {
	l := logger()
	b.ReportAllocs()
	for b.Loop() {
		l.Debug("request served", slog.String("path", "/api/items"), slog.Int("status", 200), slog.Float64("ratio", 0.75), slog.Bool("cached", true), slog.Duration("took", 1500*time.Microsecond))
	}
}
