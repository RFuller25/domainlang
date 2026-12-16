package codegen_test

import (
	"strings"
	"testing"

	"domain/codegen"
)

// TestCompiledLineagesMatchInterpreter pins Lineages in both backends: the
// struct and its printing, defaults, an Order By key under Sort, sort(), <, =
// and a Set, Lineages inside Lineages, the Incarnate stage, and Techniques,
// Heirlooms and the Curtain.
func TestCompiledLineagesMatchInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles binaries; skipped in -short mode")
	}
	requireGo(t)
	cell := "Lineage \"Cell\":\n    Trait r: Int\n    Trait c: Int As 0\n    Order By: (x) -> tuple(x.c, -x.r)\n"
	progs := []struct{ name, src, input, want string }{
		{"Sort, descending, and sort()", cell + expHead + `Cursed Technique: Map Each
    Using: (n) -> Cell{r: n, c: n % 3}
Domain Expansion: Quicksort, Descending
Cursed Technique: Apply
    Using: (xs) -> tuple(xs, sort(xs))
Reveal: stdout
`, "1\n2\n3\n4", "[[Cell{r: 2, c: 2}, Cell{r: 1, c: 1}, Cell{r: 4, c: 1}, Cell{r: 3, c: 0}], [Cell{r: 3, c: 0}, Cell{r: 4, c: 1}, Cell{r: 1, c: 1}, Cell{r: 2, c: 2}]]"},
		{"<, = and a Set", cell + expHead + `Cursed Technique: Map Each
    Using: (n) -> Cell{r: n % 2}
Cursed Technique: Apply
    Using: (xs) -> tuple(first(xs) < last(xs), first(xs) = Cell{r: 1}, size(toset(xs)))
Reveal: stdout
`, "1\n2\n3", "[false, true, 2]"},
		{"nested, defaults, with", `Lineage "Pos":
    Trait r: Int
    Trait c: Int
Lineage "Bot":
    Trait at: Pos
    Trait name: Text As "bot"
    Trait hp: Int As 10
` + expHead + `Cursed Technique: Map Each
    Using: (n) -> with(Bot{at: Pos{r: n, c: -n}}, "hp", n)
Reveal: stdout
`, "1\n2", "[Bot{at: Pos{r: 1, c: -1}, name: bot, hp: 1}, Bot{at: Pos{r: 2, c: -2}, name: bot, hp: 2}]"},
		{"Incarnate, from records and through Using", cell + `Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Using: "{r:int}"
Incarnate: Cell
Incarnate: Cell
    Using: (x) -> record("c", x.r, "r", x.r * 10)
Reveal: stdout
`, "5\n7", "[Cell{r: 50, c: 5}, Cell{r: 70, c: 7}]"},
		{"Techniques, Heirlooms and the Curtain", `Lineage "Num":
    Trait v: Int
    Heirloom made As 0
    Innate Technique "fib" () : Int
        if self.v < 2 then self.v else Num{v: self.v - 1}.fib() + Num{v: self.v - 2}.fib()
    Hereditary Technique "of" (n: Int) : Num
        Num{v: n} also Num.made := Num.made + 1
    Curtain:
        Trait seen: Set<Int> As emptyset(0)
        Innate Technique "mark" (x: Int) : Num
            with(self, "seen", insert(self.seen, x))
    Innate Technique "add" (x: Int) : Num
        if contains(self.seen, x) then self else with(self.mark(x), "v", self.v + x)
` + expHead + `Cursed Technique: Map Each
    Using: (n) -> Num.of(n).add(n).add(n).fib()
Cursed Technique: Apply
    Using: (xs) -> tuple(xs, Num.made)
Reveal: stdout
`, "3\n10", "[[8, 6765], 2]"},
		{"a Lineage that holds itself", `Lineage "Tree":
    Trait v: Int
    Trait kids: List<Tree>
    Order By: (t) -> t.v
    Innate Technique "sum" () : Int
        self.v + Tree.all(self.kids, 0)
    Hereditary Technique "all" (ts: List<Tree>, i: Int) : Int
        if i >= length(ts) then 0 else item(ts, i).sum() + Tree.all(ts, i + 1)
Lineage "Dir":
    Trait subs: Map<Text, Dir>
    Trait size: Int As 1
` + expHead + `Cursed Technique: Map Each
    Using: (n) -> Tree{v: n, kids: list(Tree{v: n * 2}, Tree{v: 1, kids: list(Tree{v: 5})})}
Cursed Technique: Apply
    Using: (ts) -> tuple(Tree.all(ts, 0), first(sort(ts)) = first(ts), size(toset(concat(ts, ts))), tojson(item(ts, 1).kids), get(insert(emptymap("", Dir{}), "a", Dir{size: 2}), "a"))
Reveal: stdout
`, "10\n3", `[51, false, 2, [{"v":6,"kids":[]},{"v":1,"kids":[{"v":5,"kids":[]}]}], Dir{subs: {}, size: 2}]`},
	}
	for _, p := range progs {
		for _, optimize := range []bool{true, false} {
			mode := "naive"
			if optimize {
				mode = "optimized"
			}
			t.Run(p.name+"/"+mode, func(t *testing.T) {
				pipe := compilePipeline(t, p.src, optimize)
				want := runInterpreter(t, pipe, []byte(p.input))
				got := buildAndRun(t, pipe, []byte(p.input), codegen.Options{})
				if strings.TrimSpace(want) != p.want || got != want {
					t.Errorf("interpreter %q, binary %q, want %q", want, got, p.want)
				}
			})
		}
	}
}
