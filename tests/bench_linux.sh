#!/bin/bash
# Times tests/bench_one (built with --target linux-x64) from outside, because the Linux native
# back end cannot read the clock. Usage: bash tests/bench_linux.sh [path to bench_one]
# Each workload runs for about 4 seconds; the startup (text generation) is measured with 0 iterations
# and subtracted.
BIN=${1:-./tests/_bin/bench_one}
names=("literal absent" "literal rare" "class run absent" "literal count" "alternation" "word + suffix" "captures" "word boundary" "case insensitive" "unicode class" "any run + literal" "pathological (x+x+)+y" "pathological (a*)*b")
now() { date +%s.%N; }
for w in $(seq 0 12); do
  t0=$(now); $BIN $w 0 > /dev/null; t1=$(now)
  base=$(echo "$t1 - $t0" | bc -l)
  iters=1
  while true; do
    t0=$(now); out=$($BIN $w $iters); t1=$(now)
    el=$(echo "$t1 - $t0 - $base" | bc -l)
    if [ $(echo "$el > 3.0" | bc -l) = 1 ]; then break; fi
    iters=$((iters * 2))
  done
  bytes=$(echo "$out" | sed 's/.*bytes //')
  m=$(echo "$out" | sed 's/matches \([0-9]*\).*/\1/')
  printf "%-24s %8.1f MB/s (%s matches)\n" "${names[$w]}" $(echo "$bytes / 1000000 / $el" | bc -l) "$m"
done