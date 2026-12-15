package solve

// Compiled into Domain and spliced into compiled programs — see linear.go.
// A graph arrives as adjacency over node indices: adj[u] lists (v, weight) for
// each arc u→v, nodes numbered in the graph's insertion order.

import (
	"errors"
	"sort"
)

// dmUndirected reads arcs as undirected edges: u–v is an edge when either arc
// exists, weighted by the larger of the two. Self-loops are dropped. The
// neighbours of each node are in ascending index order.
func dmUndirected(adj [][][2]int64) []map[int]int64 {
	und := make([]map[int]int64, len(adj))
	for u := range adj {
		und[u] = map[int]int64{}
	}
	for u, es := range adj {
		for _, e := range es {
			v := int(e[0])
			if v == u {
				continue
			}
			if w, ok := und[u][v]; !ok || e[1] > w {
				und[u][v] = e[1]
				und[v][u] = e[1]
			}
		}
	}
	return und
}

func dmSortedKeys(m map[int]int64) []int {
	ks := make([]int, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	return ks
}

// dmMinCut finds a global minimum cut of the graph read as undirected: the
// cheapest set of edges whose removal splits it in two. It returns the cut's
// weight and, for each node, whether it is on node 0's side.
//
// For a fixed s, the global minimum cut separates s from some t, so it is the
// least s–t maximum flow over every t. Each flow is Edmonds–Karp, stopped as
// soon as it reaches the best cut found so far, since it can no longer win.
func dmMinCut(adj [][][2]int64) (int64, []bool, error) {
	n := len(adj)
	if n < 2 {
		return 0, nil, errors.New("a cut needs a graph of at least two nodes")
	}
	und := dmUndirected(adj)
	for _, m := range und {
		for _, w := range m {
			if w < 0 {
				return 0, nil, errors.New("a cut needs non-negative edge weights")
			}
		}
	}
	type arc struct {
		to, rev int
		cap     int64
	}
	g := make([][]arc, n)
	for u := 0; u < n; u++ {
		for _, v := range dmSortedKeys(und[u]) {
			if u < v {
				w := und[u][v]
				g[u] = append(g[u], arc{v, len(g[v]), w})
				g[v] = append(g[v], arc{u, len(g[u]) - 1, w})
			}
		}
	}
	orig := make([][]int64, n)
	for u := range g {
		orig[u] = make([]int64, len(g[u]))
		for i, a := range g[u] {
			orig[u][i] = a.cap
		}
	}
	reset := func() {
		for u := range g {
			for i := range g[u] {
				g[u][i].cap = orig[u][i]
			}
		}
	}
	type step struct{ node, arc int }
	maxflow := func(s, t int, limit int64) int64 {
		var flow int64
		prev := make([]step, n)
		for limit < 0 || flow < limit {
			for i := range prev {
				prev[i] = step{-1, -1}
			}
			prev[s] = step{s, -1}
			q := []int{s}
			for len(q) > 0 && prev[t].node < 0 {
				u := q[0]
				q = q[1:]
				for i, a := range g[u] {
					if a.cap > 0 && prev[a.to].node < 0 {
						prev[a.to] = step{u, i}
						q = append(q, a.to)
					}
				}
			}
			if prev[t].node < 0 {
				break
			}
			push := int64(-1)
			for v := t; v != s; v = prev[v].node {
				c := g[prev[v].node][prev[v].arc].cap
				if push < 0 || c < push {
					push = c
				}
			}
			for v := t; v != s; v = prev[v].node {
				a := &g[prev[v].node][prev[v].arc]
				a.cap -= push
				g[v][a.rev].cap += push
			}
			flow += push
		}
		return flow
	}
	side := func() []bool {
		seen := make([]bool, n)
		seen[0] = true
		q := []int{0}
		for len(q) > 0 {
			u := q[0]
			q = q[1:]
			for _, a := range g[u] {
				if a.cap > 0 && !seen[a.to] {
					seen[a.to] = true
					q = append(q, a.to)
				}
			}
		}
		return seen
	}
	best := int64(-1)
	var bestSide []bool
	for t := 1; t < n; t++ {
		reset()
		f := maxflow(0, t, best)
		if best < 0 || f < best {
			best = f
			bestSide = side()
		}
	}
	return best, bestSide, nil
}

// dmLargestClique is the largest set of nodes all joined to one another, the
// graph read as undirected, as ascending node indices. Among cliques of the
// largest size, the first Bron–Kerbosch (with pivoting) meets is returned.
func dmLargestClique(adj [][][2]int64) []int {
	und := dmUndirected(adj)
	n := len(adj)
	var best []int
	var bk func(r, p, x []int)
	bk = func(r, p, x []int) {
		if len(p) == 0 && len(x) == 0 {
			if len(r) > len(best) {
				best = append([]int(nil), r...)
			}
			return
		}
		if len(r)+len(p) <= len(best) {
			return
		}
		// Pivot on the node of p ∪ x with the most neighbours in p.
		pivot, most := -1, -1
		for _, cand := range [][]int{p, x} {
			for _, u := range cand {
				k := 0
				for _, v := range p {
					if _, ok := und[u][v]; ok {
						k++
					}
				}
				if k > most {
					pivot, most = u, k
				}
			}
		}
		for i := 0; i < len(p); i++ {
			v := p[i]
			if _, ok := und[pivot][v]; ok {
				continue
			}
			var np, nx []int
			for _, w := range p {
				if _, ok := und[v][w]; ok {
					np = append(np, w)
				}
			}
			for _, w := range x {
				if _, ok := und[v][w]; ok {
					nx = append(nx, w)
				}
			}
			bk(append(r, v), np, nx)
			p = append(p[:i:i], p[i+1:]...)
			i--
			x = append(x, v)
		}
	}
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	bk(nil, all, nil)
	sort.Ints(best)
	return best
}

// dmLongestPath is the greatest total weight of a path from s to t that visits
// no node twice, following arcs the way they point, or -1 when t cannot be
// reached. Simple longest paths are a search with no shortcut, so the graph
// is shrunk first: a node (other than s and t) joined to exactly two others is
// a corridor, and is replaced by direct arcs between them carrying the summed
// weight. A maze's thousands of cells become its few dozen junctions.
func dmLongestPath(adj [][][2]int64, s, t int) int64 {
	n := len(adj)
	out := make([]map[int]int64, n)
	in := make([]map[int]int64, n)
	for u := range adj {
		out[u], in[u] = map[int]int64{}, map[int]int64{}
	}
	for u, es := range adj {
		for _, e := range es {
			v := int(e[0])
			if v == u {
				continue
			}
			if w, ok := out[u][v]; !ok || e[1] > w {
				out[u][v] = e[1]
				in[v][u] = e[1]
			}
		}
	}
	alive := make([]bool, n)
	for i := range alive {
		alive[i] = true
	}
	link := func(a, b int, w int64) {
		if old, ok := out[a][b]; !ok || w > old {
			out[a][b] = w
			in[b][a] = w
		}
	}
	for changed := true; changed; {
		changed = false
		for v := 0; v < n; v++ {
			if !alive[v] || v == s || v == t {
				continue
			}
			nb := map[int]bool{}
			for u := range in[v] {
				nb[u] = true
			}
			for u := range out[v] {
				nb[u] = true
			}
			if len(nb) != 2 {
				continue
			}
			var ab []int
			for u := range nb {
				ab = append(ab, u)
			}
			sort.Ints(ab)
			a, b := ab[0], ab[1]
			if wa, ok := in[v][a]; ok {
				if wb, ok := out[v][b]; ok {
					link(a, b, wa+wb)
				}
			}
			if wb, ok := in[v][b]; ok {
				if wa, ok := out[v][a]; ok {
					link(b, a, wb+wa)
				}
			}
			for _, u := range ab {
				delete(out[u], v)
				delete(in[u], v)
			}
			out[v], in[v] = map[int]int64{}, map[int]int64{}
			alive[v] = false
			changed = true
		}
	}
	type edge struct {
		to int
		w  int64
	}
	g := make([][]edge, n)
	for u := 0; u < n; u++ {
		for _, v := range dmSortedKeys(out[u]) {
			g[u] = append(g[u], edge{v, out[u][v]})
		}
	}
	best := int64(-1)
	seen := make([]bool, n)
	var dfs func(u int, d int64)
	dfs = func(u int, d int64) {
		if u == t {
			if d > best {
				best = d
			}
			return
		}
		seen[u] = true
		for _, e := range g[u] {
			if !seen[e.to] {
				dfs(e.to, d+e.w)
			}
		}
		seen[u] = false
	}
	dfs(s, 0)
	return best
}

// dmCutEdges lists the edges a cut severs, the graph read as undirected, each
// once and oriented from node 0's side: by that end's index, then the other's.
func dmCutEdges(adj [][][2]int64, side []bool) [][2]int {
	und := dmUndirected(adj)
	var out [][2]int
	for u := range und {
		if !side[u] {
			continue
		}
		for _, v := range dmSortedKeys(und[u]) {
			if !side[v] {
				out = append(out, [2]int{u, v})
			}
		}
	}
	return out
}

// dmGridAdj is the adjacency of a grid's walkable cells (mask, row-major),
// each joined to its walkable orthogonal neighbours with weight 1. slope, when
// not nil, holds for each cell the one direction it may be left in — 0 up,
// 1 down, 2 left, 3 right — or -1 for any.
func dmGridAdj(rows, cols int, mask []bool, slope []int8) [][][2]int64 {
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	adj := make([][][2]int64, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			i := r*cols + c
			if !mask[i] {
				continue
			}
			for k, d := range dirs {
				if slope != nil && slope[i] >= 0 && int(slope[i]) != k {
					continue
				}
				nr, nc := r+d[0], c+d[1]
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || !mask[nr*cols+nc] {
					continue
				}
				adj[i] = append(adj[i], [2]int64{int64(nr*cols + nc), 1})
			}
		}
	}
	return adj
}

// dmSlopeOf is the direction a slope character forces, or -1.
func dmSlopeOf(s string) int8 {
	switch s {
	case "^":
		return 0
	case "v":
		return 1
	case "<":
		return 2
	case ">":
		return 3
	}
	return -1
}

// dmGridLinks is the adjacency of a grid's walkable cells (mask, row-major)
// to their walkable neighbours, four of them or, with diag, eight.
func dmGridLinks(rows, cols int, mask []bool, diag bool) [][][2]int64 {
	dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
	if !diag {
		dirs = dirs[:4]
	}
	adj := make([][][2]int64, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			i := r*cols + c
			if !mask[i] {
				continue
			}
			for _, d := range dirs {
				nr, nc := r+d[0], c+d[1]
				if nr >= 0 && nr < rows && nc >= 0 && nc < cols && mask[nr*cols+nc] {
					adj[i] = append(adj[i], [2]int64{int64(nr*cols + nc), 1})
				}
			}
		}
	}
	return adj
}

// dmComponentGroups splits the nodes into connected pieces, the arcs read as
// undirected, keeping only the nodes keep allows (nil keeps all). Each piece
// lists its members in ascending index order, and the pieces come in the
// order of their first member.
func dmComponentGroups(adj [][][2]int64, keep []bool) [][]int {
	n := len(adj)
	und := make([][]int, n)
	for u, es := range adj {
		for _, e := range es {
			v := int(e[0])
			und[u] = append(und[u], v)
			und[v] = append(und[v], u)
		}
	}
	seen := make([]bool, n)
	var groups [][]int
	for s := 0; s < n; s++ {
		if seen[s] || (keep != nil && !keep[s]) {
			continue
		}
		seen[s] = true
		group := []int{s}
		for q := []int{s}; len(q) > 0; {
			u := q[0]
			q = q[1:]
			for _, v := range und[u] {
				if !seen[v] {
					seen[v] = true
					group = append(group, v)
					q = append(q, v)
				}
			}
		}
		sort.Ints(group)
		groups = append(groups, group)
	}
	return groups
}

// dmGroupSizes is each piece's size, largest first.
func dmGroupSizes(groups [][]int) []int64 {
	out := make([]int64, len(groups))
	for i, g := range groups {
		out[i] = int64(len(g))
	}
	sort.Slice(out, func(i, j int) bool { return out[i] > out[j] })
	return out
}
