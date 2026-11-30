package typecheck

import (
	"sort"
	"strings"
)

// unknownFunctionHint is what follows "unknown function" — the builtin the
// call probably meant, rather than a list of all two hundred of them.
//
// Three cases, tried in order: a function that takes a function, which no
// builtin does, so the answer is a pipeline body; a name another language uses
// for a builtin Domain spells differently; and a near-miss by edit distance.
func unknownFunctionHint(name string) string {
	lower := strings.ToLower(name)
	if higherOrder[lower] {
		return "; no builtin takes a function. To map, filter or fold inside a lambda, " +
			"write a pipeline body: Using: followed by an indented pipeline " +
			"(docs/expressions.md, \"Pipeline bodies\")"
	}
	if want, ok := otherSpellings[lower]; ok {
		return "; Domain spells it " + want
	}
	if near := nearestBuiltins(name); len(near) > 0 {
		return "; did you mean " + strings.Join(near, " or ") + "?"
	}
	return "; the builtins are listed in docs/expressions.md"
}

// higherOrder are the names under which other languages take a function
// argument.
var higherOrder = map[string]bool{
	"map": true, "filter": true, "reduce": true, "fold": true, "foldl": true,
	"foldr": true, "any": true, "all": true, "each": true, "foreach": true,
	"sortby": true, "sumby": true, "countby": true, "groupby": true,
	"maxby": true, "minby": true, "find": true, "flatmap": true, "apply": true,
	"iterate": true, "takewhile": true, "dropwhile": true,
}

// otherSpellings maps a common name from another language to Domain's.
var otherSpellings = map[string]string{
	"len":        "length",
	"str":        "totext",
	"string":     "totext",
	"tostring":   "totext",
	"int":        "toint",
	"parseint":   "toint",
	"atoi":       "toint",
	"float":      "tofloat",
	"join":       "textjoin",
	"strip":      "trim",
	"append":     "concat",
	"sorted":     "sort",
	"reversed":   "reverse",
	"dict":       "tomap",
	"includes":   "contains",
	"count":      "countof for a List, occurrences for Text, countneighbors4/countneighbors8 around a grid cell, or the Count reduction",
	"neighbours": "neighbors4 or neighbors8",
	"dist":       "sqdist (squared Euclidean, any dimension) or taxicab",
	"distance":   "sqdist (squared Euclidean, any dimension) or taxicab",
	"euclidean":  "sqdist, the squared Euclidean distance",
	"hash":       "md5",
	"head":       "first",
	"tail":       "drop(xs, 1)",
	"substr":     "slice",
	"substring":  "slice",
	"index":      "indexof",
}

// nearestBuiltins returns the builtins within a small edit distance of name,
// closest first, at most three.
func nearestBuiltins(name string) []string {
	budget := 1
	if len(name) >= 5 {
		budget = 2
	}
	type cand struct {
		n string
		d int
	}
	var cs []cand
	for b := range builtinArity {
		if d := editDistance(strings.ToLower(name), b); d <= budget {
			cs = append(cs, cand{b, d})
		}
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].d != cs[j].d {
			return cs[i].d < cs[j].d
		}
		return cs[i].n < cs[j].n
	})
	var out []string
	for i := 0; i < len(cs) && i < 3; i++ {
		out = append(out, cs[i].n)
	}
	return out
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
