// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The fasthttp server of the HTTP harness, the twin of the x/http one:
// GET /hello answers "hello" as text, and POST /echo answers the body it
// was sent, on 127.0.0.1 and the port its argument names, with the
// timeouts x/http has by default, so that each server arms the same
// deadlines.
//
//	go run ./fasthttp 8080
package main

import (
	"os"
	"time"

	"github.com/valyala/fasthttp"
)

func main() {
	port := "8080"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	handler := func(ctx *fasthttp.RequestCtx) {
		switch {
		case string(ctx.Path()) == "/hello" && ctx.IsGet():
			ctx.SetContentType("text/plain; charset=utf-8")
			ctx.SetBodyString("hello")
		case string(ctx.Path()) == "/echo" && ctx.IsPost():
			ctx.SetContentType("text/plain; charset=utf-8")
			ctx.SetBody(ctx.PostBody())
		default:
			ctx.SetStatusCode(fasthttp.StatusNotFound)
		}
	}

	server := &fasthttp.Server{
		Handler:      handler,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  75 * time.Second,
	}

	if err := server.ListenAndServe("127.0.0.1:" + port); err != nil {
		panic(err)
	}
}
