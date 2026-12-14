// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package xmlbench measures Go's encoding/xml on the rows of
// _designs/xml.md, over the same document.
package xmlbench

import (
	"bytes"
	"encoding/xml"
	"io"
	"strconv"
	"testing"
)

const people = 10_000

type Person struct {
	XMLName xml.Name `xml:"person"`
	ID      int      `xml:"id,attr"`
	Active  bool     `xml:"active,attr"`
	Name    string   `xml:"name"`
	Email   string   `xml:"email"`
	City    string   `xml:"city"`
	Note    string   `xml:"note"`
}

func persons() []Person {
	all := make([]Person, 0, people)
	cities := []string{"London & Kent", "Lagos", "Paris", "Tokyo"}
	for i := 0; i < people; i++ {
		note := "plain note"
		if i%5 == 0 {
			note = "said \u201chi\u201d"
		}
		all = append(all, Person{ID: i, Active: i%2 == 0, Name: "Name " + strconv.Itoa(i), Email: "user" + strconv.Itoa(i) + "@example.com", City: cities[i%4], Note: note})
	}
	return all
}

func document() []byte {
	out := []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<people xmlns=\"urn:example:people\">\n")
	for i := 0; i < people; i++ {
		out = append(out, "  <person id=\""...)
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, "\" active=\""...)
		if i%2 == 0 {
			out = append(out, "true"...)
		} else {
			out = append(out, "false"...)
		}
		out = append(out, "\">\n    <name>Name "...)
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, "</name>\n    <email>user"...)
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, "@example.com</email>\n    <city>"...)
		switch i % 4 {
		case 0:
			out = append(out, "London &amp; Kent"...)
		case 1:
			out = append(out, "Lagos"...)
		case 2:
			out = append(out, "Paris"...)
		default:
			out = append(out, "Tokyo"...)
		}
		out = append(out, "</city>\n    <note>"...)
		if i%5 == 0 {
			out = append(out, "said &#x201C;hi&#x201D;"...)
		} else {
			out = append(out, "plain note"...)
		}
		out = append(out, "</note>\n  </person>\n"...)
	}
	out = append(out, "</people>\n"...)
	return out
}

// chunked gives at most chunk bytes a read, as a socket does.
type chunked struct {
	data  []byte
	chunk int
}

func (c *chunked) Read(p []byte) (int, error) {
	if len(c.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p[:min(len(p), c.chunk)], c.data)
	c.data = c.data[n:]
	return n, nil
}

func BenchmarkToken(b *testing.B) {
	data := document()
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		d := xml.NewDecoder(bytes.NewReader(data))
		total := 0
		for {
			token, err := d.Token()
			if err != nil {
				break
			}
			if start, ok := token.(xml.StartElement); ok {
				total += len(start.Name.Local)
			}
		}
		_ = total
	}
}

func BenchmarkTokenSmallReads(b *testing.B) {
	data := document()
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		d := xml.NewDecoder(&chunked{data: data, chunk: 1500})
		total := 0
		for {
			token, err := d.Token()
			if err != nil {
				break
			}
			if start, ok := token.(xml.StartElement); ok {
				total += len(start.Name.Local)
			}
		}
		_ = total
	}
}

func BenchmarkDecode(b *testing.B) {
	data := document()
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		d := xml.NewDecoder(bytes.NewReader(data))
		total := 0
		for {
			token, err := d.Token()
			if err != nil {
				break
			}
			if start, ok := token.(xml.StartElement); ok && start.Name.Local == "person" {
				var p Person
				if err := d.DecodeElement(&p, &start); err != nil {
					break
				}
				total += p.ID
			}
		}
		_ = total
	}
}

func BenchmarkEncode(b *testing.B) {
	all := persons()
	b.ReportAllocs()
	for b.Loop() {
		e := xml.NewEncoder(io.Discard)
		root := xml.StartElement{Name: xml.Name{Space: "urn:example:people", Local: "people"}}
		_ = e.EncodeToken(root)
		for i := range all {
			_ = e.Encode(&all[i])
		}
		_ = e.EncodeToken(root.End())
		_ = e.Flush()
	}
}

func BenchmarkCopy(b *testing.B) {
	data := document()
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		d := xml.NewDecoder(bytes.NewReader(data))
		e := xml.NewEncoder(io.Discard)
		for {
			token, err := d.Token()
			if err != nil {
				break
			}
			_ = e.EncodeToken(token)
		}
		_ = e.Flush()
	}
}
