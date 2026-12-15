# Map, Set and Graph builtins

Part of the [expression layer reference](expressions.md). These are the
functions on a `Map`, a `Set` or a `Graph` you can call **inside a lambda**.
The pipeline statements that build and reshape them (`Count By`, `Group By`,
`Map Values`, `Filter Entries`, `Convert To Map`, …) are on other pages; for
every job on a list, map or set side by side — statement and function — see
[lists-and-maps.md](lists-and-maps.md).

On this page: [maps](#maps) — building, reading, changing ·
[sets](#sets) — building, reading, changing, combining · [graphs](#graphs) ·
[how updates cost](#building-and-updating-a-collection).

### Maps

A `Map<K,V>` binds keys to values. Keys are
[keyable](data-model.md#three-properties-types-differ-in) — `Int`, `Text`, or
tuples, records and lists of them — and a map remembers the order keys were
first inserted, which is the order `keys`, `values`, `entries` and printing
use.

The total lookups, which is what a frequency map needs — `get` errors on a
missing key and `getor` does not:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Maximum Technique: Count By
    Using: (c) -> c
Cursed Technique: Apply
    Using: (m) -> getor(m, "a", 0) + getor(m, "z", 0)
Reveal: stdout
```
```input
banana
```
```output
3
```

`keys`, `values` and `size` read a map without leaving the expression layer,
and `haskey` is the guard `get` never had:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Maximum Technique: Count By
    Using: (c) -> c
Cursed Technique: Apply
    Using: (m) -> if haskey(m, "n") then size(m) else -1
Reveal: stdout
```
```input
banana
```
```output
3
```


`Group By` and `Count By` are among the most reachable primitives and both
produce a `Map`, so reading one back has to be as ordinary as building it.
`get` **errors** on a missing key; `haskey` and `getor` are the two ways to ask
without one, and a frequency map is normally queried through `getor`.

#### Building a map

| Builtin | Type | Behavior |
|---|---|---|
| `emptymap(k, v)` | `K × V -> Map<K,V>` (K keyable, a List of keyables included) | The empty map; both arguments are type witnesses. |
| `tomap(ps)` | `List<(K,V)> -> Map<K,V>` (K keyable, a List of keyables included) | Builds from key/value pairs; last write wins. |

Most maps are built by a statement rather than a function: `Count By` (a
frequency table), `Group By` (lists under each key) or `Convert To Map` (from
pairs). To build one a write at a time, fold over the input with `insert` — see
[below](#building-and-updating-a-collection).

#### Reading a map

| Builtin | Type | Behavior |
|---|---|---|
| `get(m, k)` | `Map<K,V> × K -> V` | Lookup. **Error** if the key is absent — use `getor` or `haskey` when it may be. |
| `getor(m, k, d)` | `Map<K,V> × K × V -> V` | Total lookup: the value, or `d` when absent. |
| `haskey(m, k)` | `Map<K,V> × K -> Bool` | Whether the key is present. The guard `get` never had. |
| `size(m)` | `Map<K,V> \| Set<T> \| Graph<K> -> Int` | Entry count (a `Graph`'s node count) — `Count`, without leaving the lambda. |
| `keys(m)` | `Map<K,V> -> List<K>` | Keys in insertion order. |
| `values(m)` | `Map<K,V> -> List<V>` | Values in the same order. |
| `entries(m)` | `Map<K,V> -> List<(K,V)>` | Pairs in insertion order — the inverse of `tomap`. |
| `pluck(m, ks)` | `Map<K,V> × List<K> -> List<V>` | The values under the keys you name, in the order you name them. **Error** on a key the map does not have, like `get` — a silently skipped entry would make a `sum` over the result quietly wrong. |

A `Map` also goes straight into the list statements (`Map Each`, `Filter`,
`Sort By`, `Max By`, …), which read it as its entries: `(key, value)` tuples.

#### Changing a map

| Builtin | Type | Behavior |
|---|---|---|
| `insert(m, k, v)` | `Map<K,V> × K × V -> Map<K,V>` | A copy with `k` bound to `v`. |
| `del(m, k)` | `Map<K,V> × K -> Map<K,V>` | A copy without `k`. Absent is not an error. |

### Sets

A `Set<T>` holds each keyable value once, remembering first-insertion order.
The commonest is a seen-set carried through a `Fold`:

The same shape over a `Set`, with `insert`'s two-argument form:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Maximum Technique: Fold
    Seed: (xs) -> emptyset("")
    Using: (acc, w) -> insert(acc, w)
Maximum Technique: Count
Reveal: stdout
```
```input
a,b,a,c
```
```output
3
```

So a fold can carry real state:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Cursed Technique: Chunk 2
Maximum Technique: Fold
    Seed: (xs) -> emptyset(list(0))
    Using: (seen, c) -> insert(seen, sort(c))
Cursed Technique: Apply
    Using: (seen) -> tuple(size(seen), contains(seen, list(1, 2)), contains(seen, list(2, 1)))
Reveal: stdout
```
```input
2 1 1 2 3 4 4 3
```
```output
[2, true, false]
```

A `List` of keyables may be a Set element, so a seen-set of whole states
works: here each chunk is sorted and inserted, so the chunks `2 1` and `1 2` land on
one element and `[2, 1]` is never a member.

#### Building a set

| Builtin | Type | Behavior |
|---|---|---|
| `emptyset(v)` | `T -> Set<T>` (T keyable, a List of keyables included) | The empty set. `v` is a **type witness**, never stored: an absence cannot say what it is an absence of, which is the same reason `sparse(d)` takes a default. |
| `toset(xs)` | `List<T> -> Set<T>` (T keyable, a List of keyables included) | Deduplicates, keeping first-seen order — `Convert To Set` inside a lambda. |

The statement `Convert To Set` does what `toset` does to the whole pipeline
value.

#### Reading a set

| Builtin | Type | Behavior |
|---|---|---|
| `contains(s, v)` | `Set<T> × T -> Bool` | Membership. The same builtin answers for a List (by value) and a Graph (node membership). |
| `size(s)` | `Set<T> -> Int` | Element count. |
| `tolist(s)` | `Set<T> -> List<T>` | Elements in insertion order. Without it a `Set` is a dead end: `Map Each` has no Set case. |

#### Changing a set

| Builtin | Type | Behavior |
|---|---|---|
| `insert(s, v)` | `Set<T> × T -> Set<T>` | A copy with `v` added. |
| `del(s, v)` | `Set<T> × T -> Set<T>` | A copy without `v`. Absent is not an error. |

#### Combining sets

| Builtin | Type | Behavior |
|---|---|---|
| `union(a, b)` | `Set<T> × Set<T> -> Set<T>` | All of `a`, then `b`'s new elements. |
| `intersect(a, b)` | `Set<T> × Set<T> -> Set<T>` | Elements in both, in `a`'s order. |
| `difference(a, b)` | `Set<T> × Set<T> -> Set<T>` | Elements of `a` not in `b`. |

The statements `Intersect`, `Union` and `Difference` do the same across a whole
list of lists.

### Graphs

An edge list becomes a graph, and the graph answers questions about itself:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word} -> {word}"
Cursed Technique: Apply
    Using: (rs) -> graph(rs)
Cursed Technique: Apply
    Using: (g) -> textjoin(list(
        totext(size(g)),
        textjoin(nodes(g), "/"),
        textjoin(neighbors(g, "a"), "/"),
        if hasedge(g, "c", "a") then "cycle" else "no cycle"
    ), " ")
Reveal: stdout
```
```input
a -> b
a -> c
b -> c
```
```output
3 a/b/c b/c no cycle
```

Weights are `Int` and default to 1, so an unweighted graph needs no separate
spelling — and a graph renders as the adjacency listing it is:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> addnode(addedge(addedge(emptygraph(""), "a", "b"), "a", "c", 7), "q")
Reveal: stdout
```
```input
```
```output
{a: [(b, 1), (c, 7)], b: [], c: [], q: []}
```

A parsed `parent -> child` listing asks two questions that are about a *node*
rather than an arc: which one is the top of it, and what its arcs weigh in
total.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word} -> {word} ({int})"
Channeled Energy: Convert To Graph
Cursed Technique: Apply
    Using: (g) -> textjoin(list(
        root(g),
        totext(weightof(g, root(g))),
        totext(weightof(flipedges(g), "d"))
    ), " ")
Reveal: stdout
```
```input
a -> b (3)
a -> c (4)
b -> d (5)
```
```output
a 7 5
```

`root` is the one graph reader that is **partial**: a forest has several roots
and a graph whose cycle reaches every node has none, and both are facts about
the data that a caller has to hear about rather than receive a made-up node
for. `weightof` is `degree` with the weights counted rather than the arcs, and
it is total for the same reason `degree` is. Both read *out*-arcs, like every
other reader here; `flipedges` is how each asks the other direction, as the
third answer above does.

`roots` is the total twin `root` is partial against — the same question,
answered with however many there are — and the rest of the group asks the
whole graph about itself rather than one arc at a time:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{word} -> {word}"
Channeled Energy: Convert To Graph
Cursed Technique: Apply
    Using: (g) -> textjoin(list(
        textjoin(roots(g), "/"),
        textjoin(leaves(g), "/"),
        totext(indegree(g, "d")),
        textjoin(reachable(g, "b"), "/"),
        if hascycle(g) then "cycle" else "no cycle",
        textjoin(nodes(delnode(g, "b")), "/")
    ), " ")
Reveal: stdout
```
```input
a -> b
a -> c
b -> d
c -> d
```
```output
a d 2 b/d no cycle a/c/d
```


A `Graph<K>` is a **directed**, `Int`-weighted adjacency over keyable nodes.
See [data-model.md](data-model.md) for the full contract; the short version is
four rules:

- **Directed.** An undirected graph is one with both arcs — that is what
  `Convert To Graph`'s `Mode: Undirected` inserts.
- **`Int` weights, default `1`.** An unweighted graph is one whose weights are
  all `1`, so no algorithm needs a separate unweighted path.
- **Insertion-ordered**, like `Map` and `Set`. An edge brings its endpoints
  into the graph, so an edge list is a complete description; `addnode` is for
  the isolated nodes an edge list cannot mention.
- **A repeated edge re-weights**, in place, rather than adding a parallel one —
  which is what keeps `weight(g, a, b)` a question with one answer.

Nodes must be keyable (`Int`, `Text`, or Lists/Tuples/Records of them), the same
rule `Set` elements and `Explore`'s state follow: the visited set is what makes a
traversal terminate. A `Graph` is not itself keyable or ordered, so it cannot
be a `Map` key, a `Set` element, or sorted. A node may therefore be a whole
`List`, and two lists are the same node when they have the same elements in
the same order (`[1, 23]` and `[12, 3]` are two nodes); a list of `Float`s is
still not a node.

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Cursed Technique: Chunk 2
Cursed Technique: Map Each
    Using: (p) -> tuple(list(item(p, 0)), list(item(p, 1)))
Channeled Energy: Convert To Graph
Cursed Technique: Apply
    Using: (g) -> tuple(size(g), neighbors(g, list(1)), reachable(g, list(2)))
Reveal: stdout
```
```input
1 2 2 3 1 3
```
```output
[3, [[2], [3]], [[2], [3]]]
```

Here every node is a one-element list; `Convert To Graph`, the readers
(`neighbors`, `reachable`, `weight`, …) and every graph primitive accept them.

| Builtin | Type | Behavior |
|---|---|---|
| `graph(es)` | `List<(K,K)> \| List<(K,K,Int)> \| List<List<K>> -> Graph<K>` | Build from an edge list. Pairs weigh 1; the ragged `List<List<K>>` form is what a positional `Match Pattern` produces: a two-element row weighs 1 and a three-element row is `(from, to, weight)`, whose last element must then be an `Int`. Any other length is an error. |
| `emptygraph(k)` | `K -> Graph<K>` | The empty graph. The argument is a *type witness* — evaluated, then discarded — like `emptyset`'s. |
| `addnode(g, k)` | `Graph<K> × K -> Graph<K>` | A copy with `k` present. An existing node keeps its arcs. |
| `addedge(g, a, b)` / `addedge(g, a, b, w)` | `Graph<K> × K × K [× Int] -> Graph<K>` | A copy with the arc `a → b` (weight `w`, default 1). Both endpoints join the graph. A repeat re-weights. |
| `deledge(g, a, b)` | `Graph<K> × K × K -> Graph<K>` | A copy without that arc. The nodes stay. |
| `nodes(g)` | `Graph<K> -> List<K>` | Nodes in insertion order. |
| `edges(g)` | `Graph<K> -> List<(K, K, Int)>` | Every arc as `(from, to, weight)`. |
| `neighbors(g, k)` | `Graph<K> × K -> List<K>` | The destinations of `k`'s out-arcs. A node not in the graph has none — total, not an error. |
| `edgesof(g, k)` | `Graph<K> × K -> List<(K, Int)>` | `neighbors` with the weights. |
| `hasedge(g, a, b)` | `Graph<K> × K × K -> Bool` | Whether `a → b` is an arc. |
| `weight(g, a, b)` | `Graph<K> × K × K -> Int` | The arc's weight. **Error** if there is no such arc. |
| `weightor(g, a, b, d)` | `Graph<K> × K × K × Int -> Int` | `weight` with a default — the total twin, exactly as `getor` is to `get`. |
| `degree(g, k)` | `Graph<K> × K -> Int` | Out-arc count; 0 for a node not in the graph. |
| `weightof(g, k)` | `Graph<K> × K -> Int` | The total weight of `k`'s out-arcs — `degree` with the weights counted. 0 for a node not in the graph; the in-weight is `weightof(flipedges(g), k)`. |
| `root(g)` | `Graph<K> -> K` | The one node with no incoming arc. **Error** when there is none (a cycle reaches everything) or several (a forest) — a self-loop counts as an arc in. The total question is `Keep If (n) -> degree(flipedges(g), n) = 0` over `nodes(g)`. |
| `flipedges(g)` | `Graph<K> -> Graph<K>` | Every arc reversed, node order kept. (`reverse` and `transpose` are taken.) |
| `subgraph(g, ks)` | `Graph<K> × List<K> -> Graph<K>` | Restricted to `ks`, keeping only arcs with both endpoints in it. A name not in `g` is skipped, not invented. |
| `roots(g)` | `Graph<K> -> List<K>` | Every node with no arc coming in, in insertion order — `root`'s total twin. Empty for a graph whose cycle reaches everything. |
| `leaves(g)` | `Graph<K> -> List<K>` | Every node with no arc going out. An isolated node is both a root and a leaf. |
| `indegree(g, k)` | `Graph<K> × K -> Int` | Arcs coming *in*; 0 for a node not in the graph. `degree`'s mirror, without building `flipedges(g)` to count them. |
| `reachable(g, k)` | `Graph<K> × K -> List<K>` | Every node reachable from `k` by following arcs, breadth-first. Includes `k`; empty for a node not in the graph. |
| `hascycle(g)` | `Graph<K> -> Bool` | Whether a directed cycle exists — what `Topological Sort` refuses, asked without the refusal. A self-loop counts. |
| `weightsum(g)` | `Graph<K> -> Int` | Every arc's weight, added up. |
| `delnode(g, k)` | `Graph<K> × K -> Graph<K>` | A copy without `k` and without every arc that touched it, either way round. `deledge`'s node-level counterpart. |
| `undirected(g)` | `Graph<K> -> Graph<K>` | A copy with each arc's reverse present, at that arc's weight. An arc already there in both directions keeps both weights. |
| `mergegraphs(a, b)` | `Graph<K> × Graph<K> -> Graph<K>` | The union of two graphs: `a`'s nodes in order then `b`'s new ones, every arc of both. A shared arc takes `b`'s weight. |
| `size(g)` | `Graph<K> -> Int` | Node count. The arc count is `length(edges(g))` — a different question. |
| `contains(g, k)` | `Graph<K> × K -> Bool` | Node membership — the `hasnode` a reader might look for, spelled the way `Set` and `Map` already spell it. |

Every update is **functional**, like `insert`/`put`/`setat`: it returns a new
graph and leaves its receiver untouched. The dead-receiver rewrite below
reaches `addnode` and `addedge`, so a graph accumulated in a `Fold` is linear
in its writes rather than quadratic — 12,000 edges into a 900-node graph takes
0.03 s against 2.1 s with `--no-optimize`. `deledge` is deliberately not
rewritten, for the reason `del` is not: removing an arc shifts the ones behind
it.

Equality is **order-insensitive**: two graphs built by reading the same edges
in a different order are the same graph, so `=` and `Iterate Until Fixed Point`
agree with that. Rendering still follows insertion order, and always shows
weights:

```
{a: [(b, 1), (c, 2)], b: [(c, 1)], c: []}
```

### Building and updating a collection

```domain
Maximum Technique: Fold                  # a frequency map, in one lambda
    Seed: (xs) -> emptymap("", 0)
    Using: (acc, w) -> insert(acc, w, getor(acc, w, 0) + 1)
```

Every update is functional, but it is not always a copy. Where the optimizer
can prove nothing reads the copied-from value after an update — which is the
usual case in a `Fold`, whose accumulator is dead the moment the lambda
returns — it marks the site and both backends write through instead, so the
fold above is linear in its writes rather than quadratic in the map. The
accumulator is cloned once on entry, because a `Part` or a `Channel` may be
holding the same value; see
[optimizer.md](optimizer.md#linear-accumulators--the-pass-that-runs-last) for
what has to be true, and `--no-optimize` for the copying behaviour.

The same applies to a `While` or `Repeat` loop whose value is the collection
(or a tuple holding it), updated by a single-statement body.

**Where the copy stays**, and the cost is real:

- **`For` and `For Each` loops.** An update in one of these bodies copies
  every lap. Write the work as a `Fold`, a `While` or a `Repeat`.
- **A body that reads the accumulator after updating it.** It needs the old
  value, so it gets a copy.
- **`set` on a `List` that is also sliced.** If the same lambda applies
  `take`, `drop` or `slice` to the list, every `set` copies.
- **`del`** is never done in place.
- **`with` on a `Record`** always copies, but a record is small.

`--explain` reports each update made in place, so you can check. And when one
pass over the data is enough, `Count By` or `Group By` builds the collection
directly and beats any fold. See also [known limits](aoc-gaps.md#updating-a-collection-can-copy-it).

A frequency map built one write at a time — `emptymap`'s arguments are type
witnesses, and `getor` supplies the zero the first write needs:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Maximum Technique: Fold
    Seed: (xs) -> emptymap("", 0)
    Using: (acc, w) -> insert(acc, w, getor(acc, w, 0) + 1)
Reveal: stdout
```
```input
a,b,a
```
```output
{a: 2, b: 1}
```

A `Map` may be keyed by a List the same way — a tally over whole states:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Maximum Technique: Fold
    Seed: (xs) -> emptymap(list(0), 0)
    Using: (m, x) -> insert(m, list(x % 2, x % 3), getor(m, list(x % 2, x % 3), 0) + 1)
Reveal: stdout
```
```input
1 2 3 4 5 6 7 8
```
```output
{[1, 1]: 2, [0, 2]: 2, [1, 0]: 1, [0, 1]: 1, [1, 2]: 1, [0, 0]: 1}
```

Every collection has a constructor and a functional update reachable from
inside an expression, so any of them can be a `Fold` accumulator — including
through a measured `Seed:`, which is itself an expression.

Every update below is **functional**: it returns a new collection and leaves its
argument untouched. That is not a stylistic choice — a lambda may be applied to
the same value twice (the optimizer folds constants by doing exactly that), and
an in-place update would let the second application see the first one's work.
