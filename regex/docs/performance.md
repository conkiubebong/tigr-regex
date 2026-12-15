# Performance

The figures below were recorded for release 0.1.0. They depend on the machine and the compiler version; measure your own case.

2 MB of generated English text, patterns searched with find all or `is_match` (`tests/bench.tg`; same text and patterns in `tests/tools/bench_go` and `tests/tools/golden_rust bench`). Native release builds, one thread, one machine (Windows 10, x64). MB/s, higher is better. The Linux numbers are DaoMai 0.2.4 cross builds timed from outside in WSL2 (`tests/bench_linux.sh`).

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

Reading the Windows column:

- Go wins on the two pure literal scans that find nothing or almost nothing, where it uses assembly (about 6 times faster).
- On the other rows Tigr is about 2 to 20 times faster than Go `regexp`; Go has no DFA.
- Rust `regex` is faster on every row, from under 3 times to about 300 times. It has SIMD literal search, required-byte prefilters and a heavily tuned DFA; the largest gaps are the rows where a prefilter skips the whole input.
- Work per match is the weak spot: the captures row runs the Pike VM on each found span.

Compiling a typical pattern took about 50 microseconds, and a pattern with `\pL`, `\p{Greek}` and `\p{Han}` about 160 microseconds (no benchmark in the repository reproduces these two figures). The Unicode tables are parsed from text each time a pattern that needs them is compiled, so compile once and reuse the `Regex`.
