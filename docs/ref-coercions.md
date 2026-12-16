# Coercions — `Channeled Energy`

One class of the [primitive reference](primitives.md).

## Channeled Energy — coercions

The stages that change a value's shape or type without computing anything new:
text to numbers, lists to sets and maps and back, lists to grids and back,
edge lists to graphs and back. Each is found by two words of its phrase, so
`Convert List to Integers`, `Convert Each List to Integers` and
`Convert To Integers` are the same stage; the form that runs is chosen by the
input type.

### Convert To Integers — `List<Text> -> List<Int>` | `List<List<Text>> -> List<List<Int>>`

```
Channeled Energy: Convert To Integers
Channeled Energy: Convert Each List to Integers
```

| | |
|---|---|
| Input | `List<Text>`, or `List<List<Text>>` |
| Output | `List<Int>`, or `List<List<Int>>` |
| Arguments | none |

Phrase words `Convert` and `Integers`. Parses every element as a base-10
integer, after removing surrounding whitespace. The nested form converts every
inner list; writing `Convert Each List to Integers` for it says which form you
meant rather than leaving the shape to be read silently. Text that is not an
integer — an empty string from a blank line included — is a runtime error that
quotes the text and gives its index.

Cost: O(total length).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Channeled Energy: Convert List to Integers
Maximum Technique: Sum
Reveal: stdout
```
```input
 12
-4
7 
```
```output
15
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Split Each by "\n"
Channeled Energy: Convert Each List to Integers
Reveal: stdout
```
```input
1
2

3
```
```output
[[1, 2], [3]]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Channeled Energy: Convert To Integers
Reveal: stdout
```
```text
domain: 3:1: item 1: "two" is not an integer (in Convert To Integers)
```

### Convert To Floats — `List<Text|Int> -> List<Float>` (or nested)

```
Channeled Energy: Convert To Floats
Channeled Energy: Convert Each List to Floats
```

| | |
|---|---|
| Input | `List<Text>` or `List<Int>`, or the nested `List<List<…>>` forms |
| Output | `List<Float>`, or `List<List<Float>>` |
| Arguments | none |

Phrase words `Convert` and `Floats`. Parses text as a floating-point number
(surrounding whitespace allowed), or widens an `Int` exactly. Text that is not
a number is a runtime error naming the item. `Sum`, `Max`, `Min`, `Product` and
`Sort` accept a `List<Float>` afterwards. Floats are not keyable, so `Unique`,
`Group By`, sets and map keys refuse them. The optimizer does not reorder float
stages, because float addition is not associative.

Cost: O(n).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Channeled Energy: Convert To Floats
Maximum Technique: Sum
Reveal: stdout
```
```input
1.5
2.25
3
```
```output
6.75
```

Widening from `Int` is how an integer pipeline reaches the float builtins
without a reparse:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Channeled Energy: Convert To Floats
Cursed Technique: Map Each
    Using: (x) -> sqrt(x)
Reveal: stdout
```
```input
1,4,9
```
```output
[1, 2, 3]
```

### Convert To Grid — `Text | List<List<T>> | List<Text> | Sparse<T> -> Grid<T>`

```
Channeled Energy: Convert To Grid
```

| | |
|---|---|
| Input | `Text`, `List<Text>`, `List<List<T>>`, or `Sparse<T>` |
| Output | `Grid<Text>`, `Grid<Text>`, `Grid<T>`, `Grid<T>` |
| Arguments | none |

Phrase words `Convert` and `Grid`, without `Sparse`. Builds a rectangular grid:

- `Text`: split into lines exactly as `Split Text by "\n"` would, then each line
  into characters — the character grid almost every grid puzzle opens with.
- `List<Text>`: each line is split into characters (runes).
- `List<List<T>>`: each inner list is a row, which is how a digit grid keeps its
  cells as `Int` rather than as text.
- `Sparse<T>`: **densify** — the bounding box of the stored cells, moved so its
  top-left corner is `(0, 0)`, with the cells inside it that were never set
  taking the default. The empty sparse grid becomes the 0×0 grid. This is how a
  sparse plot becomes a printable picture. There is no size limit: two
  far-apart cells imply a large box, and a very large one is slow and
  memory-hungry rather than refused; only a box beyond what any machine could
  allocate is an error.

Every row must have the same length (`grid is not rectangular: row 1 has 2
cells, expected 3`). An empty input gives a 0×0 grid.

Cost: O(cells).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Maximum Technique: Count Cells
    Using: (c) -> c = "#"
Reveal: stdout
```
```input
#.#
.##
```
```output
4
```

From `List<List<Int>>` the cells stay numbers, and a `Grid<Int>` prints with a
space between cells:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Fields
Channeled Energy: Convert Each List to Integers
Channeled Energy: Convert To Grid
Cursed Technique: Map Cells
    Using: (n) -> n * 2
Reveal: stdout
```
```input
1 2 3
4 5 6
```
```output
2 4 6
8 10 12
```

```domain ignore
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Reveal: stdout
```
```text
domain: 2:1: grid is not rectangular: row 1 has 2 cells, expected 3 (in Convert To Grid)
```

### Convert To Sparse Grid — `… -> Sparse<T>`

```
Channeled Energy: Convert To Sparse Grid
    Default: <Int or Text>
    Mark: <Int or Text>        # only for a list of points
```

| | |
|---|---|
| Input | `Grid<T>`, `Map<(Int, Int), V>`, `List<(Int, Int)>`, or `List<List<Int>>` (two per row) |
| Output | `Sparse<T>` |
| Arguments | `Default:` (required); `Mark:` (required for a list of points) |

Phrase words `Convert` and `Sparse`. A `Sparse<T>` is an unbounded plane in
which only written cells are stored; every other cell reads as the default (see
[data-model.md](data-model.md) for the contract). Three sources, chosen by the
input type:

- `Grid<T>`: every cell *different from the default* is stored. `Default:` must
  match the cell type.
- `Map<(Int, Int), V>`: every entry is stored, keyed by `(row, col)`.
  `Default:` must match `V`. This is the natural continuation of `Count By`
  over points.
- `List<(Int, Int)>`, or `List<List<Int>>` with two integers per row (the shape
  `Extract Integers` or a positional `Match Pattern "{int},{int}"` produces):
  each point `(row, col)` is set to `Mark:`. Duplicate points collapse. A row
  that is not exactly two integers is a runtime error.

`Default:` and `Mark:` are an `Int` or `Text` literal, or a lambda over the
current value (a [measured argument](ref-transforms.md#measured-arguments));
the default's type fixes the element type, and `Mark:` must have the same type.
`Mark:` is only read for a list of points.

A sparse grid prints as its stored cells, keyed by position. Only stored cells
are kept, so the plane can grow past any original bounds; `Convert To Grid`
turns it back into a picture.

Cost: O(cells) for a grid, O(n) otherwise.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Channeled Energy: Convert To Sparse Grid
    Default: "."
    Mark: "#"
Channeled Energy: Convert To Grid
Reveal: stdout
```
```input
10,10
10,12
11,11
```
```output
#.#
.#.
```

From a `Grid<T>`, the cells that differ from the default become the stored
cells:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Channeled Energy: Convert To Sparse Grid
    Default: "."
Reveal: stdout
```
```input
.#
#.
```
```output
{[0, 1]: #, [1, 0]: #}
```

### Convert To Rows — `Grid<T> -> List<List<T>>`

```
Channeled Energy: Convert To Rows
```

| | |
|---|---|
| Input | `Grid<T>` |
| Output | `List<List<T>>` |
| Arguments | none |

Phrase words `Convert` and `Rows`. The grid's rows as lists, top to bottom: the
inverse of `Convert To Grid`, and the way back out of the grid layer, so
anything the grid stages do not cover can be reached with the list stages.

Cost: O(cells).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Channeled Energy: Convert To Rows
Reveal: stdout
```
```input
ab
cd
```
```output
[[a, b], [c, d]]
```

Column sums of a digit grid:

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Cursed Technique: Transpose
Channeled Energy: Convert To Rows
Cursed Technique: Map Each
    Using: (r) -> sum(r)
Reveal: stdout
```
```input
123
456
```
```output
[5, 7, 9]
```

### Convert To Graph — `List<(K,K)> | List<(K,K,Int)> | Map<K,List<K>> -> Graph<K>`

```
Channeled Energy: Convert To Graph
    Mode: Directed | Undirected       # optional, Directed by default
```

| | |
|---|---|
| Input | `List<(K, K)>`, `List<(K, K, Int)>`, `List<List<K>>`, or `Map<K, List<K>>` |
| Output | `Graph<K>` |
| Arguments | `Mode:` |

Phrase words `Convert` and `Graph`. The pipeline half of the `graph` builtin: a
parse that has just produced an edge list becomes a graph without a detour
through an `Apply`. Four input shapes, all of them shapes a parse lands on:

| Input | Weights |
|---|---|
| `List<(K, K)>` | all 1 |
| `List<(K, K, Int)>` | as given |
| `List<List<K>>` — rows `[from, to]`, what a positional `Match Pattern` or `Split Each` produces | all 1 |
| `Map<K, List<K>>` — an adjacency map | all 1 |

The adjacency form is the only one that can name an **isolated** node: every key
becomes a node even when its list is empty, while an edge list mentions a node
only by connecting it. Nodes are kept in the order they are first seen, and
must be keyable (`Int`, `Text`, or a tuple, record or list of them).

`Mode: Undirected` inserts an arc in each direction for every edge. There is no
separate undirected graph type: an undirected graph *is* one with the arcs both
ways, which keeps one set of algorithms working over both. Any other mode is an
error (`Convert To Graph: unknown Mode "X"; write Directed (the default) or
Undirected`).

A graph prints as each node with its `(target, weight)` arcs.

Cost: O(edges).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word} -> {word}"
Channeled Energy: Convert To Graph
Reveal: stdout
```
```input
a -> b
a -> c
b -> c
```
```output
{a: [(b, 1), (c, 1)], b: [(c, 1)], c: []}
```

Weighted and undirected:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} to {word} = {int}"
Channeled Energy: Convert To Graph
    Mode: Undirected
Domain Expansion: Shortest Path
    Start: "London"
    Goal: "Belfast"
Reveal: stdout
```
```input
London to Dublin = 464
London to Belfast = 700
Dublin to Belfast = 141
```
```output
[London, Dublin, Belfast]
```

### Convert To Edges — `Graph<K> -> List<(K, K, Int)>`

```
Channeled Energy: Convert To Edges
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `List<(K, K, Int)>` |
| Arguments | none |

Phrase words `Convert` and `Edges`. Every arc as `(from, to, weight)`, grouped
by source node in node insertion order, and each node's arcs in theirs — the
order the graph prints in. An undirected graph lists each edge twice, once in
each direction. It is the way back out of the graph layer, as `Convert To Rows`
is for a grid, and weights survive the round trip, so the pair is a way to
*edit* a graph with the list stages and put it back.

Cost: O(nodes + arcs).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by "-"
Channeled Energy: Convert To Graph
    Mode: Undirected
Channeled Energy: Convert To Edges
Reveal: stdout
```
```input
a-b
b-c
```
```output
[[a, b, 1], [b, a, 1], [b, c, 1], [c, b, 1]]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> list(tuple("a", "b", 4), tuple("b", "c", 6))
Channeled Energy: Convert To Graph
Channeled Energy: Convert To Edges
Reveal: stdout
```
```input
```
```output
[[a, b, 4], [b, c, 6]]
```

### Convert To Adjacency — `Graph<K> -> Map<K, List<K>>`

```
Channeled Energy: Convert To Adjacency
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `Map<K, List<K>>` |
| Arguments | none |

Phrase words `Convert` and `Adjacency`. Each node mapped to its successors, in
arc order — the adjacency map `Convert To Graph` reads *in*, and the shape
`Topological Sort` and the map stages already speak. Every node is a key,
including nodes with no outgoing arcs. **The weights go**: a `Map<K, List<K>>`
has nowhere to put them (`Convert To Edges` is the way out that keeps them), so
the round trip through this one is lossy on a weighted graph and exact on an
unweighted one.

Cost: O(nodes + arcs).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by ")"
Channeled Energy: Convert To Graph
Channeled Energy: Convert To Adjacency
Reveal: stdout
```
```input
COM)B
B)C
B)D
```
```output
{COM: [B], B: [C, D], C: [], D: []}
```

The round trip on an unweighted graph:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Channeled Energy: Convert To Adjacency
Channeled Energy: Convert To Graph
Domain Expansion: Topological Sort
Reveal: stdout
```
```input
a b
b c
a c
```
```output
[a, b, c]
```

### Convert To Entries — `Map<K,V> -> List<(K, V)>`

```
Channeled Energy: Convert To Entries
```

| | |
|---|---|
| Input | `Map<K, V>` |
| Output | `List<(K, V)>` |
| Arguments | none |

Any phrase with `Entries` and without `Filter`. The map's entries as tuples, in
the map's insertion order (the order it prints in): the reverse of
`Convert To Map`. A `Map` has insertion order, not a sorted one; its entries are
a list, where `Sort By` and `Select Top K` live. This is how "which key occurred
most?" is written.

Cost: O(n).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Maximum Technique: Count By
    Using: (c) -> c
Channeled Energy: Convert To Entries
Reveal: stdout
```
```input
aabc
```
```output
[[a, 2], [b, 1], [c, 1]]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Fields
Maximum Technique: Count By
    Using: (w) -> w
Channeled Energy: Convert To Entries
Domain Expansion: Sort By, Descending
    Using: (e) -> item(e, 1)
Cursed Technique: Take Item 0
Reveal: stdout
```
```input
b a b c b a
```
```output
[b, 3]
```

### Convert To Map — `List<(K, V)> -> Map<K,V>` (K keyable, or a List of keyables)

```
Channeled Energy: Convert To Map
```

| | |
|---|---|
| Input | `List<(K, V)>`, `K` keyable |
| Output | `Map<K, V>` |
| Arguments | none |

Phrase words `Convert` and `Map`, without `Each`. Builds a map from key/value
tuples, in insertion order. When a key repeats, the later value replaces the
earlier one (last write wins) and the key keeps the position where it was first
inserted — which is what makes it usable on input that restates a setting. A
key may be a list of keyables, the same rule as `Convert To Set`.

Cost: O(n).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} = {int}"
Channeled Energy: Convert To Map
Reveal: stdout
```
```input
a = 1
b = 2
a = 3
```
```output
{a: 3, b: 2}
```

A list as the key — anagrams share their sorted letters, and the last one
written wins:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Cursed Technique: Map Each
    Using: (w) -> tuple(sort(split(w, "")), w)
Channeled Energy: Convert To Map
Reveal: stdout
```
```input
tea,eat,ate,tan
```
```output
{[a, e, t]: ate, [a, n, t]: tan}
```

### Convert To Set — `List<T> -> Set<T>` (T keyable, or a List of keyables)

```
Channeled Energy: Convert To Set
```

| | |
|---|---|
| Input | `List<T>`, `T` keyable |
| Output | `Set<T>` |
| Arguments | none |

Phrase words `Convert` and `Set`. Builds a set: duplicates are dropped, and the
set remembers the order in which elements were first seen, which is the order
it prints and iterates in. An element may itself be a list (of `Int`, `Text`, or
lists, tuples and records of them): `[1, 23]` and `[12, 3]` are different
elements, as are `["a,b"]` and `["a", "b"]`. Lists of floats are not keyable.
Use `size(s)` for the size in a lambda, or `Maximum Technique: Count` in the
pipeline.

**A set is accepted wherever a list-shaped stage takes a list** — `Map Each`,
`Filter`, `Count Matching`, `Count By`, `Group By`, `Fold`, `Reduce`, `Scan`,
`Unique`, `Enumerate`, `Pairs`, `Window`, `Chunk`, `Partition`, `Take Item`,
`Sort By`, `Permutations`, `Subsets`, `Merge Ranges`, `Find Cycle` — and is read in
insertion order. The **result is a list**: a transform may map two elements onto
one value, and silently deduplicating would lose data the program asked for.
Stages that check for a list by its type rather than its shape (`Join`, `Sum`,
`Sort`) still require one.

Cost: O(n).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Channeled Energy: Convert To Set
Reveal: stdout
```
```input
abracadabra
```
```output
{a, b, r, c, d}
```

Lists as elements — `[a, b]` and `[b, a]` differ:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by ","
Channeled Energy: Convert To Set
Reveal: stdout
```
```input
a,b
c
a,b
b,a
```
```output
{[a, b], [c], [b, a]}
```

`Count` over the set is the distinct count:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Channeled Energy: Convert To Set
Maximum Technique: Count
Reveal: stdout
```
```input
3,1,3,1,2
```
```output
3
```
