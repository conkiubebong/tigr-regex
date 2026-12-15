# tigr_regex module map

Import name: `regex`. Dependencies: none. Targets: windows-x64 and linux-x64 (all tests run natively on both).

| File | Responsibility | Public names |
| --- | --- | --- |
| `regex/__init__.tg` | re-exports the public API | everything below |
| `regex/_regex.tg` | `Regex`, `Match`, `Options`: search, find all, replace, split, expand, text and bytes mode, engine choice | `Regex`, `Match`, `Options`, `compile`, `compile_with`, `match_string`, `quote_meta`, `expand_template`, `utf8_valid`, `utf8_to_str`, `str_to_utf8`, `decode_rune` |
| `regex/_parse.tg` | RE2 / Go syntax to a syntax tree, errors, repeat rules | `RegexError`, `parse_pattern`, `Node` |
| `regex/_prog.tg` | syntax tree to a program (forward, reversed), literal prefix analysis | `Prog`, `compile_tree` |
| `regex/_pike.tg` | Pike VM (captures, leftmost-first or longest) | `Pike` |
| `regex/_dfa.tg` | lazy forward and reverse DFA | `Dfa` |
| `regex/_cc.tg` | character class sets, case folding, Unicode tables access | `cc_*`, `unicode_table` |
| `regex/_util.tg` | UTF-8 decode, empty-width flags, literal search | `decode`, `ctx_flags`, `find_seq` |
| `regex/_utables.tg` | generated Unicode categories, scripts, fold orbits (`tests/tools/gen_unicode`) | none |

The `regex/` folder also holds `docs/` (user documentation), `LICENSE-MIT`, `LICENSE-APACHE`, `LICENSE-UPSTREAM` and this map. Paths here are relative to the repository root.

Internal imports: `_regex` uses `_parse`, `_prog`, `_pike`, `_dfa`, `_util`; `_dfa` uses `_prog`, `_pike`, `_util`; `_pike` uses `_prog`, `_util`; `_prog` uses `_parse`, `_cc`, `_util`; `_parse` uses `_cc`; `_util` uses `_cc`; `_cc` uses `_utables`. Files with a leading underscore are private; import from `regex`.

Tests: `tests/test_corpus.tg`, `tests/test_replace.tg`, `tests/test_api.tg` (golden data in `tests/corpus/` and `tests/golden/`), runner `tests/run_tests.ps1`. Benchmarks: `tests/bench.tg`, `tests/bench_one.tg`, `tests/bench_linux.sh`. Tools (Go and Rust, development only): `tests/tools/gen_unicode`, `tests/tools/mkcorpus`, `tests/tools/golden_go`, `tests/tools/golden_go_replace`, `tests/tools/golden_rust`, `tests/tools/bench_go`.