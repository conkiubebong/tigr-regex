// Builds tests/corpus/go_cases.txt: pattern/input pairs taken from the Go regexp test data
// (BSD-3-Clause, The Go Authors) plus generated random patterns. One case per line:
// hex(pattern) TAB hex(input). Run from the repository root:
//   go run tests/tools/mkcorpus/main.go > tests/corpus/go_cases.txt
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

var out *bufio.Writer
var seen = map[string]bool{}

func emit(p, s string) {
	k := p + "\x00" + s
	if seen[k] {
		return
	}
	seen[k] = true
	fmt.Fprintf(out, "%s\t%s\n", hex.EncodeToString([]byte(p)), hex.EncodeToString([]byte(s)))
}

var defaultInputs = []string{"", "a", "ab", "abc", "aaa", "xaby", "ABC abc", "a\nb\nc", "foo bar_baz 123", "é日本語 z", "a.b*c", "0123456789", "  \t x ", "abab abab", "aXbXc", "\xff\xfeab"}

func main() {
	out = bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	root := filepath.Join(runtime.GOROOT(), "src", "regexp")
	fromSearch(filepath.Join(root, "testdata", "re2-search.txt"))
	for _, f := range []string{"basic.dat", "nullsubexpr.dat", "repetition.dat"} {
		fromDat(filepath.Join(root, "testdata", f))
	}
	fromFindTests(filepath.Join(root, "find_test.go"))
	fromStrings(filepath.Join(root, "syntax", "parse_test.go"))
	fromStrings(filepath.Join(root, "all_test.go"))
	fromStrings(filepath.Join(root, "syntax", "prog_test.go"))
	fromStrings(filepath.Join(root, "syntax", "simplify_test.go"))
	fromStrings(filepath.Join(root, "exec_test.go"))
	generated()
}

func unq(s string) (string, bool) {
	r, err := strconv.Unquote(s)
	return r, err == nil
}

func fromSearch(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(b), "\n")
	var strs, res []string
	mode := ""
	flush := func() {
		for _, r := range res {
			for _, s := range strs {
				emit(r, s)
			}
		}
		strs, res = nil, nil
	}
	for _, l := range lines {
		l = strings.TrimRight(l, "\r")
		switch {
		case l == "strings":
			flush()
			mode = "s"
		case l == "regexps":
			mode = "r"
		case strings.HasPrefix(l, "\""):
			if u, ok := unq(l); ok {
				if mode == "s" {
					strs = append(strs, u)
				} else if mode == "r" {
					res = append(res, u)
				}
			}
		}
	}
	flush()
}

func fromDat(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Split(strings.TrimRight(l, "\r"), "\t")
		var fs []string
		for _, x := range f {
			if x != "" {
				fs = append(fs, x)
			}
		}
		if len(fs) < 3 || strings.HasPrefix(fs[0], "#") || strings.HasPrefix(fs[0], "NOTE") {
			continue
		}
		pat, in := fs[1], fs[2]
		if in == "NULL" {
			in = ""
		}
		in = strings.NewReplacer("\\n", "\n").Replace(in)
		emit(pat, in)
		for _, d := range defaultInputs[:6] {
			emit(pat, d)
		}
	}
}

func lits(e ast.Expr) []string {
	var r []string
	ast.Inspect(e, func(n ast.Node) bool {
		if bl, ok := n.(*ast.BasicLit); ok && bl.Kind == token.STRING {
			if u, ok := unq(bl.Value); ok {
				r = append(r, u)
			}
		}
		return true
	})
	return r
}

func fromFindTests(path string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		panic(err)
	}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Names) == 0 || (vs.Names[0].Name != "findTests" && vs.Names[0].Name != "findTests2") {
				continue
			}
			for _, v := range vs.Values {
				cl, ok := v.(*ast.CompositeLit)
				if !ok {
					continue
				}
				for _, el := range cl.Elts {
					c, ok := el.(*ast.CompositeLit)
					if !ok || len(c.Elts) < 2 {
						continue
					}
					p := lits(c.Elts[0])
					s := lits(c.Elts[1])
					if len(p) == 1 && len(s) == 1 {
						emit(p[0], s[0])
						for _, d := range defaultInputs[:5] {
							emit(p[0], d)
						}
					}
				}
			}
		}
	}
}

// fromStrings takes every string literal of a Go test file as a pattern and as a subject.
func fromStrings(path string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return
	}
	var all []string
	ast.Inspect(f, func(n ast.Node) bool {
		if bl, ok := n.(*ast.BasicLit); ok && bl.Kind == token.STRING {
			if u, ok := unq(bl.Value); ok && len(u) < 80 {
				all = append(all, u)
			}
		}
		return true
	})
	for _, p := range all {
		for _, d := range defaultInputs {
			emit(p, d)
		}
	}
}

var atoms = []string{"a", "b", "c", "A", "é", ".", "[ab]", "[^a]", "\\d", "\\w", "\\s", "\\b", "^", "$", "(?i:a)", "[a-c]", "x", "日", "\\pL", "[[:alpha:]]", "(?s:.)", "\\n", "\\B", "\\A", "\\z", "(?m:^)", "(?m:$)"}
var quants = []string{"", "", "", "*", "+", "?", "*?", "+?", "??", "{2}", "{1,2}", "{0,3}", "{2,}", "{1,2}?"}

func genRe(r *rand.Rand, depth int) string {
	n := 1 + r.Intn(4)
	var alts []string
	na := 1
	if r.Intn(4) == 0 {
		na = 2 + r.Intn(2)
	}
	for ; na > 0; na-- {
		var sb strings.Builder
		for i := 0; i < n; i++ {
			var a string
			if depth > 0 && r.Intn(4) == 0 {
				g := genRe(r, depth-1)
				switch r.Intn(3) {
				case 0:
					a = "(" + g + ")"
				case 1:
					a = "(?:" + g + ")"
				default:
					a = "(?P<n" + strconv.Itoa(r.Intn(100)) + ">" + g + ")"
				}
			} else {
				a = atoms[r.Intn(len(atoms))]
			}
			sb.WriteString(a + quants[r.Intn(len(quants))])
		}
		alts = append(alts, sb.String())
	}
	return strings.Join(alts, "|")
}

var inAlpha = []string{"a", "b", "c", "A", "é", " ", "\n", "x", "日", "1", "_", "ab", "abc", "aa"}

func genIn(r *rand.Rand) string {
	n := r.Intn(12)
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteString(inAlpha[r.Intn(len(inAlpha))])
	}
	return sb.String()
}

func genLong(r *rand.Rand) string {
	n := 80 + r.Intn(250)
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteString(inAlpha[r.Intn(len(inAlpha))])
	}
	return sb.String()
}

func generated() {
	r := rand.New(rand.NewSource(20261212))
	for i := 0; i < 12000; i++ {
		p := genRe(r, 2)
		for j := 0; j < 4; j++ {
			emit(p, genIn(r))
		}
	}
	// long subjects: they cross the DFA threshold of the default engine choice
	r2 := rand.New(rand.NewSource(20261213))
	for i := 0; i < 5000; i++ {
		p := genRe(r2, 2)
		for j := 0; j < 2; j++ {
			emit(p, genLong(r2))
		}
	}
}