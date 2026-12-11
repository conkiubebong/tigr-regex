# tigr-regex

Regular expressions for Tigr with the syntax and the semantics of Go `regexp` (RE2): matching takes time linear in the input, there is no backtracking and no catastrophic pattern. A parser builds a syntax tree, a compiler emits a priority ordered NFA program, and three engines run it: a literal search, a lazy DFA and a Pike VM. Captures (numbered and named), find all, replace with `$1` / `${name}` expansion, split, text mode (`str`) and bytes mode (UTF-8 in `list[int]`), Unicode classes and case folding, strict limits on the pattern.

## Install

```sh
daomai install tigr-regex
```

## Import

```python
import regex

re = regex.compile("(?P<user>[a-z0-9._-]+)@(?P<host>[a-z0-9.-]+)")
m = re.find("write to joe.p@example.org today")
print(m.matched, m.start(0), m.end(0))     # True 9 26
print(m.named("user"), m.group(2))         # joe.p example.org

print(re.replace_all("a@b.c, d@e.f", "${host}:${user}"))    # b.c:a, e.f:d
print(regex.compile(",\\s*").split("a, b,c", -1))            # ['a', 'b', 'c']
for hit in regex.compile("\\d+").find_all("a1 b22 c333", -1):
    print(hit.text(), hit.start(0))                           # 1 1 / 22 4 / 333 8

# bytes mode: input is a UTF-8 byte list, offsets are byte offsets (as in Go and Rust)
data = regex.str_to_utf8("héllo wörld")
print(regex.compile("w\\pL+").find_bytes(data).start(0))      # 7
```

A pattern that does not compile raises `regex.RegexError` (its `msg` says why):

```python
try:
    regex.compile("a(b")
except regex.RegexError as e:
    print(e.msg)       # regex parse error at 3: missing closing )
```

## Syntax

The syntax of Go `regexp/syntax` with Perl flags: literals and escapes (`\n \x41 \x{1F600} \101 \Q...\E`), `.` `[a-z]` `[^a-z]` `[[:alpha:]]` `[[:^digit:]]`, `\d \s \w \D \S \W` (ASCII), `\pL \p{Greek} \PL \p{^Greek}` (Unicode 17 general categories and scripts, canonical names and long names such as `\p{Uppercase_Letter}`, `\p{Any}`, `\p{Assigned}`, `\p{Ascii}`), anchors `^ $ \A \z \b \B`, groups `( )`, `(?:)`, `(?P<name>)`, `(?<name>)`, flags `i m s U` as `(?i)` or `(?i:...)` and `(?i-s)`, repetition `* + ? {n} {n,} {n,m}` and the lazy forms `*? +? ?? {n,m}?`, alternation. Not supported, like RE2: back references (`\1`) and look around (`(?=`, `(?<!`); they are errors.

Differences from Go that you can opt into with `Options`:

- `Options.unicode = True`: `\d \s \w \b \B` are Unicode aware as in Rust `regex`, and the flag `(?u)` / `(?-u)` is accepted (it is an error in the default mode, as in Go).
- `Options.longest = True`: leftmost-longest instead of leftmost-first (POSIX style, Go `Longest()`); uses the Pike VM.

Known differences from Rust `regex` (which follows its own rules): nested repetition such as `a**` is an error here and in Go (Rust accepts it); `\101` octal escapes and `\p{^X}` are accepted (Rust rejects them); duplicate group names are accepted (as in Go 1.27, Rust rejects them); invalid UTF-8 bytes in bytes mode are the character U+FFFD of width one, so `.` matches them (Rust `regex::bytes` does not); `\b{start}` style assertions do not exist.

## API

```python
re = regex.compile(pattern)                # Regex; raises RegexError
re = regex.compile_with(pattern, opts)     # opts = regex.Options()
```

| Text mode (`str`, offsets count code points) | Result |
| --- | --- |
| `re.is_match(s)` | `bool` |
| `re.find(s)`, `re.find_at(s, start)` | `Match` (`m.matched` is False when nothing matched) |
| `re.find_index(s)` | `[start, end]` or `[]` |
| `re.find_all(s, limit)` | `list[Match]`, `limit < 0` for all |
| `re.find_all_index(s, limit)` | `list[[start, end]]` |
| `re.replace_all(s, template)` | `str`; `$1`, `${1}`, `$name`, `${name}`, `$$` expand as in Go |
| `re.replace_all_literal(s, repl)` | `str`, no expansion |
| `re.replace_n(s, repl, expand, count)` | at most `count` replacements |
| `re.split(s, limit)` | `list[str]`, Go `Split` rules |

| Bytes mode (`list[int]` UTF-8, offsets count bytes) | Result |
| --- | --- |
| `re.is_match_bytes(b)` | `bool` |
| `re.find_bytes(b)`, `re.find_bytes_at(b, start)`, `re.find_index_bytes(b)` | `Match` / `[start, end]` |
| `re.find_all_bytes(b, limit)` | `list[Match]` |
| `re.find_all_submatch_index_bytes(b, limit)` | flat `list[int]`, `2 * (groups + 1)` offsets per match, `-1` for a group that did not take part (Go `FindAllSubmatchIndex`) |
| `re.replace_all_bytes(b, template)`, `re.split_bytes(b, limit)` | `list[int]`, `list[list[int]]` |

`Match`: `matched`, `start(i)`, `end(i)` (-1 when group `i` did not take part), `span(i)`, `participated(i)`, `group(i)` and `text()` (strings; in bytes mode they decode the bytes), `group_bytes(i)`, `named(name)`, `group_index(name)`, `num_groups()`.
`Regex`: `num_groups()`, `group_names()` (index 0 is `""`), `group_index(name)`, `pattern`.
Helpers: `regex.quote_meta(s)`, `regex.expand_template(template, match)`, `regex.match_string(pattern, s)`, `regex.str_to_utf8(s)`, `regex.utf8_to_str(b, start, end)`, `regex.utf8_valid(b)`.

Empty matches follow Go: `a*` on `baaab` gives `[0,0] [1,4] [5,5]` (an empty match right after a match is skipped).

### Limits (`Options`)

| Field | Default | Meaning |
| --- | --- | --- |
| `max_pattern_len` | 100000 | characters in the pattern |
| `nest_limit` | 250 | nesting depth of groups |
| `size_limit` | 100000 | instructions of the compiled program (`a{1000}` is about 1000) |
| (fixed) | 1000 | repeat count of `{n,m}`; nested counts may not multiply to more than 1000 (Go rule) |
| `dfa_state_limit` | 2000 | DFA states kept; above it the cache is cleared once, then the Pike VM takes over |
| `dfa_min_len` | 64 | inputs shorter than this skip the DFA (building it costs more than it saves) |
| `use_dfa` | True | False runs only the Pike VM |

Memory is bounded by these limits: the Pike VM uses `2 * instructions * (groups + 1)` integers, the DFA at most 8 million table entries.

## Design

- **Linear time by construction.** All engines simulate the NFA, so the work is O(input length x program size). `(x+x+)+y` on 200 000 `x`, `(a*)*b` on 20 000 `a` and `(?:a?){200}a{200}` finish in milliseconds (tests in `tests/test_api.tg`, with and without the DFA).
- **Parser and compiler follow Go.** The syntax tree has the same repeat rules as `regexp/syntax` (repeat product at most 1000, empty-width operands, `\Q..\E` applies a repetition to the last character only, nullable `x*` is compiled as `(x+)?` so capture priority is right). The program is built back to front: `compile(node, next)` returns the entry, so no patch lists are needed.
- **Engines.** (1) A pattern that is a plain literal is found with a first-character scan. (2) When the only empty-width assertions are `\A` and `\z` (and `^` `$` without `(?m)`), a lazy DFA finds where the leftmost-first match ends, a reverse DFA built from the reversed program finds where it starts, and the Pike VM runs only on that span when captures are wanted (the idea of Rust `regex-automata`). DFA states are ordered lists of NFA instructions, so a match cuts the threads of lower priority and the unanchored restart is a pseudo thread of lowest priority: leftmost-first semantics are exact. A required literal prefix lets the DFA and the Pike VM jump over text that cannot start a match. (3) Everything else (`(?m)^`, `\b`, ...) runs on the Pike VM, which uses flat arrays and an explicit stack (no recursion, so nothing overflows on long programs).
- **Text and bytes.** Text mode converts the `str` to code points once; bytes mode decodes UTF-8 while matching with Go's rule (an invalid byte is U+FFFD of width 1). The same engines serve both, so offsets are directly comparable with Go and Rust in bytes mode. Text mode offsets count code points, because Tigr strings index by code point.
- **Unicode.** `regex/_utables.tg` is generated by `tools/gen_unicode` from the tables of Go 1.27.4 (Unicode 17.0.0): general categories, scripts, aliases and the simple case folding orbits. Tables are hex range text parsed on first use, so loading the module costs nothing. `(?i)` uses the fold orbits (so `(?i)k` matches the Kelvin sign) as Go does.
- **No tuples, no Optional.** The Linux x64 native back end of DaoMai 0.2.4 cannot compile tuples and the language has no `Optional`, so engines return `list[int]` (empty means no match) and `Match.matched` says whether a match exists. A rune and its width are packed into one `int`. See `work/ecosystem/compiler-gaps-regex.md` in the coordination repository for the compiler defects found.
- **Not ported (on purpose).** One-pass DFA and bounded backtracker (the DFA plus Pike pair is enough and keeps one code path), regex sets, the multi-pattern Aho-Corasick prefilter, SIMD memchr (Tigr has no SIMD), `(?x)` extended mode, look around and back references (they are not linear time).

## Tests

```sh
powershell -NoProfile -File tests/run_tests.ps1                      # Windows x64, native build
powershell -NoProfile -File tests/run_tests.ps1 -Target linux-x64    # cross build, run in WSL
```

Set `DAOMAI` to the compiler path when `daomai` is not on `PATH`. The runner builds three programs natively (the interpreter is about 50 times slower):

| Program | What it checks | Cases |
| --- | --- | --- |
| `tests/test_corpus.tg` | every case of `tests/corpus/*_cases.txt` in bytes mode and text mode against the golden results of Go `regexp` (`tests/golden/go_*`), in three engine configurations (default, DFA forced on every input, Pike VM only); also reports agreement with Rust `regex` | 75 811 cases x 3 configurations |
| `tests/test_replace.tg` | `replace_all`, `replace_all_literal`, `split(-1)`, `split(2)`, `group_names`, bytes-mode replace against Go (`tests/golden/go_replace.txt`) | 14 612 |
| `tests/test_api.tg` | error tables (patterns that must and must not compile), limits, linear time, `Match` API, text versus bytes offsets, replace and split rules, options, engines agreeing | 164 checks |

Result: **all pass on Windows x64 and on Linux x64 (Debian in WSL2)**. Tigr equals Go on every case. The corpus is the Go regexp test data (`re2-search.txt`, `basic.dat`, `nullsubexpr.dat`, `repetition.dat`, the patterns of `find_test.go`, `parse_test.go`, `all_test.go`, `exec_test.go`, `simplify_test.go`) crossed with sample subjects, the default-option cases of the Rust regex suite (`testdata/*.toml`, 528 cases) and 12 000 generated random patterns with 4 short subjects each plus 5 000 with 2 long subjects (80 to 330 characters, they reach the DFA in the default configuration; seeds in `tools/mkcorpus`). Go and Rust themselves agree on 68 973 of the 75 811 cases (the rest are the documented syntax differences above); Tigr equals Rust on the same 68 973; with `Options.unicode = True` Tigr equals Rust on 72 814 cases. A one-off run with other seeds (151 598 fresh generated cases, not committed) also equalled Go on all three engine configurations. Regenerate the golden files with `tools/golden_go`, `tools/golden_go_replace` and `tools/golden_rust` (`cargo run --release -- run tests/corpus/go_cases.txt`; needs the `regex` 1.13.2 crate).

## Performance

2 MB of generated English text, patterns searched with find all or `is_match` (`tests/bench.tg`, same text and patterns in `tools/bench_go` and `tools/golden_rust bench`). Native release builds, one thread, same machine (Windows 10, x64). MB/s, higher is better. Linux numbers are DaoMai 0.2.4 cross builds timed from outside in WSL2 (`tests/bench_linux.sh`).

| Workload | Tigr Windows | Tigr Linux (WSL2) | Go 1.27 regexp | Rust regex 1.13 |
| --- | --- | --- | --- | --- |
| literal absent `zzzqqq` | 714 | 549 | 4393 | 16595 |
| literal rare (29 chars) | 680 | 512 | 4025 | 16152 |
| `[0-9]{4}-[0-9]{2}` absent | 174 | 107 | 23 | 30373 |
| `Holmes` count | 299 | 321 | 156 | 2916 |
| `Sherlock\|Watson\|London` count | 65 | 60 | 8.8 | 629 |
| `[a-z]+ing` count | 82 | 70 | 12.7 | 346 |
| `(\w+) (\w+)\.` captures | 20 | 17 | 6.1 | 565 |
| `\bfox\b` | 69 | 60 | 20.8 | 1672 |
| `(?i)sherlock holmes` | 159 | 103 | 14.9 | 1081 |
| `\p{Lu}\p{Ll}+` | 50 | 50 | 11.6 | 254 |
| `.*Holmes` | 83 | 56 | 11.0 | 324 |
| `(x+x+)+y` on 200 000 `x` | 167 | 106 | 9.2 | 438 |
| `(a*)*b` on 20 000 `a` | 170 | 107 | 8.3 | 53327 |

Honest reading: Tigr is 2 to 20 times faster than Go `regexp` on everything that is not a pure literal scan, because Go has no DFA (the lazy DFA of Tigr is the reason), and 4 to 300 times slower than Rust `regex`, which has SIMD literal search, required-byte prefilters and a heavily tuned DFA (the largest gaps are the rows where Rust skips the whole input with a prefilter). Go wins on the pure literal scan, where it uses assembly. Work per match is the weak spot: the `captures` row spends most of its time in the Pike VM on each found span. Compiling a typical pattern takes about 50 microseconds; a pattern with `\pL`, `\p{Greek}` and `\p{Han}` about 160 microseconds (the tables are parsed from text on every use).

## Origin

Ported designs: Go `regexp` and `regexp/syntax` 1.27.4 (https://github.com/golang/go, BSD-3-Clause, Copyright 2009 The Go Authors) and Rust `regex` 1.13.2, `regex-syntax` 0.8.12, `regex-automata` 0.4.19 (https://github.com/rust-lang/regex, MIT OR Apache-2.0, Copyright (c) 2014 The Rust Project Developers). No source code was copied; this is a Tigr implementation of the algorithms. Test data from both projects and the Unicode tables of Go (Unicode 17.0.0) are used; licenses are in `LICENSE-UPSTREAM`. The module itself is MIT OR Apache-2.0 (`LICENSE-MIT`, `LICENSE-APACHE`).