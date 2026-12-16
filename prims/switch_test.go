package prims

import (
	"strings"
	"testing"
)

// TestSwitchRefusals pins what a Switch refuses and how it says so.
func TestSwitchRefusals(t *testing.T) {
	const head = "Cursed Energy: stdin\nCursed Technique: Split Text by \"\\n\"\nChanneled Energy: Convert List to Integers\nMaximum Technique: Sum\n"
	const abs = "        Cursed Technique: Apply\n            Using: (v) -> abs(v)\n"
	cases := []struct{ name, body, want string }{
		{"otherwise not last", "Switch\n    Otherwise:\n" + abs + "    Case: (v) -> v > 1\n" + abs, "must be the Switch's last arm"},
		{"type change without otherwise", "Switch\n    Case: (v) -> v > 1\n        Cursed Technique: Apply\n            Using: (v) -> tohex(v)\n",
			"needs an Otherwise: arm"},
		{"arms disagree", "Switch\n    Case: (v) -> v > 1\n        Cursed Technique: Apply\n            Using: (v) -> tohex(v)\n    Otherwise:\n" + abs,
			"every Switch arm must end at one type"},
		{"test not Bool", "Switch\n    Case: (v) -> v\n" + abs, "must return Bool"},
		{"stage outside an arm", "Switch\n    Cursed Technique: Apply\n        Using: (v) -> v\n", "only Case: and Otherwise: arms"},
		{"channel in an arm", "Switch\n    Case: (v) -> v > 1\n        Channel \"c\":\n" + "    " + abs, "inside a Switch arm"},
		{"no arms", "Switch\n", "needs Case: arms"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolveSrc(t, head+c.body)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

// TestSwitchKeywordIsInferred: a bare `Switch` is a Cursed Technique.
func TestSwitchKeywordIsInferred(t *testing.T) {
	pipe, err := resolveSrc(t, "Cursed Energy: stdin\nCursed Technique: Split Text by \"\\n\"\nChanneled Energy: Convert List to Integers\nSwitch\n"+
		"    Case: (xs) -> length(xs) > 2\n        Maximum Technique: Sum\n    Otherwise:\n        Maximum Technique: Max\n")
	if err != nil {
		t.Fatal(err)
	}
	if n := pipe.Nodes[len(pipe.Nodes)-1]; n.Prim != "Switch" || n.Out.String() != "Int" {
		t.Fatalf("last node %s -> %s", n.Prim, n.Out)
	}
}
