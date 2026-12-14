// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package yamlbench measures Go's gopkg.in/yaml.v3 on the rows of
// _designs/yaml.md, over the same document.
package yamlbench

import (
	"strconv"
	"testing"

	"gopkg.in/yaml.v3"
)

const servers = 1000

type Server struct {
	Name    string   `yaml:"name"`
	IP      string   `yaml:"ip"`
	Port    int      `yaml:"port"`
	Enabled bool     `yaml:"enabled"`
	Weight  float64  `yaml:"weight"`
	Tags    []string `yaml:"tags"`
}

type Owner struct {
	Name  string `yaml:"name"`
	Email string `yaml:"email"`
}

type Config struct {
	Title   string   `yaml:"title"`
	Owner   Owner    `yaml:"owner"`
	Servers []Server `yaml:"servers"`
}

func document() string {
	out := "title: Fleet\nowner:\n  name: Ada Lovelace\n  email: ada@example.com\nservers:\n"
	for i := 0; i < servers; i++ {
		enabled := "false"
		if i%2 == 0 {
			enabled = "true"
		}
		out += "  - name: server-" + strconv.Itoa(i) + "\n    ip: 10.0." + strconv.Itoa(i/256) + "." + strconv.Itoa(i%256) + "\n    port: " + strconv.Itoa(8000+i) + "\n    enabled: " + enabled + "\n    weight: " + strconv.Itoa(i%10) + ".5\n    tags: [web, zone-" + strconv.Itoa(i%3) + "]\n"
	}
	return out
}

func BenchmarkUnmarshal(b *testing.B) {
	text := []byte(document())
	b.ReportAllocs()
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		var config Config
		if err := yaml.Unmarshal(text, &config); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUnmarshalTree(b *testing.B) {
	text := []byte(document())
	b.ReportAllocs()
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		var tree yaml.Node
		if err := yaml.Unmarshal(text, &tree); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarshal(b *testing.B) {
	var config Config
	if err := yaml.Unmarshal([]byte(document()), &config); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := yaml.Marshal(&config); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarshalTree(b *testing.B) {
	var tree yaml.Node
	if err := yaml.Unmarshal([]byte(document()), &tree); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := yaml.Marshal(&tree); err != nil {
			b.Fatal(err)
		}
	}
}
