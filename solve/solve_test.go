package solve

import (
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

func TestLinearInt(t *testing.T) {
	// AoC 2024 day 13: 94a + 22b = 8400, 34a + 67b = 5400 → a=80, b=40.
	got, err := LinearInt([][]int64{{94, 22, 8400}, {34, 67, 5400}})
	if err != nil || !slices.Equal(got, []int64{80, 40}) {
		t.Fatalf("got %v, %v", got, err)
	}
	// The second machine has no integer solution.
	got, err = LinearInt([][]int64{{26, 67, 12748}, {66, 21, 12176}})
	if err != nil || len(got) != 0 {
		t.Fatalf("fractional: got %v, %v", got, err)
	}
	// Inconsistent: x + y = 1, x + y = 2.
	got, err = LinearInt([][]int64{{1, 1, 1}, {1, 1, 2}})
	if err != nil || len(got) != 0 {
		t.Fatalf("inconsistent: got %v, %v", got, err)
	}
	// Underdetermined is an error that names Smallest.
	if _, err := LinearInt([][]int64{{1, 1, 2}}); err == nil || !strings.Contains(err.Error(), "Smallest") {
		t.Fatalf("underdetermined: %v", err)
	}
	// Redundant equations are fine; three unknowns.
	got, err = LinearInt([][]int64{{1, 1, 1, 6}, {0, 2, 5, -4}, {2, 5, -1, 27}, {2, 2, 2, 12}})
	if err != nil || !slices.Equal(got, []int64{5, 3, -2}) {
		t.Fatalf("3x3: got %v, %v", got, err)
	}
	if _, err := LinearInt([][]int64{{1, 2, 3}, {1, 2}}); err == nil {
		t.Fatal("ragged rows accepted")
	}
}

func TestLinearFloat(t *testing.T) {
	got, err := LinearFloat([][]int64{{2, 0, 1}, {0, 4, 3}})
	if err != nil || !slices.Equal(got, []float64{0.5, 0.75}) {
		t.Fatalf("got %v, %v", got, err)
	}
}

// AoC 2025 day 10's example, part two: buttons as columns, joltage targets
// as right-hand sides; the fewest presses are 10, 12 and 11.
func TestLinearSmallest(t *testing.T) {
	machine := func(buttons [][]int, target []int64) [][]int64 {
		rows := make([][]int64, len(target))
		for i := range target {
			rows[i] = make([]int64, len(buttons)+1)
			rows[i][len(buttons)] = target[i]
		}
		for j, b := range buttons {
			for _, i := range b {
				rows[i][j] = 1
			}
		}
		return rows
	}
	for _, c := range []struct {
		buttons [][]int
		target  []int64
		want    int64
	}{
		{[][]int{{3}, {1, 3}, {2}, {2, 3}, {0, 2}, {0, 1}}, []int64{3, 5, 4, 7}, 10},
		{[][]int{{0, 2, 3, 4}, {2, 3}, {0, 4}, {0, 1, 2}, {1, 2, 3, 4}}, []int64{7, 5, 12, 7, 2}, 12},
		{[][]int{{0, 1, 2, 3, 4}, {0, 3, 4}, {0, 1, 2, 4, 5}, {1, 2}}, []int64{10, 11, 11, 5, 10, 5}, 11},
	} {
		sol, err := LinearSmallest(machine(c.buttons, c.target))
		if err != nil {
			t.Fatal(err)
		}
		var sum int64
		for _, x := range sol {
			sum += x
		}
		if sum != c.want {
			t.Errorf("%v: got %v (sum %d), want sum %d", c.target, sol, sum, c.want)
		}
	}
	// Unbounded free unknown: x - y = 0.
	if _, err := LinearSmallest([][]int64{{1, -1, 0}}); err == nil {
		t.Fatal("unbounded search accepted")
	}
	// No non-negative solution.
	if sol, err := LinearSmallest([][]int64{{1, 1, 1}, {1, 0, 2}}); err != nil || len(sol) != 0 {
		t.Fatalf("got %v, %v", sol, err)
	}
}

func TestExtrapolate(t *testing.T) {
	// AoC 2023 day 9.
	for _, c := range []struct {
		xs         []int64
		next, prev int64
	}{
		{[]int64{0, 3, 6, 9, 12, 15}, 18, -3},
		{[]int64{1, 3, 6, 10, 15, 21}, 28, 0},
		{[]int64{10, 13, 16, 21, 30, 45}, 68, 5},
	} {
		n, err := Extrapolate(c.xs, int64(len(c.xs)))
		p, err2 := Extrapolate(c.xs, -1)
		if err != nil || err2 != nil || n != c.next || p != c.prev {
			t.Errorf("%v: next %d prev %d (%v %v)", c.xs, n, p, err, err2)
		}
	}
	// A quadratic, far out: n² at n = 10^6.
	if v, _ := Extrapolate([]int64{0, 1, 4}, 1_000_000); v != 1_000_000_000_000 {
		t.Errorf("quadratic: %d", v)
	}
	if v, _ := Extrapolate([]int64{7}, 5); v != 7 {
		t.Errorf("constant: %d", v)
	}
}

func TestPolygon(t *testing.T) {
	// AoC 2023 day 18's example trench: 62 cells.
	pts := [][2]int64{{0, 0}, {0, 6}, {5, 6}, {5, 4}, {7, 4}, {7, 6}, {9, 6}, {9, 1}, {7, 1}, {7, 0}, {5, 0}, {5, 2}, {2, 2}, {2, 0}}
	if c, _ := PolygonCells(pts); c != 62 {
		t.Errorf("cells %d", c)
	}
	sq := [][2]int64{{0, 0}, {0, 4}, {4, 4}, {4, 0}}
	a, _ := PolygonArea(sq)
	i, _ := PolygonInterior(sq)
	if a != 16 || i != 9 {
		t.Errorf("square: area %v interior %d", a, i)
	}
	if _, err := PolygonArea(sq[:2]); err == nil {
		t.Error("two corners accepted")
	}
}

// Each spliced file must still be a valid Go file once its declarations are
// wrapped in a package clause and its imports.
func TestDeclsParse(t *testing.T) {
	for _, f := range []string{"linear.go", "extrapolate.go", "area.go", "graph.go", "ranges.go", "compress.go", "nested.go"} {
		src, imps := Decls(f)
		var b strings.Builder
		b.WriteString("package main\nimport (\n")
		for _, i := range imps {
			b.WriteString("\t\"" + i + "\"\n")
		}
		b.WriteString(")\n" + src + "\n")
		if _, err := parser.ParseFile(token.NewFileSet(), f, b.String(), 0); err != nil {
			t.Errorf("%s: %v", f, err)
		}
		if strings.Contains(src, "package ") {
			t.Errorf("%s: package clause left in", f)
		}
	}
}

// AoC 2023 day 5's example, part two: the lowest location is 46.
func TestMapRanges(t *testing.T) {
	ranges := [][2]int64{{79, 92}, {55, 67}}
	for _, block := range [][][]int64{
		{{50, 98, 2}, {52, 50, 48}},
		{{0, 15, 37}, {37, 52, 2}, {39, 0, 15}},
		{{49, 53, 8}, {0, 11, 42}, {42, 0, 7}, {57, 7, 4}},
		{{88, 18, 7}, {18, 25, 70}},
		{{45, 77, 23}, {81, 45, 19}, {68, 64, 13}},
		{{0, 69, 1}, {1, 0, 69}},
		{{60, 56, 37}, {56, 93, 4}},
	} {
		var err error
		if ranges, err = MapRanges(ranges, block); err != nil {
			t.Fatal(err)
		}
	}
	if ranges[0][0] != 46 {
		t.Fatalf("got %v", ranges)
	}
	if _, err := MapRanges([][2]int64{{5, 1}}, nil); err == nil {
		t.Fatal("inverted range accepted")
	}
}

func TestCompress(t *testing.T) {
	got := Compress([][]int64{{100, 7, 100, 50}}, false)
	if !slices.Equal(got[0], []int64{2, 0, 2, 1}) {
		t.Fatalf("got %v", got)
	}
	got = Compress([][]int64{{100, 7, 50}}, true)
	if !slices.Equal(got[0], []int64{4, 0, 2}) {
		t.Fatalf("gaps: got %v", got)
	}
}

// AoC 2025 day 10's example, part one: the fewest presses are 2, 3 and 2.
func TestLinearXor(t *testing.T) {
	machine := func(lights string, buttons [][]int) [][]int64 {
		rows := make([][]int64, len(lights))
		for i := range lights {
			rows[i] = make([]int64, len(buttons)+1)
			if lights[i] == '#' {
				rows[i][len(buttons)] = 1
			}
		}
		for j, b := range buttons {
			for _, i := range b {
				rows[i][j] = 1
			}
		}
		return rows
	}
	for _, c := range []struct {
		lights  string
		buttons [][]int
		want    int64
	}{
		{".##.", [][]int{{3}, {1, 3}, {2}, {2, 3}, {0, 2}, {0, 1}}, 2},
		{"...#.", [][]int{{0, 2, 3, 4}, {2, 3}, {0, 4}, {0, 1, 2}, {1, 2, 3, 4}}, 3},
		{".###.#", [][]int{{0, 1, 2, 3, 4}, {0, 3, 4}, {0, 1, 2, 4, 5}, {1, 2}}, 2},
	} {
		sol, err := LinearXor(machine(c.lights, c.buttons))
		if err != nil {
			t.Fatal(err)
		}
		var sum int64
		for _, x := range sol {
			sum += x
		}
		if sum != c.want {
			t.Errorf("%s: got %v (%d presses), want %d", c.lights, sol, sum, c.want)
		}
	}
	if sol, _ := LinearXor([][]int64{{1, 1, 1}, {1, 1, 0}}); len(sol) != 0 {
		t.Errorf("inconsistent: got %v", sol)
	}
}

// AoC 2022 day 13's example: pairs 1, 2, 4 and 6 are in order (sum 13), and
// with the divider packets [[2]] and [[6]] sorted in, they land at 10 and 14.
func TestNested(t *testing.T) {
	packets := []string{"[1,1,3,1,1]", "[1,1,5,1,1]", "[[1],[2,3,4]]", "[[1],4]", "[9]", "[[8,7,6]]",
		"[[4,4],4,4]", "[[4,4],4,4,4]", "[7,7,7,7]", "[7,7,7]", "[]", "[3]", "[[[]]]", "[[]]",
		"[1,[2,[3,[4,[5,6,7]]]],8,9]", "[1,[2,[3,[4,[5,6,0]]]],8,9]"}
	var sum int
	for i := 0; i < len(packets); i += 2 {
		c, err := NestedCmp(packets[i], packets[i+1])
		if err != nil {
			t.Fatal(err)
		}
		if c < 0 {
			sum += i/2 + 1
		}
	}
	if sum != 13 {
		t.Errorf("ordered pairs sum %d, want 13", sum)
	}
	sorted, err := NestedSort(append(packets, "[[2]]", "[[6]]"))
	if err != nil {
		t.Fatal(err)
	}
	key := 1
	for i, p := range sorted {
		if p == "[[2]]" || p == "[[6]]" {
			key *= i + 1
		}
	}
	if key != 140 {
		t.Errorf("decoder key %d, want 140", key)
	}
	flat, err := NestedFlat("[1,[2,[]],-3]")
	if err != nil || len(flat) != 3 || flat[1] != [2]int64{2, 2} || flat[2] != [2]int64{1, -3} {
		t.Errorf("flat: %v %v", flat, err)
	}
	for _, bad := range []string{"[1,2", "[1,,2]", "[1]x", "", "[a]"} {
		if _, err := NestedFlat(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}
