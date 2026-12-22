// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package jsonrpcbench measures Go's sourcegraph/jsonrpc2 on the rows
// docs/jsonrpc.md lists.
package jsonrpcbench

import (
	"context"
	"encoding/json"
	"net"
	"sync"
	"testing"

	"github.com/sourcegraph/jsonrpc2"
)

const callers = 64

type Operands struct {
	Minuend    int `json:"minuend"`
	Subtrahend int `json:"subtrahend"`
}

// loopback returns both ends of a connection.
func loopback(b *testing.B) (near, far net.Conn) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	defer listener.Close()

	near, err = net.Dial("tcp", listener.Addr().String())
	if err != nil {
		b.Fatal(err)
	}

	far, err = listener.Accept()
	if err != nil {
		b.Fatal(err)
	}

	return near, far
}

func subtract(_ context.Context, _ *jsonrpc2.Conn, request *jsonrpc2.Request) (any, error) {
	if request.Method != "subtract" || request.Params == nil {
		return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeMethodNotFound, Message: "method not found"}
	}

	var operands Operands
	if err := json.Unmarshal(*request.Params, &operands); err != nil {
		return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: err.Error()}
	}

	return operands.Minuend - operands.Subtrahend, nil
}

// connect returns one end of a connection whose other end
// serves subtract, a goroutine for each request.
func connect(b *testing.B) *jsonrpc2.Conn {
	near, far := loopback(b)
	handler := jsonrpc2.AsyncHandler(jsonrpc2.HandlerWithError(subtract))
	server := jsonrpc2.NewConn(context.Background(), jsonrpc2.NewPlainObjectStream(far), handler)
	client := jsonrpc2.NewConn(context.Background(), jsonrpc2.NewPlainObjectStream(near), handler)
	b.Cleanup(func() {
		client.Close()
		server.Close()
	})
	return client
}

func BenchmarkCall(b *testing.B) {
	client := connect(b)
	b.ReportAllocs()
	for b.Loop() {
		var difference int
		if err := client.Call(context.Background(), "subtract", Operands{42, 23}, &difference); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalls64(b *testing.B) {
	client := connect(b)
	b.ReportAllocs()
	for b.Loop() {
		var group sync.WaitGroup
		for range callers {
			group.Go(func() {
				for i := range 100 {
					var difference int
					if err := client.Call(context.Background(), "subtract", Operands{i, 1}, &difference); err != nil {
						b.Error(err)
						return
					}
				}
			})
		}

		group.Wait()
	}
}
