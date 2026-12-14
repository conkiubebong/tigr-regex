# Replace and split

## Replace

| Method | Result |
|---|---|
| `re.replace_all(s, template)` | `str`, template expanded for each match |
| `re.replace_all_literal(s, repl)` | `str`, `repl` inserted as written |
| `re.replace_n(s, repl, expand, count)` | at most `count` replacements (`count < 0`: all); `expand` turns template expansion on |
| `re.replace_all_bytes(b, template)` | `list[int]`; `b` is UTF-8 bytes, `template` is a `str` |

In a template, `$1`, `${1}`, `$name`, `${name}` and `$$` expand as in Go. A group that does not exist or did not take part expands to nothing. The name after `$` is as long as possible, so `$1a` means the group named `1a`; write `${1}a` for group 1 followed by `a`.

```tigr
import regex

def main() -> None:
    re = regex.compile("(x)")
    print(re.replace_all("x", "${1}a"))                     # xa
    print(re.replace_all("x", "[$1a]"))                     # []
    print(re.replace_all_literal("axb", "$1"))              # a$1b
    print(regex.compile("a").replace_n("aaaa", "b", False, 2))    # bbaa
    print(regex.compile("a*").replace_all("baaac", "-"))    # -b-c-

main()
```

## Split

| Method | Result |
|---|---|
| `re.split(s, limit)` | `list[str]` |
| `re.split_bytes(b, limit)` | `list[list[int]]` |

The rules are those of Go `Split`:

- `limit < 0` returns every piece.
- `limit > 0` returns at most `limit` pieces; the last one is the unsplit rest.
- `limit == 0` returns an empty list.
- An empty input with a non-empty pattern returns one empty piece.

```tigr
import regex

def main() -> None:
    print(regex.compile(",\\s*").split("a, b,c,   d", -1))    # ['a', 'b', 'c', 'd']
    print(regex.compile(",").split("a,b,c", 2))               # ['a', 'b,c']
    print(regex.compile("").split("abc", -1))                 # ['a', 'b', 'c']

main()
```
