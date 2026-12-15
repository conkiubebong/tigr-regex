// Throughput of Go regexp on the same text and patterns as tests/bench.tg.
// Run: go run tests/tools/bench_go/main.go
package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func makeText(n int) []byte {
	words := []string{"the", "quick", "brown", "fox", "jumps", "over", "lazy", "dog", "Sherlock", "Holmes", "walking", "talking", "regular", "expression", "engine", "Watson", "street", "London", "noise", "of", "and", "in", "a"}
	var sb strings.Builder
	seed := 12345
	for sb.Len() < n {
		seed = (seed*1103515245 + 12345) % 2147483648
		sb.WriteString(words[(seed/65536)%len(words)])
		if (seed/4096)%17 == 0 {
			sb.WriteString(".\n")
		} else {
			sb.WriteString(" ")
		}
	}
	return []byte(sb.String())
}

func bench(name, pat string, text []byte, count bool) {
	re := regexp.MustCompile(pat)
	start := time.Now()
	iters, cnt := 0, 0
	for time.Since(start) < 1500*time.Millisecond {
		if count {
			cnt = len(re.FindAllSubmatchIndex(text, -1))
		} else if re.Match(text) {
			cnt = 1
		}
		iters++
	}
	el := time.Since(start).Seconds()
	fmt.Printf("%s: %.1f MB/s (%d matches)   %s\n", name, float64(len(text))*float64(iters)/1e6/el, cnt, pat)
}

func main() {
	text := makeText(2000000)
	bench("literal absent       ", "zzzqqq", text, false)
	bench("literal rare         ", "Watson street London noise of", text, false)
	bench("class run absent     ", "[0-9]{4}-[0-9]{2}", text, false)
	bench("literal count        ", "Holmes", text, true)
	bench("alternation          ", "Sherlock|Watson|London", text, true)
	bench("word + suffix        ", "[a-z]+ing", text, true)
	bench("captures             ", `(\w+) (\w+)\.`, text, true)
	bench("word boundary        ", `\bfox\b`, text, true)
	bench("case insensitive     ", "(?i)sherlock holmes", text, true)
	bench("unicode class        ", `\p{Lu}\p{Ll}+`, text, true)
	bench("any run + literal    ", ".*Holmes", text, true)
	xs := []byte(strings.Repeat("x", 200000))
	bench("pathological (x+x+)+y", "(x+x+)+y", xs, false)
	ys := []byte(strings.Repeat("a", 20000))
	bench("pathological (a*)*b  ", "(a*)*b", ys, false)
}