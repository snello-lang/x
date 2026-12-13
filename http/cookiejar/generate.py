# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Write table.snello from public_suffix_list.dat, publicsuffix.org's
list, pinned beside it with its licence notice at its head: the list's
rules, its ICANN and private sections both, as one text the package
reads once. The list's version is written into the table.

    python3 generate.py
"""

import pathlib

HERE = pathlib.Path(__file__).parent
SOURCE = HERE / "public_suffix_list.dat"
TARGET = HERE / "table.snello"

HEADER = """// Code written by generate.py from public_suffix_list.dat; do not edit.
//
// The rules are publicsuffix.org's Public Suffix List, version {version},
// subject to the terms of the Mozilla Public License, v. 2.0, which is at
// https://mozilla.org/MPL/2.0/; this file is a form of that list and is
// under that licence too.

package cookiejar

// The rules of the public suffix list, one a line.
const listText = "{rules}"
"""


def rules(text):
    """Return the list's rules, comments and empty lines left out."""
    kept = []
    for line in text.splitlines():
        rule = line.strip()
        if rule and not rule.startswith("//"):
            kept.append(rule.split()[0])
    return kept


def escape(rule):
    """Return rule as it goes inside a Snello string literal."""
    return rule.replace("\\", "\\\\").replace('"', '\\"')


def version(text):
    """Return the list's version, from its VERSION comment."""
    for line in text.splitlines():
        if line.startswith("// VERSION: "):
            return line[len("// VERSION: "):].strip()
    raise SystemExit("public_suffix_list.dat names no VERSION")


def main():
    text = SOURCE.read_text(encoding="utf-8")
    listed = rules(text)
    body = "\\n".join(escape(rule) for rule in listed)
    TARGET.write_text(HEADER.replace("{version}", version(text)).replace("{rules}", body), encoding="utf-8")
    print(f"{len(listed)} rules written to {TARGET.name}")


if __name__ == "__main__":
    main()
