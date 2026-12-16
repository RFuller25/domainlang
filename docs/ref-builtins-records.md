# Record, grid, point and sparse builtins

Part of the [expression layer reference](expressions.md).

### Records

A `Record` groups values of different types under names. `Match Pattern`
produces one, a literal builds one, and `.field` reads a field. A record is
what lets a fold carry a **named** accumulator instead of a positional tuple
whose `item(acc, 2)` nobody can read:

```domain
Maximum Technique: Fold
    Seed: (xs) -> {lo: 0, hi: 0}
    Using: (acc, n) -> with(with(acc, "lo", min(acc.lo, n)), "hi", max(acc.hi, n))
```

| Form | Type | Behavior |
|---|---|---|
| `{a: x, b: y, …}` | `-> {a:T1, b:T2, …}` | Build a record. Field names are bare identifiers, each written once; at least one is required. |
| `record("a", x, "b", y, …)` | `Text × T1 × … -> {a:T1, b:T2, …}` | The same thing spelled as a call — what the literal parses to. The names must be Text **literals**, must not be empty and must not repeat, and the argument count must be even. |
| `r.a` | `{a:T, …} -> T` | Read a field. A name the record does not have is a type error. |
| `with(r, "a", v)` | `{a:T, …} × Text × T -> {a:T, …}` | A copy of `r` with field `a` replaced. The name is a literal naming an existing field and `v` must have that field's type, so the result has the type of `r`. `r` itself is unchanged. |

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

`record` and the literal build the same value; `with` returns a copy and
leaves the original alone:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> consider r as record("lo", min(xs), "hi", max(xs)) in consider lit as {lo: min(xs), hi: max(xs)} in {r: r, same: r = lit, span: r.hi - r.lo, widened: with(r, "hi", r.hi + 100), original: r}
Reveal: stdout
```
```input
8
3
12
```
```output
{r: {lo: 3, hi: 12}, same: true, span: 9, widened: {lo: 3, hi: 112}, original: {lo: 3, hi: 12}}
```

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

A literal inside `Map Each`, with `with` filling in a field:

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

Field names are fixed where they are written, for the same reason
`item(t, 0)` over a tuple needs a literal index: the result type is only
knowable when they are. `{a: x}` is exactly `record("a", x)` — the literal is
parsed into that call, so the two spellings are one construct with one set of
rules, and `domain fmt` gives each back as it was written. These are refused
before the program runs, each with its own message:

- `with({name: s, age: 3}, "age", "three")` — `with field "age" must be Int,
  got Text`.
- `record("a", 1, "b")` — `record takes name/value pairs, so an even number of
  arguments; got 3`.
- `{a: 1, a: 2}` — `record has a duplicate field "a"`.
- `{a: 1}.b` — `record {a:Int} has no field "b"`.

Braces are **only** record literals. A map or a set is built with `tomap` and
`toset`; writing `{1: 2}` or `{1, 2}` is refused by name ("Braces are not (yet)
map or set literals") rather than by a generic syntax error.

A record type is written the same way, which is also how `Reveal` and every
type error print one — so a declared signature and the type it is checked
against read identically:

```domain
Shikigami "Widen" : List<{a: Int, b: Text}> -> List<Text>
    Cursed Technique: Map Each
        Using: (r) -> r.b + totext(r.a)
```

Field order is not part of a record's identity: a signature declaring
`{b: Text, a: Int}` matches a pipeline producing `{a: Int, b: Text}`, and
`{a: 1, b: "x"} = {b: "x", a: 1}` is `true`. Equality compares every field. A
record is keyable (it can be a Set element or a Map key) when all its fields
are, but it is never ordered: `<` and `sort` refuse it.

A record is written in its type's field order, however it was built:
`Reveal`, `text` and `tojson` all write
`if length(s) > 0 then {a: 1, b: 2} else {b: 3, a: 4}` on empty input as
`{a: 4, b: 3}` (`{"a":4,"b":3}` for `tojson`).

`with` also works on a Lineage value; a Trait behind the Lineage's Curtain can
be changed only inside the Lineage's own Techniques. A record compiles to a
plain Go struct literal and `with` to a struct assignment, so a named
accumulator costs nothing a tuple did not.

Interval idioms need no dedicated Range type — a range is a two-field record
(from `Match Pattern: "{lo:int}-{hi:int}"`) and the operators express
containment and overlap directly (see `Merge Ranges` in
[primitives.md](primitives.md) for coalescing, and `mapranges` in
[ref-builtins-list.md](ref-builtins-list.md#ranges)):

```
(r) -> r.lo <= 42 and 42 <= r.hi                          # Contains
(a, b) -> a.lo <= b.hi and b.lo <= a.hi                   # Overlaps
```

### Grids

A `Grid<T>` is a dense rectangle of cells with a fixed number of rows and
columns, addressed `(row, col)` from `(0, 0)` at the top left, rows growing
downward. A grid usually comes from the pipeline: `Convert To Grid` turns the
input text into a `Grid<Text>` with one cell per character, and `Map Cells`
changes every cell. No builtin builds a grid from nothing. These builtins read
a grid from inside a lambda — most often the positional `(g, r, c)` form of
`Map Cells`, which hands the lambda the grid and a position. The pipeline
operations on whole grids are on [ref-transforms-grid.md](ref-transforms-grid.md).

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

The same reads, named:

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Apply
    Using: (g) -> {rows: rows(g), cols: cols(g), corner: at(g, 2, 3), row1: row(g, 1), col0: col(g, 0), inside: inbounds(g, 2, 3), outside: inbounds(g, 3, 0)}
Reveal: stdout
```
```input
abcd
efgh
ijkl
```
```output
{rows: 3, cols: 4, corner: l, row1: [e, f, g, h], col0: [a, e, i], inside: true, outside: false}
```

`countneighbors8` is the usual grid-automaton question ("how many of my eight
neighbours are alive?") in one call, without building a list. Inside a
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
| `at(g, r, c)` | `Grid<T> \| Sparse<T> × Int × Int -> T` | 0-based `(row, col)` cell. Dense: **error** out of bounds. Sparse: never fails — an unset cell reads the default. |
| `inbounds(g, r, c)` | `Grid<T> × Int × Int -> Bool` | Whether `(r, c)` is inside the grid. Pairs with `at` under short-circuit `and`. |
| `rows(g)` / `cols(g)` | `Grid<T> -> Int` | The number of rows / columns. |
| `row(g, r)` | `Grid<T> × Int -> List<T>` | Row `r`, left to right. **Error** out of range. |
| `col(g, c)` | `Grid<T> × Int -> List<T>` | Column `c`, top to bottom. **Error** out of range. |

Reading outside a dense grid stops the program: on a 2×2 grid, `at(g, rows(g),
0)` fails with `at: position (2, 0) out of range (grid 2x2)`. Check with
`inbounds` first when the position might be outside.

#### The neighbours of a cell

| Builtin | Type | Behavior |
|---|---|---|
| `neighbors4(g, r, c)` | `Grid<T> × Int × Int -> List<(Int, Int)>` | The positions next to `(r, c)` that lie inside the grid: up, down, left, right. |
| `neighbors8(g, r, c)` | `Grid<T> × Int × Int -> List<(Int, Int)>` | The same with the diagonals after them: up-left, up-right, down-left, down-right. |
| `neighborvals4(g, r, c)` / `neighborvals8(g, r, c)` | `Grid<T> \| Sparse<T> × Int × Int -> List<T>` | The **values** of the neighbours, in the same order as `neighbors4`/`neighbors8`. On a `Grid` only the ones inside it; on a `Sparse` plane all four or eight, an unset cell reading the default. |
| `countneighbors4(g, r, c, v)` / `countneighbors8(g, r, c, v)` | `Grid<T> \| Sparse<T> × Int × Int × T -> Int` | How many of those neighbour values equal `v`. `T` is `Int`, `Text` or `Bool`. On a `Sparse` plane an unset neighbour counts when `v` is the default. |

Positions outside the grid are left out, and `(r, c)` itself need not be
inside: a point far outside the grid has no neighbours and gives `[]`.

```domain run
# The order is up, down, left, right, then up-left, up-right, down-left,
# down-right.
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Apply
    Using: (g) -> {n4_corner: neighbors4(g, 0, 0), n8_centre: neighbors8(g, 1, 1), vals4: neighborvals4(g, 1, 1), vals8_corner: neighborvals8(g, 0, 0), hashes_around_centre: countneighbors8(g, 1, 1, "#"), hashes_beside_corner: countneighbors4(g, 0, 0, "#")}
Reveal: stdout
```
```input
#.#
.#.
##.
```
```output
{n4_corner: [[1, 0], [0, 1]], n8_centre: [[0, 1], [2, 1], [1, 0], [1, 2], [0, 0], [0, 2], [2, 0], [2, 2]], vals4: [., #, ., .], vals8_corner: [., ., #], hashes_around_centre: 4, hashes_beside_corner: 0}
```

#### Changing a grid

| Builtin | Type | Behavior |
|---|---|---|
| `setat(g, r, c, v)` | `Grid<T> × Int × Int × T -> Grid<T>` | A copy with cell `(r, c)` replaced; `g` is unchanged. **Error** out of bounds — a dense grid is finite, so unlike `put` there is no cell to write. The copy costs O(rows × cols); in a `Fold`, `While` or `Repeat` it is usually avoided — see [building and updating a collection](ref-builtins-collections.md#building-and-updating-a-collection). |

`setat` does not take a `Sparse` grid; that is refused before the program runs
with `setat needs a Grid argument, got Sparse<Text> (a Sparse grid uses put)`.

```domain run
# setat returns a new Grid with one cell replaced; the input grid is unchanged.
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Apply
    Using: (g) -> textjoin(list(text(setat(setat(g, 0, 0, "@"), 2, 2, "@")), text(g)), "\n---\n")
Reveal: stdout
```
```input
...
.#.
...
```
```output
@..
.#.
..@
---
...
.#.
...
```

### Points and grid geometry

A **point** is an `(Int, Int)` tuple of `(row, col)` — the same coordinate
system grids use, and exactly what `Find Cells` and these builtins produce. It
is a plain tuple and prints as `[r, c]`.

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

`around8`, `padd` and `rotr` work on points alone, with no grid and no bounds
check:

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

#### Making and reading points

| Builtin | Type | Behavior |
|---|---|---|
| `point(r, c)` | `Int × Int -> (Int, Int)` | Construct a point; the same as `tuple(r, c)`. |
| `prow(p)` / `pcol(p)` | `(Int, Int) -> Int` | The row / column component; the same as `item(p, 0)` / `item(p, 1)`. |

#### Moving a point

| Builtin | Type | Behavior |
|---|---|---|
| `padd(p, q)` | `(Int, Int) × (Int, Int) -> (Int, Int)` | Component-wise sum (move by a direction vector). |
| `psub(p, q)` | `(Int, Int) × (Int, Int) -> (Int, Int)` | Component-wise difference. |
| `pscale(p, n)` | `(Int, Int) × Int -> (Int, Int)` | Both parts times `n`: step `n` times along a direction with `padd(position, pscale(direction, n))`. |
| `rotl(p)` / `rotr(p)` | `(Int, Int) -> (Int, Int)` | Rotate a direction a quarter turn. Rows grow downward, so `rotr` turns clockwise on screen (`rotr((-1, 0))`, up, is `(0, 1)`, right) and `rotl` counterclockwise. As formulas, `rotl((r, c))` is `(-c, r)` and `rotr((r, c))` is `(c, -r)`. |
| `dirs4()` | `-> List<(Int, Int)>` | The four unit steps: up, down, left, right — `[-1, 0]`, `[1, 0]`, `[0, -1]`, `[0, 1]`. |
| `dirs8()` | `-> List<(Int, Int)>` | All eight, in reading order from up-left to down-right. |

```domain run
# A point is an (Int, Int) tuple: (row, column).
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> consider p as point(first(xs), item(xs, 1)) in consider q as point(1, -2) in {p: p, row: prow(p), col: pcol(p), sum: padd(p, q), diff: psub(p, q), scaled: pscale(q, 3), left_turn: rotl(q), right_turn: rotr(q), manhattan: manhattan(p, q), chebyshev: chebyshev(p, q)}
Reveal: stdout
```
```input
4
3
```
```output
{p: [4, 3], row: 4, col: 3, sum: [5, 1], diff: [3, 5], scaled: [3, -6], left_turn: [2, 1], right_turn: [-2, -1], manhattan: 8, chebyshev: 5}
```

```domain run
# Facing up, turn right and walk 3, then turn right again and walk 2.
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> consider d0 as point(-1, 0) in consider d1 as rotr(d0) in consider d2 as rotr(d1) in {facing_after_RR: d2, position: padd(padd(point(0, 0), pscale(d1, 3)), pscale(d2, 2))}
Reveal: stdout
```
```input
```
```output
{facing_after_RR: [1, 0], position: [2, 3]}
```

#### Distances

| Builtin | Type | Behavior |
|---|---|---|
| `manhattan(p, q)` | `(Int, Int) × (Int, Int) -> Int` | `abs(Δrow) + abs(Δcol)`. |
| `chebyshev(p, q)` | `(Int, Int) × (Int, Int) -> Int` | `max(\|Δrow\|, \|Δcol\|)` — 8-connectivity distance. |
| `sqdist(a, b)` | `List<Int> × List<Int> -> Int`, or two tuples of Ints of one shape | The squared Euclidean distance `Σ (aᵢ - bᵢ)²` in any number of dimensions — exact, and orders pairs exactly as the true distance does. 3-D points straight from `Extract Integers` work. Lists of different lengths stop the program. |
| `taxicab(a, b)` | the same | Manhattan distance `Σ \|aᵢ - bᵢ\|` in any number of dimensions; `manhattan` is its 2-D, point-only form. |

On lists of three and two numbers, `sqdist` stops with `sqdist: the points have
3 and 2 coordinates`.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {sqdist_3d: sqdist(xs, list(0, 0, 0)), taxicab_3d: taxicab(xs, list(0, 0, 0)), sqdist_points: sqdist(point(1, 1), point(4, 5)), taxicab_tuples: taxicab(tuple(1, 2, 3), tuple(3, 2, 1))}
Reveal: stdout
```
```input
1
-2
2
```
```output
{sqdist_3d: 9, taxicab_3d: 5, sqdist_points: 25, taxicab_tuples: 4}
```

#### Points near a point

| Builtin | Type | Behavior |
|---|---|---|
| `around4(p)` / `around8(p)` | `(Int, Int) -> List<(Int, Int)>` | The four or eight points next to `p`, in the `dirs4` / `dirs8` order, with no grid and no bounds check. `neighbors4`/`neighbors8` require a dense `Grid`, so these are what a `Sparse<T>` automaton or a Set of points needs. |
| `nearby4(ps, center, radius)` / `nearby8(ps, center, radius)` | `List<(Int, Int)> × (Int, Int) × Int -> List<Int>` | The **indices** into `ps` of every point within `radius` of `center` — `manhattan` for `nearby4`, `chebyshev` for `nearby8` — in one pass over the list. Ascending index order; a negative radius or an empty list gives `[]`. Indices rather than points, because they are the join key back into whatever parallel list of entities `ps` was built from — `set(entities, i, …)` writes the hit back. |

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

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {dirs4: dirs4(), dirs8: dirs8(), around4: around4(point(0, 0)), around8: around8(point(5, 5)), within_2_manhattan: nearby4(list(point(0, 0), point(1, 1), point(2, 0), point(3, 3)), point(0, 0), 2), negative: nearby4(list(point(0, 0)), point(0, 0), -1)}
Reveal: stdout
```
```input
```
```output
{dirs4: [[-1, 0], [1, 0], [0, -1], [0, 1]], dirs8: [[-1, -1], [-1, 0], [-1, 1], [0, -1], [0, 1], [1, -1], [1, 0], [1, 1]], around4: [[-1, 0], [1, 0], [0, -1], [0, 1]], around8: [[4, 4], [4, 5], [4, 6], [5, 4], [5, 6], [6, 4], [6, 5], [6, 6]], within_2_manhattan: [0, 1, 2], negative: []}
```

### Sparse grids

`Sparse<T>` is an unbounded plane with a default value, written a cell at a
time. Only the cells that have been `put` are stored; every other cell reads
as the default. Rows and columns may be negative. See
[data-model.md](data-model.md) for how it prints and converts.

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
plane never has to be made dense to be measured:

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

| Builtin | Type | Behavior |
|---|---|---|
| `sparse(d)` | `T -> Sparse<T>` | An empty plane whose default is `d`. The default also fixes the cell type. |
| `put(g, r, c, v)` | `Sparse<T> × Int × Int × T -> Sparse<T>` | A copy with cell `(r, c)` set to `v`; the original is untouched. Putting a cell again replaces its value. Putting the default still stores the cell, so `has` and `cells` count it. O(cells) per call for the copy — fine for small grids; in a `Fold`, `While` or `Repeat` the copy is usually avoided, and `Convert To Sparse Grid` builds one in bulk. |
| `at(g, r, c)` | `Sparse<T> × Int × Int -> T` | The stored value, or the default for a cell never put. Never fails. |
| `has(g, r, c)` | `Sparse<T> × Int × Int -> Bool` | Whether `(r, c)` was put, whatever its value. |
| `cells(g)` | `Sparse<T> -> Int` | The number of cells put. |
| `minrow(g)` / `maxrow(g)` | `Sparse<T> -> Int` | Row bounds over the cells put. Kept up to date as cells are put, so each call is O(1). **Error** on a plane with no cells: `minrow of an empty sparse grid is undefined`. |
| `mincol(g)` / `maxcol(g)` | `Sparse<T> -> Int` | Column bounds, same rules. |
| `cellpoints(g)` | `Sparse<T> -> List<(Int, Int)>` | The positions of the cells put, sorted by row and then column. `cells` counts them; this is what walks them. O(n log n) for the sort. |

```domain run
# put returns a new grid; at reads any cell, set or not; has asks whether a
# cell was put.
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> consider s as put(put(put(sparse("."), 0, 0, "#"), -2, 5, "#"), 3, -1, "o") in {grid: s, cells: cells(s), rows: tuple(minrow(s), maxrow(s)), cols: tuple(mincol(s), maxcol(s)), at_set: at(s, 3, -1), at_unset: at(s, 100, 100), has_set: has(s, -2, 5), has_unset: has(s, 1, 1), points: cellpoints(s)}
Reveal: stdout
```
```input
```
```output
{grid: {[-2, 5]: #, [0, 0]: #, [3, -1]: o}, cells: 3, rows: [-2, 3], cols: [-1, 5], at_set: o, at_unset: ., has_set: true, has_unset: false, points: [[-2, 5], [0, 0], [3, -1]]}
```

Over a sparse plane the neighbour builtins visit every surrounding cell, unset
ones reading the default:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> consider g as put(put(sparse(0), 0, 1, 5), 1, 1, 7) in {vals4: neighborvals4(g, 0, 0), vals8: neighborvals8(g, 0, 0), sevens: countneighbors8(g, 0, 0, 7)}
Reveal: stdout
```
```input
```
```output
{vals4: [0, 0, 0, 5], vals8: [0, 0, 0, 5, 0, 0, 0, 7], sevens: 1}
```

`draw` turns a sparse plane into a picture of its bounding box, with the
default in the unset cells (see [ref-builtins-view.md](ref-builtins-view.md#drawing-a-board)):

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> draw(put(put(put(sparse("."), 0, 0, "#"), 1, 3, "#"), 2, 1, "o"))
Reveal: stdout
```
```input
```
```output
#...
...#
.o..
```
