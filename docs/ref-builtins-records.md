# Record, grid, point and sparse builtins

Part of the [expression layer reference](expressions.md).

### Records

```domain
Maximum Technique: Fold
    Seed: (xs) -> {lo: 0, hi: 0}
    Using: (acc, n) -> with(with(acc, "lo", min(acc.lo, n)), "hi", max(acc.hi, n))
```

The literal renders the way the value prints, so a record reads the same in the
source and in the output:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> {name: "hi", n: 2}
Reveal: stdout
```
```input
```
```output
{name: hi, n: 2}
```


Braces are **only** record literals. A map or a set is built with `tomap` and
`toset`; writing `{1: 2}` or `{1, 2}` is refused by name rather than by a
generic syntax error, so the spelling stays available.

A record type is written the same way, which is also how `Reveal` and every
type error print one — so a declared signature and the type it is checked
against read identically:

```domain
Shikigami "Widen" : List<{a: Int, b: Text}> -> List<Text>
    Cursed Technique: Map Each
        Using: (r) -> r.b + totext(r.a)
```

Field order is not part of a record's identity: a signature declaring
`{b: Text, a: Int}` matches a pipeline producing `{a: Int, b: Text}`.

`Match Pattern` produces records, and `.field` reads them:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{lo:int}-{hi:int}"
Maximum Technique: Sum By
    Using: (r) -> r.hi - r.lo
Reveal: stdout
```
```input
1-5
10-12
```
```output
6
```

A **record literal** builds one, and `with` copies it with a field replaced:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Using: (n) -> with({v: n, double: 0}, "double", n * 2)
Reveal: stdout
```
```input
1,2
```
```output
[{v: 1, double: 2}, {v: 2, double: 4}]
```


A `Record` is named fields. `Match Pattern` produces one; a literal builds one,
which is what lets a fold carry a **named** accumulator instead of a positional
tuple whose `item(acc, 2)` nobody can read.

| Form | Type | Behavior |
|---|---|---|
| `{a: x, b: y, …}` | `-> {a:T1, b:T2, …}` | Build a record. Field names are bare identifiers, written once each; at least one is required. |
| `record("a", x, "b", y, …)` | `Text × T1 × … -> {a:T1, b:T2, …}` | The same thing spelled as a call — what the literal parses to. Field names must be **literals** and the argument count must be even. |
| `with(r, "a", v)` | `{a:T, …} × Text × T -> {a:T, …}` | A copy with field `a` replaced. The name is a literal and must already exist; the type is unchanged. |

Field names are fixed at the point they are written, for the same reason
`item(t, 0)` over a tuple needs a literal index: the result type is only
knowable when they are. `{a: x}` is exactly `record("a", x)` — the literal is
parsed into that call, so the two spellings are one construct with one set of
rules, and `domain fmt` gives each back as it was written.

Both compile to a plain Go struct literal, and `with` to a struct assignment,
so a named accumulator costs nothing a tuple did not:

### Grids

A `Grid<T>` is a rectangle of cells addressed `(row, col)` from `(0, 0)`.
These read it from inside a lambda — most often the positional `(g, r, c)`
form of `Map Cells`, which hands the lambda the grid and a position. The
pipeline operations on whole grids are on
[ref-transforms-grid.md](ref-transforms-grid.md).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Apply
    Using: (g) -> tuple(rows(g), cols(g), at(g, 1, 2), inbounds(g, 5, 0), textjoin(col(g, 0), ""))
Reveal: stdout
```
```input
abc
def
```
```output
[2, 3, f, false, ad]
```

`countneighbors8` is the usual grid-automaton question in one call. Inside a
positional `Map Cells`, "a `@` with fewer than four `@` neighbours":

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Map Cells
    Using: (g, r, c) -> at(g, r, c) = "@" and countneighbors8(g, r, c, "@") < 4
Maximum Technique: Count Cells
    Using: (b) -> b
Reveal: stdout
```
```input
@@@
@@@
.@.
```
```output
3
```

#### Reading a grid

| Builtin | Type | Behavior |
|---|---|---|
| `at(g, r, c)` | `Grid<T> \| Sparse<T> × Int × Int -> T` | 0-based `(row, col)` cell. Dense: **error** out of bounds. Sparse: total — unset cells read the default. |
| `inbounds(g, r, c)` | `Grid<T> × Int × Int -> Bool` | Whether `(r, c)` is a legal cell. Pairs with `at` under short-circuit `and`. |
| `rows(g)` / `cols(g)` | `Grid<T> -> Int` | The grid's dimensions. |
| `row(g, r)` | `Grid<T> × Int -> List<T>` | Row `r` as a list. **Error** out of range. |
| `col(g, c)` | `Grid<T> × Int -> List<T>` | Column `c` as a list. **Error** out of range. |

#### The neighbours of a cell

| Builtin | Type | Behavior |
|---|---|---|
| `neighbors4(g, r, c)` | `Grid<T> × Int × Int -> List<(Int, Int)>` | In-bounds orthogonal neighbor coordinates of `(r, c)`. |
| `neighbors8(g, r, c)` | `Grid<T> × Int × Int -> List<(Int, Int)>` | In-bounds neighbors including diagonals. |
| `neighborvals4(g, r, c)` / `neighborvals8(g, r, c)` | `Grid<T> \| Sparse<T> × Int × Int -> List<T>` | The **values** of the neighbours, in the same order as `neighbors4`/`neighbors8`. On a `Grid` only in-bounds ones; on a `Sparse` plane all four or eight, an unset cell reading the default. |
| `countneighbors4(g, r, c, v)` / `countneighbors8(g, r, c, v)` | `Grid<T> \| Sparse<T> × Int × Int × T -> Int` | How many of those neighbours equal `v`. `T` is `Int`, `Text` or `Bool`. On a `Sparse` plane an unset neighbour counts when `v` is the default. |

#### Changing a grid

| Builtin | Type | Behavior |
|---|---|---|
| `setat(g, r, c, v)` | `Grid<T> × Int × Int × T -> Grid<T>` | A copy with cell `(r, c)` replaced. **Error** out of bounds — a dense grid is finite, so unlike `put` there is no cell to write. In a `Fold`, `While` or `Repeat` the copy is usually avoided; see [building and updating a collection](ref-builtins-collections.md#building-and-updating-a-collection). |

### Points and grid geometry

Points are `(Int, Int)` tuples, and the builtins read and combine them:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Find Cells
    Using: (c) -> c = "#"
Maximum Technique: Sum By
    Using: (p) -> manhattan(p, point(0, 0))
Reveal: stdout
```
```input
.#
#.
```
```output
2
```

`dirs4` and `padd` are how a walk steps, with no grid and no bounds check:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> point(0, 0)
Cursed Technique: Apply
    Using: (p) -> length(around8(p)) + prow(padd(p, point(3, 4))) + pcol(rotr(point(-1, 0)))
Reveal: stdout
```
```input
```
```output
12
```


A **point** is an `(Int, Int)` tuple of `(row, col)` — the same coordinate
system grids use, and exactly what `Find Cells` and these builtins produce.


#### Making and reading points

| Builtin | Type | Behavior |
|---|---|---|
| `point(r, c)` | `Int × Int -> (Int, Int)` | Construct a point. |
| `prow(p)` / `pcol(p)` | `(Int, Int) -> Int` | The row / column component. |

#### Moving a point

| Builtin | Type | Behavior |
|---|---|---|
| `padd(p, q)` | `(Int, Int) × (Int, Int) -> (Int, Int)` | Component-wise sum (move by a direction vector). |
| `psub(p, q)` | `(Int, Int) × (Int, Int) -> (Int, Int)` | Component-wise difference. |
| `pscale(p, n)` | `(Int, Int) × Int -> (Int, Int)` | Step `n` times along a direction. `padd` alone can only step by one. |
| `rotl(p)` / `rotr(p)` | `(Int, Int) -> (Int, Int)` | Rotate a direction vector 90° left/right in grid coordinates: `rotr((-1, 0))` (up) is `(0, 1)` (right). |
| `dirs4()` | `-> List<(Int, Int)>` | The four orthogonal unit vectors: up, down, left, right. |
| `dirs8()` | `-> List<(Int, Int)>` | All eight, diagonals included. |

#### Distances

| Builtin | Type | Behavior |
|---|---|---|
| `manhattan(p, q)` | `(Int, Int) × (Int, Int) -> Int` | `abs(Δrow) + abs(Δcol)`. |
| `chebyshev(p, q)` | `(Int, Int) × (Int, Int) -> Int` | `max(\|Δrow\|, \|Δcol\|)` — 8-connectivity distance. |
| `sqdist(a, b)` | `List<Int> × List<Int> -> Int`, or two tuples of Ints of one size | The squared Euclidean distance `Σ (aᵢ - bᵢ)²` in any number of dimensions — exact, and orders pairs exactly as the true distance does. 3-D points straight from `Extract Integers` work. |
| `taxicab(a, b)` | the same | Manhattan distance `Σ \|aᵢ - bᵢ\|` in any number of dimensions; `manhattan` is its 2-D, point-only form. |

#### Points near a point

| Builtin | Type | Behavior |
|---|---|---|
| `around4(p)` / `around8(p)` | `(Int, Int) -> List<(Int, Int)>` | Neighbours of a **point**, with no grid and no bounds check. `neighbors4`/`neighbors8` require a dense `Grid`, so these are what a `Sparse<T>` automaton needs. |
| `nearby4(ps, center, radius)` / `nearby8(ps, center, radius)` | `List<(Int, Int)> × (Int, Int) × Int -> List<Int>` | The **indices** into `ps` of every point within `radius` of `center` — `manhattan`/`chebyshev`, asked of a whole list at once, in one call instead of a loop that checks each entity by hand. Ascending index order; a negative radius or an empty list gives the empty list. Indices rather than points, because they are the join key back into whatever parallel list of entities `ps` was built from — `set(entities, i, …)` writes the hit back. |

`nearby8` is the shape a tower-defence-style range check wants: which of a
list of entities sit within a radius of a point, without walking every one by
hand and comparing `chebyshev` to a limit.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> nearby8(list(point(0, 0), point(1, 1), point(5, 5), point(2, 0)), point(0, 0), 2)
Reveal: stdout
```
```input
```
```output
[0, 1, 3]
```

### Sparse grids

An unbounded plane, written a cell at a time — negative coordinates included:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> put(put(sparse("."), 0, 0, "#"), -5, -5, "#")
Reveal: stdout
```
```input
```
```output
{[-5, -5]: #, [0, 0]: #}
```

`cells` counts the set ones and the bounds builtins read the extent, so the
plane never has to be densified to be measured:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> put(put(sparse("."), 0, 0, "#"), -5, 3, "#")
Cursed Technique: Apply
    Using: (g) -> cells(g) + minrow(g) + maxcol(g)
Reveal: stdout
```
```input
```
```output
0
```


`Sparse<T>` is the unbounded default-valued plane — see
[data-model.md](data-model.md) for the full contract. `at` (above) is
*total* over a sparse grid.

| Builtin | Type | Behavior |
|---|---|---|
| `sparse(d)` | `T -> Sparse<T>` | An empty plane whose default is `d`. |
| `put(g, r, c, v)` | `Sparse<T> × Int × Int × T -> Sparse<T>` | Functional update: a copy with cell `(r, c)` set to `v` (the original is untouched). O(cells) per call — fine for building small grids in folds and loops; use `Convert To Sparse Grid` for bulk construction. |
| `has(g, r, c)` | `Sparse<T> × Int × Int -> Bool` | Whether `(r, c)` was explicitly set (a cell set to the default is still set). |
| `cells(g)` | `Sparse<T> -> Int` | The number of set cells. |
| `minrow(g)` / `maxrow(g)` | `Sparse<T> -> Int` | Bounds over set cells. **Error** on an empty sparse grid. |
| `mincol(g)` / `maxcol(g)` | `Sparse<T> -> Int` | Column bounds, same rules. |
| `cellpoints(g)` | `Sparse<T> -> List<(Int, Int)>` | The set cells' coordinates in sorted row-major order. `cells` counts them; this is what walks them. |

Builtins compose freely with each other and with operators:

```
(g) -> item(g, 0) * 1000 + sum(take(g, 2)) + length(drop(g, 1))
(m) -> sum(get(m, 1))
(grid) -> at(grid, 1, 2) * 10 + at(grid, 0, 0)
(grid) -> inbounds(grid, 5, 0) and at(grid, 5, 0) = "#"
(ps) -> manhattan(first(ps), last(ps))
(n) -> lcm(gcd(n, 12), 8) + modpow(n, 10, 97)
```

Interval idioms need no dedicated Range type — a range is a two-field record
(from `Match Pattern: "{lo:int}-{hi:int}"`) and the operators express
containment and overlap directly (see `Merge Ranges` in
[primitives.md](primitives.md) for coalescing):

```
(r) -> r.lo <= 42 and 42 <= r.hi                          # Contains
(a, b) -> a.lo <= b.hi and b.lo <= a.hi                   # Overlaps
```

Typing errors (unknown function, wrong arity, wrong argument types) are
positioned resolve-time errors; the message for an unknown name lists the
whole builtin table.
