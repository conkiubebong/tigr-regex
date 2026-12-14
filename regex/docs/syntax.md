# Syntax

The syntax is that of Go `regexp/syntax` with Perl flags.

| Kind | Forms |
|---|---|
| Literals and escapes | `\n` `\t` `\x41` `\x{1F600}` `\101` `\Q...\E` |
| Classes | `.` `[a-z]` `[^a-z]` `[[:alpha:]]` `[[:^digit:]]` |
| Perl classes (ASCII) | `\d` `\s` `\w` `\D` `\S` `\W` |
| Unicode classes | `\pL` `\p{Greek}` `\PL` `\p{^Greek}` |
| Anchors | `^` `$` `\A` `\z` `\b` `\B` |
| Groups | `( )` `(?: )` `(?P<name> )` `(?<name> )` |
| Flags | `i` `m` `s` `U`, as `(?i)`, `(?i: )` or `(?i-s)` |
| Repetition | `*` `+` `?` `{n}` `{n,}` `{n,m}`, lazy forms `*?` `+?` `??` `{n,m}?` |
| Alternation | `a\|b` |

Unicode classes cover the general categories and scripts of Unicode 17, by short name or long name (such as `\p{Uppercase_Letter}`), plus `\p{Any}`, `\p{Assigned}` and `\p{Ascii}`.

Back references (`\1`) and look around (`(?=`, `(?<!`) are not supported, as in RE2: they cannot be matched in linear time. They raise `RegexError`. The extended mode `(?x)` is not supported either.

## Options that change the meaning

[`Options`](options.md) can switch on two behaviours that are not the Go default:

- `unicode = True`: `\d` `\s` `\w` `\b` `\B` are Unicode aware as in Rust `regex`, and the flag `(?u)` / `(?-u)` is accepted. In the default mode that flag is an error, as in Go.
- `longest = True`: leftmost-longest instead of leftmost-first (POSIX style, Go `Longest()`). It uses the Pike VM only.

```tigr
import regex

def main() -> None:
    o = regex.Options()
    o.unicode = True
    print(regex.compile("\\w").is_match("é"))              # False
    print(regex.compile_with("\\w", o).is_match("é"))      # True
    p = regex.Options()
    p.longest = True
    print(regex.compile("a|ab").find("ab").text())         # a
    print(regex.compile_with("a|ab", p).find("ab").text())    # ab

main()
```

## Differences from Rust regex

Rust `regex` follows its own rules:

- Nested repetition such as `a**` is an error here and in Go; Rust accepts it.
- `\101` octal escapes and `\p{^X}` are accepted here; Rust rejects them.
- Duplicate group names are accepted here; Rust rejects them.
- In bytes mode an invalid UTF-8 byte is U+FFFD of width one, so `.` matches it; Rust `regex::bytes` does not.
- `\b{start}` style assertions do not exist here.
