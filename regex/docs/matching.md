# Matching

## Compile

| Call | Result |
|---|---|
| `regex.compile(pattern)` | `Regex` with default options |
| `regex.compile_with(pattern, opts)` | `Regex` with a [`regex.Options()`](options.md) |

Both raise `regex.RegexError`. A `Regex` has `pattern`, `num_groups()`, `group_names()` (index 0 is `""`, unnamed groups are `""`) and `group_index(name)` (-1 when there is no such group).

## Text mode

Text mode takes a `str`. Offsets count code points.

| Method | Result |
|---|---|
| `re.is_match(s)` | `bool` |
| `re.find(s)`, `re.find_at(s, start)` | `Match` (`m.matched` is `False` when nothing matched) |
| `re.find_index(s)` | `[start, end]` or `[]` |
| `re.find_all(s, limit)` | `list[Match]`, `limit < 0` for all |
| `re.find_all_index(s, limit)` | `list[list[int]]` of `[start, end]` |

`find_at` still sees the whole string: `^` does not match at `start > 0`.

## Match

| Member | Meaning |
|---|---|
| `matched` | whether a match exists |
| `start(i)`, `end(i)` | offsets of group `i` (0 is the whole match), -1 when the group did not take part |
| `span(i)` | `[start, end]`, or `[]` |
| `participated(i)` | whether group `i` took part |
| `group(i)`, `text()` | string of group `i` (of the whole match); `""` when it did not take part |
| `group_bytes(i)` | the bytes of group `i` in bytes mode, the code points in text mode |
| `named(name)` | string of the named group, `""` when absent |
| `group_index(name)`, `num_groups()` | group number of a name, number of groups |

```tigr
import regex

def main() -> None:
    re = regex.compile("(?P<year>\\d{4})-(?P<month>\\d{2})(-(?P<day>\\d{2}))?")
    print(re.num_groups(), re.group_index("month"))     # 4 2
    for m in re.find_all("on 2024-05 and 2025-06-07", -1):
        print(m.text(), m.participated(4), m.named("day"))
    print(re.find_index("on 2024-05"))                  # [3, 10]

main()
```

## Empty matches

Empty matches follow Go: an empty match right after a match is skipped. `a*` on `baaab` gives `[0, 0]`, `[1, 4]`, `[5, 5]`.

## Bytes mode

Bytes mode takes a `list[int]` holding UTF-8. Offsets count bytes, the same offsets as Go `regexp` and Rust `regex::bytes`. An invalid byte is the character U+FFFD with width one.

| Method | Result |
|---|---|
| `re.is_match_bytes(b)` | `bool` |
| `re.find_bytes(b)`, `re.find_bytes_at(b, start)` | `Match` |
| `re.find_index_bytes(b)` | `[start, end]` or `[]` |
| `re.find_all_bytes(b, limit)` | `list[Match]` |
| `re.find_all_submatch_index_bytes(b, limit)` | flat `list[int]`, `2 * (groups + 1)` offsets per match, -1 for a group that did not take part |

`replace_all_bytes` and `split_bytes` are on the [replace and split](replace-and-split.md) page.

## Helpers

| Function | Result |
|---|---|
| `regex.match_string(pattern, s)` | `bool`; compiles the pattern on every call |
| `regex.quote_meta(s)` | `s` with regex metacharacters escaped |
| `regex.expand_template(template, match)` | the template filled with the groups of `match` |
| `regex.str_to_utf8(s)` | UTF-8 bytes of `s` |
| `regex.utf8_to_str(b, start, end)` | the string of `b[start:end]`, invalid bytes become U+FFFD |
| `regex.utf8_valid(b)` | whether `b` is valid UTF-8 |
| `regex.decode_rune(b, pos)` | `rune \| (width << 24)` at `pos`; -1 at the end or on an invalid sequence |

```tigr
import regex

def main() -> None:
    b = regex.str_to_utf8("né")
    v = regex.decode_rune(b, 1)
    print(v & 16777215, v >> 24)                      # 233 2
    print(regex.utf8_valid(b), regex.utf8_valid([255]))    # True False
    print(regex.utf8_to_str(b, 0, len(b)))            # né
    print(regex.match_string("^n", "né"))             # True
    print(regex.quote_meta("1+1"))                    # 1\+1

main()
```
