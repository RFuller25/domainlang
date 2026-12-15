package format

import "testing"

// The two declaration keywords normalize their own segment like any other.
func TestFormatNormalizesDeclarationKeywords(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Innate Domain:   Advent of Code\nReveal: stdout\n", "Innate Domain: Advent of Code\nReveal: stdout\n"},
		{"Inherited Technique:  lib/shapes\nReveal: stdout\n", "Inherited Technique: lib/shapes\nReveal: stdout\n"},
	}
	for _, c := range cases {
		out, err := Format(c.in)
		if err != nil {
			t.Errorf("Format(%q): %v", c.in, err)
			continue
		}
		if out != c.want {
			t.Errorf("Format(%q) = %q, want %q", c.in, out, c.want)
		}
	}
}
