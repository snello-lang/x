// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package logbench

import (
	"io"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

// zerologger writes JSON to a writer that discards it, every line with
// a timestamp, as x/log's and slog's lines have one.
func zerologger() zerolog.Logger {
	return zerolog.New(io.Discard).Level(zerolog.InfoLevel).With().Timestamp().Logger()
}

func BenchmarkZerologNoField(b *testing.B) {
	l := zerologger()
	b.ReportAllocs()
	for b.Loop() {
		l.Info().Msg("request served")
	}
}

func BenchmarkZerologFiveFields(b *testing.B) {
	l := zerologger()
	b.ReportAllocs()
	for b.Loop() {
		l.Info().Str("path", "/api/items").Int("status", 200).Float64("ratio", 0.75).Bool("cached", true).Dur("took", 1500*time.Microsecond).Msg("request served")
	}
}

func BenchmarkZerologContextFiveFields(b *testing.B) {
	l := zerologger().With().Str("service", "items").Int("pid", 4242).Float64("version", 1.5).Bool("primary", true).Str("region", "eu-west-1").Logger()
	b.ReportAllocs()
	for b.Loop() {
		l.Info().Msg("request served")
	}
}

func BenchmarkZerologDisabledFiveFields(b *testing.B) {
	l := zerologger()
	b.ReportAllocs()
	for b.Loop() {
		l.Debug().Str("path", "/api/items").Int("status", 200).Float64("ratio", 0.75).Bool("cached", true).Dur("took", 1500*time.Microsecond).Msg("request served")
	}
}
