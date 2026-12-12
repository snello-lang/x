// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The Silesia harness for Go's compress/flate, the twin of the Snello
// one beside it: the same files, levels and runs, the same lines.
//
//	go run . /path/to/silesia dickens,mozilla 1,6,9 3
package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	dir := os.Args[1]
	names := strings.Split(os.Args[2], ",")
	runs, _ := strconv.Atoi(os.Args[4])
	var files [][]byte
	total := 0
	for _, name := range names {
		data, _ := os.ReadFile(dir + "/" + name)
		files = append(files, data)
		total += len(data)
	}
	for _, levelText := range strings.Split(os.Args[3], ",") {
		level, _ := strconv.Atoi(levelText)
		var compress, decompress []float64
		size := 0
		for run := 0; run < runs; run++ {
			size = 0
			var took, back time.Duration
			for _, data := range files {
				var out bytes.Buffer
				out.Grow(len(data))
				began := time.Now()
				z, _ := flate.NewWriter(&out, level)
				z.Write(data)
				z.Close()
				took += time.Since(began)
				size += out.Len()
				began = time.Now()
				got, _ := io.ReadAll(flate.NewReader(bytes.NewReader(out.Bytes())))
				back += time.Since(began)
				if !bytes.Equal(got, data) {
					fmt.Println("MISMATCH")
				}
			}
			compress = append(compress, float64(total)/took.Seconds()/1e6)
			decompress = append(decompress, float64(total)/back.Seconds()/1e6)
		}
		sort.Float64s(compress)
		sort.Float64s(decompress)
		fmt.Printf("go level %d: %d -> %d bytes, %.0f MB/s compress, %.0f MB/s decompress\n", level, total, size, compress[runs/2], decompress[runs/2])
	}
}
