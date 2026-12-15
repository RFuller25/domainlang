package solve

// Compiled into Domain and spliced into compiled programs — see linear.go.

import (
	"sort"
)

// dmCompress replaces each value of each column by its rank among that
// column's distinct values, from 0. With gaps, ranks are doubled, so two
// values that were not adjacent stay one cell apart and a flood fill on the
// compressed grid cannot leak between them.
func dmCompress(cols [][]int64, gaps bool) [][]int64 {
	out := make([][]int64, len(cols))
	for k, col := range cols {
		vals := append([]int64(nil), col...)
		sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
		rank := map[int64]int64{}
		for _, v := range vals {
			if _, ok := rank[v]; !ok {
				rank[v] = int64(len(rank))
			}
		}
		out[k] = make([]int64, len(col))
		for i, v := range col {
			r := rank[v]
			if gaps {
				r *= 2
			}
			out[k][i] = r
		}
	}
	return out
}
