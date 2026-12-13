-- Copyright 2026 The Snello Programming Language. All rights reserved.
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file.

-- The POST of the HTTP harness, which wrk sends with -s: a body of 1 KiB
-- of text to /echo, which each server reads whole and sends back.
wrk.method = "POST"
wrk.path = "/echo"
wrk.body = string.rep("0123456789abcdef", 64)
wrk.headers["Content-Type"] = "text/plain; charset=utf-8"
