# Options and limits

Create `regex.Options()`, change its fields, and pass it to `regex.compile_with`.

| Field | Default | Meaning |
|---|---|---|
| `unicode` | `False` | Unicode aware `\d \s \w \b \B`, see [syntax](syntax.md) |
| `longest` | `False` | leftmost-longest matching |
| `max_pattern_len` | 100000 | characters in the pattern |
| `nest_limit` | 250 | nesting depth of groups |
| `size_limit` | 100000 | instructions of the compiled program (`a{1000}` is about 1000) |
| `use_dfa` | `True` | `False` runs without the lazy DFA |
| `dfa_state_limit` | 2000 | DFA states kept; when full, the cache is cleared and the scan retried once, then the Pike VM takes over |
| `dfa_min_len` | 64 | inputs shorter than this skip the DFA, which costs more to build than it saves |

Two further limits are fixed, as in Go: a repeat count of `{n,m}` is at most 1000, and nested counts may not multiply to more than 1000.

## Memory

Memory is bounded by these limits. The Pike VM keeps two thread queues, each with `instructions * 2 * (groups + 1)` capture integers. A DFA stops adding states at `dfa_state_limit` states or about 8 million transition entries.

## Untrusted patterns

Lower `max_pattern_len` and `size_limit` for patterns that come from users, and catch `RegexError`.

```tigr
import regex

def main() -> None:
    o = regex.Options()
    o.size_limit = 500
    try:
        regex.compile_with("a{1000}", o)
    except regex.RegexError as e:
        print(e.msg)    # compiled regex exceeds the size limit of 500 instructions

main()
```
