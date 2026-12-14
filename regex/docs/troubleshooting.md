# Troubleshooting

| Symptom | Cause and fix |
|---|---|
| `\d` or `\b` does not behave as expected | A backslash must be doubled in a string literal: `"\\d"`. |
| `\w` does not match `é` | Perl classes are ASCII by default. Use `\p{L}` or set [`Options.unicode`](options.md). |
| `invalid or unsupported Perl syntax` for `(?u)` | The flag is accepted only with `Options.unicode = True`. Look around, such as `(?=`, is never supported. |
| `invalid nested repetition operator` | Patterns such as `a**` are errors, as in Go. |
| `invalid repeat count` | A count is above 1000, the minimum is above the maximum, or nested counts multiply to more than 1000. |
| `compiled regex exceeds the size limit` | Simplify the pattern or raise `Options.size_limit`. |
| `expression nests too deeply` | Groups are nested deeper than `Options.nest_limit`. |
| A replacement like `$1a` gives nothing | It names the group `1a`. Write `${1}a`. |
| Offsets differ from Go or Rust | Text mode counts code points. Use [bytes mode](matching.md#bytes-mode) for byte offsets. |
| `^` does not match in `find_at` | `find_at` sees the whole string, so `^` matches only at offset 0 (or after a newline with `(?m)`). |
| Matching is slow | Compile once instead of calling `match_string` in a loop, and use a native release build: the interpreter is far slower. |
