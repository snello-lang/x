-- Copyright 2026 The Snello Programming Language. All rights reserved.
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file.

-- The pipelined GET of the HTTP harness, which wrk sends with -s: each
-- write carries depth requests for the path wrk is pointed at, and the
-- next write waits for all their answers.
local depth = 16

init = function(args)
  local requests = {}
  for i = 1, depth do
    requests[i] = wrk.format("GET")
  end
  batch = table.concat(requests)
end

request = function()
  return batch
end
