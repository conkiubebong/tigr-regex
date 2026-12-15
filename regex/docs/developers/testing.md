# Testing

Run from the repository root (the tests are not part of the installed package):

```sh
powershell -NoProfile -File tests/run_tests.ps1                      # Windows x64, native build
powershell -NoProfile -File tests/run_tests.ps1 -Target linux-x64    # cross build, run in WSL
```

Set `DAOMAI` to the compiler path when `daomai` is not on `PATH`. The runner builds three programs natively, because the interpreter is far slower.

| Program | What it checks | Cases |
| --- | --- | --- |
| `tests/test_corpus.tg` | every case of `tests/corpus/*_cases.txt` in bytes mode and text mode against the golden results of Go `regexp` (`tests/golden/go_*`), in three engine configurations (default, DFA forced on every input, Pike VM only); also reports agreement with Rust `regex` | 75 811 cases x 3 configurations |
| `tests/test_replace.tg` | `replace_all`, `replace_all_literal`, `split(-1)`, `split(2)`, `group_names` and bytes-mode replace against Go (`tests/golden/go_replace.txt`) | 14 612 |
| `tests/test_api.tg` | patterns that must and must not compile, limits, linear time, the `Match` API, text versus bytes offsets, replace and split rules, options, engines agreeing | 164 checks |

All pass on Windows x64 and on Linux x64, and Tigr equals Go on every case.

## Corpus

The corpus is the Go regexp test data (`re2-search.txt`, `basic.dat`, `nullsubexpr.dat`, `repetition.dat`, patterns from the Go test files), crossed with sample subjects, the default-option cases of the Rust regex suite (`testdata/*.toml`, 528 cases), 12 000 generated random patterns with 4 short subjects each, and 5 000 with 2 long subjects (80 to 330 pieces; they reach the DFA in the default configuration). The seeds are in `tests/tools/mkcorpus`.

Go and Rust agree on 68 973 of the 75 811 cases; the rest are the documented [syntax differences](../syntax.md#differences-from-rust-regex). Tigr equals Rust on the same 68 973, and with `Options.unicode = True` on 72 814 cases. A one-off run with other seeds (151 598 fresh generated cases, not committed) also equalled Go in all three engine configurations.

## Golden files

Regenerate them with `tests/tools/golden_go`, `tests/tools/golden_go_replace` and `tests/tools/golden_rust` (`cargo run --release -- run tests/corpus/go_cases.txt`; it needs the `regex` 1.13.2 crate).

## Benchmarks

`tests/bench.tg` times itself and needs `--path tests/clock_win` (Windows x64). On Linux build `tests/bench_one.tg` and time it with `tests/bench_linux.sh`. Results are on the [performance](../performance.md) page.
