// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package csvbench measures Go's encoding/csv on the rows
// _designs/csv.md lists, over the same text; encoding/csv maps no
// struct, so the Decode and Encode rows convert each field by hand, as
// a Go program without a library does.
package csvbench

import (
	"bytes"
	"encoding/csv"
	"io"
	"strconv"
	"testing"
)

const records = 10_000
const header = "id,name,email,city,amount,active,note,created\n"

type Person struct {
	ID      int
	Name    string
	Email   string
	City    string
	Amount  float64
	Active  bool
	Note    string
	Created string
}

func city(i int) string {
	switch i % 4 {
	case 0:
		return `"London, UK"`
	case 1:
		return "Lagos"
	case 2:
		return "Paris"
	}
	return "Tokyo"
}

func text() []byte {
	out := []byte(header)
	for i := 0; i < records; i++ {
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, ",Name "...)
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, ",user"...)
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, "@example.com,"...)
		out = append(out, city(i)...)
		out = append(out, ',')
		out = strconv.AppendInt(out, int64(i*7%10000), 10)
		out = append(out, ".25,"...)
		if i%2 == 0 {
			out = append(out, "true,"...)
		} else {
			out = append(out, "false,"...)
		}
		if i%5 == 0 {
			out = append(out, `"said ""hi""",`...)
		} else {
			out = append(out, "plain note,"...)
		}
		out = append(out, "2026-12-13\n"...)
	}
	return out
}

func people() []Person {
	cities := []string{"London, UK", "Lagos", "Paris", "Tokyo"}
	all := make([]Person, 0, records)
	for i := 0; i < records; i++ {
		note := "plain note"
		if i%5 == 0 {
			note = `said "hi"`
		}
		all = append(all, Person{ID: i, Name: "Name " + strconv.Itoa(i), Email: "user" + strconv.Itoa(i) + "@example.com",
			City: cities[i%4], Amount: float64(i*7%10000) + 0.25, Active: i%2 == 0, Note: note, Created: "2026-12-13"})
	}
	return all
}

func BenchmarkSize(b *testing.B) {
	b.Logf("bytes %d", len(text()))
	for b.Loop() {
	}
}

func BenchmarkRead(b *testing.B) {
	data := text()
	b.ReportAllocs()
	for b.Loop() {
		r := csv.NewReader(bytes.NewReader(data))
		total := 0
		for {
			record, err := r.Read()
			if err != nil {
				break
			}
			total += len(record[1])
		}
		_ = total
	}
}

func BenchmarkReadReuse(b *testing.B) {
	data := text()
	b.ReportAllocs()
	for b.Loop() {
		r := csv.NewReader(bytes.NewReader(data))
		r.ReuseRecord = true
		total := 0
		for {
			record, err := r.Read()
			if err != nil {
				break
			}
			total += len(record[1])
		}
		_ = total
	}
}

// trickled gives chunk bytes a read at most, as a socket does.
type trickled struct {
	data  []byte
	chunk int
}

func (t *trickled) Read(buf []byte) (int, error) {
	if len(t.data) == 0 {
		return 0, io.EOF
	}
	n := copy(buf[:min(len(buf), t.chunk)], t.data)
	t.data = t.data[n:]
	return n, nil
}

func BenchmarkReadSmallReads(b *testing.B) {
	data := text()
	b.ReportAllocs()
	for b.Loop() {
		r := csv.NewReader(&trickled{data: data, chunk: 1500})
		r.ReuseRecord = true
		total := 0
		for {
			record, err := r.Read()
			if err != nil {
				break
			}
			total += len(record[1])
		}
		_ = total
	}
}

func BenchmarkReadAll(b *testing.B) {
	data := text()
	b.ReportAllocs()
	for b.Loop() {
		r := csv.NewReader(bytes.NewReader(data))
		_, _ = r.ReadAll()
	}
}

func BenchmarkDecode(b *testing.B) {
	data := text()
	b.ReportAllocs()
	for b.Loop() {
		r := csv.NewReader(bytes.NewReader(data))
		r.ReuseRecord = true
		if _, err := r.Read(); err != nil { // the header
			b.Fatal(err)
		}
		for {
			f, err := r.Read()
			if err != nil {
				break
			}
			id, _ := strconv.Atoi(f[0])
			amount, _ := strconv.ParseFloat(f[4], 64)
			active, _ := strconv.ParseBool(f[5])
			p := Person{ID: id, Name: f[1], Email: f[2], City: f[3], Amount: amount, Active: active, Note: f[6], Created: f[7]}
			_ = p
		}
	}
}

func BenchmarkWrite(b *testing.B) {
	all := people()
	rows := make([][]string, 0, len(all))
	for _, p := range all {
		rows = append(rows, []string{strconv.Itoa(p.ID), p.Name, p.Email, p.City, strconv.FormatFloat(p.Amount, 'g', -1, 64), strconv.FormatBool(p.Active), p.Note, p.Created})
	}
	b.ReportAllocs()
	for b.Loop() {
		w := csv.NewWriter(io.Discard)
		for _, row := range rows {
			_ = w.Write(row)
		}
		w.Flush()
	}
}

func BenchmarkEncode(b *testing.B) {
	all := people()
	b.ReportAllocs()
	for b.Loop() {
		w := csv.NewWriter(io.Discard)
		_ = w.Write([]string{"id", "name", "email", "city", "amount", "active", "note", "created"})
		row := make([]string, 8)
		for _, p := range all {
			row[0] = strconv.Itoa(p.ID)
			row[1], row[2], row[3] = p.Name, p.Email, p.City
			row[4] = strconv.FormatFloat(p.Amount, 'g', -1, 64)
			row[5] = strconv.FormatBool(p.Active)
			row[6], row[7] = p.Note, p.Created
			_ = w.Write(row)
		}
		w.Flush()
	}
}
