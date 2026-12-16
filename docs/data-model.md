# The data model

Every value in a Domain program has one of the types on this page. For each
type this page says what it is, how you get one, how you read it, and how it
prints.

Types are fixed when the program is checked, before it runs. A program that
mixes types the wrong way is refused with an error that names the position and
the types involved; nothing is converted silently except Int to Float in
arithmetic.

For the operations that work on these types see
[primitives.md](primitives.md); for the functions that read them inside a
lambda see [expressions.md](expressions.md).

## The types at a glance

| Type | Written | What it is | Example value | Prints as |
|---|---|---|---|---|
| Int | `Int` | a 64-bit whole number | `42` | `42` |
| Float | `Float` | a 64-bit floating-point number | `3.25` | `3.25` |
| Text | `Text` | a string | `"hello"` | `hello` |
| Bool | `Bool` | true or false | `1 < 2` | `true` |
| List | `List<T>` | any number of values of one type, in order | `list(1, 2, 3)` | `[1, 2, 3]` |
| Tuple | `(A, B)` | a fixed number of values, each with its own type | `tuple(1, "x")` | `[1, x]` |
| Record | `{a: Int, b: Text}` | a fixed set of named fields | `{a: 1, b: "x"}` | `{a: 1, b: x}` |
| Lineage | `Point` | a record type with a name, declared by `Lineage "Point":` | `Point{r: 1, c: 2}` | `Point{r: 1, c: 2}` |
| Map | `Map<K,V>` | keys, each with a value | `tomap(list(tuple("a", 1)))` | `{a: 1}` |
| Set | `Set<T>` | distinct values | `toset(list(3, 1))` | `{3, 1}` |
| Grid | `Grid<T>` | a rectangle of cells | from `Convert To Grid` | its rows, one per line |
| Sparse | `Sparse<T>` | an unbounded plane of cells | `sparse(".")` | `{[0, 0]: #, [1, 2]: #}` |
| Graph | `Graph<K>` | nodes joined by weighted, directed edges | `graph(list(tuple("a", "b")))` | `{a: [(b, 1)], b: []}` |
| View | `View` | a picture to draw | `box(text("hi"))` | the picture |

The "Written" column is how a type appears in a
[Shikigami signature](language.md#declared-signatures), in a Domain
Expansion's parameters, in a Lineage's Traits and in error messages.

You never write a type on a value or a lambda. Types are worked out from the
input and the operations applied to it, and a program whose types do not fit
is rejected before it runs.

A *point* is not a separate type: it is the tuple `(Int, Int)`, read as
(row, column). The point builtins are on
[ref-builtins-records.md](ref-builtins-records.md#points-and-grid-geometry).

## Scalars

**Int** is a signed 64-bit integer, from -9223372036854775808 to
9223372036854775807. Integer literals are written in decimal (`0`, `42`); a
leading minus sign is the negation operator.

**Float** is a 64-bit IEEE 754 floating-point number. A Float literal needs
digits on both sides of the point: `2.5` and `0.5` are Floats, `.5` and `5.`
are not valid, and there is no exponent form (`1e3` does not parse, though
`tofloat("1e3")` reads it). To get a Float from an Int, write it with `.0`
(`3.0`), use it in arithmetic with a Float, or call `tofloat`.

**Text** is a string of Unicode characters. Every Text builtin that counts or
indexes (`length`, `slice`, `charat`, `indexof`, `padleft` and so on) counts
characters (code points), not bytes.

**Bool** is the result of a comparison or a logical operation. There are no
`true` and `false` literals; write a comparison (`1 = 1`) when a constant is
needed. A Bool prints as `true` or `false`.

```domain run
# One value of each scalar type, held in a record so each is labelled.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {int: length(s), float: 2.5, whole: 3.0, text: s, bool: length(s) > 3}
Reveal: stdout
```
```input
hello world
```
```output
{int: 11, float: 2.5, whole: 3, text: hello world, bool: true}
```

### Text literals and escapes

A Text literal is written in double quotes. Six escapes are recognised inside
it: `\n` (newline), `\t` (tab), `\r` (carriage return), `\\` (backslash),
`\"` (double quote) and `\0` (the NUL character). Any other backslash
sequence is refused before the program runs: `"\u00e9"` gives `unknown escape
sequence \u`.

```domain run
# length counts characters (runes), not bytes.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {tab: length("a\tb"), newline: length("a\nb"), quote: "say \"hi\"", backslash: "C:\\dir", accented: length("café"), nul: length("\0")}
Reveal: stdout
```
```input
```
```output
{tab: 3, newline: 3, quote: say "hi", backslash: C:\dir, accented: 4, nul: 1}
```

## Three properties types differ in

**Equality.** `=` works on any two values of the same type, and compares
contents. The one exception is `View`, which cannot be compared at all.

**Order.** `<`, `>`, sorting, and `Min By` / `Max By` work on types that have
an order: `Int`, `Float`, `Text`, tuples of those, and a Lineage with an
`Order By:` line.

**Keyable.** A Map's keys, a Set's elements, a Graph's nodes, and the states
of an `Explore` search must be *keyable*: `Int`, `Text`, or a tuple, record,
Lineage or list built from keyable types. The same rule applies to `Unique`
and `Group By`, and to the builtins that compare elements by hashing.

### Equality

Comparison is structural:

- Lists and Tuples are equal when their elements are equal, in order.
- Maps, Sets and Graphs are equal when they hold the same entries, elements
  or arcs, in any order.
- Records are equal when every field is equal, whatever order the fields were
  written in.
- Int and Float compare by value after promotion, so `2 = 2.0` is `true`.
  Promotion does not reach inside a collection: `list(1, 2) = list(1.0, 2.0)`
  is refused (`cannot compare List<Int> = List<Float> (different types)`).

There is no `!=` operator; "not equal" is written `ikke a = b`, and `!=` is
refused by name.

```domain run
# Lists and tuples compare in order; Maps, Sets and Graphs compare by
# contents, whatever order they were built in.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {lists: list(1, 2) = list(1, 2), list_order: list(1, 2) = list(2, 1), sets: toset(list(1, 2)) = toset(list(2, 1)), maps: tomap(list(tuple("a", 1), tuple("b", 2))) = tomap(list(tuple("b", 2), tuple("a", 1))), graphs: graph(list(tuple(1, 2), tuple(2, 3))) = graph(list(tuple(2, 3), tuple(1, 2))), records: {x: 1, y: 2} = {y: 2, x: 1}, int_float: 2 = 2.0}
Reveal: stdout
```
```input
```
```output
{lists: true, list_order: false, sets: true, maps: true, graphs: true, records: true, int_float: true}
```

Comparing two Views is refused: `a View cannot be compared — it describes a
picture rather than a value. Compare what the picture was drawn from instead`.

### Ordering

The ordered types are:

- Int and Float, which can be mixed;
- Text, ordered by character code (the same as its UTF-8 bytes), so all
  uppercase ASCII letters sort before lowercase ones, a prefix sorts before a
  longer text, and `"2" < "10"` is `false`;
- a Tuple whose elements are ordered, compared element by element from the
  left;
- a Lineage that declares `Order By`.

Lists, Records, Maps, Sets, Grids, Sparse grids, Graphs, Bools and Views have
no ordering: `list(1, 2) < list(1, 3)` is refused with `List<Int> has no
ordering, so < cannot compare it`. To sort records, map each one to a tuple
key first.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {upper_first: "Zed" < "apple", prefix_first: "app" < "apple", tuples: tuple(2, "a") < tuple(2, "b"), mixed: 3 < 2.5, at_most: 2 <= 2}
Reveal: stdout
```
```input
```
```output
{upper_first: true, prefix_first: true, tuples: true, mixed: false, at_most: true}
```

```domain run
# A tuple orders field by field, which makes it a compound sort key.
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (names) -> sort(names)
Reveal: stdout
Cursed Technique: Map Each
    Using: (name) -> tuple(length(name), name)
Cursed Technique: Apply
    Using: (keyed) -> sort(keyed)
Reveal: stdout
```
```input
pear
Apple
fig
apple
```
```output
[Apple, apple, fig, pear]
[[3, fig], [4, pear], [5, Apple], [5, apple]]
```

### Keyable types

`Float` and `Bool` are not keyable, and neither is anything that contains them;
nor are Grid, Sparse, Graph or View. `toset(list(0.5, 1.5))` is refused with
`toset needs keyable elements (Int, Text, or Lists/Tuples/Records of them), got
Float`. The rule is checked in type expressions too, so `Map<Float, Int>` in a
signature is refused.

```domain run
# Keys may be Int, Text, or Lists, Tuples and Records built from them.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {points: toset(list(point(0, 1), point(2, 3), point(0, 1))), lists: tomap(list(tuple(list(1, 2), "a"), tuple(list(1), "b"))), records: toset(list({x: 1}, {x: 1}, {x: 2}))}
Reveal: stdout
```
```input
```
```output
{points: {[0, 1], [2, 3]}, lists: {[1, 2]: a, [1]: b}, records: {{x: 1}, {x: 2}}}
```

## Numbers

`Int` is a 64-bit signed integer, and there are no big integers. `Float` is a
64-bit floating-point number, written with a dot and at least one digit on each
side: `3.25`.

- **Mixing Int and Float gives a Float.** This applies to arithmetic,
  comparison and `=`, and to the builtins that take "a number" (`min`, `max`,
  `clamp`, `hypot`, `atan2`, `pow`).
- **Going back to Int is explicit**: `trunc`, `floor`, `ceil` or `round`.
- `tofloat` converts an Int or a Text. `Convert To Floats` converts a whole
  list.
- `Sum`, `Max`, `Min`, `Product` and `Sort` accept a list of floats; `abs`,
  `sum`, `min` and `max` work on either kind of number.
- Float literals appear in expressions and named arguments. A number written
  in an operation phrase (`Window 3`) is always an Int.

The numeric builtins are on [ref-builtins-math.md](ref-builtins-math.md).

### Arithmetic and promotion

`+`, `-`, `*` and `/` work on Int and Float. When both operands are Int the
result is an Int; when either is a Float, the Int is converted and the result
is a Float. `%` takes Ints only (`% needs Int operands, got Float and Int`).

```domain run
# Mixing Int and Float computes in Float; Int with Int stays Int.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {int_div: 7 / 2, float_div: 7 / 2.0, mixed: 1 + 0.5, sum: 0.1 + 0.2, product: 3 * 1.5}
Reveal: stdout
```
```input
```
```output
{int_div: 3, float_div: 3.5, mixed: 1.5, sum: 0.30000000000000004, product: 4.5}
```

### Integer overflow

`+`, `-`, `*` and Int `pow` **wrap around** on overflow, as two's-complement
64-bit arithmetic does; they never raise an error. Negating the smallest Int
gives the smallest Int back, and `pow(2, 64)` is `0`. A few builtins check for
overflow and stop with an error instead: `factorial` (past `20!`), `choose`,
`fromdigits`, and the text-to-number conversions (`toint`, `frombase`,
`fromhex`, `frombin`), which reject a number too large for an Int. `lcm` does
not check (see [ref-builtins-math.md](ref-builtins-math.md#math--number-theory)).

```domain run
# +, - and * wrap around on overflow; they do not raise an error.
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> tuple(n + 1, n * 2)
Reveal: stdout
```
```input
9223372036854775807
4611686018427387904
```
```output
[[-9223372036854775808, -2], [4611686018427387905, -9223372036854775808]]
```

### Division and remainder

Int `/` truncates toward zero: `-7 / 2` is `-3`. The remainder operator `%`
and the builtin `mod` are *floored*: the result has the sign of the divisor,
so `-7 % 2` is `1` and `7 % -2` is `-1`. So `(a / b) * b + a % b` equals `a`
only when `a` and `b` have the same sign. `divmod` returns a floored quotient
and remainder that always satisfy `q * b + r = a` (see
[ref-builtins-math.md](ref-builtins-math.md#math--number-theory)).

```domain run
# / on Ints truncates toward zero; % takes the sign of the divisor.
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (line) -> consider a as toint(first(words(line))) in consider b as toint(last(words(line))) in totext(a) + " / " + totext(b) + " = " + totext(a / b) + "    " + totext(a) + " % " + totext(b) + " = " + totext(a % b)
Maximum Technique: Join with "\n"
Reveal: stdout
```
```input
7 2
-7 2
7 -2
-7 -2
```
```output
7 / 2 = 3    7 % 2 = 1
-7 / 2 = -3    -7 % 2 = 1
7 / -2 = -3    7 % -2 = -1
-7 / -2 = 3    -7 % -2 = -1
```

Dividing by zero stops the program, whether the operands are Ints or Floats
(`1.0 / 0.0` included), and so does `%`, `mod` or `divmod` by zero. With the
input `5` and `0`, `Map Each` with `(n) -> 100 / n` stops at the second
element with `element 1: …: division by zero (in Map Each)`.

### Float formatting

A Float prints in the shortest form that reads back as the same number. A
whole number prints without a decimal point (`3.0` prints `3`). Exponent
notation is used from 1e+06 upward and below 1e-04. Negative zero prints `-0`.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Map Each
    Using: (t) -> tofloat(t)
Reveal: stdout
```
```input
3.0
2.5
0.1
100000
1000000
1234567.5
0.0001
0.00001
-0.0
```
```output
[3, 2.5, 0.1, 100000, 1e+06, 1.2345675e+06, 0.0001, 1e-05, -0]
```

There is no literal for infinity or NaN, but they can still arise:
`tofloat("inf")` and `tofloat("nan")` read them, and `pow(10.0, 400.0)`
overflows to infinity. They print as `+Inf`, `-Inf` and `NaN`. NaN is not
equal to itself. Converting either to an Int (with `trunc`, `floor`, `ceil` or
`round`) gives -9223372036854775808, as does converting any Float too large
for an Int. `tojson` refuses them (see
[floats](ref-builtins-math.md#floats)).

## Lists and tuples

A **List** holds any number of values of one type. Most pipelines are a list
being reshaped: `Split` makes one, `Map Each` and `Filter` transform one,
`Sum` and `Count` reduce one. Inside a lambda, `list(a, b, c)` builds one and
`item(xs, i)`, `first`, `last` and `length` read one; indexes start at 0.

A **Tuple** holds a fixed number of values that may differ in type — a pair
of a name and a count, say. `tuple(a, b)` builds one, `item(t, 0)` reads a
field (the index must be a literal), and a lambda parameter can
[unpack one directly](expressions.md#destructuring-a-tuple-parameter):
`(acc, (name, qty)) -> …`. `Enumerate`, `Zip` and `Pairs` produce tuples.

A point on a grid is a tuple `(Int, Int)` of row and column.

A tuple **prints like a list**: `[3, x]`. The parenthesized spelling
`(Int, Text)` is how the *type* is written, never the value.

Every job on a list — statement and function — is in
[lists-and-maps.md](lists-and-maps.md); the functions in full are on
[ref-builtins-list.md](ref-builtins-list.md).

## Records

A record is a fixed set of named fields.

- **You get one from** `Match Pattern` with named holes (see
  [match-pattern.md](match-pattern.md)), or by writing a record literal in a
  lambda: `{a: 1, b: x}`.
- **You read a field** with `r.field`. A field the record does not have is an
  error before the program runs.
- **Two records have the same type** when they have the same field names with
  the same types. The order the fields were written in does not matter.
- **It prints** as `{a: 1, b: x}`. `Reveal` writes the fields in the order the
  record's type lists them.

`text()` and `tojson` write the fields in the order the value was built in.
The two orders differ only when one expression can produce records built in
different orders, such as the two branches of an `if` — and there the
interpreter and a compiled program disagree; see
[Records](ref-builtins-records.md#records).

See [ref-builtins-records.md](ref-builtins-records.md).

A **Lineage** is a record type with a name (see
[language.md](language.md#lineage--your-own-record-types)). Its `Trait` lines
declare fields, optionally with a default (`As`). A value is built with
`Name{field: value, …}`, its fields are read with `.field`, and `with` returns
a copy with one field changed. A `Point` is a different type from a record
with the same fields and from another Lineage with the same Traits. It is
keyable when its Traits are, ordered only when it has an `Order By:` line,
prints with its name, and `tojson` writes it as an object. Its Innate
Techniques are called on a value, `p.step("U")`, and its Hereditary Techniques
and Heirlooms through the name, `Point.parse(t)`, `Point.made`.

```domain run
# Values print with the Lineage's name, compare structurally, and are
# ordered only when the Lineage has Order By.
Lineage "Card":
    Trait rank: Int
    Trait suit: Text As "spades"
    Order By: (c) -> tuple(c.rank, c.suit)

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> consider ace as Card{rank: 14} in consider two as Card{rank: 2, suit: "hearts"} in {cards: sort(list(ace, two)), equal: ace = Card{rank: 14, suit: "spades"}, less: two < ace, set: toset(list(ace, ace, two)), json: tojson(two)}
Reveal: stdout
```
```input
```
```output
{cards: [Card{rank: 2, suit: hearts}, Card{rank: 14, suit: spades}], equal: true, less: true, set: {Card{rank: 14, suit: spades}, Card{rank: 2, suit: hearts}}, json: {"rank":2,"suit":"hearts"}}
```

## Maps and Sets

A **Map** holds keys, each with a value. A **Set** holds distinct values.
Both remember the order things were added, and print in that order.

**Getting one:**

| You want | Use |
|---|---|
| elements grouped by something | `Group By` → `Map<K, List<V>>` |
| how many of each | `Count By` → `Map<K, Int>` |
| a map from a list of pairs | `tomap` in a lambda |
| a set from a list | `Convert To Set`, or `toset` in a lambda |
| to build one up piece by piece | `emptymap` / `emptyset`, then `insert` in a `Fold` |

**Reading one:** `get`, `getor`, `haskey`, `keys`, `values` for a Map;
`contains` for a Set; `size` for either. `tolist` turns a Set back into a
List, and `Convert To Entries` turns a Map into a list of `(key, value)`
tuples. The Set operations `Intersect`, `Union` and `Difference` are reductions
over channels, and `intersect`, `union` and `difference` are builtins.

**A Map can be used where a List is expected.** It is read as its entries —
`(key, value)` tuples — in insertion order, so `Map Each`, `Filter` and
`Count` work on one directly.

There is no literal syntax for a Map or Set. Braces in a lambda always build
a record.

Every job on a map or a set — statement and function — is in
[lists-and-maps.md](lists-and-maps.md); the functions in full are on
[ref-builtins-collections.md](ref-builtins-collections.md).

## Grids

A `Grid<T>` is a rectangle of cells.

- **You get one from** `Convert To Grid`: raw `Text` (split into lines) or a
  `List<Text>` becomes a grid of single characters, and a `List<List<T>>`
  becomes a `Grid<T>`. The prelude's
  `Digit Grid` goes straight from text to a `Grid<Int>`.
- **Positions are `(row, col)`, starting at 0.**
- **Reading outside the grid is an error**:
  `at: position (5, 5) out of range (grid 2x2)`. Check first with
  `inbounds(g, r, c)`, or use `neighbors4` / `neighbors8`, which only ever
  return positions inside the grid.
- **Four neighbours or eight** is decided by which function you call:
  `neighbors4` / `neighbors8` for a position in a grid, `around4` / `around8`
  for a bare point. `neighborvals4` / `neighborvals8` give the neighbours'
  values instead of their positions, and `countneighbors4` /
  `countneighbors8` count the ones equal to a value.
- **It prints** as its rows, one per line. Text cells are written side by side
  with nothing between them; cells of any other type are separated by one
  space.

The operations on grids are `Map Cells`, `Find Cells`, `Count Cells`,
`Transpose`, `Subgrid`, `Pad Grid`, `Rotate Grid` and `Flip Grid`
([grid transforms](ref-transforms-grid.md)), and the searches `BFS`,
`Dijkstra`, `Flood Fill`, `Connected Components` and `Longest Path`
([expansions](ref-expansions.md)). Inside a lambda, `at`, `inbounds`, `row`,
`col`, `rows` and `cols` read one; see
[ref-builtins-records.md](ref-builtins-records.md#grids).

```domain run
Cursed Energy: stdin
Channeled Energy: Convert To Grid
Reveal: stdout
Cursed Technique: Map Cells
    Using: (c) -> if c = "#" then 10 else 0
Reveal: stdout
```
```input
#.#
.#.
```
```output
#.#
.#.
10 0 10
0 10 0
```

## Sparse grids

A `Sparse<T>` is an **unbounded plane**. Every position — negative
coordinates included — holds a *default value* until something is written
there, and only written cells are stored. Use it when you do not know the
extent in advance: scattered points, cellular automata, anything that draws.

**The rules:**

- **Reading never fails.** `at(g, r, c)` gives the stored value, or the
  default.
- **A written cell stays written**, even if the value written is the default.
  `has` reports it, and it counts toward the bounds.
- **Cells are visited in row order**, then column order — not the order they
  were written. `Find Cells`, `Map Cells`, `Count Cells`, `cellpoints` and
  printing all use this order.
- **`Map Cells` transforms the default too**, since the default is the value
  of every unwritten cell. The `(grid, row, col)` form of its lambda is for
  dense grids only.
- **Neighbours have no edge.** `neighborvals4` / `neighborvals8` and
  `countneighbors4` / `countneighbors8` take a `Sparse` too, and see all four
  or eight surrounding cells, an unwritten one reading the default.
  `neighbors4` / `neighbors8` (positions) need a dense grid; `around4` /
  `around8` are the sparse-plane positions.

**Getting one** — `Convert To Sparse Grid` with a `Default:` value, from:

- a `Grid<T>`: every cell that differs from the default becomes a written
  cell;
- a `Map<(Int, Int), V>`: every entry becomes a written cell;
- a list of points, with a `Mark:` value: every point is written with the
  mark.

Inside a lambda, `sparse(default)` makes an empty plane and
`put(g, r, c, v)` gives back the plane with one more cell written.

**Reading one:** `at`, `has`, `cells` (how many are written), `cellpoints`
(where they are), and `minrow` / `maxrow` / `mincol` / `maxcol` for the extent
of the written cells. See [ref-builtins-records.md](ref-builtins-records.md#sparse-grids).

**Printing one.** A sparse grid prints as a listing of its written cells,
`{[0, 0]: #, [1, 2]: #}`. To print the *picture*, convert it with
`Convert To Grid`, or draw it with `draw`: either covers the smallest
rectangle containing every written cell, with the default everywhere else.
There is no size limit on the conversion, so two cells very far apart make a
very large grid.

The challenges `11_game_of_life`, `12_origami` and `13_minesweeper` in
[../challenges/](../challenges/README.md) are built on sparse grids.

## Graphs

A `Graph<K>` is a set of nodes of type `K` joined by edges.

- **You get one from** `Convert To Graph` — given a list of edges or a map
  from each node to its neighbours — or from the `graph` and `emptygraph`
  builtins.
- **Edges are directed.** For an undirected graph, `Mode: Undirected` adds
  each edge in both directions.
- **Every edge has an `Int` weight**, 1 unless you say otherwise.
- **There is one edge at most from one node to another.** Adding it again
  replaces its weight.
- **Nodes must be [keyable](#three-properties-types-differ-in).**
- **Two graphs are equal** when they have the same nodes and edges,
  whatever order they were added in.
- **It prints** as `{a: [(b, 1), (c, 2)], b: [], c: []}` — each node with its
  outgoing edges as `(to, weight)`, nodes in the order they were added.
  Weights are always shown.

The graph operations — `BFS`, `Dijkstra`, `Shortest Path`,
`Topological Sort`, `Connected Components` and others — are in
[ref-expansions.md](ref-expansions.md); the builtins are on
[ref-builtins-collections.md](ref-builtins-collections.md#graphs).

```domain run
# A Sparse grid prints its written cells sorted by row, then column; a Graph
# prints each node with its out-arcs as (destination, weight).
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> tuple(put(put(sparse("."), 5, 1, "#"), -2, 7, "@"), graph(list(tuple("a", "b", 3), tuple("b", "c", 1))))
Reveal: stdout
```
```input
```
```output
[{[-2, 7]: @, [5, 1]: #}, {a: [(b, 3)], b: [(c, 1)], c: []}]
```

## Views

A `View` is a description of a picture. It is built by the
[view builtins](ref-builtins-view.md) and drawn by `Reveal`.

A View is the one type you cannot inspect: it has no equality, no order, and
cannot be a key or be written as JSON. Comparing two views, or two values that
contain views, is an error. Its width is measured in characters, the same unit
`length` uses for Text. A View inside a list or record is written the same
way as at the top level, so its lines break the surrounding brackets.

## Rendering

How `Reveal` prints each type, in one place. The same rules apply wherever a
value is turned into text: `text()`, `textjoin`, and a value nested inside a
collection.

| Type | Prints as |
|---|---|
| Int, Float, Text, Bool | the value itself: `42`, `3.25`, `hello`, `true` |
| List | `[v1, v2, …]` |
| Tuple | `[v1, v2, …]` — the same as a List. `(T1, T2)` is how the *type* is written; no value ever renders that way |
| Record | `{a: v1, b: v2}`, fields in the order the type declares them |
| Lineage | `Point{r: 1, c: 2}`, Traits in declared order, curtained ones included |
| Map | `{k1: v1, k2: v2}`, in the order entries were added; `{}` when empty |
| Set | `{v1, v2, …}`, in the order elements were added; `{}` when empty |
| Grid | rows joined by newlines |
| Sparse | `{[r, c]: v, …}` — the written cells, by row then column |
| Graph | `{a: [(b, 1), (c, 2)], b: [], c: []}` — each edge as `(to, weight)` |
| View | the picture, trailing spaces removed from each line |

Text is printed without quotes, both at the top level and inside a
collection: `[a, b]`. A Text that contains `, ` or `]` can therefore make a
printed list ambiguous; use `tojson` when the output has to be read back.

```domain run
# A Text at the top level prints as its characters, with no quotes.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> "name:\t" + s + "\nquote: \"" + s + "\""
Reveal: stdout
```
```input
Ada
```
```output
name:	Ada
quote: "Ada"
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Apply
    Using: (lines) -> {list: lines, tuple: tuple(1, "one", 1.5), map: tomap(enumerate(lines)), set: toset(concat(lines, lines)), nested: list(list(1, 2), emptylist(0))}
Reveal: stdout
```
```input
red
green
blue
```
```output
{list: [red, green, blue], tuple: [1, one, 1.5], map: {0: red, 1: green, 2: blue}, set: {red, green, blue}, nested: [[1, 2], []]}
```

## Type expressions

Types are written out in a Shikigami signature, a Domain Expansion's
parameter list and return type, and a Lineage's `Trait` declarations:

- `Int`, `Float`, `Text`, `Bool`, `View`
- `List<T>`, `Set<T>`, `Grid<T>`, `Sparse<T>`, `Graph<K>`
- `Map<K, V>`
- a tuple: `(Int, Text)` (two or more elements)
- a record: `{name: Text, age: Int}`
- the name of a Lineage

They nest freely: `Map<(Int, Int), List<Text>>`. The keyability rule is
checked here too, so `Map<Float, Int>` is refused with `Map keys must be
keyable (Int, Text, or Lists/Tuples/Records of them), got Float`.

```domain run
Domain Expansion "summary" (counts: Map<Text, Int>, at: (Int, Int), who: {name: Text, age: Int}, seen: Set<List<Int>>) : List<Text>
    list(textjoin(keys(counts), "+"), totext(prow(at) + pcol(at)), who.name, totext(size(seen)))

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> summary(tomap(list(tuple("a", 1), tuple("b", 2))), point(3, 4), {age: 36, name: "Ada"}, toset(list(list(1), list(1, 2))))
Reveal: stdout
```
```input
```
```output
[a+b, 7, Ada, 2]
```

## Converting between types

| From | To | How |
|---|---|---|
| Text | Int | `toint` (base 10), `frombase`, `fromhex`, `frombin` |
| Text | Float | `tofloat` |
| Int or Float | Text | `totext` |
| Int | Text (one character) | `chr` |
| Text | Int (character code) | `ord` |
| Int | Float | `tofloat`, or arithmetic with a Float |
| Float | Int | `trunc` (toward zero), `floor`, `ceil`, `round` |
| Int | Text in another base | `tobase`, `tohex`, `tobin` |
| any value | Text | `textjoin(list(v), "")` |
| any value except a View, Grid, Sparse or Graph | JSON Text | `tojson` |
| any value except a View | View | `text` |
| List of pairs | Map | `tomap` |
| List | Set | `toset` |
| Set | List | `tolist` |
| Map | List | `keys`, `values`, `entries` |

`+` joins two Texts, but `+` between a Text and a number is refused
("arithmetic needs Int or Float operands"); convert the number with `totext`
first.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {text_to_int: toint(s), int_to_text: totext(42) + "!", text_to_float: tofloat("2.75"), int_to_float: tofloat(7), float_to_text: totext(0.5), float_to_int: trunc(-2.75), rounded: round(2.5), code_point: ord("A"), from_code: chr(97), bool_as_text: textjoin(list(1 < 2), "")}
Reveal: stdout
```
```input
 123 
```
```output
{text_to_int: 123, int_to_text: 42!, text_to_float: 2.75, int_to_float: 7, float_to_text: 0.5, float_to_int: -2, rounded: 3, code_point: 65, from_code: a, bool_as_text: true}
```

## What the model does not have

- **Literals for Maps and Sets.** Build them from data with `Group By`,
  `Count By`, `Convert To Set`, `tomap` or `toset`.
- **Big integers.** `Int` is 64 bits, and arithmetic wraps.
- **Literals for `true`, `false`, infinity and NaN**, or an exponent form for
  Float literals.
- **Built-in types that contain themselves.** A tree is a Lineage that holds
  itself through a List, Set or Map; see
  [trees](language.md#trees-a-lineage-that-holds-itself).
