package codegen_test

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"domain/ast"
	"domain/codegen"
	"domain/interp"
	"domain/ir"
)

// expHead reads one Int per line.
const expHead = "Cursed Energy: stdin\nCursed Technique: Split Text by \"\\n\"\nChanneled Energy: Convert List to Integers\n"

// TestCompiledExpansionsMatchInterpreter pins custom Domain Expansions in both
// backends: memoized recursion over one and several parameters, mutual
// recursion, Consider lines, the pipeline-stage form, and expansions that
// take and return lists, text and floats.
func TestCompiledExpansionsMatchInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles binaries; skipped in -short mode")
	}
	requireGo(t)
	progs := []struct{ name, src, input, want string }{
		{"memoized, two parameters", `Domain Expansion "paths" (r: Int, c: Int) : Int
    Consider edge As r = 0 or c = 0
    if edge then 1 else paths(r - 1, c) + paths(r, c - 1)
` + expHead + `Cursed Technique: Map Each
    Using: (n) -> paths(n, n)
Reveal: stdout
`, "2\n16", "[6, 601080390]"},
		{"mutual recursion and a function line", `Domain Expansion "even" (n: Int) : Bool
    if n = 0 then 1 = 1 else odd(n - 1)
Domain Expansion "odd" (n: Int) : Bool
    Consider pred As (k) -> k - 1
    if n = 0 then 1 = 2 else even(pred(n))
` + expHead + `Cursed Technique: Map Each
    Using: (n) -> if even(n) then "e" else "o"
Maximum Technique: Join with ""
Reveal: stdout
`, "1\n2\n7\n1000", "oeoe"},
		{"the stage form, with a global argument", `Cursed Object: factor As 3
Domain Expansion "scale" (xs: List<Int>, by: Int, label: Text) : Text
    label + totext(sum(xs) * by)
` + expHead + `Domain Expansion: scale
    by: factor
    label: "total="
Reveal: stdout
`, "1\n2\n3", "total=18"},
		{"globals: a constant read under the memo, and a counter written", `Domain Expansion "ways" (n: Int) : Int
    if n < 0 then 0 else if n = 0 then 1 else ways(n - step) + ways(n - 1)
Domain Expansion "tick" (n: Int) : Int
    if n = 0 then calls else tick(n - 1) also calls := calls + 1
` + expHead + `Cursed Object: step As 2
Cursed Object: calls As 0
Cursed Technique: Map Each
    Using: (n) -> ways(n) * 1000 + tick(n)
Reveal: stdout
`, "5\n30", "[8000, 1346269006]"},
		{"lists in and out, recursive", `Domain Expansion "evens" (xs: List<Int>) : List<Int>
    if length(xs) = 0 then xs
    else concat(if first(xs) % 2 = 0 then take(xs, 1) else drop(xs, length(xs)), evens(drop(xs, 1)))
` + expHead + `Domain Expansion: evens
Reveal: stdout
`, "1\n2\n3\n4\n6", "[2, 4, 6]"},
		{"floats, inside a fold", `Domain Expansion "half" (x: Float) : Int
    floor(x / 2.0)
` + expHead + `Maximum Technique: Fold
    Seed: 0
    Using: (acc, n) -> acc + half(tofloat(n) * 3.0)
Reveal: stdout
`, "1\n2\n3", "8"},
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

// TestExpansionDepthCapInBothBackends: a recursion past the cap fails with the
// same message in each backend, and one just under it succeeds in the
// interpreter, whose frames are the larger.
func TestExpansionDepthCapInBothBackends(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles binaries; skipped in -short mode")
	}
	requireGo(t)
	src := `Domain Expansion "deep" (n: Int) : Int
    if n = 0 then 0 else 1 + deep(n - 1)
` + expHead + `Cursed Technique: Map Each
    Using: (n) -> deep(n)
Reveal: stdout
`
	pipe := compilePipeline(t, src, true)
	under := []byte("99999")
	if got := runInterpreter(t, pipe, under); strings.TrimSpace(got) != "[99999]" {
		t.Fatalf("under the cap: %q", got)
	}
	over := []byte("100001")
	_, err := interp.Run(pipe, &ir.Context{Stdin: bytes.NewReader(over), Stdout: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), ast.ExpansionDepthError("deep")) {
		t.Fatalf("interpreter over the cap: %v", err)
	}
	goSrc, err := codegen.EmitProgram(pipe, codegen.Options{})
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "prog")
	if err := codegen.BuildBinary(goSrc, bin); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin)
	cmd.Stdin = bytes.NewReader(over)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err == nil || !strings.Contains(errb.String(), ast.ExpansionDepthError("deep")) {
		t.Fatalf("binary over the cap: %v, stderr %q", err, errb.String())
	}
}
