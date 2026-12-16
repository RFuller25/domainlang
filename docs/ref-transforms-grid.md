# Grid, Sparse and Map transforms — `Cursed Technique`

One class of the [primitive reference](primitives.md).

The `Cursed Technique` stages that work on a `Grid<T>` (a rectangular table of
cells), a `Sparse<T>` (an unbounded plane of cells with a default value) or a
`Map<K,V>`, and keep its shape. The list and text transforms are on
[ref-transforms.md](ref-transforms.md).

Grids are built with
[`Convert To Grid`](ref-coercions.md#convert-to-grid--text--listlistt--listtext--sparset---gridt)
or the prelude Shikigami `Digit Grid` (a text of digits to a `Grid<Int>`), and
turned back into lists with
[`Convert To Rows`](ref-coercions.md#convert-to-rows--gridt---listlistt). A
`Grid<Text>` prints one row per line with the cells run together; a `Grid<Int>`
puts one space between cells. Counting cells is a reduction,
[`Count Cells`](ref-reductions.md#count-cells--gridt--sparset--t---bool---int);
the grid searches (`BFS`, `Dijkstra`, `Flood Fill`, `Connected Components`,
`Longest Path`) are on [ref-expansions.md](ref-expansions.md).

Positions are `(row, col)`, counted from 0 at the top left. Where a cell lambda
may take three parameters, `(grid, row, col)`, the body can look at other cells
with `at(g, r, c)`, `inbounds(g, r, c)`, `neighbors4(g, r, c)` and the other
[grid builtins](ref-builtins-records.md#grids).

### Map Cells — `Grid<T> × (T -> U) -> Grid<U>` (or Sparse)

```
Cursed Technique: Map Cells
    Using: (cell) -> <expression>
Cursed Technique: Map Cells
    Using: (g, r, c) -> <expression>
```

| | |
|---|---|
| Input | `Grid<T>` or `Sparse<T>` |
| Output | `Grid<U>` or `Sparse<U>` |
| Arguments | `Using:` (one parameter, or three) |

Applies the lambda to every cell and returns a grid of the same size. The form
is chosen by the lambda's arity: one parameter binds the cell's value; three
bind `(grid, row, col)` — the positional form — so the body can look around. In
the positional form the lambda always sees the original grid, not cells already
replaced.

Over a `Sparse<T>` only the one-parameter form is allowed. It maps the stored
cells **and the default** (the whole infinite plane is transformed), giving a
`Sparse<U>`. The positional form needs dense bounds, so it is a resolve error
there (`… the positional (grid, row, col) form needs dense bounds — Convert To
Grid first`).

Cost: one call per cell.

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Cursed Technique: Map Cells
    Using: (d) -> d * d
Reveal: stdout
```
```input
123
456
```
```output
1 4 9
16 25 36
```

The positional form, counting each cell's in-bounds neighbours:

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Map Cells
    Using: (g, r, c) -> if at(g, r, c) = "#" then "#" else totext(length(neighbors4(g, r, c)))
Reveal: stdout
```
```input
...
.#.
```
```output
232
2#2
```

The positional form reading the cell itself, to rewrite the diagonal:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Map Cells
    Using: (g, r, c) -> if r = c then "X" else at(g, r, c)
Reveal: stdout
```
```input
ab
cd
```
```output
Xb
cX
```

### Find Cells — `Grid<T> | Sparse<T> × (T -> Bool) -> List<(Int, Int)>`

```
Cursed Technique: Find Cells
    Using: (cell) -> <Bool expression>
```

| | |
|---|---|
| Input | `Grid<T>` or `Sparse<T>` |
| Output | `List<(Int, Int)>` |
| Arguments | `Using:` (a one-parameter predicate) |

Phrase words `Find` and `Cells`. The `(row, col)` positions of every cell for
which the predicate is true, in row-major order (left to right, then top to
bottom). The positions are points — `(Int, Int)` tuples — ready for the point
builtins (`prow`, `pcol`, `manhattan`, …; see
[points and grid geometry](ref-builtins-records.md#points-and-grid-geometry)).
Over a `Sparse<T>` only the *stored* cells are visited, in row-major order; the
default never matches.

Unlike `Map Cells` and `Count Cells`, the predicate takes one parameter only; a
three-parameter lambda is refused (`Find Cells lambda must take 1 parameter(s),
got 3`).

Cost: one call per cell.

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Find Cells
    Using: (c) -> c = "S" or c = "E"
Reveal: stdout
```
```input
S..
.#.
..E
```
```output
[[0, 0], [2, 2]]
```

The positions are points, so the point builtins read them directly:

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
.#.
..#
```
```output
4
```

### Transpose — `Grid<T> -> Grid<T>` | `List<List<T>> -> List<List<T>>`

```
Cursed Technique: Transpose
```

| | |
|---|---|
| Input | `Grid<T>` or `List<List<T>>` |
| Output | the same type |
| Arguments | none |

Swaps rows and columns: cell `(r, c)` moves to `(c, r)`. A `Grid<T>` transposes
to a `Grid<T>`; a **list of rows** transposes to a list of columns, which is
the shape `Extract Integers`, `Split Fields`, `Split Each` and a positional
`Match Pattern` all produce — so a column-wise question needs no detour through
`Convert To Grid` (which would also demand one element type across the whole
thing).

A **ragged** list of rows is a runtime error naming the row and both lengths,
the same one `Convert To Grid` raises: transposing it would have to invent or
drop cells. For ragged text use
[`Ragged Columns`](ref-transforms.md#ragged-columns--listtext---listlisttext).
Rows with no columns transpose to the empty list, so that round trip is the one
place `Transpose` twice is not the identity: a matrix with no columns has no
rows to remember.

Cost: O(cells).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Fields
Channeled Energy: Convert Each List to Integers
Cursed Technique: Transpose
Reveal: stdout
```
```input
3   4
4   3
2   5
```
```output
[[3, 4, 2], [4, 3, 5]]
```

Over a `Grid<T>` it gives back a grid:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Transpose
Reveal: stdout
```
```input
ab
cd
```
```output
ac
bd
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Fields
Cursed Technique: Transpose
Reveal: stdout
```
```text
domain: 4:1: grid is not rectangular: row 1 has 1 cells, expected 2 (in Transpose)
```

### Subgrid — `Grid<T> -> Grid<T>`

```
Cursed Technique: Subgrid <row> <col> <height> <width>
Cursed Technique: Subgrid
    Row: <Int or lambda>
    Col: <Int or lambda>
    Height: <Int or lambda>
    Width: <Int or lambda>
```

| | |
|---|---|
| Input | `Grid<T>` |
| Output | `Grid<T>` |
| Arguments | the top-left corner and the size: four phrase integers, or `Row:`, `Col:`, `Height:`, `Width:` |

A rectangular crop. Each of the four numbers can be given in the phrase or by
name, and a named one may be a lambda over the grid (a
[measured argument](ref-transforms.md#measured-arguments)). Height and width
must be at least 0. A crop that does not fit inside the grid is a **runtime
error, not a clamp** — silently returning fewer rows than asked for would be a
wrong answer that looks right.

Cost: O(height × width).

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Cursed Technique: Subgrid 1 1 2 2
Reveal: stdout
```
```input
1234
5678
9012
```
```output
6 7
0 1
```

A crop one row high lifts a strip out as a grid rather than as a list:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Subgrid 0 0 1 3
Reveal: stdout
```
```input
abcd
efgh
```
```output
abc
```

```domain ignore
Cursed Energy: stdin
Shikigami: Digit Grid
Cursed Technique: Subgrid
    Row: 1
    Col: 1
    Height: 3
    Width: 3
Reveal: stdout
```
```text
domain: 3:1: crop (1, 1) 3x3 does not fit a 3x3 grid (in Subgrid)
```

### Pad Grid — `Grid<T> -> Grid<T>`

```
Cursed Technique: Pad Grid
    Fill: <Int or Text, matching the cells>
Cursed Technique: Pad Grid <thickness>
    Fill: ...
```

| | |
|---|---|
| Input | `Grid<T>` |
| Output | `Grid<T>` |
| Arguments | thickness (phrase integer or `Thickness:`, default 1, at least 0); `Fill:` (required) |

Any phrase with `Pad`. Adds a border of the given thickness on all four sides,
filled with `Fill:`. The fill must have the cell type (`Text` for a text grid,
`Int` for a digit grid), or be a lambda over the grid that returns one. The
dimensions grow by twice the thickness each way; `Pad Grid 0` returns the grid
unchanged. This is the standard move before a flood fill: a one-cell border lets
the fill reach every outside cell without special-casing the edges.

Cost: O(cells of the result).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Pad Grid 1
    Fill: "."
Reveal: stdout
```
```input
ab
cd
```
```output
....
.ab.
.cd.
....
```

A 1×2 grid padded by 2 is 5×6; 30 cells less the 2 original ones is 28:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Pad Grid 2
    Fill: "#"
Maximum Technique: Count Cells
    Using: (c) -> c = "#"
Reveal: stdout
```
```input
ab
```
```output
28
```

```domain ignore
Cursed Energy: stdin
Shikigami: Digit Grid
Cursed Technique: Pad Grid 2
    Fill: "."
Reveal: stdout
```
```text
domain: pad_wrong_fill.domain: 3:1: Pad Grid: Fill: is Text but the grid holds Int
```

### Rotate Grid — `Grid<T> -> Grid<T>`

```
Cursed Technique: Rotate Grid
    Mode: Right | Left | Half       # optional, Right by default
```

| | |
|---|---|
| Input | `Grid<T>` |
| Output | `Grid<T>` |
| Arguments | `Mode:` |

Any phrase with `Rotate`. Turns the grid a quarter turn clockwise (`Right`, the
default), anticlockwise (`Left`) or half a turn (`Half`). `Right` sends
`(r, c)` to `(c, rows-1-r)`: the first column, read bottom to top, becomes the
first row. A quarter turn swaps the number of rows and columns. `Rotate Right`
equals `Transpose` then `Flip Grid Horizontal`, and four right turns are the
identity. The mode is matched without regard to case; any other word is an error
(`Rotate Grid: unknown Mode "bogus" (Right, Left, Half)`).

Cost: O(cells).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Rotate Grid
Reveal: stdout
```
```input
abc
def
```
```output
da
eb
fc
```

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Rotate Grid
    Mode: Left
Reveal: stdout
```
```input
abc
def
```
```output
cf
be
ad
```

### Flip Grid — `Grid<T> -> Grid<T>`

```
Cursed Technique: Flip Grid
    Mode: Horizontal | Vertical     # optional, Horizontal by default
```

| | |
|---|---|
| Input | `Grid<T>` |
| Output | `Grid<T>` |
| Arguments | `Mode:` |

Any phrase with `Flip`. `Horizontal` mirrors left to right (the columns
reverse); `Vertical` mirrors top to bottom (the rows reverse). Neither changes
the dimensions.

Cost: O(cells).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Flip Grid
Reveal: stdout
```
```input
abc
def
```
```output
cba
fed
```

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Cursed Technique: Flip Grid
    Mode: Vertical
Reveal: stdout
```
```input
abc
def
```
```output
def
abc
```

### Map Values — `Map<K,V> × (V -> W) -> Map<K,W>`

```
Cursed Technique: Map Values
    Using: (v) -> <expression>
```

| | |
|---|---|
| Input | `Map<K, V>` |
| Output | `Map<K, W>` |
| Arguments | `Using:` (a one-parameter lambda over the value, or an indented body) |

Applies the lambda to every value; the keys and their order are unchanged, so
the value type may change freely. `Group By` then `Map Values` is the two-line
spelling of a grouped aggregation. Its other half,
[`Map Keys`](ref-transforms.md#map-keys--mapkv--k---j---mapjv), is on the list
page.

Cost: one call per entry.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {int}"
Maximum Technique: Group By
    Using: (r) -> item(r, 0)
Cursed Technique: Map Values
    Using: (rs) -> length(rs)
Reveal: stdout
```
```input
ana 3
bo 4
ana 1
```
```output
{ana: 2, bo: 1}
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Group By
    Using: (w) -> length(w)
Cursed Technique: Map Values
    Using: (g) -> textjoin(g, "+")
Reveal: stdout
```
```input
ab
cd
xyz
```
```output
{2: ab+cd, 3: xyz}
```

### Filter Entries — `Map<K,V> × ((K, V) -> Bool) -> Map<K,V>`

```
Cursed Technique: Filter Entries
    Using: (k, v) -> <Bool expression>
```

| | |
|---|---|
| Input | `Map<K, V>` |
| Output | `Map<K, V>` |
| Arguments | `Using:` (**two** parameters: key, then value; must return `Bool`) |

Phrase words `Filter` and `Entries`. Keeps the entries for which the predicate
is true, in their original order, and returns a map (`Filter` over a map
returns a list of entries).

Cost: one call per entry.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Maximum Technique: Count By
    Using: (c) -> c
Cursed Technique: Filter Entries
    Using: (k, n) -> n >= 2
Reveal: stdout
```
```input
bababc
```
```output
{b: 3, a: 2}
```

Both halves of the entry are in scope, so a filter may ask about the key
instead of the count:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Maximum Technique: Count By
    Using: (c) -> c
Cursed Technique: Filter Entries
    Using: (k, n) -> k = "a"
Reveal: stdout
```
```input
abracadabra
```
```output
{a: 5}
```
