// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command corpus writes the benchmark text: about 1 MB of English-like
// words, with a name, addresses, dates and Greek words among them, from
// a fixed seed, so that every run reads the same bytes.
//
//	go run ./corpus PATH [MEGABYTES]
//
// It writes 1 MB when no size is given.
package main

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	words := strings.Fields("the of and to in is was that he it for with as his on be at by had not are but from or have an they which one you were her all she there would their we him been has when who will more no if out so said what up its about into than them can only other new some could time these two may then do first any my now such like our over man me even most made after also did many before must through back years where much your way well down should because each just those people how too little state good very make world still own see men work long get here between both life being under never day same another know while last might us great old year off come since against go came right used take three")
	r := rand.New(rand.NewSource(1))
	var b strings.Builder
	line := 0
	megabytes := 1
	if len(os.Args) > 2 {
		megabytes, _ = strconv.Atoi(os.Args[2])
	}
	for b.Len() < megabytes<<20 {
		switch n := r.Intn(1000); {
		case n < 2:
			b.WriteString("Sherlock Holmes")
		case n < 4:
			b.WriteString("user" + string(rune('a'+r.Intn(26))) + "@example.com")
		case n < 6:
			b.WriteString("2026-12-0" + string(rune('1'+r.Intn(9))))
		case n < 8:
			b.WriteString("αλφα")
		case n < 20:
			w := words[r.Intn(len(words))]
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		default:
			b.WriteString(words[r.Intn(len(words))])
		}
		line++
		if line%12 == 0 {
			b.WriteByte('\n')
		} else {
			b.WriteByte(' ')
		}
	}
	os.WriteFile(os.Args[1], []byte(b.String()), 0o644)
}
