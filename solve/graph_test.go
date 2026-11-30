package solve

import (
	"slices"
	"strings"
	"testing"
)

// named builds index adjacency from "a b" pairs (weight 1), numbering nodes
// in first-seen order, and returns the names too.
func named(pairs string) ([][][2]int64, []string) {
	idx := map[string]int{}
	var names []string
	var adj [][][2]int64
	id := func(s string) int {
		if i, ok := idx[s]; ok {
			return i
		}
		idx[s] = len(names)
		names = append(names, s)
		adj = append(adj, nil)
		return len(names) - 1
	}
	for _, f := range strings.Split(strings.TrimSpace(pairs), "\n") {
		w := strings.Fields(f)
		a := id(w[0])
		for _, x := range w[1:] {
			b := id(x)
			adj[a] = append(adj[a], [2]int64{int64(b), 1})
		}
	}
	return adj, names
}

// AoC 2023 day 25's example: cutting three wires leaves groups of 9 and 6.
func TestMinCut(t *testing.T) {
	adj, _ := named(`jqt rhn xhk nvd
rsh frs pzl lsr
xhk hfx
cmg qnr nvd lhk bvb
rhn xhk bvb hfx
bvb xhk hfx
pzl lsr hfx nvd
qnr nvd
ntq jqt hfx bvb xhk
nvd lhk
lsr lhk
rzs qnr cmg lsr rsh
frs qnr lhk lsr`)
	cut, side, err := MinCut(adj)
	if err != nil {
		t.Fatal(err)
	}
	k := 0
	for _, b := range side {
		if b {
			k++
		}
	}
	if cut != 3 || k*(len(side)-k) != 54 {
		t.Fatalf("cut %d, sides %d and %d", cut, k, len(side)-k)
	}
}

// AoC 2024 day 23's example: the LAN party is co,de,ka,ta.
func TestLargestClique(t *testing.T) {
	adj, names := named(`kh tc
qp kh
de cg
ka co
yn aq
qp ub
cg tb
vc aq
tb ka
wh tc
yn cg
kh ub
ta co
de co
tc td
tb wq
wh td
ta ka
td qp
aq cg
wq ub
ub vc
de ta
wq aq
wq vc
wh yn
ka de
kh ta
co tc
wh qp
tb vc
td yn`)
	var got []string
	for _, i := range LargestClique(adj) {
		got = append(got, names[i])
	}
	slices.Sort(got)
	if strings.Join(got, ",") != "co,de,ka,ta" {
		t.Fatalf("got %v", got)
	}
}

// AoC 2023 day 23's example maze, both parts: 94 with slopes, 154 without.
func TestLongestPath(t *testing.T) {
	maze := strings.Split(`#.#####################
#.......#########...###
#######.#########.#.###
###.....#.>.>.###.#.###
###v#####.#v#.###.#.###
###.>...#.#.#.....#...#
###v###.#.#.#########.#
###...#.#.#.......#...#
#####.#.#.#######.#.###
#.....#.#.#.......#...#
#.#####.#.#.#########v#
#.#...#...#...###...>.#
#.#.#v#######v###.###v#
#...#.>.#...>.>.#.###.#
#####v#.#.###v#.#.###.#
#.....#...#...#.#.#...#
#.#########.###.#.#.###
#...###...#...#...#.###
###.###.#.###v#####v###
#...#...#.#.>.#...#.###
#.###.###.#.###.#.#v###
#.....###...###...#...#
#####################.#`, "\n")
	for _, c := range []struct {
		slopes bool
		want   int64
	}{{true, 94}, {false, 154}} {
		R, C := len(maze), len(maze[0])
		adj := make([][][2]int64, R*C)
		dirs := map[byte][2]int{'^': {-1, 0}, 'v': {1, 0}, '<': {0, -1}, '>': {0, 1}}
		for r := 0; r < R; r++ {
			for col := 0; col < C; col++ {
				ch := maze[r][col]
				if ch == '#' {
					continue
				}
				for k, d := range dirs {
					if c.slopes && ch != '.' && k != ch {
						continue
					}
					nr, nc := r+d[0], col+d[1]
					if nr >= 0 && nr < R && nc >= 0 && nc < C && maze[nr][nc] != '#' {
						adj[r*C+col] = append(adj[r*C+col], [2]int64{int64(nr*C + nc), 1})
					}
				}
			}
		}
		if got := LongestPath(adj, 1, (R-1)*C+C-2); got != c.want {
			t.Errorf("slopes=%v: got %d, want %d", c.slopes, got, c.want)
		}
	}
	adj := [][][2]int64{{{1, 1}}, {}}
	if got := LongestPath(adj, 1, 0); got != -1 {
		t.Errorf("unreachable: %d", got)
	}
}
