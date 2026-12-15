// Writes tests/golden/go_replace.txt: for a sample of the corpus, the results of Go
// ReplaceAllString, ReplaceAllLiteralString, Split(s, -1), Split(s, 2) and the
// SubexpNames. Fields (tab separated, hex): pattern, input, template, replace,
// replace_literal, split_all (pieces joined by 0x01, preceded by "n:" count), split_2, names.
// Run: go run tests/tools/golden_go_replace/main.go tests/corpus/go_cases.txt > tests/golden/go_replace.txt
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var templates = []string{"$0", "<$1>", "${1}x", "$n1", "$$ $", "[$2$1]", "$1$", "${x", "$10", "${n1}${n2}", "-"}

func h(s string) string { return hex.EncodeToString([]byte(s)) }

func split(re *regexp.Regexp, s string, n int) string {
	p := re.Split(s, n)
	return strconv.Itoa(len(p)) + ":" + h(strings.Join(p, "\x01"))
}

func main() {
	f, _ := os.Open(os.Args[1])
	defer f.Close()
	w := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer w.Flush()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	i := 0
	for sc.Scan() {
		i++
		if i%5 != 0 {
			continue
		}
		parts := strings.Split(sc.Text(), "\t")
		pb, _ := hex.DecodeString(parts[0])
		ib, _ := hex.DecodeString(parts[1])
		re, err := regexp.Compile(string(pb))
		if err != nil || !utf8Valid(string(ib)) {
			continue
		}
		tpl := templates[(i/5)%len(templates)]
		s := string(ib)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", parts[0], parts[1], h(tpl),
			h(re.ReplaceAllString(s, tpl)), h(re.ReplaceAllLiteralString(s, tpl)),
			split(re, s, -1), split(re, s, 2), h(strings.Join(re.SubexpNames(), "\x01")))
	}
}

func utf8Valid(s string) bool { return utf8.ValidString(s) }
