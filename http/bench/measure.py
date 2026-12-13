# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""The HTTP harness: x/http, fasthttp and net/http each serve GET /hello,
which answers "hello", and POST /echo, which reads a body of 1 KiB whole
and sends it back, and wrk loads each over kept-alive connections. The
rounds are interleaved, each starting at another server, so that a change
of the machine's state falls on every server alike; a table for each
request gives the median of the rounds: requests per second, latency at
the 50th and 99th percentiles, and the server's peak resident memory.

    python3 measure.py
    python3 measure.py --snello main=/path/to/snello --rounds 5

--snello LABEL=PATH adds an x/http server built by another compiler, to
compare two versions of Snello; the first is the one SNELLO names, snello
by default, and go, wrk and curl are found on PATH.
"""

import argparse
import json
import os
import pathlib
import re
import statistics
import subprocess
import tempfile
import threading
import time

HERE = pathlib.Path(__file__).resolve().parent
CONNECTIONS = [1, 64, 256]
FIRST_PORT = 18100
WARM_UP_SECONDS = 2
SETTLE_SECONDS = 0.5
SAMPLE_SECONDS = 0.1
MOST_THREADS = 4
POST_SCRIPT = HERE / "post.lua"
POST_BODY = "0123456789abcdef" * 64  # the body post.lua sends

# Each request measured: its name, the path wrk is pointed at, and the
# script that makes it, none for a GET.
WORKLOADS = [
    ("GET /hello", "/hello", None),
    ("POST /echo, 1 KiB", "/echo", POST_SCRIPT),
]


def build(directory, snellos):
    """Build every server into directory; return their labels and paths."""
    servers = []
    for label, compiler in snellos:
        output = directory / ("x-http-" + label)
        subprocess.run([compiler, "build", "-o", str(output), "./main"], cwd=HERE / "snello", check=True)
        servers.append((("x/http " + label).strip(), output))

    for name in ["fasthttp", "nethttp"]:
        output = directory / name
        subprocess.run(["go", "build", "-o", str(output), "./" + name], cwd=HERE / "go", check=True)
        servers.append((name, output))

    return servers


def start(path, port):
    """Start the server at path on port and give it time to listen."""
    server = subprocess.Popen([str(path), str(port)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(SETTLE_SECONDS)
    return server


def stop(server):
    server.kill()
    server.wait()


def check(servers):
    """Refuse a server whose answers are not the ones measured: hello to
    the GET, and to the POST the body it was sent."""
    for index, (label, path) in enumerate(servers):
        port = FIRST_PORT - 1 - index
        server = start(path, port)
        try:
            url = f"http://127.0.0.1:{port}"
            hello = subprocess.run(["curl", "-s", url + "/hello"], capture_output=True, text=True).stdout
            echoed = subprocess.run(["curl", "-s", "--data-binary", POST_BODY, "-H", "Content-Type: text/plain", url + "/echo"], capture_output=True, text=True).stdout
        finally:
            stop(server)

        if hello != "hello" or echoed != POST_BODY:
            raise SystemExit(f"{label} answers {hello[:40]!r} to the GET and {echoed[:40]!r}... to the POST")


def sample_memory(pid, stop_sampling, peak):
    """Sample the resident memory of pid until stop_sampling is set,
    keeping the peak in KB."""
    while not stop_sampling.is_set():
        out = subprocess.run(["ps", "-o", "rss=", "-p", str(pid)], capture_output=True, text=True).stdout.strip()
        if out:
            peak[0] = max(peak[0], int(out))
        time.sleep(SAMPLE_SECONDS)


def milliseconds(text):
    """Return a latency as wrk prints it, 812.00us, 1.20ms, 2.01s or
    1.05m, in milliseconds."""
    matched = re.fullmatch(r"([\d.]+)(us|ms|s|m|h)", text)
    if matched is None:
        raise ValueError(f"a latency wrk printed as {text!r}")
    number, unit = matched.groups()
    return float(number) * {"us": 0.001, "ms": 1.0, "s": 1000.0, "m": 60000.0, "h": 3600000.0}[unit]


def percentile(out, share):
    """Return the latency of wrk's distribution line for share, 50 or 99,
    not a share in its threads' table, in milliseconds."""
    matched = re.search(rf"^\s*{share}%\s+(\S+)", out, re.MULTILINE)
    if matched is None:
        raise ValueError(f"wrk printed no {share}th percentile:\n{out}")
    return milliseconds(matched.group(1))


def load(path, workload, connections, port, seconds):
    """Start the server at path on port, load it with wrk with workload's
    request and return what wrk measured and the server's peak memory."""
    _, request_path, script = workload
    server = start(path, port)
    try:
        threads = min(MOST_THREADS, connections)
        url = f"http://127.0.0.1:{port}{request_path}"
        wrk = ["wrk", f"-t{threads}", f"-c{connections}"] + (["-s", str(script)] if script else [])
        subprocess.run(wrk + [f"-d{WARM_UP_SECONDS}s", url], capture_output=True, check=True)
        stop_sampling, peak = threading.Event(), [0]
        sampler = threading.Thread(target=sample_memory, args=(server.pid, stop_sampling, peak))
        sampler.start()
        try:
            out = subprocess.run(wrk + [f"-d{seconds}s", "--latency", url], capture_output=True, text=True, check=True).stdout
        finally:
            stop_sampling.set()
            sampler.join()
    finally:
        stop(server)

    rate = re.search(r"Requests/sec:\s+([\d.]+)", out)
    if rate is None:
        raise ValueError(f"wrk printed no rate:\n{out}")
    errors = re.search(r"Socket errors:.*|Non-2xx.*", out)
    return {
        "rate": float(rate.group(1)),
        "p50": percentile(out, 50),
        "p99": percentile(out, 99),
        "memory": peak[0],
        "errors": errors.group(0) if errors else "",
    }


def table(workload, servers, results, failures):
    """Print the medians of workload's runs, a row per server and count of
    connections, with how many runs wrk could not finish and how many it
    reported socket errors or statuses that are no 2xx in."""
    print(f"\n{workload}\n")
    print("| server | connections | requests/s | p50 | p99 | peak memory | failed runs | runs with errors |")
    print("|---|---|---|---|---|---|---|---|")
    for connections in CONNECTIONS:
        for label, _ in servers:
            key = (workload, label, connections)
            runs, failed = results.get(key, []), len(failures.get(key, []))
            if not runs:
                print(f"| {label} | {connections} | - | - | - | - | {failed} | 0 |")
                continue
            print(
                f"| {label} | {connections} | {statistics.median(r['rate'] for r in runs):,.0f} "
                f"| {statistics.median(r['p50'] for r in runs):.3f} ms | {statistics.median(r['p99'] for r in runs):.3f} ms "
                f"| {statistics.median(r['memory'] for r in runs) / 1024:.1f} MB | {failed} | {sum(1 for r in runs if r['errors'])} |"
            )


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--snello", action="append", default=[], metavar="LABEL=PATH")
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument("--seconds", type=int, default=5)
    arguments = parser.parse_args()
    snellos = [("", os.environ.get("SNELLO", "snello"))] + [tuple(pair.split("=", 1)) for pair in arguments.snello]

    results, failures = {}, {}
    with tempfile.TemporaryDirectory() as directory:
        servers = build(pathlib.Path(directory), snellos)
        check(servers)
        port = FIRST_PORT
        for round_index in range(arguments.rounds):
            for workload in WORKLOADS:
                for connections in CONNECTIONS:
                    shift = round_index % len(servers)
                    for label, path in servers[shift:] + servers[:shift]:
                        key = (workload[0], label, connections)
                        line = {"round": round_index, "request": workload[0], "server": label, "connections": connections}
                        try:
                            result = load(path, workload, connections, port, arguments.seconds)
                        except ValueError as failure:
                            failures.setdefault(key, []).append(str(failure))
                            print(json.dumps({**line, "failed": str(failure)}), flush=True)
                            continue
                        finally:
                            port += 1

                        results.setdefault(key, []).append(result)
                        print(json.dumps({**line, **result}), flush=True)

    for workload in WORKLOADS:
        table(workload[0], servers, results, failures)


if __name__ == "__main__":
    main()
