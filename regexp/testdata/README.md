# Conformance tests

The files the package's conformance tests read, each from its upstream source, kept as published, under its own licence.

| File | Source | Licence |
|---|---|---|
| `re2-search.txt` | RE2's search tests, written by `make log` in [RE2](https://github.com/google/re2), dated 2021-05-12 in its header | BSD 3-clause, `LICENSE-re2` |
| `basic.dat`, `nullsubexpr.dat`, `repetition.dat` | The AT&T POSIX regular-expression tests of Glenn Fowler's `testregex`, as the Go project keeps them, edited where RE2's leftmost-longest semantics differ from POSIX's | AT&T's, in `testregex.c`'s header, `LICENSE-att` |

The copies were taken from the Go 1.27.4 distribution's `src/regexp/testdata/`, which carries `re2-search.txt` as RE2 wrote it and the `.dat` files with the edits its `README` lists. `re2-search.txt` gives, for each pattern and text, four results: the match of the whole text, the leftmost-first match, and the same two leftmost-longest. The `.dat` files give the leftmost-longest match and its groups.
