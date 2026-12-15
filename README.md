# tigr_regex

Regular expressions for Tigr with the syntax and the semantics of Go `regexp` (RE2). Matching takes time linear in the input: there is no backtracking and no catastrophic pattern. It has numbered and named captures, find all, replace with `$1` / `${name}` expansion, split, a text mode (`str`) and a bytes mode (UTF-8 in `list[int]`), Unicode classes and case folding, and limits on patterns. Tested on Windows x64 and Linux x64.

## Install

```sh
daomai install tigr_regex
```

## Quick start

```tigr
import regex

def main() -> None:
    re = regex.compile("(?P<user>[a-z0-9._-]+)@(?P<host>[a-z0-9.-]+)")
    m = re.find("write to joe.p@example.org today")
    print(m.matched, m.start(0), m.end(0))    # True 9 26
    print(m.named("user"), m.group(2))        # joe.p example.org

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `regex` | `compile`, `compile_with`, `Regex`, `Match`, `Options`, `RegexError` and helpers | [Quick start](regex/docs/quick-start.md), [matching](regex/docs/matching.md), [replace and split](regex/docs/replace-and-split.md), [syntax](regex/docs/syntax.md) |

Full index: [regex/docs/README.md](regex/docs/README.md). Licence: MIT or Apache-2.0; upstream notices are in [LICENSE-UPSTREAM](regex/LICENSE-UPSTREAM).
