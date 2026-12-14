// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package tomlbench measures Go's BurntSushi/toml on the rows of
// _designs/toml.md, over the same document.
package tomlbench

import (
	"bytes"
	"strconv"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

const servers = 1000

type Server struct {
	Name    string    `toml:"name"`
	IP      string    `toml:"ip"`
	Port    int       `toml:"port"`
	Enabled bool      `toml:"enabled"`
	Weight  float64   `toml:"weight"`
	Tags    []string  `toml:"tags"`
	Created time.Time `toml:"created"`
}

type Owner struct {
	Name  string `toml:"name"`
	Email string `toml:"email"`
}

type Config struct {
	Title   string   `toml:"title"`
	Owner   Owner    `toml:"owner"`
	Servers []Server `toml:"servers"`
}

func document() string {
	out := "title = \"Fleet\"\n\n[owner]\nname = \"Ada Lovelace\"\nemail = \"ada@example.com\"\n"
	for i := 0; i < servers; i++ {
		enabled := "false"
		if i%2 == 0 {
			enabled = "true"
		}
		minute := strconv.Itoa(i % 60)
		if i%60 < 10 {
			minute = "0" + minute
		}
		out += "\n[[servers]]\nname = \"server-" + strconv.Itoa(i) + "\"\nip = \"10.0." + strconv.Itoa(i/256) + "." + strconv.Itoa(i%256) + "\"\nport = " + strconv.Itoa(8000+i) + "\nenabled = " + enabled + "\nweight = " + strconv.Itoa(i%10) + ".5\ntags = [\"web\", \"zone-" + strconv.Itoa(i%3) + "\"]\ncreated = 2026-12-13T09:" + minute + ":00Z\n"
	}
	return out
}

func BenchmarkUnmarshal(b *testing.B) {
	text := document()
	b.ReportAllocs()
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		var config Config
		if _, err := toml.Decode(text, &config); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUnmarshalTree(b *testing.B) {
	text := document()
	b.ReportAllocs()
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		var tree map[string]any
		if _, err := toml.Decode(text, &tree); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarshal(b *testing.B) {
	var config Config
	if _, err := toml.Decode(document(), &config); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		var out bytes.Buffer
		if err := toml.NewEncoder(&out).Encode(config); err != nil {
			b.Fatal(err)
		}
	}
}
