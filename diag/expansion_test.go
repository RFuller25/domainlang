package diag

import "testing"

// TestLintNamesUnmemoizedRecursion: a recursive expansion that cannot be
// memoized gets a hint saying why; a memoized one and a plain one get none.
func TestLintNamesUnmemoizedRecursion(t *testing.T) {
	r := analyze(t, `Domain Expansion "roll" (n: Int) : Int
    if n = 0 then 0 else random(6) + roll(n - 1)
Domain Expansion "fsum" (xs: List<Float>) : Float
    if length(xs) = 0 then 0.0 else first(xs) + fsum(drop(xs, 1))
Domain Expansion "fib" (n: Int) : Int
    if n < 2 then n else fib(n - 1) + fib(n - 2)
Domain Expansion "sq" (n: Int) : Int
    n * n
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> roll(fib(sq(length(s)))) + floor(fsum(list(1.5, 2.0)))
Reveal: stdout
`)
	for _, want := range []string{
		"Domain Expansion roll is recursive but not memoized: it draws randomness",
		"Domain Expansion fsum is recursive but not memoized: its parameter xs is List<Float>",
	} {
		if diagWith(r, Hint, want) == nil {
			t.Errorf("no hint %q in %v", want, r.Diags)
		}
	}
	for _, name := range []string{"Domain Expansion fib", "Domain Expansion sq"} {
		if diagWith(r, Hint, name) != nil {
			t.Errorf("unexpected hint about %s", name)
		}
	}
}
