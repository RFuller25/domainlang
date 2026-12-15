package interp

import (
	"strings"
	"testing"

	"domain/ir"
	"domain/lexer"
	"domain/parser"
	"domain/prims"
)

// runWithProgress runs src with a Progress installed and returns its output,
// its error, and what the Progress still holds afterwards.
func runWithProgress(t *testing.T, src, stdin string, watch bool) (string, error, []ir.LoopStatus) {
	t.Helper()
	toks, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	prog, err := parser.Parse(src, toks)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	pipe, err := prims.Resolve(prog)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	var p *ir.Progress
	if watch {
		p = ir.NewProgress()
	}
	var out strings.Builder
	ctx := &ir.Context{Stdin: strings.NewReader(stdin), Stdout: &out, Progress: p}
	_, runErr := Run(pipe, ctx)
	return strings.TrimRight(out.String(), "\n"), runErr, p.Snapshot()
}

// Watching a run changes nothing it computes, and every loop that started
// has finished by the end — including the ones a failure left half-way.
func TestProgressLeavesTheRunAsItWas(t *testing.T) {
	src := `Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Simple Domain: Repeat 3
    Cursed Technique: Map Each
        Using: (x) -> x + 1
Simple Domain: While
    Using: (xs) -> length(xs) < 6
    Cursed Technique: Apply
        Using: (xs) -> concat(xs, list(0))
Simple Domain: For Each n In
    Using: (xs) -> xs
    Cursed Technique: Apply
        Using: (xs, n, i) -> set(xs, i, n * 2)
Simple Domain: Iterate Until Fixed Point
    Cursed Technique: Map Each
        Using: (x) -> if x > 10 then x - 1 else x
Reveal: stdout
Cursed Technique: Apply
    Using: (xs) -> item(xs, 0)
Cursed Technique: Unfold
    While: (n) -> n > 1
    Using: (n) -> n / 2
Reveal: stdout
`
	want, err, _ := runWithProgress(t, src, "1,2,3", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err, left := runWithProgress(t, src, "1,2,3", true)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("watched, the run printed:\n%s\nunwatched:\n%s", got, want)
	}
	if len(left) != 0 {
		t.Errorf("loops still open after the run: %+v", left)
	}

	failing := `Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Simple Domain: Repeat 3
    Cursed Technique: Map Each
        Using: (x) -> 10 / (x - 2)
Reveal: stdout
`
	if _, err, left := runWithProgress(t, failing, "1,2,3", true); err == nil {
		t.Error("dividing by zero inside two loops succeeded")
	} else if len(left) != 0 {
		t.Errorf("a failure inside a loop left it open: %+v", left)
	}
}
