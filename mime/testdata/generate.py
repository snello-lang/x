# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Writes the multipart forms the mime packages are tested on: one curl -F
# posts, caught by a listener on localhost, its body and its boundary
# saved; and one in the form a browser writes by the HTML standard's
# multipart/form-data encoding, its boundary WebKitFormBoundary, a " in a
# file name written %22, and its file's type its own. Run from this directory
# with curl on the path: python3 generate.py.

import socket
import subprocess
import threading

NOTES = b"line one\r\nline two, with \xc3\xa9\r\n--not a boundary\r\n"


def catch(server, caught):
    connection, _ = server.accept()
    data = b""
    while b"\r\n\r\n" not in data:
        data += connection.recv(65536)
    head, body = data.split(b"\r\n\r\n", 1)
    headers = dict(
        line.split(b": ", 1) for line in head.split(b"\r\n")[1:]
    )
    length = int(headers[b"Content-Length"])
    while len(body) < length:
        body += connection.recv(65536)
    connection.sendall(b"HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n")
    connection.close()
    caught["type"] = headers[b"Content-Type"].decode()
    caught["body"] = body


with open("notes.txt", "wb") as f:
    f.write(NOTES)

server = socket.socket()
server.bind(("127.0.0.1", 0))
server.listen(1)
caught = {}
thread = threading.Thread(target=catch, args=(server, caught))
thread.start()
port = server.getsockname()[1]
subprocess.run(
    [
        "curl", "-s", "-o", "/dev/null",
        "-F", "title=Notes of the day",
        "-F", "tags=one", "-F", "tags=two",
        "-F", "upload=@notes.txt",
        "-F", "empty=",
        "http://127.0.0.1:%d/" % port,
    ],
    check=True,
)
thread.join()
boundary = caught["type"].split("boundary=", 1)[1]
with open("curl.form", "wb") as f:
    f.write(caught["body"])
with open("curl.boundary", "w") as f:
    f.write(boundary)

boundary = "----WebKitFormBoundary7MA4YWxkTrZu0gW"
png = bytes([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A]) + bytes(range(256)) * 4
parts = [
    b"--" + boundary.encode() + b"\r\n"
    b'Content-Disposition: form-data; name="name"\r\n\r\n'
    b"Ada Lovelace",
    b"--" + boundary.encode() + b"\r\n"
    b'Content-Disposition: form-data; name="avatar"; filename="ada %22the%22 first.png"\r\n'
    b"Content-Type: image/png\r\n\r\n" + png,
    b"--" + boundary.encode() + b"\r\n"
    b'Content-Disposition: form-data; name="bio"\r\n\r\n'
    b"Wrote the first program.\r\nFor the Analytical Engine.",
]
body = b"\r\n".join(parts) + b"\r\n--" + boundary.encode() + b"--\r\n"
with open("browser.form", "wb") as f:
    f.write(body)
with open("browser.boundary", "w") as f:
    f.write(boundary)
with open("avatar.png", "wb") as f:
    f.write(png)
