package prims

import "domain/ast"

// PrimDoc is human-facing documentation for one primitive: enough for an
// editor to render a signature and a one-line summary on hover and in
// completion. The summaries are distilled from the reference pages; DocAnchor
// and DocPage together link back into them (served by `domain expansion:
// documentation`) for the full text.
type PrimDoc struct {
	ID        string // matches Primitive.ID
	Keyword   string // the themed keyword this primitive lives under
	Signature string // type step, e.g. "List<T> → List<List<T>>"
	Summary   string // one sentence, plain text
	DocAnchor string // heading slug on its page, e.g. "window"
}

// gridTransforms are the Cursed Technique primitives that work on a Grid,
// Sparse or Map rather than on a list. They are the one place the reference's
// page split does not follow the keyword: `Cursed Technique` is far the
// largest class, so it is documented as two pages, and this is the set that
// lives on the second one.
var gridTransforms = map[string]bool{
	"Map Cells": true, "Find Cells": true, "Transpose": true,
	"Subgrid": true, "Pad Grid": true,
	"Rotate Grid": true, "Flip Grid": true, "Map Values": true,
	"Filter Entries": true,
}

// keywordPages maps each themed keyword to the reference page documenting it.
// Deriving the page from the keyword rather than storing it per entry is what
// keeps the catalog's 86 literals unchanged: the page a primitive is on is
// already determined by the class it belongs to.
var keywordPages = map[string]string{
	"Cursed Energy":            "ref-sources.md",
	"Cursed Technique":         "ref-transforms.md",
	"Channeled Energy":         "ref-coercions.md",
	"Maximum Technique":        "ref-reductions.md",
	"Domain Expansion":         "ref-expansions.md",
	"Reverse Cursed Technique": "ref-structure.md",
	// The statement keywords share the structure page, which is where the
	// reference points at language.md for their full treatment.
	"Binding Vow": "ref-structure.md",
	"Reveal":      "ref-structure.md",
	// `Simple Domain`'s loop kinds are language constructs documented in
	// language.md, so the keyword had no reference page of its own until a
	// scope registered a primitive under it.
	"Simple Domain": "ref-structure.md",
}

// DocPage is the reference page whose DocAnchor heading documents this
// primitive. Empty when the keyword is one the reference does not paginate,
// which a test refuses.
func (d PrimDoc) DocPage() string {
	if d.Keyword == "Cursed Technique" && gridTransforms[d.ID] {
		return "ref-transforms-grid.md"
	}
	return keywordPages[d.Keyword]
}

// Catalog documents every primitive in Core, keyed by ID. A test
// (catalog_test.go) pins it to exactly the registered set, so a new primitive
// cannot ship without its documentation.
var Catalog = map[string]PrimDoc{
	// Simple Domain — control flow added by a scope
	// Domain Expansion — a scope's own, and the one it may not swap
	"Request": {"Request", "Domain Expansion", "W → W",
		"Fires an HTTP request and returns the world unchanged; the answer arrives at a Part Reply (Game Dev).", "request"},

	"Quit": {"Quit", "Simple Domain", "T → T",
		"Ends the program, optionally only when a Using: predicate holds; passes its value through (Game Dev).", "quit"},

	"Beep": {"Beep", "Simple Domain", "T → T",
		"Rings the terminal bell, optionally only when a Using: predicate holds; passes its value through (Game Dev).", "beep"},

	"Load": {"Load", "Domain Expansion", "W → T",
		"Reads persisted state back in, synchronously; Default: covers a missing save and every replayed run unless its script says otherwise (Game Dev).", "load"},
	"Save": {"Save", "Domain Expansion", "W → W",
		"Writes state that outlives the run; a no-op under a host that never touches disk, which every replayed run is (Game Dev).", "save"},

	// Channeled Energy — coercions added by a scope
	"Convert From JSON": {"Convert From JSON", "Channeled Energy", "Text → T",
		"Decodes a JSON document into the shape declared by Into: (Game Dev).", "convert-from-json"},
	"Convert To JSON": {"Convert To JSON", "Channeled Energy", "T → Text",
		"Writes a value as JSON; the value decides the shape (Game Dev).", "convert-to-json"},

	// Cursed Energy — sources
	"Read Source": {"Read Source", "Cursed Energy", "(nothing) → Text",
		"Reads the named file (falling back to stdin when it is absent); must be the first stage.", "read-source"},

	// Cursed Technique — transforms
	"Split": {"Split", "Cursed Technique", "Text → List<Text>",
		"Splits text on a required separator string (an empty separator splits into characters).", "split"},
	"Split Each": {"Split Each", "Cursed Technique", "List<Text> → List<List<Text>>",
		"Split applied to every element of a list.", "split-each"},
	"Split Fields": {"Split Fields", "Cursed Technique", "Text → List<Text> | List<Text> → List<List<Text>>",
		"Splits on runs of whitespace, discarding empty fields — the classic fields() helper.", "split-fields"},
	"Extract Integers": {"Extract Integers", "Cursed Technique", "Text → List<Int> | List<Text> → List<List<Int>>",
		"Mines every integer out of messy text — the AoC parse-ints workhorse.", "extract-integers"},
	"Ragged Columns": {"Ragged Columns", "Cursed Technique", "List<Text> → List<List<Text>>",
		"The character columns of a block of lines, tolerating ragged line lengths.", "ragged-columns"},
	"Window": {"Window", "Cursed Technique", "List<T> → List<List<T>>",
		"Fully-contained sliding windows of a fixed size or a measured Size:/Step: (with an optional step).", "window"},
	"Flatten": {"Flatten", "Cursed Technique", "List<List<T>> → List<T>",
		"Concatenates the groups in order.", "flatten"},
	"Enumerate": {"Enumerate", "Cursed Technique", "List<T> → List<(Int, T)>",
		"Pairs every element with its 0-based index.", "enumerate"},
	"Pairs": {"Pairs", "Cursed Technique", "List<T> → List<(T, T)>",
		"Every element tupled with the one after it (n elements give n-1 pairs).", "pairs"},
	"Chunk": {"Chunk", "Cursed Technique", "List<T> → List<List<T>>",
		"Consecutive blocks of a fixed or measured size, keeping a short final block.", "chunk"},
	"Take While": {"Take While", "Cursed Technique", "List<T> × (T → Bool) → List<T>",
		"The longest leading run whose elements all satisfy the predicate.", "take-while--drop-while"},
	"Drop While": {"Drop While", "Cursed Technique", "List<T> × (T → Bool) → List<T>",
		"Everything from the first element that fails the predicate onward.", "take-while--drop-while"},
	"Partition": {"Partition", "Cursed Technique", "List<T> × (T → Bool) → List<List<T>>",
		"One pass splitting into [matching, non-matching]; Take Item 0/1 picks a half.", "partition"},
	"Iterate": {"Iterate", "Cursed Technique", "T × (T → T) → List<T>",
		"The value after each of n applications of the step lambda.", "iterate"},
	"Unfold": {"Unfold", "Cursed Technique", "T × (T → Bool) × (T → T) → List<T>",
		"The dual of Fold: grows a value into a list while the While: predicate holds.", "unfold"},
	"Scan": {"Scan", "Cursed Technique", "List<T> × Seed? × (Acc, T → Acc) → List<Acc>",
		"The running fold: one accumulator per element. Without a Seed: the first element starts it.", "scan"},
	"Map Each": {"Map Each", "Cursed Technique", "List<T> × (T → U) → List<U>",
		"Applies the Using: lambda to every element.", "map-each"},
	"Filter": {"Filter", "Cursed Technique", "List<T> × (T → Bool) → List<T>",
		"Keeps the elements for which the Using: predicate is true.", "filter"},
	"Unique": {"Unique", "Cursed Technique", "List<T> → List<T>",
		"Order-preserving deduplication (first occurrence wins); T must be keyable.", "unique"},
	"Match Pattern": {"Match Pattern", "Cursed Technique", "Text → V | List<Text> → List<V>",
		"Parses each line against a typed-hole template into a Record, Tuple, or List.", "match-pattern"},
	"Take Item": {"Take Item", "Cursed Technique", "List<T> → T",
		"Picks the element at a 0-based index (out of range is a runtime error).", "take-item"},
	"Map Cells": {"Map Cells", "Cursed Technique", "Grid<T> × (T → U) → Grid<U>",
		"Transforms every grid cell; a 3-parameter lambda binds (grid, row, col).", "map-cells"},
	"Find Cells": {"Find Cells", "Cursed Technique", "Grid<T> | Sparse<T> × (T → Bool) → List<(Int, Int)>",
		"The (row, col) positions of every cell satisfying the predicate, row-major.", "find-cells"},
	"Transpose": {"Transpose", "Cursed Technique", "Grid<T> → Grid<T> | List<List<T>> → List<List<T>>",
		"Swaps rows and columns; a ragged list of rows is an error.", "transpose"},
	"Apply": {"Apply", "Cursed Technique", "T × (T → U) → U",
		"The scalar analogue of Map Each: transforms the whole current value.", "apply"},

	// Channeled Energy — coercions
	"Convert To Integers": {"Convert To Integers", "Channeled Energy", "List<Text> → List<Int> | List<List<Text>> → List<List<Int>>",
		"Parses each field to an Int (form chosen by input type).", "convert-to-integers"},
	"Convert To Floats": {"Convert To Floats", "Channeled Energy", "List<Text|Int> → List<Float>",
		"Parses or widens each field to a Float (form chosen by input type).", "convert-to-floats"},
	"Convert To Grid": {"Convert To Grid", "Channeled Energy", "Text | List<List<T>> | List<Text> | Sparse<T> → Grid<T>",
		"Materializes a dense Grid from raw text, rows, characters, or a sparse plane.", "convert-to-grid"},
	"Convert To Sparse Grid": {"Convert To Sparse Grid", "Channeled Energy", "… → Sparse<T>",
		"Builds an unbounded default-valued plane from a grid, map, or list of points.", "convert-to-sparse-grid"},
	"Convert To Set": {"Convert To Set", "Channeled Energy", "List<T> → Set<T>",
		"Deduplicates a list into a Set, preserving first-seen order; T must be keyable.", "convert-to-set"},

	// Maximum Technique — reductions
	"Sum": {"Sum", "Maximum Technique", "List<Int> → Int",
		"Sum of all elements (0 for the empty list).", "sum"},
	"Sum Each Group": {"Sum Each Group", "Maximum Technique", "List<List<Int>> → List<Int>",
		"Per-group sums, preserving order.", "sum-each-group"},
	"Max": {"Max", "Maximum Technique", "List<Int> → Int",
		"The largest element (the empty list is a runtime error).", "max--min--product"},
	"Min": {"Min", "Maximum Technique", "List<Int> → Int",
		"The smallest element (the empty list is a runtime error).", "max--min--product"},
	"Product": {"Product", "Maximum Technique", "List<Int> → Int",
		"The product of all elements (the empty list is a runtime error).", "max--min--product"},
	"Count": {"Count", "Maximum Technique", "List<T> | Set<T> → Int",
		"Cardinality — how many elements.", "count"},
	"Count Matching": {"Count Matching", "Maximum Technique", "List<T> × (T → Bool) → Int",
		"How many elements satisfy the predicate.", "count-matching"},
	"Count Cells": {"Count Cells", "Maximum Technique", "Grid<T> | Sparse<T> × (T → Bool) → Int",
		"How many grid cells satisfy the predicate (3-param lambda binds coordinates).", "count-cells"},
	"Select Top K": {"Select Top K", "Maximum Technique", "List<Int> → List<Int> (or → Int with , Sum)",
		"Takes the first K (literal or measured Count:) of the ordered list; a literal fuses with Sort into a quickselect.", "select-top-k"},
	"Fold": {"Fold", "Maximum Technique", "List<T> × Seed × (Acc, T → Acc) → Acc",
		"Left fold from a Seed accumulator; also a channel consumer with From:. An optional Then: lambda computes a final expression over the finished accumulator.", "fold"},
	"Reduce": {"Reduce", "Maximum Technique", "List<T> × (T, T → T) → T",
		"The seedless fold: the first element starts the accumulator (the empty list is a runtime error).", "reduce"},
	"Any": {"Any", "Maximum Technique", "List<T> × (T → Bool) → Bool",
		"Whether any element satisfies the predicate; stops at the first that does.", "any--all"},
	"All": {"All", "Maximum Technique", "List<T> × (T → Bool) → Bool",
		"Whether every element satisfies the predicate; stops at the first that does not.", "any--all"},
	"Find": {"Find", "Maximum Technique", "List<T> × (T → Bool) → T",
		"The first element satisfying the predicate (no match is a runtime error).", "find--find-index"},
	"Find Index": {"Find Index", "Maximum Technique", "List<T> × (T → Bool) → Int",
		"The 0-based position of the first match, or -1 when there is none.", "find--find-index"},
	"Sum By": {"Sum By", "Maximum Technique", "List<T> × (T → Int) → Int",
		"Sums the lambda's Int key in one pass, without building the mapped list.", "sum-by--product-by"},
	"Product By": {"Product By", "Maximum Technique", "List<T> × (T → Int) → Int",
		"Multiplies the lambda's Int key in one pass (1 for the empty list).", "sum-by--product-by"},
	// Zip With is a From: channel consumer, resolved in channel.go rather than
	// registered — like Combine, Zip and Difference, it has no Catalog entry.
	"Join": {"Join", "Maximum Technique", "List<Text> → Text",
		"Concatenates the elements, with an optional separator.", "join"},
	"Group By": {"Group By", "Maximum Technique", "List<T> × (T → K) → Map<K, List<T>>",
		"Buckets elements by the lambda's key; K must be keyable.", "group-by"},
	"Count By": {"Count By", "Maximum Technique", "List<T> × (T → K) → Map<K, Int>",
		"Frequency map of the lambda's key; K must be keyable.", "count-by"},
	"Min By": {"Min By", "Maximum Technique", "List<T> × (T → K) → T",
		"The element whose ordered key is smallest (first wins ties).", "min-by--max-by"},
	"Max By": {"Max By", "Maximum Technique", "List<T> × (T → K) → T",
		"The element whose ordered key is largest (first wins ties).", "min-by--max-by"},
	"Intersect": {"Intersect", "Maximum Technique", "List<List<T>> → Set<T>",
		"Set intersection over the groups (T keyable).", "intersect--union--difference"},
	"Union": {"Union", "Maximum Technique", "List<List<T>> → Set<T>",
		"Set union over the groups, deduplicated left-to-right (T keyable).", "intersect--union--difference"},
	"Difference": {"Difference", "Maximum Technique", "List<List<T>> → Set<T>",
		"Elements of the first group not present in any later group; also a two-channel consumer.", "difference"},
	"Merge Ranges": {"Merge Ranges", "Maximum Technique", "List<(Int, Int)> → List<(Int, Int)>",
		"Coalesces overlapping or adjacent inclusive integer intervals.", "merge-ranges"},

	// Domain Expansion — swappable algorithms
	"Range": {"Range", "Cursed Technique", "→ List<Int>",
		"The half-open integer range [lo, hi), matching range(N) in a For header.", "range"},
	"Rotate Grid": {"Rotate Grid", "Cursed Technique", "Grid<T> → Grid<T>",
		"Quarter or half turn (Mode: Right | Left | Half).", "rotate-grid"},
	"Subgrid": {"Subgrid", "Cursed Technique", "Grid<T> → Grid<T>",
		"A rectangular crop: Subgrid ROW COL HEIGHT WIDTH. Out of bounds is an error, not a clamp.", "subgrid"},
	"Pad Grid": {"Pad Grid", "Cursed Technique", "Grid<T> → Grid<T>",
		"Adds a border of Fill: cells — the standard move before a flood fill.", "pad-grid"},
	"Flip Grid": {"Flip Grid", "Cursed Technique", "Grid<T> → Grid<T>",
		"Mirrors left-right or top-bottom (Mode: Horizontal | Vertical).", "flip-grid"},
	"Convert To Rows": {"Convert To Rows", "Channeled Energy", "Grid<T> → List<List<T>>",
		"The inverse of Convert To Grid, so a grid can drop back to lists.", "convert-to-rows"},
	"Find Cycle": {"Find Cycle", "Maximum Technique", "List<T> → (Int, Int)",
		"Where a trajectory first repeats and its period — what turns a billion iterations into arithmetic. With a Using: step it runs from a start state until one repeats (Key:, Limit: optional).", "find-cycle"},
	"Map Elements": {"Map Elements", "Cursed Technique", "Set<T> × (T → U) → Set<U>",
		"Maps a Set's elements and keeps a Set; two elements mapping to one value are one element.", "map-elements"},
	"Map Keys": {"Map Keys", "Cursed Technique", "Map<K,V> × (K → J) → Map<J,V>",
		"Maps a Map's keys and keeps the Map; two keys mapping to one keep the later value.", "map-keys"},
	"Map Nodes": {"Map Nodes", "Cursed Technique", "Graph<K> × (K → J) → Graph<J>",
		"Relabels a Graph's nodes, keeping every arc and weight; two nodes mapping to one become one node holding both their arcs.", "map-nodes"},
	"Map Weights": {"Map Weights", "Cursed Technique", "Graph<K> × ((K, K, Int) → Int) → Graph<K>",
		"Re-weights every arc from its endpoints and its old weight — how a node-weighted graph becomes one the search vocabulary reads.", "map-weights"},
	"Map Values": {"Map Values", "Cursed Technique", "Map<K,V> × (V → W) → Map<K,W>",
		"Transforms every value, keys and order unchanged — the reduce half of a Group By.", "map-values"},
	"Filter Entries": {"Filter Entries", "Cursed Technique", "Map<K,V> × ((K, V) → Bool) → Map<K,V>",
		"Keeps the entries whose key and value satisfy the predicate.", "filter-entries"},
	"Convert To Entries": {"Convert To Entries", "Channeled Energy", "Map<K,V> → List<(K, V)>",
		"Drops a Map back into the list vocabulary, in insertion order — how a Count By reaches Sort By.", "convert-to-entries"},
	"Convert To Graph": {"Convert To Graph", "Channeled Energy", "List<(K,K)> | List<(K,K,Int)> | Map<K,List<K>> → Graph<K>",
		"Builds a directed, Int-weighted graph from an edge list or an adjacency map; Mode: Undirected inserts both arcs.", "convert-to-graph"},
	"Convert To Edges": {"Convert To Edges", "Channeled Energy", "Graph<K> → List<(K, K, Int)>",
		"Drops a Graph back into the list vocabulary as (from, to, weight) triples — the way back out.", "convert-to-edges"},
	"Convert To Adjacency": {"Convert To Adjacency", "Channeled Energy", "Graph<K> → Map<K, List<K>>",
		"Drops a Graph into the adjacency map Convert To Graph reads back; every node is a key, and the weights go.", "convert-to-adjacency"},
	"Convert To Map": {"Convert To Map", "Channeled Energy", "List<(K, V)> → Map<K,V>",
		"Builds a Map from key/value pairs; last write wins.", "convert-to-map"},
	"Root": {"Root", "Domain Expansion", "Graph<K> → K",
		"The one node with no incoming arc; an error unless the graph has exactly one.", "root"},
	"Accumulate Up": {"Accumulate Up", "Domain Expansion", "Graph<K> × (K → Int) → Map<K,Int>",
		"Folds each node's own value together with everything under it, children first; a cycle is a runtime error.", "accumulate-up"},
	"Minimum Spanning Tree": {"Minimum Spanning Tree", "Domain Expansion", "Graph<K> → Graph<K>",
		"The cheapest arcs that keep the graph connected, read as undirected; a graph in pieces gives a forest.", "minimum-spanning-tree"},
	"Strongly Connected Components": {"Strongly Connected Components", "Domain Expansion", "Graph<K> → List<List<K>>",
		"The groups of nodes that can all reach each other, in a topological order of the groups — the directed question Connected Components does not ask.", "strongly-connected-components"},
	"Topological Sort": {"Topological Sort", "Domain Expansion", "Graph<K> | Map<K, List<K>> | List<(K, K)> → List<K>",
		"A dependency order over an explicit graph; a cycle is a runtime error naming a blocked node.", "topological-sort"},
	"Foreign Block": {"Foreign Block", "Domain Expansion", "T → Text, or a declared `In -> Out`",
		"Runs an indented block of Python, Go, rask or cRust as a subprocess, with the current value on its stdin and its stdout as the next stage's value.", "foreign-block"},
	"Explore": {"Explore", "Domain Expansion", "S × (S → List<S>) → List<S> | Int | Map<S,Int> | V",
		"Search over an implicit state graph — breadth-first, cheapest-first with a Cost:, or folded with Tally; the answer to a problem that seems to need recursion.", "explore"},
	"Sort": {"Sort", "Domain Expansion", "List<T> → List<T>",
		"Sorts ascending (Descending flips it); the optimizer may substitute the algorithm.", "sort--quicksort"},
	"Sort By": {"Sort By", "Domain Expansion", "List<T> × (T → K) → List<T>",
		"Stable sort by the lambda's Int key, ascending by default.", "sort-by"},
	"Sliding Reduce": {"Sliding Reduce", "Domain Expansion", "List<Int> → List<Int>",
		"Every window's Sum/Max/Min/Product in one streaming pass; the named form of the Window fusion.", "sliding-reduce"},
	"All Pairs": {"All Pairs", "Domain Expansion", "List<T> × Mode × lambda → …",
		"Visits every pair; Mode picks Filter/Count/First/Map. Sum-to-constant is optimized to O(n).", "all-pairs--combinations-k"},
	"Combinations": {"Combinations", "Domain Expansion", "List<T> × Mode × lambda → …",
		"Visits every k-combination in lexicographic order; Mode picks the result shape.", "all-pairs--combinations-k"},
	"Solve Linear System": {"Solve Linear System", "Domain Expansion", "List<List<Int>> → List<Int> | List<Float>",
		"Solves equations given as coefficients then right-hand side, exactly; Mode picks Integer, Float, Smallest or Xor (over GF(2), fewest ones).", "solve-linear-system"},
	"Extrapolate": {"Extrapolate", "Domain Expansion", "List<Int> → Int",
		"The next (or previous, or Index:) term of a sequence, exactly, by finite differences.", "extrapolate"},
	"Polygon Area": {"Polygon Area", "Domain Expansion", "List<(Int, Int)> | List<List<Int>> → Float | Int",
		"Area of the polygon through the corners (shoelace), or with Mode the lattice points Interior or Cells (Pick).", "polygon-area"},
	"Minimum Cut": {"Minimum Cut", "Domain Expansion", "Graph<K> → List<List<K>> | Int | List<(K, K)>",
		"The cheapest set of edges splitting the graph in two; Mode picks the two Sides, the cut's Size or its Edges.", "minimum-cut"},
	"Largest Clique": {"Largest Clique", "Domain Expansion", "Graph<K> → List<K>",
		"The largest set of nodes all joined to one another, arcs read as undirected.", "largest-clique"},
	"Longest Path": {"Longest Path", "Domain Expansion", "Graph<K> × Start: × Goal: → Int",
		"The heaviest path from Start to Goal that repeats no node (-1 when unreachable); corridors are contracted first.", "longest-path"},
	"Compress Coordinates": {"Compress Coordinates", "Domain Expansion", "List<Int> | List<(Int, Int)> | List<List<Int>> → same shape",
		"Replaces each coordinate by its rank among that axis's distinct values; Mode: Gaps doubles the ranks.", "compress-coordinates"},
	"Fast Forward": {"Fast Forward", "Domain Expansion", "S × (S → S) × Times: N → S",
		"The state after N steps, skipping ahead once a state repeats.", "fast-forward"},
	"Evolve Counts": {"Evolve Counts", "Domain Expansion", "List<T> × (T → List<T>) × Times: N → Map<T, Int>",
		"How many of each element there are after N steps of replacing each by its successors.", "evolve-counts"},
	"Sort Nested": {"Sort Nested", "Domain Expansion", "List<Text> → List<Text>",
		"Nested lists written as text, sorted by the packet ordering.", "sort-nested"},
	"Permutations": {"Permutations", "Domain Expansion", "List<T> → List<List<T>>",
		"Every ordering of the list (bounded: more than 9 elements errors).", "permutations"},
	"Subsets": {"Subsets", "Domain Expansion", "List<T> → List<List<T>>",
		"The power set (bounded: more than 16 elements errors).", "subsets"},
	"Shortest Path": {"Shortest Path", "Domain Expansion", "Graph<K> × Start: × Goal: → List<K>",
		"The cheapest path between two nodes as a list of nodes, empty when unreachable.", "shortest-path"},
	"BFS": {"BFS", "Domain Expansion", "Grid<T> × (T → Bool) → Grid<Int> | Graph<K> × Start: → Map<K,Int>",
		"Breadth-first step distances from a start over walkable cells (unreachable = -1).", "bfs"},
	"Dijkstra": {"Dijkstra", "Domain Expansion", "Grid<Int> → Grid<Int> | Graph<K> × Start: → Map<K,Int>",
		"Minimum entry-cost from a start to every cell (4-connectivity, min-heap).", "dijkstra"},
	"Flood Fill": {"Flood Fill", "Domain Expansion", "Grid<T> × (T → Bool) → Grid<Int>",
		"Marks the start's 4-connected matching region: 1 inside, 0 elsewhere.", "flood-fill"},
	"Connected Components": {"Connected Components", "Domain Expansion", "Grid<T> × (T → Bool) → Int | Graph<K> → Int",
		"How many 4-connected regions of matching cells the grid contains (union-find); Answer: Sizes or Groups gives the pieces.", "connected-components"},

	// Reverse Cursed Technique — inversions
	"Reverse": {"Reverse", "Reverse Cursed Technique", "List<T> → List<T>",
		"Reverses element order.", "reverse"},

	// Sinks and assertions
	"Emit": {"Emit", "Reveal", "T → (output)",
		"Writes the current value to the output sink (Reveal: stdout).", "simple-domain-channel-shikigami-binding-vow-reveal"},
	"Binding Vow": {"Binding Vow", "Binding Vow", "T → T (asserts)",
		"Asserts an invariant about the current value; stripped under --release.", "simple-domain-channel-shikigami-binding-vow-reveal"},
}

// Doc returns the documentation for a primitive ID.
func Doc(id string) (PrimDoc, bool) {
	d, ok := Catalog[id]
	return d, ok
}

// Lookup identifies the primitive a statement resolves to, without running the
// full type checker — enough for an editor to document the operation on a line
// even when the program does not yet type-check. It returns nil when no
// primitive matches the statement's keyword and operation phrase.
//
// It searches the shared vocabulary. An editor that knows which Innate Domain
// the buffer declares should call LookupIn, which also sees that scope's own
// primitives.
func Lookup(stmt *ast.Statement) *Primitive {
	return LookupIn(DefaultScope, stmt)
}

// LookupIn is Lookup against a particular scope.
func LookupIn(sc *Scope, stmt *ast.Statement) *Primitive {
	for _, p := range RegistryFor(sc) {
		if p.Keyword == stmt.Keyword && p.Match(stmt.Op) {
			return p
		}
	}
	return nil
}
