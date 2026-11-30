package solve

// Compiled into Domain and spliced into compiled programs — see linear.go.
//
// Nested lists written as text — `[1,[2,[3,4]],5]` — are data of a depth the
// input decides, which Domain's types cannot hold. These read them without a
// type for them: flattened to (depth, value) pairs, or compared element by
// element the way puzzle packets are.

import (
	"fmt"
)

// dmNested is a parsed nested list: a number (isList false) or a list.
type dmNested struct {
	isList bool
	n      int64
	items  []*dmNested
}

func dmParseNested(s string) (*dmNested, error) {
	p := 0
	skip := func() {
		for p < len(s) && (s[p] == ' ' || s[p] == '\t' || s[p] == '\r' || s[p] == '\n') {
			p++
		}
	}
	var value func(depth int) (*dmNested, error)
	value = func(depth int) (*dmNested, error) {
		if depth > 10000 {
			return nil, fmt.Errorf("nested more than 10000 deep")
		}
		skip()
		if p >= len(s) {
			return nil, fmt.Errorf("%q ends where a value was expected", s)
		}
		if s[p] == '[' {
			p++
			node := &dmNested{isList: true}
			skip()
			if p < len(s) && s[p] == ']' {
				p++
				return node, nil
			}
			for {
				item, err := value(depth + 1)
				if err != nil {
					return nil, err
				}
				node.items = append(node.items, item)
				skip()
				if p >= len(s) {
					return nil, fmt.Errorf("%q has an unclosed [", s)
				}
				if s[p] == ']' {
					p++
					return node, nil
				}
				if s[p] != ',' {
					return nil, fmt.Errorf("%q: expected , or ] at position %d, got %q", s, p, s[p])
				}
				p++
			}
		}
		start := p
		if p < len(s) && s[p] == '-' {
			p++
		}
		for p < len(s) && s[p] >= '0' && s[p] <= '9' {
			p++
		}
		if p == start || (p == start+1 && s[start] == '-') {
			return nil, fmt.Errorf("%q: expected a number or [ at position %d", s, start)
		}
		var n int64
		neg := s[start] == '-'
		for _, c := range s[start:p] {
			if c == '-' {
				continue
			}
			d := int64(c - '0')
			if n > (1<<63-1-d)/10 {
				return nil, fmt.Errorf("%q: %s overflows Int", s, s[start:p])
			}
			n = n*10 + d
		}
		if neg {
			n = -n
		}
		return &dmNested{n: n}, nil
	}
	v, err := value(0)
	if err != nil {
		return nil, err
	}
	skip()
	if p != len(s) {
		return nil, fmt.Errorf("%q has text after the value, at position %d", s, p)
	}
	return v, nil
}

// dmNestedFlat lists every number in s, left to right, with how many lists
// enclose it: `[1,[2]]` is (1, 1), (2, 2). A bare number has depth 0.
func dmNestedFlat(s string) ([][2]int64, error) {
	v, err := dmParseNested(s)
	if err != nil {
		return nil, err
	}
	out := [][2]int64{}
	var walk func(x *dmNested, d int64)
	walk = func(x *dmNested, d int64) {
		if !x.isList {
			out = append(out, [2]int64{d, x.n})
			return
		}
		for _, it := range x.items {
			walk(it, d+1)
		}
	}
	walk(v, 0)
	return out, nil
}

// dmNestedOrder compares two parsed values by the packet rules: numbers by
// value; lists element by element, a shorter list that runs out first being
// smaller; a number against a list as if the number were a one-element list.
func dmNestedOrder(a, b *dmNested) int {
	if !a.isList && !b.isList {
		switch {
		case a.n < b.n:
			return -1
		case a.n > b.n:
			return 1
		}
		return 0
	}
	if !a.isList {
		a = &dmNested{isList: true, items: []*dmNested{a}}
	}
	if !b.isList {
		b = &dmNested{isList: true, items: []*dmNested{b}}
	}
	for i := 0; i < len(a.items) && i < len(b.items); i++ {
		if c := dmNestedOrder(a.items[i], b.items[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(a.items) < len(b.items):
		return -1
	case len(a.items) > len(b.items):
		return 1
	}
	return 0
}

// dmNestedCmp is -1, 0 or 1 as a sorts before, with or after b.
func dmNestedCmp(a, b string) (int64, error) {
	x, err := dmParseNested(a)
	if err != nil {
		return 0, err
	}
	y, err := dmParseNested(b)
	if err != nil {
		return 0, err
	}
	return int64(dmNestedOrder(x, y)), nil
}

// dmNestedSort sorts nested-list texts by dmNestedOrder, stably.
func dmNestedSort(xs []string) ([]string, error) {
	parsed := make([]*dmNested, len(xs))
	for i, s := range xs {
		v, err := dmParseNested(s)
		if err != nil {
			return nil, err
		}
		parsed[i] = v
	}
	idx := make([]int, len(xs))
	for i := range idx {
		idx[i] = i
	}
	// Insertion-free stable merge sort, so the order of equal values is the
	// input's in both backends without depending on the library's algorithm.
	var sortIdx func(a []int) []int
	sortIdx = func(a []int) []int {
		if len(a) < 2 {
			return a
		}
		mid := len(a) / 2
		l, r := sortIdx(append([]int(nil), a[:mid]...)), sortIdx(append([]int(nil), a[mid:]...))
		out := make([]int, 0, len(a))
		for len(l) > 0 && len(r) > 0 {
			if dmNestedOrder(parsed[r[0]], parsed[l[0]]) < 0 {
				out, r = append(out, r[0]), r[1:]
			} else {
				out, l = append(out, l[0]), l[1:]
			}
		}
		return append(append(out, l...), r...)
	}
	out := make([]string, len(xs))
	for i, k := range sortIdx(idx) {
		out[i] = xs[k]
	}
	return out, nil
}
