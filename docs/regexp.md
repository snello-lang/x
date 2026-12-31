# `x/regexp`: regular expressions in linear time

Status: built. This note is the package's design, reviewed before any code and kept true to it; where building it changed a decision, the section says so and why. Its use is the package's documentation and examples, `snello doc x/regexp`; its measurements end this note.

## What it is for

A program that searches, validates or rewrites text by a pattern: a log scanner, a grep, a router's path rules, a form's checks. `x/regexp` is the first package of `x`, Snello's libraries outside the standard library. It is written as a package of a program's own, under the rules every such package keeps: no function without a body, none of the standard library's privileges, no C. That makes it the proof that the core is enough to write a real library on. Every gap it meets in the core is closed there or recorded as a decision in the core's design note it belongs to.

## The guarantee: time linear in the input

Every match takes time proportional to the length of the text times the size of the pattern, whatever the pattern and whatever the text. No pattern can make a search take exponential time.

That is the reason for the syntax below. A matcher that backtracks, trying one alternative and returning to the next, can take time exponential in the input on a pattern as plain as `(a*)*b`. A program that matches text it does not control, a request's path or a user's input, then becomes a denial of service. The construction that avoids it is Ken Thompson's, "Regular Expression Search Algorithm" (CACM, 1968). It simulates every alternative at once, so each byte of the input is looked at a bounded number of times.

The price is two features that cannot be matched in linear time:
- **Backreferences**, `(a+)\1`. Matching with them is NP-complete (Aho, "Algorithms for Finding Patterns in Strings", 1990).
- **Lookaround**, `(?=...)` and `(?<=...)`.

The package leaves both out. A program that needs them needs a different tool; a pattern that uses them is refused when compiled, with a message that says so.

The references for everything below are Russ Cox's three articles on RE2's design:
- "Regular Expression Matching Can Be Simple And Fast" (2007), for Thompson's construction;
- "Regular Expression Matching: the Virtual Machine Approach" (2009), for the Pike VM and submatches;
- "Regular Expression Matching in the Wild" (2010), for the engines RE2 runs and how it chooses among them.

RE2's syntax (its wiki page "Syntax") is the syntax of every linear-time engine in wide use, so a pattern written for one runs on the others.

## The syntax

The whole of RE2's syntax, so that a pattern from elsewhere either works or is refused by name:

- **Single characters:** `.`; a class, `[xyz]`, `[^xyz]`, with ranges, `[a-z]`; the Perl classes `\d`, `\s`, `\w` and their negations `\D`, `\S`, `\W`, ASCII only; the fourteen ASCII classes, `[[:alpha:]]` and `[[:^alpha:]]`, POSIX's twelve with `ascii` and `word`; and the Unicode classes:
  - a general category, `\pL`, `\p{Lu}`, `\PL`, `\P{Lu}`;
  - a script, `\p{Greek}`, `\P{Greek}`;
  - a class negated with a caret, `\p{^Greek}`.
- **Composites:** `xy` and `x|y`.
- **Repetitions:**
  - `x*`, `x+`, `x?`, `x{n,m}`, `x{n,}` and `x{n}`, each taking as much as it can;
  - `x*?`, `x+?`, `x??`, `x{n,m}?`, `x{n,}?` and `x{n}?`, each taking as little as it can.

  A count is at most 1000, so a small pattern cannot compile to a huge program.
- **Groups:** `(re)`, numbered; `(?P<name>re)` and `(?<name>re)`, named and numbered; `(?:re)`, not captured.
- **Flags:** `(?flags)` from where it is to the end of its group, and `(?flags:re)` for `re` alone. The flags are:
  - `i`, case-insensitive, by Unicode's simple case folding;
  - `m`, `^` and `$` at each line;
  - `s`, `.` matching `\n`;
  - `U`, swapping greedy and lazy repetition.

  A flag is cleared with a minus, `(?i-s)`.
- **Empty strings:**
  - `^` and `$`: the text's start and end, or each line's under `m`;
  - `\A` and `\z`: the text's start and end always;
  - `\b` and `\B`: at and not at an ASCII word boundary.
- **Escapes:** `\a`, `\f`, `\t`, `\n`, `\r`, `\v`; octal `\123`; hexadecimal `\x7F` and `\x{10FFFF}`; any punctuation escaped, `\.`; and `\Q...\E`, the text between taken literally.
- **Refused by name:** backreferences, numbered and named (`\1`, `\k<name>`, `\g{1}`, `(?P=name)`), lookaround, possessive repetition `x*+`, atomic groups `(?>...)`, `\Z`, `\G`, and `\C`. Each gets a message that names the feature, `regexp: backreferences are not supported: \1`, not a bare syntax error.

**Matching semantics:** leftmost-first, as Perl and RE2 define it. Of the matches starting at the leftmost place, the one the pattern's order of alternatives and greediness prefers wins. `NewLongest` gives POSIX's leftmost-longest instead, for a program that wants the longest match.

**Text:** UTF-8.
- A byte that is not part of valid UTF-8 matches no character, not even `.` or `[^a]`. An unanchored search steps over it, and a match never contains it.
- That falls out of matching on bytes: every class compiles to the byte sequences of valid UTF-8 alone (see "How a pattern is matched").
- A pattern's `\xFF` is the code point U+00FF, whose UTF-8 is two bytes, never the single byte 0xFF. A surrogate, `\x{D800}`, which no UTF-8 text holds, matches nothing.

## The API

```go
re := regexp.New("(?P<year>\\d{4})-(?P<month>\\d{2})")?
if re.Match(ref line) { ... }
match re.Find(ref line) {
	Some(span) => fmt.Println(line[span.Start:span.End]),
	None => {},
}
for _, captures := range re.CapturesAll(ref text) {
	year := captures.Named("year")?
	...
}
dated := re.Replace(ref text, "${month}/${year}")
```

- **`New(pattern ref string) Result<Regexp, Error>`**, and **`NewLongest`**. Nothing panics, so there is no form that panics on a bad pattern.
  - An `Error` carries a `Kind()`, an enum of the ways a pattern can be wrong, and the text it was wrong at. For example: `MissingParen` with `(a`, giving `regexp: missing closing ): (a`; or `RepeatCount` with `a{1001}`.
  - A pattern is compiled when the program runs (see "Compiled when the program runs" below).
- **A `Regexp` is immutable and cheap to share.** It holds its compiled form in an `Arc`, so `Clone` copies a handle and two tasks can match with one `Regexp` at once (see "Many tasks" below).
- **Spans, not slices.** A match is a `Span{Start, End}` of byte offsets into the text. Spans are plain integers, so they keep no borrow of the text, and a program slices the text when it wants the matched string.
- **Strings and bytes.** Every method takes `ref string`, and has a twin with a `Bytes` suffix that takes `ref []byte`, `re.MatchBytes(ref data)`. One engine serves both: a string is read through its bytes.
- **Methods:**
  - `Match` reports whether the text holds a match. It is the fastest question, answered by the DFA alone.
  - `Find`, the first match's `Span?`. `FindAll`, the matches that do not overlap, each a `Span`. An empty match right after a previous match is skipped, so the walk always moves on.
  - `Captures`, the first match with its groups, `Captures?`. `CapturesAll`, every match with its groups. `Captures` has:
    - `Get(i) Span?` and `Named(name) Span?`, each `None` for a group that took no part in the match;
    - `Span()`, the whole match's, and `Len()`;
    - `Expand(template, text)`, the template with `$1`, `${1}`, `$name` and `${name}` replaced by the groups' text in `text`, the text the match was found in, since a `Captures` holds spans and no borrow of the text.
  - `Replace(text, template)` replaces every match with the expanded template; `ReplaceLiteral(text, replacement)`, with the text as given; `ReplaceFunc(text, f func(ref Captures) string)`, with what `f` returns. Each returns a new string, and the text itself unchanged when nothing matched.
  - `Split(text, limit)`, the spans of the pieces between matches.
  - `GroupCount()`, `GroupNames()`, `GroupIndex(name) int?` and `String()`, the pattern.
  - `QuoteMeta(text) string`, the pattern that matches `text` literally.
- **Slices, not iterators.** `FindAll`, `CapturesAll` and `Split` return slices. The design had them return the core's `iter.Iterator`, which borrows the text; but a method's returned borrow is tied to its receiver alone, so a method of `Regexp` cannot return an iterator that borrows its argument, `cannot return a borrow of text: a method's returned borrow is tied to its receiver`. The owner chose slices: owned, borrowing nothing, ranged over as any slice. The gap is recorded under "What it needs from the core"; when the language can say it, the iterators come back.

## Compiled when the program runs

`New` parses and compiles a pattern when the program calls it, in time linear in the pattern's length. A program compiles each pattern once and keeps the `Regexp`. A pattern used across a package is kept in a package variable that compiles it on first use, so a program that never uses it never pays for it:

```go
var dated = sync.NewLazy(func() Result<regexp.Regexp, regexp.Error> {
	return regexp.New("(?P<year>\\d{4})-(?P<month>\\d{2})")
})
```

Compiling at build time instead, so that a bad pattern fails the build and nothing is compiled at startup, would need the compiler to run a library's code while it compiles. Snello has no such feature, and the compiler does not special-case a library of `x`. The search, not the compile, is where a program spends its time, and the search is where this package is faster: the lazy DFA and the prefilters below.

## How a pattern is matched

A pattern goes through four steps, and a search then picks the fastest engine that can answer the question asked. The steps and engines are RE2's, from "Regular Expression Matching in the Wild".

1. **Parse.** The pattern is parsed into a tree, and classes are merged into sorted, disjoint code-point ranges. Before it is compiled, each counted repetition is written out as the copies of its operand it stands for (`x{2,3}` becomes `xx(x)?`).
   - Case folding expands each letter to every letter it folds with, `k` to `[Kk\x{212A}]`. A negated class is folded before it is negated, so `(?i)\W` leaves out `k`, `K` and U+212A alike.
   - The parser keeps an explicit stack, not recursion. A recursive function on a task's path makes the core's stack analysis give every task a large stack, and a deeply nested pattern must not exhaust any stack. Nesting is limited to 1000.
2. **Compile.** The tree becomes a program over bytes: instructions that match a byte range, split, save a capture, assert an empty string or end in a match.
   - A Unicode range becomes the alternation of the UTF-8 byte sequences that encode it, the construction RE2 uses, so that every engine reads bytes and none decodes UTF-8 as it matches.
   - The program is limited in size, so a pattern cannot compile into memory without bound.
   - The compiler, like the parser, walks the tree with an explicit stack.
3. **Analyze.**
   - The literal text every match must start with, if any, its prefix: the pattern's leading parts read in order through groups and concatenations, literals taken whole and assertions passed over.
   - Whether it is a plain literal.
   - The classes of bytes the program does not tell apart, so that a DFA keeps a transition a class, not a byte.

   Whether the pattern is one-pass is worked out, and the reversed program compiled, the first time a search needs them, in that search's scratch memory: a pattern only ever asked whether it matches pays for neither.
4. **Search**, with the first engine that fits the question:
   - **A literal pattern** is a search for the literal, its rarest byte first, as below. No engine runs, and no scratch memory is taken.
   - **The prefilter.** The forward DFA, each time no match is under way, jumps to the next place a match can start, found by looking for a literal every match holds.
     - *A literal at the start.* When every match starts with a literal, the next place is where the literal is.
     - *A literal further on.* Otherwise the rarest literal every match holds is looked for: `ing` in `[a-zA-Z]+ing`, `-` in `\d{4}-\d{2}`. The DFA resumes just after the last byte before it that no match can hold, a space or a digit for the first pattern. No match is missed: one that started earlier would hold that byte. The DFA then reads on as it always does, so which match wins is decided where it was. This is the "must have" string of GNU grep, whose window is the line; here the window ends at any byte the pattern does not read.
     - *Which literal.* The one whose bytes' ranks add up highest in a fixed table of how often each byte occurs in text. A literal as frequent as a space or an `e` is not looked for.
     - *Finding it.* Its rarest byte is looked for with the core's byte search, then its second rarest, then the whole literal. When the text holds the rarest byte so often that the false stops cost more than the bytes read, the rest is left to the core's substring search, which compares two bytes of the literal at once.
     - *When it does not pay.* A text can be full of a literal that is rare elsewhere, a comma in a CSV file. Each look costs as much as reading 16 bytes, stepping back from the literal one byte for every two steps, and each byte skipped earns one back. A prefilter that has spent what it had rests while the DFA reads 4 KB alone, or eight times the way it stepped back when that is more, and is then tried again. The most this was measured to cost, on texts of 1 MB made to defeat it, is a ninth of the search's time.
   - **What was designed and not built.** A literal inside every match was first designed to be followed backward with the reversed DFA. The step back to a byte no match holds is simpler and needs no guard against reading the same text twice. Its limit is a pattern that reads nearly every byte, `\w+\s+Holmes\s+\w+` in prose: the window is then wide and most of it is read. Aho–Corasick for an alternation of literals, and Teddy for a few literals, are not built: against Go no row asks for them, `Sherlock|Holmes|example` being 19 times ahead. A pattern of either kind has no single literal every match holds, so the DFA reads the whole text for it.
   - **The lazy DFA** answers whether there is a match and where it ends.
     - It is Thompson's subset construction built on demand, as RE2's is. A state is the set of program positions alive after the bytes read so far, and a transition is computed the first time it is taken and cached.
     - Each byte then costs one table lookup, whatever the pattern.
     - Where a match starts is found by running a DFA of the reversed program backward from the end.
     - A state's flags carry what assertions need of the byte before a place: the text's edge, a `\n`, a word character. A transition says whether the place before its byte ends a match, so that `$` and `\b`, which need the byte after, are decided by it.
     - An unanchored search starts a match only at a byte that does not continue a rune, outside 0x80 to 0xBF, so that no match starts inside one: the same rule in every engine, decided by the byte alone. A stray byte of that range, which continues no rune, is no start either, so an empty match is not found there, where a search that reads invalid bytes as U+FFFD would find one.
     - The cache is bounded by RE2's default of 8 MB a pattern: 4 MB for the forward DFA, which reads the most, 2 MB for the reversed one and 2 MB for the leftmost-longest one. The design had 2 MB; measurement showed a pattern of many states, `[a-q][^u-z]{13}x`, thrashing at 2 MB and taking the Pike VM's time, and running in a twentieth of Go's at 4. Memory is taken only as states are made, so a pattern that needs few takes little. A state is kept as its key, its instructions' numbers seven bits a byte, and its transitions as 32-bit numbers.
     - When the cache fills it is cleared and rebuilt. A search that fills it having read fewer than ten bytes for each state it made, or that would clear it more than eight times, gives up to the Pike VM, which needs no cache and stays linear.
     - `Match` and `Find` need nothing more. For leftmost-longest, a third DFA, anchored where the match starts, finds its longest end. For captures, the DFAs give the match's span, and one of the three engines below finds its groups along that span alone, its end known.
   - **The one-pass engine**, for a one-pass pattern's captures. Its table has, for each instruction a thread goes on from and each class of bytes, the one next state and the slots and assertions on the one path there; a program where two paths from one state reach one class, or the match, is not one-pass. It runs a single thread, with its captures in place, in one pass over the span, a look-up a byte.
   - **The bounded backtracker**, for captures when the program's size times the span's length fits a bitmap of 256K bits. It backtracks, but it marks each (instruction, position) pair it has visited and never visits one twice, so it stays linear. On short spans it is the fastest engine for captures; it accepts the match only at the span's end.
   - **The Pike VM**, for everything else. It runs every thread in step, each with its own captures, in priority order, so the first thread to match is the leftmost-first match. It is Pike's construction as Cox describes it in "the Virtual Machine Approach".

Each engine is tested against the others on every pattern of the conformance tests. They must agree on every span and every capture.

## Many tasks, one `Regexp`

The program is immutable and shared. The engines need scratch memory: the DFA's cache, the Pike VM's thread lists, the backtracker's bitmap.

A `Regexp` keeps a small pool of these, under a `sync.Mutex`. A search takes one, or makes one when the pool is empty, and gives it back when it ends. The DFA's cache therefore survives from one search to the next, and two tasks matching at once each have their own. The lock is held only to take and to give back, never while matching. The pool holds each scratch by an owned pointer, so that taking and giving back moves a word: moved by value, the engines' state cost a search on a short text more than the search, ten times Go's time for `Match` on 34 bytes, against a tenth of it now.

The alternative is to make the scratch memory a value the program owns, a `Matcher` made from the `Regexp`. That would put the bookkeeping on every program that matches from more than one task, for no gain over a pool held one instruction at a time.

## Memory safety, no garbage collector

- A `Regexp` owns its program through an `Arc`; dropping the last handle frees it, and its pool with it.
- The pool's scratch memory is owned by the pool, lent to one search at a time under the lock, and moved back when the search ends.
- A search borrows the text for its own duration. What it returns, spans and captures, is plain integers that borrow nothing, so a match outlives neither the text nor the `Regexp`.
- `ReplaceFunc`'s function borrows each `Captures` for one call.
- No pattern and no text can make the package use memory without bound:
  - repetition counts are limited, and so are nesting and program size, a bound on the program checked before a repetition is written out as its copies, so that no pattern takes memory for copies it will not compile;
  - the DFA's cache is bounded;
  - the Pike VM's thread lists are as long as the program.

## What it needs from the core

These are the gaps the design meets, each closed in the core before the package depends on it. The first two are closed in the core:

1. **Unicode's ranges.** A program over bytes needs each category's and script's code points as sorted ranges, so that `\p{Greek}` compiles into byte ranges. `unicode.CategoryRanges(name)` and `unicode.ScriptRanges(name)` give them as `([]Range)?`, `None` for a name Unicode does not have, with names matched loosely as Unicode's own rule for property values says.
2. **Case-fold orbits.** `(?i)k` must match `k`, `K` and U+212A KELVIN SIGN. Compiling a class needs every code point that folds with a given one, Unicode's simple case-fold orbit. `unicode.SimpleFold(r)` gives the next code point in it, so a class walks the orbit until it is back at `r`.
3. **A method's borrow tied to an argument.** A method can return a borrow of its receiver alone, and a function of its one borrowed parameter, so `re.FindAll(ref text)` cannot return an iterator that borrows `text`, nor `Captures` the text of its match. `FindAll`, `CapturesAll` and `Split` return slices until the language can say which argument a returned borrow is tied to.
4. **The core's byte search.** A search for a literal that is not in the text reads the whole text for its rarest byte. The core's search was the system's `memchr`, about half as fast as Go's on an Apple M1; it is now written on `simd` and ahead of it.
5. **SIMD, not used yet.** Teddy would need SIMD vectors, which the core now has.

## Testing

- **Conformance:**
  - RE2's own test file of searches, every pattern against every text, with the expected spans for each kind of search: the whole-text and the first match, leftmost-first and leftmost-longest, every group, 7,216 results;
  - the AT&T POSIX regular-expression tests (Glenn Fowler's `testregex`) for leftmost-longest.

  These come from their upstream sources, kept in `regexp/testdata/` with their licences, under the same rule as the core's `resources/`: pinned and named. A POSIX test whose text is not valid UTF-8 is left out, since here such a byte matches no character where POSIX matches bytes.
- **Table tests** of every form of the syntax and of every refusal, each refusal by its `Kind`.
- **The linear guarantee:** `(a*)*b` against thirty `a`s and no `b`, `(x+x+)+y` against long runs of `x`, and a pattern nested 1000 deep, each matched in time proportional to its input, by a test that measures it.
- **Engine agreement**, as above: each engine against the Pike VM on every pattern and text of RE2's tests, from every place: the DFAs on the span, the backtracker and the one-pass table on the groups.
- **Fuzzing**, once `snello test` can fuzz: the engines against each other on random patterns and texts.

## The example

A grep, in a module of its own that requires `x` and imports `x/regexp`, is `x`'s example of a program with a dependency, in `regexp/examples/grep`. It is for a user to run, `snello run . PATTERN notes.txt` in its directory; `make check` keeps it compiling. It requires `x` by its directory until `x` has a release to require by version.

## Where other libraries differ

This section is a comparison only; no choice above rests on it.

| | `x/regexp` | Go's `regexp` | RE2 | Rust's `regex` |
|---|---|---|---|---|
| Syntax | RE2's | RE2's | RE2's | RE2's, with more Unicode classes |
| Compiled | at run time, `New` | at run time, `Compile` | at run time | at run time |
| Lazy DFA | yes | no | yes | yes |
| Prefilters | prefix, or a literal further on, by its rarest byte | prefix | prefix | prefix, inner and suffix, rarest byte, Aho–Corasick and Teddy |
| One-pass, bounded backtracker, Pike VM | all three | all three | all three | all three |
| Invalid pattern | a `Result` | an error, or a panic from `MustCompile` | an error | an error |
| Many threads, one regex | a pool under a lock | a pool | a lock on the DFA's cache | a pool |

## Measured

- **Bar:** ahead of Go's `regexp` on every row, every row behind it reported first, measured on the same machine with the machine, system and compilers named.
- **Rows:** the grep of a 100 MB file the issue names, and the benchmark set of "rebar", Andrew Gallant's regex benchmark suite, so that the comparison is a standard one. RE2 and Rust's `regex` crate, which have a lazy DFA as this design does and Go's does not, are not measured.
- The numbers are below, with the programs that measure them in `regexp/bench/`: the Snello rows, their Go twins, the corpus they read and the Go grep the example is timed against.

On an Apple M1, 16 GB, macOS 27.3.1; Go 1.27.5; Snello at bbdb509 with Apple clang 21.0.0. Against Go's `regexp`, over the 1 MB corpus `regexp/bench/go/corpus` writes, the better of two runs of Go's rows and one of this package's; the machine had other work. No row is behind Go.

| Row | Pattern | Go | x/regexp | |
|---|---|---|---|---|
| Literal, no match | `Match` of `Sherlock Holmesx` | 27.6 µs | 20.4 µs | 1.4× |
| Literal | `FindAll` of `Sherlock Holmes` | 207 µs | 31.9 µs | 6.5× |
| Caseless | `FindAll` of `(?i)sherlock holmes` | 29.8 ms | 2.4 ms | 12.3× |
| Alternation | `FindAll` of `Sherlock\|Holmes\|example` | 40.5 ms | 2.4 ms | 16.7× |
| Suffix | `FindAll` of `[a-zA-Z]+ing` | 30.7 ms | 314 µs | 98× |
| Email | `FindAll` of `\w+@\w+\.com` | 31.3 ms | 70.0 µs | 447× |
| Unicode | `FindAll` of `\p{Greek}+` | 22.2 ms | 2.4 ms | 9.3× |
| Line start | `FindAll` of `(?m)^the` | 11.5 ms | 1.1 ms | 10.4× |
| Many states | `Match` of `[a-q][^u-z]{13}x` | 77.9 ms | 46.2 µs | 1,686× |
| Dates | `CapturesAll` of `(\d{4})-(\d{2})-(\d{2})` | 24.6 ms | 80.4 µs | 306× |
| Word pairs | `CapturesAll` of `(\w+)\s(\w+)` | 59.1 ms | 13.5 ms | 4.4× |
| Whole text | `Captures` of `(?s)^(.*)$` | 10.3 ms | 7.5 ms | 1.4× |
| Replace | `Replace` of `\d+` by `#` | 20.3 ms | 2.5 ms | 8.0× |
| Short match | `Match` on 34 bytes | 582 ns | 57 ns | 10.3× |
| Short find | `Find` on 34 bytes | 589 ns | 129 ns | 4.6× |
| Short groups | `Captures` on 34 bytes | 713 ns | 192 ns | 3.7× |
| Compile | `New` of a date-and-time pattern with named groups | 2.33 µs | 2.04 µs | 1.1× |

The corpus holds an `x` only in its addresses, 430 in 1 MB, so the *Many states* row reads little more than the text around each: a text with many more of them gains less. Looking for a literal further on costs `New` about 0.3 µs more for a pattern that has one, measured on the *Compile* row, each side run in turn.

The grep of a 100 MB file, written by the same generator, the lines of `regexp/examples/grep` against a Go program that does the same with Go's `regexp`, each printing the same lines, the best of three runs:

| Pattern | Go | x/regexp | |
|---|---|---|---|
| `Sherlock Holmes` | 0.10 s | 0.07 s | 1.4× |
| `\w+@\w+\.com` | 2.37 s | 0.25 s | 9.5× |
| `[a-q][^u-z]{13}x` | 4.15 s | 0.60 s | 6.9× |
| `\d{4}-\d{2}-\d{2}` | 1.37 s | 0.24 s | 5.7× |

The grep's figures above are from before the prefilter looked for a literal further on, on Snello at e763a63.

To measure again:

```sh
cd regexp/bench/go && go run ./corpus /tmp/corpus.txt
REGEXP_CORPUS=/tmp/corpus.txt go test -bench . -count 3
cd ../snello && REGEXP_CORPUS=/tmp/corpus.txt snello test -bench . ./bench
```

The grep: `go run ./corpus /tmp/corpus100.txt 100` writes the 100 MB file, `go build -o /tmp/gogrep ./grep` in `regexp/bench/go` builds the Go side, and `snello build -o /tmp/grep .` in `regexp/examples/grep` the Snello side.
