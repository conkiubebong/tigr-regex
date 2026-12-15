// Reads tests/corpus/*.txt (hex(pattern) TAB hex(input)) and writes, for each case, the
// result of Go regexp.FindAllSubmatchIndex: "E" (does not compile) or the matches as
// "s,e,s,e;s,e,..." (empty line: no match). Run from the repository root:
//   go run tests/tools/golden_go/main.go tests/corpus/go_cases.txt > tests/golden/go_go_cases.txt
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	w := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer w.Flush()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	cache := map[string]*regexp.Regexp{}
	bad := map[string]bool{}
	for sc.Scan() {
		parts := strings.Split(sc.Text(), "\t")
		pb, _ := hex.DecodeString(parts[0])
		ib, _ := hex.DecodeString(parts[1])
		p := string(pb)
		if bad[p] {
			fmt.Fprintln(w, "E")
			continue
		}
		re, ok := cache[p]
		if !ok {
			var err error
			re, err = regexp.Compile(p)
			if err != nil {
				bad[p] = true
				fmt.Fprintln(w, "E")
				continue
			}
			if len(cache) > 64 {
				cache = map[string]*regexp.Regexp{}
			}
			cache[p] = re
		}
		ms := re.FindAllSubmatchIndex(ib, -1)
		var sb strings.Builder
		for i, m := range ms {
			if i > 0 {
				sb.WriteByte(';')
			}
			for j, x := range m {
				if j > 0 {
					sb.WriteByte(',')
				}
				sb.WriteString(strconv.Itoa(x))
			}
		}
		fmt.Fprintln(w, sb.String())
	}
}