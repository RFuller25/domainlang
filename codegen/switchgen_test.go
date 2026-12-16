package codegen_test

import (
	"strings"
	"testing"

	"domain/codegen"
)

// TestCompiledSwitchMatchesInterpreter pins `Cursed Technique: Switch` in both
// backends: the first true test wins, only its arm runs, a type-changing
// Switch needs its Otherwise, and one with none passes a value through.
func TestCompiledSwitchMatchesInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles binaries; skipped in -short mode")
	}
	requireGo(t)
	const head = "Cursed Energy: stdin\nCursed Technique: Split Text by \"\\n\"\nChanneled Energy: Convert List to Integers\n"
	progs := []struct{ name, src, input, want string }{
		{"nested and type-changing", head + `Switch
    Case: (xs) -> length(xs) > 5
        Maximum Technique: Sum
        Cursed Technique: Apply
            Using: (s) -> tohex(s)
    Case: (xs) -> sum(xs) > 100
        Cursed Technique: Switch
            Case: (xs) -> length(xs) = 3
                Maximum Technique: Max
                Cursed Technique: Apply
                    Using: (m) -> tobin(m)
            Otherwise:
                Cursed Technique: Apply
                    Using: (xs) -> "two"
    Otherwise:
        Cursed Technique: Apply
            Using: (xs) -> "none"
Reveal: stdout
`, "5\n50\n500", "111110100"},
		{"in a for loop, with a channel and a binding", head + `Channel "top":
    Maximum Technique: Max
Maximum Technique: Sum
Simple Domain: For x in range(6)
    Switch
        Case: (v, x) -> x % 2 = 0
            Cursed Technique: Apply
                Using: (v, x) -> v + x
        Case: (v, x) -> v > 600
            Maximum Technique: Combine
                From: top
                Using: (t, x) -> t
    Cursed Technique: Apply
        Using: (v, x) -> v + 1
Switch
    Consider k As 7
    Case: (v) -> v > k
        Cursed Technique: Apply
            Using: (v) -> v - k
Reveal: stdout
`, "5\n50\n500\n1\n2\n3", "566"},
		{"per element, in a Using: body", head + `Cursed Technique: Map Each
    Switch
        Case: (n) -> n % 15 = 0
            Cursed Technique: Apply
                Using: (n) -> "FizzBuzz"
        Case: (n) -> n % 3 = 0
            Cursed Technique: Apply
                Using: (n) -> "Fizz"
        Case: (n) -> n % 5 = 0
            Cursed Technique: Apply
                Using: (n) -> "Buzz"
        Otherwise:
            Cursed Technique: Apply
                Using: (n) -> totext(n)
Maximum Technique: Join with ","
Reveal: stdout
`, "1\n3\n5\n15\n7", "1,Fizz,Buzz,FizzBuzz,7"},
		{"no Otherwise passes through", head + `Switch
    Case: (xs) -> first(xs) < 0
        Reverse
Cursed Technique: Map Each
    Using: (v) -> totext(v)
Maximum Technique: Join with ","
Reveal: stdout
`, "1\n2\n3", "1,2,3"},
	}
	for _, p := range progs {
		for _, optimize := range []bool{true, false} {
			mode := "naive"
			if optimize {
				mode = "optimized"
			}
			t.Run(p.name+"/"+mode, func(t *testing.T) {
				// Not parallel: a For body's ambient stack is package-level
				// (see TestCompiledForLoopsMatchInterpreter).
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
