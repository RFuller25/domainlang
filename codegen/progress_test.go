package codegen_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"domain/codegen"
)

// The progress bar is opt-in for the backend: a build that does not ask for
// it must emit exactly what this backend always has, or every golden file and
// every published claim about compiled programs would change with it.
func TestNoProgressMeansNoProgressCode(t *testing.T) {
	pipe := compilePipeline(t, progressLoops, true)
	src, err := codegen.EmitProgram(pipe, codegen.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"dmProgress", "dmLoopEnter", "os/signal"} {
		if strings.Contains(src, s) {
			t.Errorf("a build without Progress emitted %q", s)
		}
	}
}

// progressLoops has one of every kind of loop the bar reports, so the
// emitted handles can be checked by name and the program run both ways.
const progressLoops = `Cursed Energy: stdin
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
    Using: (xs) -> sum(xs)
Cursed Technique: Iterate 4
    Using: (n) -> n * 2
Reveal: stdout
Cursed Technique: Apply
    Using: (xs) -> item(xs, 0)
Cursed Technique: Unfold
    While: (n) -> n > 1
    Using: (n) -> n / 2
Reveal: stdout
`

// Every loop kind gets a handle, a While with a one-comparison condition is
// measured rather than counted, and the program prints exactly what it does
// without a bar — with stderr not a terminal the bar never draws, so this is
// the path every test, pipe and CI log takes.
func TestProgressInstrumentsEveryLoopAndKeepsTheOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles binaries; skipped in -short mode")
	}
	requireGo(t)
	input := []byte("1,2,3")
	for _, optimize := range []bool{true, false} {
		pipe := compilePipeline(t, progressLoops, optimize)
		src, err := codegen.EmitProgram(pipe, codegen.Options{Progress: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{"Repeat", "Map Each", "While", "For Each", "Fixed Point", "Iterate", "Unfold"} {
			if !strings.Contains(src, fmt.Sprintf("dmLoopEnter(%q", kind)) {
				t.Errorf("optimize=%v: no progress handle for %s", optimize, kind)
			}
		}
		if !strings.Contains(src, ".measure(") {
			t.Errorf("optimize=%v: the While's condition is not measured", optimize)
		}
		if !strings.Contains(src, "dmProgressStop()\n\tfmt.Fprintf(os.Stderr") {
			t.Errorf("optimize=%v: dmFail does not take the bar down before it exits", optimize)
		}
		want := runInterpreter(t, pipe, input)
		if got := buildAndRun(t, pipe, input, codegen.Options{Progress: true}); got != want {
			t.Errorf("optimize=%v: with a bar the output changed\n got: %q\nwant: %q", optimize, got, want)
		}
	}
}

// Every program in the repository's example and challenge corpora still
// builds with the bar in it. One module, one `go build ./...`: building each
// on its own would cost a toolchain start apiece.
func TestProgressBuildsAcrossTheCorpus(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles binaries; skipped in -short mode")
	}
	requireGo(t)
	var files []string
	for _, pat := range []string{"../examples/*.domain", "../challenges/*.domain", "../testdata/*.domain"} {
		m, err := filepath.Glob(pat)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module domainprog\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	built := 0
	for i, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		pipe, err := frontEnd(string(src), true)
		if err != nil {
			continue // not every corpus file is meant to compile on its own
		}
		goSrc, err := codegen.EmitProgram(pipe, codegen.Options{Progress: true})
		if err != nil {
			continue // outside what the backend supports, with or without a bar
		}
		if strings.Contains(goSrc, "charm.land/") {
			continue // a game: it never gets a bar, and needs modules to build
		}
		pkg := filepath.Join(dir, fmt.Sprintf("p%03d", i))
		if err := os.MkdirAll(pkg, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkg, "main.go"), []byte(goSrc), 0o644); err != nil {
			t.Fatal(err)
		}
		built++
	}
	if built < 20 {
		t.Fatalf("only %d corpus programs reached the backend; the corpus moved?", built)
	}
	cmd := exec.Command("go", "vet", "./...")
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("programs built with a progress bar do not compile: %v\n%s", err, out.String())
	}
}

// The searches and Find Cycle have loops of their own, one per kind of search,
// and each gets a handle.
func TestProgressInstrumentsTheSearches(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles binaries; skipped in -short mode")
	}
	requireGo(t)
	head := "Cursed Energy: stdin\nCursed Technique: Apply\n    Using: (s) -> toint(s)\n"
	progs := []struct{ name, kind, src string }{
		{"breadth first", "Explore", head + "Domain Expansion: Explore\n    Mode: Count\n" +
			"    Using: (n) -> list(mod(n + 1, 50), mod(n + 7, 50))\nReveal: stdout\n"},
		{"cheapest", "Explore", head + "Domain Expansion: Explore\n    Mode: Cheapest\n    Cost: (n) -> n % 7\n" +
			"    Until: (n) -> n = 30\n    Using: (n) -> if n < 30 then list(n + 1, n + 3, n + 7) else take(list(n), 0)\nReveal: stdout\n"},
		{"tally", "Explore", head + "Domain Expansion: Explore\n    Mode: Tally\n    Value: (n) -> 1\n" +
			"    Combine: (a, b) -> a + b\n    Using: (n) -> if n < 60 then list(n + 1, n + 2) else take(list(n), 0)\nReveal: stdout\n"},
		{"find cycle", "Find Cycle", head + "Maximum Technique: Find Cycle\n    Using: (n) -> mod(n * 3 + 1, 7)\nReveal: stdout\n"},
		{"find cycle with a limit", "Find Cycle", head + "Maximum Technique: Find Cycle\n    Using: (n) -> n + 1\n    Limit: 5\nReveal: stdout\n"},
	}
	for _, p := range progs {
		pipe := compilePipeline(t, p.src, true)
		src, err := codegen.EmitProgram(pipe, codegen.Options{Progress: true})
		if err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
		if !strings.Contains(src, fmt.Sprintf("dmLoopEnter(%q", p.kind)) {
			t.Errorf("%s: no progress handle for %s", p.name, p.kind)
		}
		want := runInterpreter(t, pipe, []byte("3"))
		if got := buildAndRun(t, pipe, []byte("3"), codegen.Options{Progress: true}); got != want {
			t.Errorf("%s: with a bar the output changed\n got: %q\nwant: %q", p.name, got, want)
		}
	}
}
