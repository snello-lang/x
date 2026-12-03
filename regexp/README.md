# regexp

Regular expressions in time linear in the text, whatever the pattern: no pattern can make a search take exponential time, so a program can match text it does not control. The syntax is RE2's; backreferences and lookaround, which no linear-time match can follow, are refused by name.

- `New` compiles leftmost-first, as Perl and RE2 define a match; `NewLongest` leftmost-longest, as POSIX does.
- A `Regexp` is immutable and shared by cloning its handle: many tasks match with one at once.
- A match is a `Span` of byte offsets, which borrows nothing: slice the text with it to get the matched string.
- Every method on a string has a twin with the `Bytes` suffix for a `[]byte`.
- Text is UTF-8: a byte that is not part of valid UTF-8 matches no character, and no match starts inside a rune.

## Using it

### Adding it to a module

`regexp` is a package of the module `x`. A module requires `x` in its `snello.mod` and imports the package by its path:

```sh
snello add x https://github.com/snello-lang/x
```

```go
import "x/regexp"
```

`x` has no release yet. Until it has, require a clone of it by its directory, in `snello.mod`:

```
module app

snello 0.1.0-beta.1

require x ../x
```

### Compiling a pattern

`New` compiles a pattern and returns a `Result`: nothing panics on a bad pattern. A raw string keeps the pattern's backslashes as they are written.

```go
re := regexp.New(`(\d{4})-(\d{2})-(\d{2})`)?
```

`?` passes the `Error` on in a function that returns a `Result` with a `regexp.Error`. Elsewhere, match on it; the error says what is wrong and where, and its `Kind` says why:

```go
re := match regexp.New(ref pattern) {
	Ok(compiled) => compiled,
	Err(refused) => {
		fmt.Println(refused.Error()) // regexp: backreferences are not supported: \1
		if refused.Kind() == regexp.Backreference { ... }
		return
	},
}
```

A pattern the program writes itself, and knows to be valid, can be taken with `Expect`, which ends the program with its message if the pattern is refused:

```go
words := regexp.New(`\w+`).Expect("a valid pattern")
```

Compile a pattern once and keep the `Regexp`. One used across a package is kept in a package variable that compiles it the first time it is asked for:

```go
var dated = sync.NewLazy(func() Result<regexp.Regexp, regexp.Error> {
	return regexp.New(`(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})`)
})

match dated.Get() {
	Ok(re) => ...,
	Err(refused) => ...,
}
```

### Asking whether a text matches

`Match` is the fastest question: it stops at the first place a match ends.

```go
if words.Match(ref line) { ... }
```

### Finding matches

`Find` returns the first match's `Span`, or `None`. `FindAll` returns every match that does not overlap the one before it, in order.

```go
line := "the quick brown fox"
if span := words.Find(ref line) {
	fmt.Println(line[span.Start:span.End]) // the
}

for _, span := range words.FindAll(ref line) {
	fmt.Println(line[span.Start:span.End]) // the, quick, brown, fox
}
```

### Groups

`Captures` returns the first match with the span of each group, `CapturesAll` every match with its groups. A group is found by its number, 0 for the whole match, or by its name; one that took no part in the match is `None`.

```go
date := regexp.New(`(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})`)?
text := "released 2026-12-24, patched 2027-01-05"
if captures := date.Captures(ref text) {
	if year := captures.Named("year") {
		fmt.Println(text[year.Start:year.End]) // 2026
	}

	if month := captures.Get(2) {
		fmt.Println(text[month.Start:month.End]) // 12
	}

	fmt.Println(captures.Expand("$day/$month/$year", ref text)) // 24/12/2026
}

for _, captures := range date.CapturesAll(ref text) {
	fmt.Println(captures.Expand("${year}${month}${day}", ref text)) // 20261224, 20270105
}
```

`GroupCount`, `GroupNames` and `GroupIndex` describe a pattern's groups; `String` returns the pattern.

### Replacing

`Replace` replaces every match with a template, in which `$1`, `${1}`, `$name` and `${name}` stand for a group's text and `$$` for a `$`. A name is the longest run of letters, digits and `_` after the `$`, so write `${1}x` for group 1 followed by an `x`; a number with a leading zero, `$01`, names no group.

```go
fmt.Println(date.Replace(ref text, "${day}.${month}.${year}"))
// released 24.12.2026, patched 05.01.2027
```

`ReplaceLiteral` takes the replacement as it is, a `$` standing for itself; `ReplaceFunc` asks a function for each match's replacement.

```go
digits := regexp.New(`\d+`)?
fmt.Println(digits.ReplaceLiteral("room 101", "$1")) // room $1
counted := digits.ReplaceFunc("3 apples and 12 pears", func(c ref regexp.Captures) string {
	span := c.Span()
	return strconv.Itoa(span.End - span.Start)
})
fmt.Println(counted) // 1 apples and 2 pears
```

### Splitting

`Split` returns the spans of the pieces between the matches: every piece for a limit below 0, at most that many above it, the last holding the rest of the text.

```go
fields := regexp.New(`\s*,\s*`)?
csv := "a , b,c ,d"
for _, span := range fields.Split(ref csv, -1) {
	fmt.Println(csv[span.Start:span.End]) // a, b, c, d
}
```

### Bytes

Every method has a twin that takes a `[]byte`, named with the `Bytes` suffix: `MatchBytes`, `FindBytes`, `FindAllBytes`, `CapturesBytes`, `CapturesAllBytes`, `ReplaceBytes`, `ReplaceLiteralBytes`, `ReplaceFuncBytes`, `SplitBytes`, and `ExpandBytes` on `Captures`.

```go
data := []byte("id=42")
if span := digits.FindBytes(ref data) { ... } // 3 to 5
```

### Leftmost-first and leftmost-longest

Of the matches that start leftmost, `New` takes the one the pattern's order of alternatives and the greediness of its repetitions prefer; `NewLongest` takes the longest, as POSIX does.

```go
regexp.New(`a|ab`)?.Find("ab")        // 0 to 1
regexp.NewLongest(`a|ab`)?.Find("ab") // 0 to 2
```

### A literal text in a pattern

`QuoteMeta` returns the pattern that matches its text literally:

```go
price := regexp.New(ref ("\\$" + regexp.QuoteMeta("1.5")))? // \$1\.5
```

### Many tasks

A `Regexp` is a handle on its compiled pattern: `Clone` gives each task its own handle, and they match at once, each search with scratch memory of its own.

```go
shared := regexp.New(`\w+@\w+\.com`)?
spawn func(re regexp.Regexp) { ... re.Match(ref text) ... }(shared.Clone())
```

### An example to run

`examples/grep` is a whole program, a module of its own that requires `x`: it prints the lines of files that hold a match.

```sh
cd regexp/examples/grep
snello run . '\d{4}-\d{2}-\d{2}' notes.txt
```

## The syntax

RE2's, whole:

| Form | Means |
|---|---|
| `.` | any character but `\n`; any character under `s` |
| `[xyz]` `[^xyz]` `[a-z]` | a class, its negation, a range |
| `\d` `\s` `\w`, `\D` `\S` `\W` | ASCII digits, space, word characters, and their negations |
| `[[:alpha:]]` `[[:^alpha:]]` | the fourteen ASCII classes |
| `\pL` `\p{Greek}` `\PL` `\p{^Greek}` | a Unicode category or script, and its negation |
| `x*` `x+` `x?` `x{n,m}` `x{n,}` `x{n}` | repetitions, as many as they can; with a `?` after, as few |
| `xy` `x\|y` | one after the other, one or the other |
| `(x)` `(?P<name>x)` `(?<name>x)` `(?:x)` | a group, a named group, a group that captures nothing |
| `(?i)` `(?m)` `(?s)` `(?U)` | ignore case, `^` and `$` at each line, `.` matches `\n`, repetitions as few as they can; `(?i:x)` for `x` alone, `(?-i)` to clear |
| `^` `$` `\A` `\z` `\b` `\B` | the text's or a line's start and end, the text's start and end, at and not at a word boundary |
| `\n` `\t` `\x7F` `\x{10FFFF}` `\123` `\.` `\Q...\E` | escapes: a control character, a code point, an octal code, a punctuation character, a text taken literally |

Refused by name, since no linear-time match can follow them or they belong to other syntaxes: backreferences (`\1`, `\k<name>`, `(?P=name)`), lookaround (`(?=`, `(?!`, `(?<=`, `(?<!`), possessive repetition (`x*+`), atomic groups (`(?>`), and `\Z`, `\G`, `\C`. A count is at most 1000, and groups nest at most 1000 deep.

`snello doc x/regexp` lists the whole API. The design, the engines and the reasons for each choice are in [docs/design.md](docs/design.md).

## Tested

- RE2's search tests: every pattern on every text, the whole-text and the first match, leftmost-first and leftmost-longest, every group, 7,216 results.
- The AT&T POSIX tests for leftmost-longest, the texts that are valid UTF-8.
- Every engine against the Pike VM on every pattern and text of RE2's tests, from every place: the DFAs on the span, the backtracker and the one-pass table on the groups.
- The linear guarantee, measured: `(a*)*b` on thirty `a`s, `(x+x+)+y` on long runs of `x`, a pattern nested 1000 deep.

## Measured

On an Apple M1, 16 GB, macOS 27.2.1; Go 1.27.4; Snello at e763a63 with Apple clang 21.0.0. The median of three runs, against Go's `regexp`, over the 1 MB corpus `bench/go/corpus` writes. Rows behind Go come first.

| Row | Pattern | Go | x/regexp | |
|---|---|---|---|---|
| Literal, no match | `Match` of `Sherlock Holmesx` | 25.8 µs | 34.1 µs | **behind, 0.76×** |
| Literal | `FindAll` of `Sherlock Holmes` | 201 µs | 38.6 µs | 5.2× |
| Caseless | `FindAll` of `(?i)sherlock holmes` | 28.6 ms | 2.0 ms | 14.3× |
| Alternation | `FindAll` of `Sherlock\|Holmes\|example` | 39.0 ms | 2.2 ms | 18.1× |
| Suffix | `FindAll` of `[a-zA-Z]+ing` | 29.4 ms | 2.1 ms | 14.1× |
| Email | `FindAll` of `\w+@\w+\.com` | 29.8 ms | 2.0 ms | 14.6× |
| Unicode | `FindAll` of `\p{Greek}+` | 19.9 ms | 2.3 ms | 8.9× |
| Line start | `FindAll` of `(?m)^the` | 10.4 ms | 1.3 ms | 8.0× |
| Many states | `Match` of `[a-q][^u-z]{13}x` | 69.0 ms | 3.4 ms | 20.5× |
| Dates | `CapturesAll` of `(\d{4})-(\d{2})-(\d{2})` | 22.3 ms | 2.0 ms | 11.0× |
| Word pairs | `CapturesAll` of `(\w+)\s(\w+)` | 53.0 ms | 12.5 ms | 4.2× |
| Whole text | `Captures` of `(?s)^(.*)$` | 8.9 ms | 7.0 ms | 1.3× |
| Replace | `Replace` of `\d+` by `#` | 18.9 ms | 2.2 ms | 8.7× |
| Short match | `Match` on 34 bytes | 530 ns | 56 ns | 9.5× |
| Short find | `Find` on 34 bytes | 545 ns | 112 ns | 4.9× |
| Short groups | `Captures` on 34 bytes | 624 ns | 190 ns | 3.3× |
| Compile | `New` of a date-and-time pattern with named groups | 2.13 µs | 1.88 µs | 1.1× |

The grep of a 100 MB file, written by the same generator, the lines of `examples/grep` against a Go program that does the same with Go's `regexp`, each printing the same lines, the best of three runs:

| Pattern | Go | x/regexp | |
|---|---|---|---|
| `Sherlock Holmes` | 0.10 s | 0.07 s | 1.4× |
| `\w+@\w+\.com` | 2.37 s | 0.25 s | 9.5× |
| `[a-q][^u-z]{13}x` | 4.15 s | 0.60 s | 6.9× |
| `\d{4}-\d{2}-\d{2}` | 1.37 s | 0.24 s | 5.7× |

The row behind is the search for a literal that is not in the text: both read the whole text for its rarest byte, and Snello's byte search, the system's `memchr`, reads it at about half the speed of Go's own on this machine. Closing it is a faster byte search in Snello's core, not a change here.

To measure again:

```sh
cd regexp/bench/go && go run ./corpus /tmp/corpus.txt
REGEXP_CORPUS=/tmp/corpus.txt go test -bench . -count 3
cd ../snello && REGEXP_CORPUS=/tmp/corpus.txt snello test -bench . ./bench
```

The grep: `go run ./corpus /tmp/corpus100.txt 100` writes the 100 MB file, `go build -o /tmp/gogrep ./grep` in `bench/go` builds the Go side, and `snello build -o /tmp/grep .` in `examples/grep` the Snello side.
