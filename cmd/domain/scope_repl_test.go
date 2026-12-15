package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The stepper visualizes an ordinary program.
func TestVisualizeStillTakesAPuzzleSolver(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.domain")
	src := "Cursed Energy: stdin\nCursed Technique: Split Text by \",\"\n" +
		"Channeled Energy: Convert To Integers\nMaximum Technique: Sum\nReveal: stdout\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Visualize(path, visualizeOptions{Optimize: true, Plain: true},
		strings.NewReader("1,2,3\n"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("visualize refused a puzzle solver: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "6") {
		t.Errorf("the trace should show the answer, got:\n%s", out.String())
	}
}

// The REPL takes the default scope written out in full — a line nobody needs
// to type, but one that must not be refused.
func TestReplTakesTheDefaultScopeDeclared(t *testing.T) {
	out := runREPL(t, "Innate Domain: Advent of Code\nCursed Technique: Apply\n:quit\n")
	if strings.Contains(out, "not one pipeline") {
		t.Errorf("the default scope was refused:\n%s", out)
	}
}

func runREPL(t *testing.T, input string) string {
	t.Helper()
	var out bytes.Buffer
	if code := Repl(strings.NewReader(input), &out); code != 0 {
		t.Fatalf("repl exited %d:\n%s", code, out.String())
	}
	return out.String()
}
