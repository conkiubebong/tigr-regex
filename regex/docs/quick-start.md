# Quick start

Install the module:

```sh
daomai install tigr-regex
```

Compile a pattern once and use the `Regex` for every search:

```tigr
import regex

def main() -> None:
    re = regex.compile("(?P<user>[a-z0-9._-]+)@(?P<host>[a-z0-9.-]+)")
    m = re.find("write to joe.p@example.org today")
    print(m.matched, m.start(0), m.end(0))    # True 9 26
    print(m.named("user"), m.group(2))        # joe.p example.org

    print(re.replace_all("a@b.c, d@e.f", "${host}:${user}"))    # b.c:a, e.f:d
    print(regex.compile(",\\s*").split("a, b,c", -1))           # ['a', 'b', 'c']
    for hit in regex.compile("\\d+").find_all("a1 b22 c333", -1):
        print(hit.text(), hit.start(0))                         # 1 1, then 22 4, then 333 8

    # bytes mode: the input is a UTF-8 byte list and offsets are byte offsets
    data = regex.str_to_utf8("héllo wörld")
    print(regex.compile("w\\pL+").find_bytes(data).start(0))    # 7

main()
```

A backslash is written twice inside a Tigr string literal: the pattern `\d+` is `"\\d+"`.

A pattern that does not compile raises `regex.RegexError`. Its `msg` says why:

```tigr
import regex

def main() -> None:
    try:
        regex.compile("a(b")
    except regex.RegexError as e:
        print(e.msg)    # regex parse error at 3: missing closing )

main()
```

Next: [matching](matching.md), [replace and split](replace-and-split.md), [syntax](syntax.md).
