package solve

// Compiled into Domain and spliced into compiled programs — see linear.go.

import (
	"fmt"
	"sort"
)

// dmMapRanges sends inclusive ranges [lo, hi] through rules written as AoC
// writes them, [destination, source, length]: the part of a range inside
// [source, source+length-1] moves by destination-source, and any part no
// rule covers keeps its value. The result is sorted and merged (overlapping
// or adjacent ranges coalesce), so it stays as small as the ranges allow.
func dmMapRanges(ranges [][2]int64, rules [][]int64) ([][2]int64, error) {
	type rule struct{ lo, hi, shift int64 }
	rs := make([]rule, len(rules))
	for i, r := range rules {
		if len(r) != 3 {
			return nil, fmt.Errorf("rule %d has %d numbers; a rule is [destination, source, length]", i, len(r))
		}
		if r[2] < 0 {
			return nil, fmt.Errorf("rule %d has a negative length", i)
		}
		rs[i] = rule{r[1], r[1] + r[2] - 1, r[0] - r[1]}
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].lo < rs[j].lo })
	var out [][2]int64
	for i, rg := range ranges {
		lo, hi := rg[0], rg[1]
		if lo > hi {
			return nil, fmt.Errorf("range %d is inverted: [%d, %d]", i, lo, hi)
		}
		for _, r := range rs {
			if r.hi < r.lo || r.hi < lo || r.lo > hi {
				continue
			}
			if lo < r.lo {
				out = append(out, [2]int64{lo, r.lo - 1})
				lo = r.lo
			}
			top := min(hi, r.hi)
			out = append(out, [2]int64{lo + r.shift, top + r.shift})
			lo = top + 1
			if lo > hi {
				break
			}
		}
		if lo <= hi {
			out = append(out, [2]int64{lo, hi})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	merged := make([][2]int64, 0, len(out))
	for _, r := range out {
		if n := len(merged); n > 0 && r[0] <= merged[n-1][1]+1 {
			merged[n-1][1] = max(merged[n-1][1], r[1])
			continue
		}
		merged = append(merged, r)
	}
	return merged, nil
}
