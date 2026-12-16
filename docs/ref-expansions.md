# Swappable algorithms — `Domain Expansion`

One class of the [primitive reference](primitives.md).

## Domain Expansion — swappable algorithms

These are the optimizer's targets: you name an algorithm, the compiler owes
you its *result*. To define one of your own, see
[Domain Expansion — your own functions](language.md#domain-expansion--your-own-functions).

The grid searches (BFS, Dijkstra, Flood Fill, Connected Components and the
grid form of Longest Path) join each cell to its four orthogonal neighbours;
`Mode: 8` adds the four diagonals where a section lists it, a choice per call
rather than a property of the grid. Rows and columns count from 0 at the
top-left. BFS, Dijkstra and Flood Fill start from one cell, written in the
phrase as `from <row> <col>` or with `Row:` and `Col:` (each a literal or a
lambda over the grid; not both forms at once). Their `Using:` predicate takes
the cell value only; a `(grid, row, col)` lambda is refused (`BFS lambda must
take 1 parameter(s), got 3`). On a graph, `Start:` and `Goal:` are a literal of
the node type or a lambda over the graph that returns a node. Graphs are built
with [Convert To Graph](ref-coercions.md) and keep their nodes in insertion
order, which several results below follow.

| Kind | Expansions |
|---|---|
| ordering and combinatorics | [Sort / Quicksort](#sort--quicksort--listt---listt-t-ordered), [Sort By](#sort-by--listt--t---k---listt-k-ordered), [All Pairs / Combinations](#all-pairs--combinations-k--listt--mode--lambda---), [Sliding Reduce](#sliding-reduce--listint---listint), [Sort Nested](#sort-nested--listtext---listtext), [Permutations](#permutations--listt---listlistt), [Subsets](#subsets--listt---listlistt) |
| repeating a step | [Fast Forward](#fast-forward--s--s---s--times-n---s), [Evolve Counts](#evolve-counts--listt--t---listt--times-n---mapt-int) |
| searching states | [Explore](#explore--s--s---lists---lists--int--mapsint--v-s-keyable-int-text-or-liststuplesrecords-of-them) |
| grid searches | [BFS](#bfs--gridt--t---bool---gridint--graphk--start---mapkint), [Dijkstra](#dijkstra--gridint---gridint--graphk--start---mapkint), [Flood Fill](#flood-fill--gridt--t---bool---gridint), [Connected Components](#connected-components--gridt--t---bool---int--graphk---int-or-sizes-or-groups), [Longest Path](#longest-path--graphk--start--goal---int--gridt--t---bool--start--goal---int) |
| graphs | [Topological Sort](#topological-sort--graphk--mapk-listk--listk-k---listk-k-keyable), [Shortest Path](#shortest-path--graphk--start--goal---listk), [Root](#root--graphk---k), [Accumulate Up](#accumulate-up--graphk--k---int---mapkint), [Minimum Spanning Tree](#minimum-spanning-tree--graphk---graphk), [Strongly Connected Components](#strongly-connected-components--graphk---listlistk), [Minimum Cut](#minimum-cut--graphk---listlistk--int--listk-k), [Largest Clique](#largest-clique--graphk---listk), [Longest Path](#longest-path--graphk--start--goal---int--gridt--t---bool--start--goal---int) |
| mathematics | [Solve Linear System](#solve-linear-system--listlistint---listint--listfloat), [Extrapolate](#extrapolate--listint---int), [Polygon Area](#polygon-area--listint-int--listlistint---float--int), [Compress Coordinates](#compress-coordinates--listint--listint-int--listlistint---same-shape) |
| other languages | [Foreign Block](#foreign-block--t---text-or-a-declared-in---out) |

### Sort / Quicksort — `List<T> -> List<T>` (T ordered)

```
Domain Expansion: Sort
Domain Expansion: Quicksort, Descending
```

| | |
|---|---|
| Input | `List<T>` with `T` ordered: `Int`, `Float`, `Text`, or a tuple of them |
| Output | `List<T>` |
| Arguments | the `, Descending` modifier, or `Mode: Ascending` / `Mode: Descending` |

Any phrase with `Sort` or `Quicksort` that has neither `By` nor `Nested`. Sorts
ascending, or descending with `, Descending` or `Mode: Descending` (any case).
`, Descending` with `Mode: Ascending` is an error. Text sorts by byte value (so
upper case before lower case); tuples sort field by field.

Ordered is narrower than keyable at both ends: `Float` is ordered but not
keyable, and a record is keyable but not ordered, its fields having names
rather than positions. A Sort followed directly by
[Select Top K](ref-reductions.md#select-top-k--listint---listint-or---int-with--sum)
is rewritten to a partial selection that never fully sorts.

Cost: O(n log n).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Quicksort, Descending
Reveal: stdout
```
```input
3
11
-2
7
```
```output
[11, 7, 3, -2]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Fields
Domain Expansion: Sort
Reveal: stdout
```
```input
pear Fig apple banana
```
```output
[Fig, apple, banana, pear]
```

### Sort By — `List<T> × (T -> K) -> List<T>` (K ordered)

```
Domain Expansion: Sort By
    Using: (x) -> <key>
Domain Expansion: Sort By, Descending
    Using: (x) -> <key>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `List<T>` |
| Arguments | `Using:` (key lambda; key `Int`, `Float`, `Text` or a tuple of them); `, Descending` or `Mode: Descending` |

Sorts by the key the lambda computes. The sort is stable: elements with equal
keys keep their input order (also when descending). A tuple key is how a
tie-break is written; it compares field by field. A set or map input gives a
list (of entries, for a map).

Cost: O(n log n) comparisons, one key call per element.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {int}"
Domain Expansion: Sort By
    Using: (r) -> tuple(0 - item(r, 1), item(r, 0))
Reveal: stdout
```
```input
cy 9
ana 7
bo 9
dee 7
```
```output
[[bo, 9], [cy, 9], [ana, 7], [dee, 7]]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Fields
Domain Expansion: Sort By, Descending
    Using: (w) -> length(w)
Reveal: stdout
```
```input
aa b cc d eee
```
```output
[eee, aa, cc, b, d]
```

### All Pairs / Combinations k — `List<T> × Mode × lambda -> …`

```
Domain Expansion: All Pairs
    Using: (a, b) -> <expression>
    Mode: Filter | Count | First | Map | Any | All     # optional, Filter by default

Domain Expansion: Combinations <k>
    Using: (a, b, c, ...) -> <expression>
    Mode: ...
```

| | |
|---|---|
| Input | `List<T>` (not a set or map: `All Pairs expects a List input, got Set<Int>`) |
| Output | depends on the mode, see below |
| Arguments | `k` (Combinations only, a phrase integer of at least 1); `Using:` (k parameters); `Mode:` |

All Pairs is Combinations with `k = 2`. Both visit every choice of `k`
elements at distinct positions `i < j < ...`, in lexicographic order of
positions, and call the lambda with them. The mode decides what the lambda
returns and what the stage outputs:

| Mode | Lambda returns | Output |
|---|---|---|
| `Filter` (default) | `Bool` | `List<List<T>>`, every combination for which it is true |
| `Count` | `Bool` | `Int`, how many are true |
| `First` | `Bool` | `List<T>`, the first that is true; an error if none: `no combination satisfied the predicate` |
| `Map` | any `U` | `List<U>`, the lambda's value for every combination |
| `Any` | `Bool` | `Bool`, whether any is true |
| `All` | `Bool` | `Bool`, whether all are true |

Any, All and First stop at the first combination that decides the answer. A
list with fewer than `k` elements gives Any `false` and All `true`. The lambda
must take exactly `k` parameters. `Combinations` without a size is an error:
`Combinations requires a size, e.g. Combinations 3`.

The lambda's parameters are elements of the current value. Over a
`List<List<T>>` they are whole inner lists, not the values inside them. To
search each inner list, put the All Pairs in a
[Map Each block](ref-transforms.md#map-each--listt--t---u---listu).

Cost: O(C(n, k)) lambda calls. The optimizer replaces an All Pairs whose
predicate is "the two sum to a constant" (`Mode: First` or `Count`) with a
hash-set pass, O(n), and one with `Mode: Any` or `All` whose predicate is
`a = b` (or its negation) with one hash pass (see [optimizer.md](optimizer.md);
`--explain` reports it).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: All Pairs
    Mode: First
    Using: (a, b) -> a + b = 2020
Maximum Technique: Product
Reveal: stdout
```
```input
1721
979
366
299
675
1456
```
```output
514579
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Combinations 3
    Mode: First
    Using: (a, b, c) -> a + b + c = 2020
Maximum Technique: Product
Reveal: stdout
```
```input
1721
979
366
299
675
1456
```
```output
241861950
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Domain Expansion: All Pairs
    Using: (a, b) -> length(a) = length(b)
Reveal: stdout
```
```input
ab
xyz
cd
pqr
```
```output
[[ab, cd], [xyz, pqr]]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: All Pairs
    Mode: Map
    Using: (a, b) -> a * b
Reveal: stdout
```
```input
2
3
5
```
```output
[6, 10, 15]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: All Pairs
    Mode: Count
    Using: (a, b) -> (a + b) % 2 = 0
Reveal: stdout
```
```input
1
2
3
4
5
```
```output
4
```

A duplicate check with `Mode: Any`:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Domain Expansion: All Pairs
    Mode: Any
    Using: (a, b) -> a = b
Reveal: stdout
```
```input
3,1,4,1,5
```
```output
true
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Domain Expansion: All Pairs
    Mode: All
    Using: (a, b) -> a + b < 100
Reveal: stdout
```
```input
3,1,4,1,5
```
```output
true
```

### Sliding Reduce — `List<Int> -> List<Int>`

```
Domain Expansion: Sliding Reduce <size>
    Mode: Sum | Max | Min | Product     # optional, Sum by default
Domain Expansion: Sliding Reduce <size> <step>
Domain Expansion: Sliding Reduce
    Size: <Int or lambda>
    Step: <Int or lambda>
```

| | |
|---|---|
| Input | `List<Int>` |
| Output | `List<Int>` |
| Arguments | size (phrase or `Size:`, at least 1); step (second phrase integer or `Step:`, default 1, at least 1); `Mode:` |

Phrase words `Sliding` (or `Rolling`) and `Reduce`. The sum, maximum, minimum or
product of every fully contained window: the same windows as
[Window](ref-transforms.md#window--listt---listlistt) with the same size and
step, without building them. A list shorter than the window gives `[]`.
`Maximum` and `Minimum` are accepted as modes. Any other mode is an error:
`Sliding Reduce Mode must be Sum, Max, Min, or Product (got "X")`.

The optimizer turns a Window followed by a Map Each that reduces each window
into this stage; naming it directly gets the streaming form whether or not the
optimizer runs.

Cost: O(n) for Sum (prefix sums) and for Max and Min (a monotonic queue),
whatever the window size; O(n × size) for Product, which has no such shortcut
(one zero spoils a running product).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Sliding Reduce 3
Reveal: stdout
```
```input
199
200
208
210
200
207
```
```output
[607, 618, 618, 617]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Sliding Reduce
    Size: 3
    Step: 2
    Mode: Max
Reveal: stdout
```
```input
1
5
2
8
3
4
9
```
```output
[5, 8, 9]
```

### Permutations — `List<T> -> List<List<T>>`

```
Domain Expansion: Permutations
```

| | |
|---|---|
| Input | `List<T>` |
| Output | `List<List<T>>` |
| Arguments | none |

Every ordering of the list, `n!` of them, in lexicographic order of the
positions (the first permutation is the list itself, the last is the list
reversed). Equal elements are not de-duplicated, so they give repeated
orderings. There is no size limit. The
output is built in full, so beyond about 10 elements (3,628,800 orderings) it
is slow and uses a lot of memory.

Cost: O(n · n!).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Permutations
Reveal: stdout
```
```input
1
2
3
```
```output
[[1, 2, 3], [1, 3, 2], [2, 1, 3], [2, 3, 1], [3, 1, 2], [3, 2, 1]]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Domain Expansion: Permutations
Maximum Technique: Count
Reveal: stdout
```
```input
1,2,3,4
```
```output
24
```

### Subsets — `List<T> -> List<List<T>>`

```
Domain Expansion: Subsets
```

| | |
|---|---|
| Input | `List<T>` |
| Output | `List<List<T>>` |
| Arguments | none |

The power set, `2^n` lists. Subset number `k` contains element `i` exactly when
bit `i` of `k` is set, so the empty list comes first and the whole list last,
and each subset keeps the input order. There is no size limit. The output
is built in full.

Cost: O(n · 2^n).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Domain Expansion: Subsets
Reveal: stdout
```
```input
a,b
```
```output
[[], [a], [b], [a, b]]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Subsets
Maximum Technique: Count Matching
    Using: (s) -> sum(s) = 25
Reveal: stdout
```
```input
20
15
10
5
5
```
```output
4
```

### Explore — `S × (S -> List<S>) -> List<S> | Int | Map<S,Int> | V` (S keyable: Int, Text, or Lists/Tuples/Records of them)

```
Domain Expansion: Explore
    Using: (state) -> <List of next states>
    Mode: Collect | Count | Distances | Steps | Cheapest | Costs | Tally
    Until: (state) -> <Bool>             # Steps, Cheapest; optional elsewhere
    Cost: (state) -> <Int>               # Cheapest, Costs; or (from, to) -> Int
    Value: (state) -> <V>                # Tally
    Combine: (a, b) -> <V>               # Tally
```

| | |
|---|---|
| Input | the start state `S`, keyable |
| Output | depends on the mode, see below |
| Arguments | `Using:` (successors, `S → List<S>`); `Mode:`; `Until:`; `Cost:`; `Value:`; `Combine:` |

Searches the graph whose nodes are states and whose arcs are given by the
`Using:` lambda, starting from the current value. States are remembered by
value, so the state type must be keyable: `Int`, `Text`, or lists, tuples and
records of them (build a compound state with `tuple(...)`). Two lists are the
same state when they have the same elements in the same order. A list of
floats is not a state. The modes:

| Mode | Output | Meaning |
|---|---|---|
| `Collect` (default) | `List<S>` | every reachable state, each once, in breadth-first order, the start first |
| `Count` | `Int` | how many states are reachable, the start included |
| `Distances` | `Map<S, Int>` | the fewest steps to each reachable state |
| `Steps` | `Int` | the fewest steps to the first state satisfying `Until:`, or `-1` |
| `Cheapest` | `Int` | the cheapest total `Cost:` to a state satisfying `Until:`, or `-1` |
| `Costs` | `Map<S, Int>` | the cheapest total `Cost:` to each reachable state |
| `Tally` | `V` | a fold over the state graph read as a DAG, see below |

`Until:` is a predicate. A state that satisfies it is recorded but not
expanded, which prunes the search in every mode; if the start satisfies it,
Steps and Cheapest answer `0`. Steps and Cheapest require it. The step-counting
modes are breadth-first, which is what makes their counts the fewest.

Explore is what Domain has instead of recursion. A Shikigami is inlined at its
call site, so a self-referential one is refused (see [language.md](language.md));
reachability, fewest moves and "how many configurations" are searches, and
Explore states them directly. Unlike BFS and Dijkstra below, which take a grid
or a graph, Explore takes a state, so the graph can be anything a successor
lambda can describe.

Cost: O(states + transitions) for the breadth-first modes and Tally; with a log
factor for the weighted modes.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Explore
    Using: (n) -> list(mod(n * 3, 10), mod(n + 4, 10))
Reveal: stdout
```
```input
1
```
```output
[1, 3, 5, 9, 7]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Explore
    Mode: Count
    Using: (n) -> if n > 20 then emptylist(0) else list(n * 2, n + 3)
Reveal: stdout
```
```input
1
```
```output
22
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Explore
    Mode: Steps
    Using: (n) -> list(n * 2, n - 1)
    Until: (n) -> n = 10
Reveal: stdout
```
```input
3
```
```output
3
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Explore
    Mode: Distances
    Using: (n) -> if n >= 4 then emptylist(0) else list(n + 1, n + 2)
Reveal: stdout
```
```input
0
```
```output
{0: 0, 1: 1, 2: 1, 3: 2, 4: 2, 5: 3}
```

A whole configuration as the state: a four-element arrangement, with two moves
(rotate left, swap the front pair) tried until it reads `1 2 3 4`:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Domain Expansion: Explore
    Mode: Steps
    Until: (s) -> s = list(1, 2, 3, 4)
    Using: (s) -> list(concat(drop(s, 1), take(s, 1)), concat(reverse(take(s, 2)), drop(s, 2)))
Reveal: stdout
```
```input
3 1 4 2
```
```output
3
```

#### `Cost:` — the weighted search

`Cheapest` and `Costs` use Dijkstra's algorithm over the same state graph: a
state is settled the first time it leaves the queue, not the first time it is
seen. `Cost:` takes one parameter, the cost of entering that state (the
convention grid [Dijkstra](#dijkstra--gridint---gridint--graphk--start---mapkint)
follows, where the start's own value is not paid), or two, the cost of the
step from one state to the next. It is required by Cheapest and Costs and
refused by the other modes: `Explore: Cost: applies to Mode: Cheapest and Mode:
Costs — …`. A negative cost is a runtime error, not a wrong answer:
`Cost: returned -1 — a negative cost has no cheapest path to settle on`.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Explore
    Mode: Cheapest
    Using: (n) -> if n > 100 then emptylist(0) else list(n + 1, n * 3)
    Cost: (a, b) -> if b = a + 1 then 1 else 5
    Until: (n) -> n = 27
Reveal: stdout
```
```input
1
```
```output
12
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Explore
    Mode: Costs
    Using: (n) -> if n >= 6 then emptylist(n) else list(n + 1, n + 2)
    Cost: (n) -> n
Reveal: stdout
```
```input
0
```
```output
{0: 0, 1: 1, 2: 2, 3: 4, 4: 6, 5: 9, 6: 12, 7: 16}
```

#### `Tally` — the counting DP

`Tally` requires `Value:` and `Combine:`, and folds the reachable states
instead of walking them. A state with no successors (or one satisfying
`Until:`) is worth `Value:` of it; any other state is worth its successors'
worths folded together with `Combine:`, in the order `Using:` returns them.
The result is the start's worth. `Value:` may return any type `V`, and
`Combine:` folds two of them into one.

Each state is computed once (memoised), however many paths reach it, which
makes path counting linear in the number of states. A successor listed twice
is counted twice. The state graph must be acyclic; a state that leads back to
itself is a runtime error that names it: `Mode: Tally needs an acyclic search,
but 0 is reachable from itself`. `Value:` and `Combine:` are refused in the
other modes.

Tally counts the monotone lattice paths from `(0, 0)` to `(2, 2)`: states past
the corner have no successors and are worth 0, the goal is worth 1:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> tuple(0, 0)
Domain Expansion: Explore
    Mode: Tally
    Using: (p) -> if item(p, 0) > 2 or item(p, 1) > 2 then emptylist(p) else list(tuple(item(p, 0) + 1, item(p, 1)), tuple(item(p, 0), item(p, 1) + 1))
    Until: (p) -> item(p, 0) = 2 and item(p, 1) = 2
    Value: (p) -> if item(p, 0) = 2 and item(p, 1) = 2 then 1 else 0
    Combine: (a, b) -> a + b
Reveal: stdout
```
```input
start
```
```output
6
```

A list-valued worth, collecting the leaves reached along every path:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Explore
    Mode: Tally
    Using: (n) -> if n >= 3 then emptylist(0) else list(n + 1, n + 2)
    Value: (n) -> list(n)
    Combine: (a, b) -> concat(a, b)
Reveal: stdout
```
```input
0
```
```output
[3, 4, 3, 3, 4]
```

### Topological Sort — `Graph<K> | Map<K, List<K>> | List<(K, K)> -> List<K>` (K keyable)

```
Domain Expansion: Topological Sort
```

| | |
|---|---|
| Input | `Graph<K>`, `Map<K, List<K>>` (node to successors), `List<(K, K)>` or `List<List<K>>` (two per row) |
| Output | `List<K>` |
| Arguments | none |

Phrase word `Topological`, or `Topo` with `Sort`. Orders the nodes so that
every arc goes from an earlier node to a later one (Kahn's algorithm). An edge
list is what a positional Match Pattern produces, so a parsed dependency file
needs no reshaping; the node set is taken from the edges, and a node that
appears only as a successor is included. `K` is keyable, so a node may be a
whole list.

Ties are broken by first-seen order: among the nodes that are ready, the one
seen first (map keys in order, then successors in list order) comes first. This
is not alphabetical order, but it is the same on every run and on both
backends, and a graph sorts exactly as the edge list it was built from. A
cycle is a runtime error that names a node still blocked:
`the graph has a cycle (b is still blocked after 1 of 3 nodes were ordered)`.

Cost: O(nodes + arcs).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "Step {word} must be finished before step {word} can begin."
Domain Expansion: Topological Sort
Maximum Technique: Join
Reveal: stdout
```
```input
Step C must be finished before step A can begin.
Step C must be finished before step F can begin.
Step A must be finished before step B can begin.
Step A must be finished before step D can begin.
Step B must be finished before step E can begin.
Step D must be finished before step E can begin.
Step F must be finished before step E can begin.
```
```output
CAFBDE
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Domain Expansion: Topological Sort
Maximum Technique: Join with ","
Reveal: stdout
```
```input
a b
b c
d a
```
```output
d,a,b,c
```

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Cursed Technique: Chunk 2
Cursed Technique: Map Each
    Using: (p) -> tuple(list(item(p, 0)), list(item(p, 1)))
Channeled Energy: Convert To Graph
Domain Expansion: Topological Sort
Reveal: stdout
```
```input
1 2 2 3 1 3
```
```output
[[1], [2], [3]]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Domain Expansion: Topological Sort
Reveal: stdout
```
```text
domain: 4:1: the graph has a cycle (b is still blocked after 1 of 3 nodes were ordered) (in Topological Sort)
```

### BFS — `Grid<T> × (T -> Bool) -> Grid<Int> | Graph<K> × Start: -> Map<K,Int>`

```
Domain Expansion: BFS from <row> <col>
    Using: (cell) -> <Bool: walkable>
    Mode: 4 | 8                         # optional

Domain Expansion: BFS
    Start: <node>
```

| | |
|---|---|
| Input | `Grid<T>`, or `Graph<K>` |
| Output | `Grid<Int>`, or `Map<K, Int>` |
| Arguments | grid: start (`from R C` or `Row:`/`Col:`), `Using:`, `Mode:`; graph: `Start:` |

Breadth-first search: the number of steps from the start to every reachable
place.

- On a grid the result is a grid of the same size holding each cell's step
  distance, `0` at the start and `-1` for cells that are not walkable or cannot
  be reached; read it with `at`, or reduce it with
  [Count Cells](ref-reductions.md#count-cells--gridt--sparset--t---bool---int).
  `Using:` takes the cell value only. A start out of bounds or not walkable is
  a runtime error: `start (0, 0) is not walkable`.
- On a graph, arcs are followed in their direction and weights are ignored
  (each arc is one step). The result maps each reachable node to its distance,
  in the order the nodes were discovered. Unreachable nodes are absent, not
  `-1`: a graph has no cell to hold a sentinel. A start that is not a node is a
  runtime error: `Start: zz is not a node of the graph`.

Cost: O(cells) or O(nodes + arcs).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Domain Expansion: BFS from 0 0
    Using: (c) -> c = "."
Cursed Technique: Apply
    Using: (g) -> at(g, 4, 4)
Reveal: stdout
```
```input
..#..
.##.#
.....
##.#.
.....
```
```output
8
```

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Domain Expansion: BFS
    Row: 1
    Col: 1
    Using: (c) -> ikke c = "#"
    Mode: 8
Reveal: stdout
```
```input
...
...
#..
```
```output
1 1 1
1 0 1
-1 1 1
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Domain Expansion: BFS from 0 0
    Using: (c) -> c = "."
Maximum Technique: Count Cells
    Using: (d) -> d >= 0
Reveal: stdout
```
```input
...
.#.
...
```
```output
8
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by ")"
Channeled Energy: Convert To Graph
Domain Expansion: BFS
    Start: "COM"
Reveal: stdout
```
```input
COM)B
B)C
C)D
B)G
G)H
```
```output
{COM: 0, B: 1, C: 2, G: 2, D: 3, H: 3}
```

A start computed by a lambda over the graph. `e` and `f` are not reachable
from `a`, so they are not in the answer:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Domain Expansion: BFS
    Start: (g) -> first(nodes(g))
Reveal: stdout
```
```input
a b
b d
a c
c d
e f
```
```output
{a: 0, b: 1, c: 1, d: 2}
```

### Dijkstra — `Grid<Int> -> Grid<Int> | Graph<K> × Start: -> Map<K,Int>`

```
Domain Expansion: Dijkstra from <row> <col>
    Mode: 4 | 8                         # optional

Domain Expansion: Dijkstra
    Start: <node>
```

| | |
|---|---|
| Input | `Grid<Int>`, or `Graph<K>` |
| Output | `Grid<Int>`, or `Map<K, Int>` |
| Arguments | grid: start (`from R C` or `Row:`/`Col:`), `Mode:`; graph: `Start:` |

The cheapest total cost from the start to every reachable place.

- On a grid, every cell can be entered, and stepping into a cell costs its
  value; the start's own value is not paid, so the start holds `0` however
  large its value. The result grid holds each cell's cheapest cost. A negative
  cell is a runtime error.
- On a graph, arcs are followed in their direction and cost their weight, the
  weighted twin of BFS. The result maps each reachable node to its cost, in
  the order the nodes were settled (cheapest first); unreachable nodes are
  absent. A negative weight is a runtime error: Dijkstra settles a node the
  first time it leaves the queue, which a negative arc could undo.

To get the path itself on a graph, use
[Shortest Path](#shortest-path--graphk--start--goal---listk); for costs over
states that are not cells or nodes, use
[Explore](#cost--the-weighted-search) with `Mode: Cheapest`.

Cost: O(n log n) with a binary heap, n being cells or nodes plus arcs.

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Domain Expansion: Dijkstra from 0 0
Cursed Technique: Apply
    Using: (g) -> at(g, rows(g) - 1, cols(g) - 1)
Reveal: stdout
```
```input
1163751742
1381373672
2136511328
3694931569
7463417111
1319128137
1359912421
3125421639
1293138521
2311944581
```
```output
40
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by ""
Channeled Energy: Convert Each List to Integers
Channeled Energy: Convert To Grid
Domain Expansion: Dijkstra from 0 0
Reveal: stdout
```
```input
91
11
```
```output
0 1
1 2
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {word} {int}"
Channeled Energy: Convert To Graph
Domain Expansion: Dijkstra
    Start: "a"
Reveal: stdout
```
```input
a b 7
a c 2
c b 3
b d 1
e a 1
```
```output
{a: 0, c: 2, b: 5, d: 6}
```

### Flood Fill — `Grid<T> × (T -> Bool) -> Grid<Int>`

```
Domain Expansion: Flood Fill from <row> <col>
    Using: (cell) -> <Bool: in the region>
    Mode: 4 | 8                         # optional
```

| | |
|---|---|
| Input | `Grid<T>` |
| Output | `Grid<Int>` |
| Arguments | start (`from R C` or `Row:`/`Col:`); `Using:` (the cell value); `Mode:` |

Phrase words `Flood` and `Fill`. Marks the region connected to the start: the
result holds `1` for every cell reachable from the start through cells that
satisfy the predicate, and `0` everywhere else. A start out of bounds or not
satisfying the predicate is a runtime error:
`start (5, 0) is out of bounds (grid 2x2)`. Combined with
[Pad Grid](ref-transforms-grid.md#pad-grid--gridt---gridt), it finds
everything outside a closed shape.

Cost: O(cells).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Pad Grid
    Fill: "."
Domain Expansion: Flood Fill from 0 0
    Using: (c) -> c = "."
Maximum Technique: Count Cells
    Using: (x) -> x = 1
Reveal: stdout
```
```input
#####
#...#
#####
```
```output
20
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Domain Expansion: Flood Fill from 0 0
    Using: (c) -> c = "#"
Reveal: stdout
```
```input
##.
#..
..#
```
```output
1 1 0
1 0 0
0 0 0
```

### Shortest Path — `Graph<K> × Start: × Goal: -> List<K>`

```
Domain Expansion: Shortest Path
    Start: <node>
    Goal: <node>
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `List<K>`, the nodes of the path including both ends |
| Arguments | `Start:`, `Goal:` (each a node literal or a lambda over the graph) |

The cheapest path from start to goal, following arcs in their direction and
adding their weights. Dijkstra answers how far everything is; this answers
which way to go. A path from a node to itself is that one node. If the goal
cannot be reached the result is an empty list, not an error, so Count on it
is `0`. A start or goal that is not a node of the graph is a runtime error
(`Goal: q is not a node of the graph`), and so is a negative weight
(`negative edge weight -1 from a to b; Shortest Path needs non-negative
weights`). Use [Dijkstra](#dijkstra--gridint---gridint--graphk--start---mapkint)
for the cost alone.

Cost: Dijkstra's algorithm, O((nodes + arcs) log nodes).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Cursed Technique: Map Each
    Using: (r) -> tuple(item(r, 0), item(r, 1), toint(item(r, 2)))
Channeled Energy: Convert To Graph
    Mode: Undirected
Domain Expansion: Shortest Path
    Start: "london"
    Goal: "exeter"
Maximum Technique: Join with "->"
Reveal: stdout
```
```input
london oxford 57
oxford bristol 74
london bristol 118
bristol exeter 84
```
```output
london->bristol->exeter
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Domain Expansion: Shortest Path
    Start: "b"
    Goal: "a"
Reveal: stdout
```
```input
a b
b c
```
```output
[]
```

### Connected Components — `Grid<T> × (T -> Bool) -> Int | Graph<K> -> Int` (or sizes, or groups)

```
Domain Expansion: Connected Components
    Using: (cell) -> <Bool: member>      # grid only
    Mode: 4 | 8                          # grid only, optional
    Answer: Count | Sizes | Groups       # optional, Count by default
```

| | |
|---|---|
| Input | `Grid<T>`, or `Graph<K>` |
| Output | Count: `Int`; Sizes: `List<Int>`; Groups: `List<List<(Int, Int)>>` (grid) or `List<List<K>>` (graph) |
| Arguments | `Using:` (grid, the cell value); `Mode:` (grid); `Answer:` |

Phrase words `Connected` and `Components`. Splits the member cells (on a grid)
or the nodes (on a graph) into connected pieces. A grid with no member cells
has `0`. On a graph there is no predicate (a `Using:` is ignored) and the arcs
are read as undirected, so this counts weakly connected components; for
components that follow arc direction, see
[Strongly Connected Components](#strongly-connected-components--graphk---listlistk).
`Answer:` chooses the result:

- `Count`: how many pieces there are.
- `Sizes`: the size of each piece, largest first.
- `Groups`: the pieces themselves. On a grid each piece is a list of
  `(row, col)` positions; on a graph a list of nodes. Pieces are ordered by
  their first member, and members within a piece in ascending order (row-major
  for positions, insertion order for nodes).

Cost: O(cells) or O(nodes + arcs) (union-find).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Domain Expansion: Connected Components
    Using: (c) -> c = "#"
Reveal: stdout
```
```input
##..#
#...#
..#..
```
```output
3
```

`Mode: 8` joins the diagonal that `Mode: 4` keeps apart:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Domain Expansion: Connected Components
    Mode: 8
    Using: (c) -> c = "#"
Reveal: stdout
```
```input
#..
.#.
..#
```
```output
1
```

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Domain Expansion: Connected Components
    Using: (d) -> d < 9
    Answer: Sizes
Maximum Technique: Select Top 3
Maximum Technique: Product
Reveal: stdout
```
```input
2199943210
3987894921
9856789892
8767896789
9899965678
```
```output
1134
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " <-> "
Channeled Energy: Convert To Graph
Domain Expansion: Connected Components
    Answer: Groups
Reveal: stdout
```
```input
0 <-> 2
1 <-> 1
2 <-> 3
3 <-> 4
5 <-> 6
```
```output
[[0, 2, 3, 4], [1], [5, 6]]
```

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Domain Expansion: Connected Components
    Using: (c) -> c = "#"
    Answer: Groups
Reveal: stdout
```
```input
##.
..#
..#
```
```output
[[[0, 0], [0, 1]], [[1, 2], [2, 2]]]
```

### Root — `Graph<K> -> K`

```
Domain Expansion: Root
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `K` |
| Arguments | none |

The one node with no incoming arc: the top of a parent-to-child listing,
wherever it appears in the input. It is the stage form of the `root` builtin.
A self-loop counts as an incoming arc. It is a runtime error if the graph is
empty (`the graph is empty`), if every node has an incoming arc
(`every node has an incoming arc, so the graph has no root`), or if more than
one node has none (`2 nodes have no incoming arc (a, x); a rooted graph has
exactly one`). Where several roots are expected, `roots(g)` in a lambda
returns all of them (see
[Graphs](ref-builtins-collections.md#graphs)).

Cost: O(nodes + arcs).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Try
    Using: "{name:word} ({w:int}) -> {kids:word+ sep=\", \"}"
Cursed Technique: Map Each
    Using: (r) -> tuple(r.name, r.kids)
Channeled Energy: Convert To Map
Channeled Energy: Convert To Graph
Domain Expansion: Root
Reveal: stdout
```
```input
pbga (66)
xhth (57)
ebii (61)
havc (66)
ktlj (57)
fwft (72) -> ktlj, cntj, xhth
qoyq (66)
padx (45) -> pbga, havc, qoyq
tknk (41) -> ugml, padx, fwft
jptl (61)
ugml (68) -> gyxo, ebii, jptl
gyxo (61)
cntj (57)
```
```output
tknk
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word}){word}"
Channeled Energy: Convert To Graph
Domain Expansion: Root
Reveal: stdout
```
```input
B)C
COM)B
C)D
```
```output
COM
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Domain Expansion: Root
Reveal: stdout
```
```text
domain: 5:1: 2 nodes have no incoming arc (a, x); a rooted graph has exactly one (in Root)
```

### Accumulate Up — `Graph<K> × (K -> Int) -> Map<K,Int>`

```
Domain Expansion: Accumulate Up
    Using: (node) -> <Int, the node's own value>
    Combine: (a, b) -> <Int>          # optional, + by default
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `Map<K, Int>` |
| Arguments | `Using:` (node to its own `Int` value); `Combine:` (optional two-parameter `Int` lambda) |

For every node, its own value combined with the totals of its children (the
targets of its outgoing arcs), children first, so each total covers the whole
subtree below the node: the size of a directory, the weight of a tower. With
the default `Combine:` the total is the node's value plus its children's
totals; with a `Combine:` the children's totals are folded onto the node's own
value one at a time, in arc order, so a non-commutative `Combine:` still has
one answer. A node reachable from two parents is counted under each. A cycle is
a runtime error naming a blocked node. The map lists every node. The node's own
value usually comes from a map of weights read with `getor`.

This is not a path question, so Dijkstra and Shortest Path cannot answer it by
re-weighting: every node under this one counts once per parent that reaches it.

Cost: O(nodes + arcs), one `Using:` call per node.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Cursed Technique: Map Each
    Using: (r) -> tuple(toint(item(r, 0)), toint(item(r, 1)))
Channeled Energy: Convert To Graph
Domain Expansion: Accumulate Up
    Using: (n) -> n
Reveal: stdout
```
```input
1 2
1 3
3 4
3 5
```
```output
{1: 15, 2: 2, 3: 12, 4: 4, 5: 5}
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Cursed Technique: Map Each
    Using: (r) -> tuple(toint(item(r, 0)), toint(item(r, 1)))
Channeled Energy: Convert To Graph
Domain Expansion: Accumulate Up
    Using: (n) -> n
    Combine: (a, b) -> max(a, b)
Reveal: stdout
```
```input
1 2
1 3
3 4
3 5
```
```output
{1: 5, 2: 2, 3: 5, 4: 4, 5: 5}
```

The size of each subtree, counting the node itself:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word} {word}"
Channeled Energy: Convert To Graph
Domain Expansion: Accumulate Up
    Using: (n) -> 1
Reveal: stdout
```
```input
a b
a c
b d
```
```output
{a: 4, b: 2, c: 1, d: 1}
```

### Minimum Spanning Tree — `Graph<K> -> Graph<K>`

```
Domain Expansion: Minimum Spanning Tree
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `Graph<K>` |
| Arguments | none |

Phrase words `Spanning` and `Tree`. The cheapest set of arcs that connects
every node, reading the arcs as undirected (Kruskal's algorithm: cheapest arcs
first, ties in insertion order, so the tree is the same on every run and on
both backends). The result keeps all nodes and the chosen arcs, each in its
original direction; `undirected(g)` in a lambda gives both directions. A graph
in several pieces gives a forest, one tree per piece, not an error.

Cost: O(arcs log arcs).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {word} {int}"
Channeled Energy: Convert To Graph
Domain Expansion: Minimum Spanning Tree
Channeled Energy: Convert To Edges
Reveal: stdout
Maximum Technique: Sum By
    Using: (e) -> item(e, 2)
Reveal: stdout
```
```input
a b 4
a c 1
b c 2
c d 7
b d 5
```
```output
[[a, c, 1], [b, c, 2], [b, d, 5]]
8
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word} {word} {int}"
Channeled Energy: Convert To Graph
    Mode: Undirected
Domain Expansion: Minimum Spanning Tree
Channeled Energy: Convert To Edges
Reveal: stdout
```
```input
a b 4
a c 1
x y 7
```
```output
[[a, c, 1], [a, b, 4], [x, y, 7]]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word} {word} {int}"
Channeled Energy: Convert To Graph
    Mode: Undirected
Domain Expansion: Minimum Spanning Tree
Cursed Technique: Apply
    Using: (g) -> weightsum(g)
Reveal: stdout
```
```input
a b 1
b c 5
a c 3
c d 2
```
```output
6
```

### Strongly Connected Components — `Graph<K> -> List<List<K>>`

```
Domain Expansion: Strongly Connected Components
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `List<List<K>>` |
| Arguments | none |

Groups of nodes in which every node can reach every other following arcs in
their direction (Kosaraju's algorithm). Every node is in exactly one group; a
node on no cycle is a group of one, so an acyclic graph has as many groups as
nodes. The groups come in a topological order of the graph of groups (a
group's arcs lead only to later groups), and each group lists its nodes in
insertion order. The result is the groups, not a count; Count on it gives the
number.

Cost: O(nodes + arcs).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Domain Expansion: Strongly Connected Components
Reveal: stdout
```
```input
a b
b c
c a
c d
d e
e d
```
```output
[[a, b, c], [d, e]]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Domain Expansion: Strongly Connected Components
Maximum Technique: Count
Reveal: stdout
```
```input
a b
b c
a c
```
```output
3
```

### Solve Linear System — `List<List<Int>> -> List<Int> | List<Float>`

```
Domain Expansion: Solve Linear System
    Mode: Integer | Float | Smallest | Xor     # optional, Integer by default
```

| | |
|---|---|
| Input | `List<List<Int>>`, one inner list per equation: the coefficients, then the right-hand side |
| Output | `List<Int>`, or `List<Float>` for `Mode: Float` |
| Arguments | `Mode:` |

Phrase words `Linear` with `System` or `Equations`. Solves simultaneous linear
equations exactly, in rational arithmetic, so a large coefficient never loses a
digit. Each inner list is one equation: one coefficient per unknown, then the
right-hand side, so `[94, 22, 8400]` is `94a + 22b = 8400`. Every row must have
the same length. The answer lists the unknowns in column order. The modes
(matched without regard to case; an unknown mode is an error listing the valid
ones):

- `Integer` (the default): the one solution, when every unknown is a whole
  number. A system with no solution, or whose only solution has a fraction,
  gives an empty list, which a program can filter on. A system with infinitely
  many solutions is an error that suggests `Smallest`.
- `Float`: the one solution as floats, or an empty list when there is none.
- `Smallest`: the solution in non-negative integers with the smallest sum of
  unknowns ("the fewest button presses"), or an empty list. It searches the
  free unknowns, and each needs a ceiling, taken from any equation whose
  numbers are all non-negative (an unknown with coefficient `a` there is at
  most `rhs / a`). A free unknown no such equation limits is an error.
- `Xor`: every number is taken modulo 2 and addition is exclusive or, so each
  unknown is 0 or 1; the result is the solution with the fewest ones, or an
  empty list. This answers "which buttons, each pressed at most once, toggle
  exactly these lights". More than 24 free unknowns is refused.

Errors: `no equations to solve` for an empty list; rows of different lengths
(`equation 1 has 2 numbers, but equation 0 has 3 — …`).

Cost: Gaussian elimination, O(rows × unknowns²); Smallest and Xor add a search
over the free unknowns.

Two buttons, one prize. The second machine's solution is fractional, so it has
no answer:

```domain run
Cursed Energy: stdin
Shikigami: Blocks
Cursed Technique: Map Each
    Cursed Technique: Extract Integers
    Cursed Technique: Flatten
    Cursed Technique: Apply
        Using: (n) -> list(list(item(n, 0), item(n, 2), item(n, 4)), list(item(n, 1), item(n, 3), item(n, 5)))
    Domain Expansion: Solve Linear System
Reveal: stdout
```
```input
Button A: X+94, Y+34
Button B: X+22, Y+67
Prize: X=8400, Y=5400

Button A: X+26, Y+66
Button B: X+67, Y+21
Prize: X=12748, Y=12176
```
```output
[[80, 40], []]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Domain Expansion: Solve Linear System
    Mode: Float
Reveal: stdout
```
```input
2 1 3
1 -1 1
```
```output
[1.3333333333333333, 0.3333333333333333]
```

With more unknowns than independent equations, `Smallest` picks the cheapest
solution. Three buttons add to two counters, `a + b = 5` and `b + c = 7`:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Domain Expansion: Solve Linear System
    Mode: Smallest
Reveal: stdout
```
```input
1 1 0 5
0 1 1 7
```
```output
[0, 5, 2]
```

`Mode: Xor` on a lights puzzle: four lights, the target `.##.` in the last
column, and six buttons, each a column with a 1 where it toggles that light:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Domain Expansion: Solve Linear System
    Mode: Xor
Maximum Technique: Sum
Reveal: stdout
```
```input
0 0 0 0 1 1 0
0 1 0 0 0 1 1
0 0 1 1 1 0 1
1 1 0 1 0 0 0
```
```output
2
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Domain Expansion: Solve Linear System
Reveal: stdout
```
```text
domain: 4:1: the system has infinitely many solutions (2 unknowns, 1 independent equations); Mode: Smallest picks the non-negative integer one with the smallest sum (in Solve Linear System)
```

### Extrapolate — `List<Int> -> Int`

```
Domain Expansion: Extrapolate
    Mode: Next | Previous        # optional, Next by default
Domain Expansion: Extrapolate
    Index: <Int>
```

| | |
|---|---|
| Input | `List<Int>` |
| Output | `Int` |
| Arguments | `Mode:` or `Index:` (not both) |

Fits the lowest-degree polynomial through the sequence and evaluates it at one
more position: after the last term (`Next`), before the first (`Previous`,
position −1), or at the 0-based position `Index:` (past the end looks forward,
below zero looks back). It takes finite differences until they are all zero,
exactly, so a sequence of `n` terms always has an answer, of degree at most
`n − 1`; a one-term sequence is constant. `Index:` is how a sequence that grows
quadratically is answered far out: measure the first few values, then ask for
the one at a large step.

An empty sequence is an error (`cannot extrapolate an empty sequence`), and so
is giving both (`Extrapolate: give Mode: (Next or Previous) or Index:, not
both`). Modes are matched without regard to case; an unknown one is an error:
`Extrapolate: unknown Mode "Up" (Next, Previous)`.

Cost: O(n²).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Domain Expansion: Extrapolate
Maximum Technique: Sum
Reveal: stdout
```
```input
0 3 6 9 12 15
1 3 6 10 15 21
10 13 16 21 30 45
```
```output
114
```

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Domain Expansion: Extrapolate
    Mode: Previous
Reveal: stdout
```
```input
10 13 16 21 30 45
```
```output
5
```

The values of `n²` at 0, 1 and 2 give the value at a million:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Domain Expansion: Extrapolate
    Index: 1000000
Reveal: stdout
```
```input
0 1 4
```
```output
1000000000000
```

### Polygon Area — `List<(Int, Int)> | List<List<Int>> -> Float | Int`

```
Domain Expansion: Polygon Area
    Mode: Area | Interior | Cells      # optional, Area by default
```

| | |
|---|---|
| Input | `List<(Int, Int)>` or `List<List<Int>>` (two per row): the corners in order |
| Output | Area: `Float`; Interior and Cells: `Int` |
| Arguments | `Mode:` |

Any phrase with `Polygon`. The corners are taken in order and the polygon is
closed back to the first corner. Edges are straight lines between consecutive
corners, and the polygon must not cross itself. Extra corners along a straight
run do no harm, so the whole loop of cells works as well as its corners.

- `Area`: the enclosed area by the shoelace formula, a `Float` because integer
  corners can enclose a half (a whole number prints without a decimal point).
- `Interior`: the number of lattice points strictly inside, by Pick's theorem:
  the tiles a pipe loop encloses.
- `Cells`: the lattice points inside or on the boundary: the unit cells a dug
  trench and its inside cover.

Fewer than three corners is an error: `a polygon needs at least three corners`.

Cost: O(n).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Channel "area":
    Domain Expansion: Polygon Area
Channel "inside":
    Domain Expansion: Polygon Area
        Mode: Interior
Channel "cells":
    Domain Expansion: Polygon Area
        Mode: Cells
Maximum Technique: Combine
    From: area, inside, cells
    Using: (a, i, c) -> tuple(a, i, c)
Reveal: stdout
```
```input
0,0
0,4
4,4
4,0
```
```output
[16, 9, 25]
```

The dig-plan form: walk the instructions with Scan to get the corners, then
count the cells:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{d:char} {n:int} {c:text}"
Cursed Technique: Scan
    Seed: (xs) -> point(0, 0)
    Using: (p, r) -> if r.d = "R" then padd(p, point(0, r.n)) else if r.d = "L" then padd(p, point(0, 0 - r.n)) else if r.d = "D" then padd(p, point(r.n, 0)) else padd(p, point(0 - r.n, 0))
Domain Expansion: Polygon Area
    Mode: Cells
Reveal: stdout
```
```input
R 6 (#70c710)
D 5 (#0dc571)
L 2 (#5713f0)
D 2 (#d2c081)
R 2 (#59c680)
D 2 (#411b91)
L 5 (#8ceee2)
U 2 (#caa173)
L 1 (#1b58a2)
U 2 (#caa171)
R 2 (#7807d2)
U 3 (#a77fa3)
L 2 (#015232)
U 2 (#7a21e3)
```
```output
62
```

### Minimum Cut — `Graph<K> -> List<List<K>> | Int | List<(K, K)>`

```
Domain Expansion: Minimum Cut
    Mode: Sides | Size | Edges       # optional, Sides by default
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | Sides: `List<List<K>>`; Size: `Int`; Edges: `List<(K, K)>` |
| Arguments | `Mode:` |

Any phrase with `Cut`. The cheapest set of edges whose removal splits the graph
into two parts, reading arcs as undirected (two opposite arcs between the same
nodes count once, at the larger weight; self-loops are ignored). The weight of
an edge is its cost, so in an unweighted graph the size is the number of edges
cut. The answer is exact: it is the least maximum flow from the first node to
any other, not the randomised guess of a contraction algorithm.

- `Sides`: the two parts, the part holding the first node first, each in
  insertion order.
- `Size`: the total weight of the cut edges.
- `Edges`: the cut edges, each once, written from the first node's side.

A graph with fewer than two nodes (`a cut needs a graph of at least two
nodes`), or with a negative weight, is an error.

Cost: one Edmonds-Karp maximum flow from the first node to each other node,
each stopped once it reaches the best cut found so far.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by "-"
Channeled Energy: Convert To Graph
Domain Expansion: Minimum Cut
Reveal: stdout
```
```input
a-b
a-c
a-d
b-c
b-d
c-d
e-f
e-g
e-h
f-g
f-h
g-h
d-e
c-f
```
```output
[[a, b, c, d], [e, f, g, h]]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by "-"
Channeled Energy: Convert To Graph
Domain Expansion: Minimum Cut
    Mode: Edges
Reveal: stdout
```
```input
a-b
a-c
a-d
b-c
b-d
c-d
e-f
e-g
e-h
f-g
f-h
g-h
d-e
c-f
```
```output
[[c, f], [d, e]]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by "-"
Channeled Energy: Convert To Graph
Domain Expansion: Minimum Cut
    Mode: Size
Reveal: stdout
```
```input
a-b
a-c
a-d
b-c
b-d
c-d
e-f
e-g
e-h
f-g
f-h
g-h
d-e
c-f
```
```output
2
```

Cutting the three wires and multiplying the sizes of the two halves:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Using: "{a:word}: {bs:word+ sep=\" \"}"
Cursed Technique: Map Each
    Using: (m) -> zip(fill(length(m.bs), m.a), m.bs)
Cursed Technique: Flatten
Channeled Energy: Convert To Graph
Domain Expansion: Minimum Cut
Cursed Technique: Map Each
    Using: (side) -> length(side)
Maximum Technique: Product
Reveal: stdout
```
```input
jqt: rhn xhk nvd
rsh: frs pzl lsr
xhk: hfx
cmg: qnr nvd lhk bvb
rhn: xhk bvb hfx
bvb: xhk hfx
pzl: lsr hfx nvd
qnr: nvd
ntq: jqt hfx bvb xhk
nvd: lhk
lsr: lhk
rzs: qnr cmg lsr rsh
frs: qnr lhk lsr
```
```output
54
```

### Largest Clique — `Graph<K> -> List<K>`

```
Domain Expansion: Largest Clique
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `List<K>` |
| Arguments | none |

Any phrase with `Clique`. The largest set of nodes that are all joined to one
another, reading arcs as undirected, listed in insertion order (sort them for
a password). When several cliques share the largest size, the first one the
search meets is returned (Bron-Kerbosch with pivoting). An empty graph gives an
empty list.

Cost: exponential in the worst case; fast on sparse graphs.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by "-"
Channeled Energy: Convert To Graph
Domain Expansion: Largest Clique
Domain Expansion: Sort
Maximum Technique: Join with ","
Reveal: stdout
```
```input
kh-tc
qp-kh
de-cg
ka-co
yn-aq
qp-ub
cg-tb
vc-aq
tb-ka
wh-tc
yn-cg
kh-ub
ta-co
de-co
tc-td
tb-wq
wh-td
ta-ka
td-qp
aq-cg
wq-ub
ub-vc
de-ta
wq-aq
wq-vc
wh-yn
ka-de
kh-ta
co-tc
wh-qp
tb-vc
td-yn
```
```output
co,de,ka,ta
```

How large it is, rather than who is in it, is a Count away:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Domain Expansion: Largest Clique
Maximum Technique: Count
Reveal: stdout
```
```input
1 2
2 3
3 1
3 4
```
```output
3
```

### Longest Path — `Graph<K> × Start: × Goal: -> Int` | `Grid<T> × (T -> Bool) × Start: × Goal: -> Int`

```
Domain Expansion: Longest Path
    Start: <node>
    Goal: <node>

Domain Expansion: Longest Path
    Using: (cell) -> <Bool: walkable>
    Start: (g) -> <point>
    Goal: (g) -> <point>
    Mode: Free | Slopes                  # optional, Free by default
```

| | |
|---|---|
| Input | `Graph<K>`, or `Grid<T>` |
| Output | `Int` |
| Arguments | `Start:`, `Goal:`; grid only: `Using:`, `Mode:` |

Phrase words `Longest` and `Path`. The greatest total weight of a path from
start to goal that visits no node twice, or `-1` when the goal cannot be
reached.

- On a graph, arcs are followed in their direction. `Start:` and `Goal:` are
  nodes.
- On a grid, the walkable cells (those `Using:` accepts) are joined
  orthogonally and each step weighs 1, so the answer is the number of steps.
  `Start:` and `Goal:` are points, written as a lambda over the grid, such as
  `(g) -> point(0, 1)`. With `Mode: Slopes` a cell holding `^`, `v`, `<` or
  `>` can only be left in the arrow's direction; it needs a grid of text
  (`Longest Path: Mode: Slopes reads ^ v < > from a Grid of Text`). The
  default, `Free`, ignores the arrows.

There is no shortcut for this question, so the graph is shrunk first: every
node other than the start and goal that has exactly two neighbours (a corridor)
is replaced by a single arc carrying the summed weight, so a maze's thousands
of cells become its few dozen junctions. The search over those is exponential
in the number of junctions.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {word} {int}"
Channeled Energy: Convert To Graph
Domain Expansion: Longest Path
    Start: "s"
    Goal: "t"
Reveal: stdout
```
```input
s a 1
a t 1
s b 5
b a 5
b t 2
```
```output
11
```

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Domain Expansion: Longest Path
    Using: (c) -> ikke c = "#"
    Start: (g) -> point(0, 1)
    Goal: (g) -> point(rows(g) - 1, cols(g) - 2)
    Mode: Slopes
Reveal: stdout
```
```input
#.#####################
#.......#########...###
#######.#########.#.###
###.....#.>.>.###.#.###
###v#####.#v#.###.#.###
###.>...#.#.#.....#...#
###v###.#.#.#########.#
###...#.#.#.......#...#
#####.#.#.#######.#.###
#.....#.#.#.......#...#
#.#####.#.#.#########v#
#.#...#...#...###...>.#
#.#.#v#######v###.###v#
#...#.>.#...>.>.#.###.#
#####v#.#.###v#.#.###.#
#.....#...#...#.#.#...#
#.#########.###.#.#.###
#...###...#...#...#.###
###.###.#.###v#####v###
#...#...#.#.>.>.#.>.###
#.###.###.#.###.#.#v###
#.....###...###...#...#
#####################.#
```
```output
94
```

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Domain Expansion: Longest Path
    Using: (c) -> ikke c = "#"
    Start: (g) -> point(0, 1)
    Goal: (g) -> point(rows(g) - 1, cols(g) - 2)
Reveal: stdout
```
```input
#.#####################
#.......#########...###
#######.#########.#.###
###.....#.>.>.###.#.###
###v#####.#v#.###.#.###
###.>...#.#.#.....#...#
###v###.#.#.#########.#
###...#.#.#.......#...#
#####.#.#.#######.#.###
#.....#.#.#.......#...#
#.#####.#.#.#########v#
#.#...#...#...###...>.#
#.#.#v#######v###.###v#
#...#.>.#...>.>.#.###.#
#####v#.#.###v#.#.###.#
#.....#...#...#.#.#...#
#.#########.###.#.#.###
#...###...#...#...#.###
###.###.#.###v#####v###
#...#...#.#.>.>.#.>.###
#.###.###.#.###.#.#v###
#.....###...###...#...#
#####################.#
```
```output
154
```

### Compress Coordinates — `List<Int> | List<(Int, Int)> | List<List<Int>> -> same shape`

```
Domain Expansion: Compress Coordinates
    Mode: Dense | Gaps        # optional, Dense by default
```

| | |
|---|---|
| Input | `List<Int>`, `List<(Int, Int)>`, or `List<List<Int>>` |
| Output | the same shape |
| Arguments | `Mode:` |

Any phrase with `Compress`. Replaces every coordinate by its rank among the
distinct values on its own axis (for points and rows, each position in the
tuple or row is a separate axis), counting from 0, so the order of values is
kept but the gaps between them disappear. A few hundred huge coordinates become
a few hundred cells, small enough to draw and flood-fill. `Mode: Gaps` doubles
every rank, leaving one free index between neighbouring values, so a fill
cannot leak through a gap that compression would otherwise close.

Cost: O(n log n).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Compress Coordinates
Reveal: stdout
```
```input
1000
-5
70
1000
```
```output
[2, 0, 1, 2]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Domain Expansion: Compress Coordinates
    Mode: Gaps
Reveal: stdout
```
```input
7,1
11,1
11,7
9,7
```
```output
[[0, 0], [4, 0], [4, 2], [2, 2]]
```

### Fast Forward — `S × (S -> S) × Times: N -> S`

```
Domain Expansion: Fast Forward <n>
    Using: (state) -> <next state>
    Key: (state) -> <keyable>        # optional
Domain Expansion: Fast Forward
    Times: <Int or lambda>
    Using: ...
```

| | |
|---|---|
| Input | any state `S` |
| Output | `S` |
| Arguments | the step count (phrase integer or `Times:`, required); `Using:` (step, `S → S`); `Key:` |

Phrase words `Fast` and `Forward`. The state after applying the step `n`
times, for an `n` too large to run: each state is remembered (by itself, or by
`Key:`), and at the first repeat the run is a loop from then on, so the answer
is read from the loop by arithmetic. The step must return the state's own type.
If the state type is not keyable, a `Key:` is required; `Key:` also says what
makes two states the same when the whole state is too much. If no state
repeats within 1,000,000,000 steps and `n` is larger, it is an error. To report
the loop itself, use
[Find Cycle](ref-reductions.md#find-cycle--listt---int-int-t-keyable-or-a-list-of-keyables).

Cost: O(min(n, steps until the first repeat)) step calls, with every visited
state kept.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Domain Expansion: Fast Forward 1000000000
    Using: (x) -> (x * x + 1) % 255
Reveal: stdout
```
```input
3
```
```output
5
```

The state can be a list. Here the list is rotated left by one each step, so
the states repeat every five steps:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Fast Forward
    Times: 1000000002
    Using: (xs) -> concat(drop(xs, 1), take(xs, 1))
Reveal: stdout
```
```input
1
2
3
4
5
```
```output
[3, 4, 5, 1, 2]
```

### Evolve Counts — `List<T> × (T -> List<T>) × Times: N -> Map<T, Int>`

```
Domain Expansion: Evolve Counts <n>
    Using: (element) -> <List of what it becomes>
Domain Expansion: Evolve Counts
    Times: <Int or lambda>
    Using: ...
```

| | |
|---|---|
| Input | `List<T>`, `T` keyable |
| Output | `Map<T, Int>` |
| Arguments | the step count (phrase integer or `Times:`, required); `Using:` (`T → List<T>`) |

Any phrase with `Evolve`. At each step every element is replaced by the list
the lambda returns for it (one element, several, or none), and after `n` steps
the result says how many of each element there are. Equal elements behave
alike, so the stage carries a count per distinct element instead of the
elements themselves, and calls the lambda once per distinct element (the result
is remembered across steps): a population that doubles every few steps stays a
few thousand entries. Sum the map's values for the total population. A count
beyond the largest `Int` is an error.

Cost: O(n × distinct elements) lambda lookups, independent of the population
size.

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Domain Expansion: Evolve Counts 256
    Using: (t) -> if t = 0 then list(6, 8) else list(t - 1)
Channeled Energy: Convert To Entries
Maximum Technique: Sum By
    Using: (e) -> item(e, 1)
Reveal: stdout
```
```input
3,4,3,1,2
```
```output
26984457539
```

The map shows every distinct element and its count. Here an even number splits
into two halves and an odd number grows by one:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Domain Expansion: Evolve Counts
    Times: 2
    Using: (n) -> if n % 2 = 0 then list(n / 2, n / 2) else list(n + 1)
Reveal: stdout
```
```input
8 3 5
```
```output
{2: 6, 3: 2}
```

Stones that split when their digits are even in number, after 25 blinks:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Domain Expansion: Evolve Counts 25
    Using: (s) -> if s = 0 then list(1) else consider t as totext(s) in if mod(length(t), 2) = 0 then list(toint(slice(t, 0, length(t) / 2)), toint(slice(t, length(t) / 2, length(t)))) else list(s * 2024)
Cursed Technique: Apply
    Using: (m) -> sum(values(m))
Reveal: stdout
```
```input
125 17
```
```output
55312
```

### Sort Nested — `List<Text> -> List<Text>`

```
Domain Expansion: Sort Nested
```

| | |
|---|---|
| Input | `List<Text>`, each element a nested list written as text, such as `[1,[2,3]]` |
| Output | `List<Text>`, the same strings, sorted |
| Arguments | none |

Phrase words `Sort` and `Nested`. Lists nested to any depth cannot be a Domain
type, but they can be text. This sorts such texts by the packet ordering: two
numbers compare by value; two lists compare element by element, and a list that
runs out first is smaller; a number against a list compares as a one-element
list. The sort is stable. An element that is not a well-formed nested list of
integers is an error. The builtins `nestedcmp` and `nestedflat`
([text builtins](ref-builtins-text.md#nested-lists-written-as-text)) compare
two directly and flatten one.

Cost: O(n log n) comparisons, each linear in the packet size.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Filter
    Using: (l) -> ikke l = ""
Domain Expansion: Sort Nested
Reveal: stdout
```
```input
[1,1,3,1,1]
[1,1,5,1,1]

[[1],[2,3,4]]
[[1],4]

[9]
[[8,7,6]]

[]
[[[]]]
```
```output
[[], [[[]]], [1,1,3,1,1], [1,1,5,1,1], [[1],[2,3,4]], [[1],4], [[8,7,6]], [9]]
```

The divider packets' positions after sorting, multiplied:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Apply
    Using: (xs) -> concat(xs, list("[[2]]", "[[6]]"))
Domain Expansion: Sort Nested
Cursed Technique: Apply
    Using: (xs) -> (indexof(xs, "[[2]]") + 1) * (indexof(xs, "[[6]]") + 1)
Reveal: stdout
```
```input
[1,1,3,1,1]
[[1],4]
[9]
[[8,7,6]]
```
```output
12
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Domain Expansion: Sort Nested
Reveal: stdout
```
```text
domain: 3:1: "[3," ends where a value was expected (in Sort Nested)
```

### Foreign Block — `T -> Text`, or a declared `In -> Out`

```
Domain Expansion: Python
    <python source>

Domain Expansion: Python : List<Text> -> List<Int>
    <python source>
```

| | |
|---|---|
| Input | the current value: `Int`, `Float`, `Text`, `Bool`, a `List` of those, or a `Grid` of those |
| Output | `Text`, or the declared output type |
| Arguments | the language name, an optional `: In -> Out` signature, and the indented block |

Runs the indented block as a program in another language. The block is not
Domain: it is source captured verbatim, dedented to column zero, and it ends
where the indentation returns to the statement that opened it, so it may use
its own comments, braces and tabs. The current value is written to the
program's standard input, and whatever it prints to standard output becomes
the next value. The languages are a closed list, matched in any case:

| Language | Runtime looked for | Override variable | How it runs |
|---|---|---|---|
| `Python` | `python3`, then `python` | `DOMAIN_PYTHON` | `python3 program.py` |
| `Go` | `go` | `DOMAIN_GO` | `go run .` over a throwaway module; the block must be a whole `package main` |
| `rask` | `rask` | `DOMAIN_RASK` | `rask program.rask`; the block reads `input`/`lines`/`blocks` |
| `cRust` | `crust` | `DOMAIN_CRUST` | `crust program.crust`; the block reads `unbox`/`lines`, prints with `deliver` |
| `Weave` | `weave` | `DOMAIN_WEAVE` | `weave run program.weave`; the block reads `Source`, and its final bare expression is what it prints |

The override variable may name a command with arguments. A runtime that is not
installed is a run-time error:
`rask not found on PATH (tried rask); set DOMAIN_RASK to name it differently`.

**The wire format**, in both directions:

| Type | On the wire |
|---|---|
| `Text` | the text itself |
| `Int` / `Float` / `Bool` | its ordinary rendering, the one `Reveal` prints |
| `List<T>` (T scalar) | one element per line |
| `Grid<T>` (T scalar) | one row per line; input only |

A non-empty value ends with one newline. On the way back one trailing newline
is removed first; empty output decodes as an empty list, and is an error for
any other declared type. Maps, sets, records, tuples and sparse grids cannot
cross, and a grid can be sent but not received (its rows have no cell
separator); both are refused at check time, by name:
`a Python block cannot be given Set<Text>: a foreign stage exchanges lines of
text, …`.

**Types.** Without a signature the block takes whatever is flowing and
produces `Text`, which the following stages can reshape. A signature
`: In -> Out` is checked against the pipeline like a Shikigami's: `In` must be
the type the pipeline produces (`the Python block declares it takes List<Int>,
but the pipeline produced Text`), and `Out` decides how the output is decoded.
It is the only way to get a non-`Text` value back.

**Running it.** The program's standard error is passed through to Domain's
standard error, so print-debugging inside a block reaches the terminal. A
non-zero exit is an error that reports what the program printed to standard
error (a Python traceback, a Go compile error), with line numbers counted in
the dedented block; a program that printed nothing says so
(`the Python block exited with status 3 and said nothing`).

**What it costs:**

- The optimizer never moves, merges, fuses through or replaces a foreign
  block: elsewhere `Domain Expansion` names a result, but this one names an
  implementation.
- A compiled binary is no longer self-contained. `domain build` embeds the
  block, not its runtime, so the binary needs `python3` (or `go`, `rask`,
  `crust`, `weave`) wherever it runs; for Go, at run time rather than build
  time.
- One process start per evaluation (for Go, a `go run` build). A foreign block
  inside a Map Each body starts one process per element.

`--stats` and `expansion: visualize` show the block as one stage with its own
cost, attributed to the statement that opened it; a failing block shows as a
failed step carrying its runtime's report. In the visualizer, `x` on a foreign
stage shows the program it ran, the runtime and the bytes that crossed in each
direction ([documented with the other panes](cli.md#inside-a-foreign-block)).
The documentation playground cannot run foreign blocks: it is compiled to
WebAssembly, which has no subprocesses. For the same reason (an external
interpreter), the examples below are not run by the documentation tests.

Given the lines `abc`, `de` and `fghij`, this prints `10`:

```domain
Cursed Energy: stdin
Shikigami: Lines
Domain Expansion: Python : List<Text> -> List<Int>
    import sys
    for line in sys.stdin:
        print(len(line.strip()))
Maximum Technique: Sum
Reveal: stdout
```

Without a signature the output is `Text`, and the next stages reshape it.
Given `pear apple fig`, this prints `[apple, fig, pear]`:

```domain
Cursed Energy: stdin
Domain Expansion: Python
    import sys
    words = sys.stdin.read().split()
    print("\n".join(sorted(words)))
Shikigami: Lines
Reveal: stdout
```

A Go block is a whole `package main`, run with `go run`. Given the lines `3`,
`9` and `4`, this prints `9`:

```domain
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Go : List<Int> -> Int
    package main

    import (
        "bufio"
        "fmt"
        "os"
        "strconv"
    )

    func main() {
        sc := bufio.NewScanner(os.Stdin)
        best := 0
        for sc.Scan() {
            n, _ := strconv.Atoi(sc.Text())
            if n > best {
                best = n
            }
        }
        fmt.Println(best)
    }
Reveal: stdout
```
