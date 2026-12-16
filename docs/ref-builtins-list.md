# List and tuple builtins

Part of the [expression layer reference](expressions.md). These are the
functions on a `List` you can call **inside a lambda**. The pipeline
statements that do the same jobs over the whole value (`Map Each`, `Filter`,
`Sort`, …) are in [ref-transforms.md](ref-transforms.md); for every job on a
list, map or set side by side — statement and function — see
[lists-and-maps.md](lists-and-maps.md).

On this page: [lists](#lists) — building, reading, searching, changing, the
numbers in one · [whole-list operations](#first-order-list-operations) ·
[tuples](#tuples) · [ranges of integers](#ranges). Grid functions (`at`,
`row`, `rows`, …) are on [ref-builtins-records.md](ref-builtins-records.md#grids),
and map and set functions (`get`, `getor`, `insert`, …) on
[ref-builtins-collections.md](ref-builtins-collections.md).

### Lists

A `List<T>` holds any number of values of one type `T`, in order, and
positions count from 0. Lists are values: nothing here changes a list in
place. `set`, `concat`, `sort` and the rest return a new list and leave their
argument as it was.

A builtin that reads one element (`item`, `first`, `last`, `set`) stops the
program when the position does not exist; builtins that cut a range out of a
list (`take`, `drop`, `slice`) clamp their bounds instead and never fail.
Several of these also accept Text (`length`, `reverse`, `slice`, `indexof`,
`contains`); the Text forms are on [ref-builtins-text.md](ref-builtins-text.md#text).

The read side: indexing, slicing and the questions that guard them.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Apply
    Using: (xs) -> item(xs, 0) + last(xs) + length(xs)
Reveal: stdout
```
```input
10,20,30
```
```output
43
```

`take`, `drop` and `slice` are total — they clamp rather than erroring, which
is what lets them be used without a length check first:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Cursed Technique: Apply
    Using: (xs) -> concat(take(xs, 99), slice(xs, 1, 2))
Reveal: stdout
```
```input
a,b,c
```
```output
[a, b, c, b]
```

#### Building a list

| Builtin | Type | Behavior |
|---|---|---|
| `list(a, b, …)` | `T × … -> List<T>` (≥ 1 arg) | Construct a list; all elements must share one type, so `list(1, 2.0)` is refused — Int and Float are different types. |
| `emptylist(v)` | `T -> List<T>` | The empty list. `v` is a **type witness**, evaluated but never stored — the same trick `emptyset`/`emptymap` play, and the reason `list()` is not the spelling: with no arguments there is nothing to read the element type from, and every expression's type is fixed at resolve time. `emptylist(0)` is an empty `List<Int>`, `emptylist(list(0))` an empty `List<List<Int>>`. |
| `range(lo, hi)` | `Int × Int -> List<Int>` | The half-open `[lo, hi)`, ascending, matching the `Range` primitive. Empty when `hi <= lo`; there is no step and no descending form (use `reverse(range(…))`). A range of more than 2⁴⁰ elements is refused with an error rather than exhausting memory. |
| `fill(n, v)` | `Int × T -> List<T>` | `n` copies of `v`. Total: a zero or negative count is the empty list, like `take`. Same size limit as `range`. |
| `concat(a, b)` | `List<T> × List<T> -> List<T>` | `a` then `b`. Both lists must share one type. Lists only; Texts join with `+`. |

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {given: list(1, 2, 3), none: emptylist(0), counting: range(1, length(xs) + 1), zeros: fill(3, 0), joined: concat(xs, list(99)), inverted: range(5, 2)}
Reveal: stdout
```
```input
10
20
30
```
```output
{given: [1, 2, 3], none: [], counting: [1, 2, 3], zeros: [0, 0, 0], joined: [10, 20, 30, 99], inverted: []}
```

#### Reading a list

| Builtin | Type | Behavior |
|---|---|---|
| `length(xs)` | `List<T> -> Int` | Number of elements. Also accepts Text and a Tuple; not a Map, Set or Graph, which use `size`. |
| `item(xs, i)` | `List<T> × Int -> T` | 0-based element. **Error** if `i` is negative or out of range. Over a Tuple, `item` reads a field instead ([below](#tuples)). |
| `first(xs)` | `List<T> -> T` | **Error** on the empty list. Lists only, not Text. |
| `last(xs)` | `List<T> -> T` | **Error** on the empty list. Lists only, not Text. |
| `take(xs, n)` | `List<T> × Int -> List<T>` | First `n` elements. Total: `n` clamps to `[0, length]`. |
| `drop(xs, n)` | `List<T> × Int -> List<T>` | All but the first `n`. Clamps like `take`. |
| `slice(xs, lo, hi)` | `List<T> × Int × Int -> List<T>` | Half-open `[lo, hi)`. Total: bounds clamp into `[0, length]`, and an inverted range gives the empty list. |

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {length: length(xs), second: item(xs, 1), first: first(xs), last: last(xs), take2: take(xs, 2), take99: take(xs, 99), drop2: drop(xs, 2), middle: slice(xs, 1, 4), past_end: slice(xs, 3, 100)}
Reveal: stdout
```
```input
5
8
13
21
34
```
```output
{length: 5, second: 8, first: 5, last: 34, take2: [5, 8], take99: [5, 8, 13, 21, 34], drop2: [13, 21, 34], middle: [8, 13, 21], past_end: [21, 34]}
```

The partial ones stop the program with the index or the emptiness:
`item(xs, length(xs))` on three elements stops with
`item: index 3 out of range (length 3)`, and `first(drop(xs, 5))` on two with
`first of an empty list is undefined`.

#### Searching a list

| Builtin | Type | Behavior |
|---|---|---|
| `contains(xs, v)` | `List<T> \| Set<T> × T -> Bool` (T keyable) | Membership over a list or a set. Element type must be keyable (Int, Text, or Lists/Tuples/Records of them) — so a set of points, or a list of lists, works, and a `List<Float>` cannot be searched. A linear scan over a List. On a Graph it asks about node membership, and a node may be a List too; on Text it is a substring test. |
| `indexof(xs, v)` | `List<T> × T -> Int` (T keyable, a List of keyables included) | Position of the first equal element, or `-1` — the sentinel `Find Index` uses. Linear. |
| `countof(xs, v)` | `List<T> × T -> Int` (T keyable, a List of keyables included) | How many elements equal `v`. Linear. A List only: `occurrences` is the same question asked of Text. |

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> consider ws as words(s) in {has_the: contains(ws, "the"), has_dog: contains(ws, "dog"), first_the: indexof(ws, "the"), first_dog: indexof(ws, "dog"), count_the: countof(ws, "the")}
Reveal: stdout
```
```input
the cat saw the bird on the roof
```
```output
{has_the: true, has_dog: false, first_the: 0, first_dog: -1, count_the: 3}
```

To find the first element that satisfies a condition, rather than one equal to
a value, use the `Find` / `Find Index` statements or a
[pipeline body](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive):
no builtin takes a lambda.

#### Changing a list

| Builtin | Type | Behavior |
|---|---|---|
| `set(xs, i, v)` | `List<T> × Int × T -> List<T>` | Copy of `xs` with element `i` replaced (functional update). **Error** if `i` is out of range. |

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {changed: set(xs, 0, 100), original: xs}
Reveal: stdout
```
```input
1
2
3
```
```output
{changed: [100, 2, 3], original: [1, 2, 3]}
```

`reverse`, `sort`, `unique` and the rest of the whole-list operations are
[below](#first-order-list-operations). The copy `set` makes costs O(n), but in
a `Fold`, `While` or `Repeat`, `set` usually updates in place rather than
copying — see
[building and updating a collection](ref-builtins-collections.md#building-and-updating-a-collection).

#### The numbers in a list

| Builtin | Type | Behavior |
|---|---|---|
| `sum(xs)` | `List<N> -> N` (N = Int or Float) | Total; `0` for the empty list. An Int total wraps on overflow like `+`. |
| `min(xs)` | `List<T> -> T` (T ordered) | The smallest; the first of equals. **Error** on the empty list. |
| `max(xs)` | `List<T> -> T` (T ordered) | The largest; the first of equals. **Error** on the empty list. |
| `product(xs)` | `List<N> -> N` (N = Int or Float) | The product; `1` for the empty list, as `sum` is `0`. |

An ordered element is an Int, Float, Text, a tuple of them, or a Lineage with
an `Order By:` line. `min` and `max` also take two numbers, `max(a, b)`
([ref-builtins-math.md](ref-builtins-math.md#math--number-theory)); that form
takes numbers only.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {sum: sum(xs), product: product(xs), min: min(xs), max: max(xs), larger: max(first(xs), 10), smaller_float: min(2, 1.5), empty_sum: sum(drop(xs, 99)), empty_product: product(drop(xs, 99))}
Reveal: stdout
```
```input
3
7
2
```
```output
{sum: 12, product: 42, min: 2, max: 7, larger: 10, smaller_float: 1.5, empty_sum: 0, empty_product: 1}
```

Over a `List<Float>` the results are Floats:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (t) -> tofloat(t)
Cursed Technique: Apply
    Using: (fs) -> {sum: sum(fs), product: product(fs), min: min(fs), max: max(fs), average: sum(fs) / length(fs)}
Reveal: stdout
```
```input
1.5
2.25
0.5
```
```output
{sum: 4.25, product: 1.6875, min: 0.5, max: 2.25, average: 1.4166666666666667}
```

### First-order list operations

The list primitives, reachable from inside a lambda — which is what lets a
per-element job sort or deduplicate without a nested body:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Using: (xs) -> first(sort(xs))
Reveal: stdout
```
```input
3 1 2
9 7 8
```
```output
[1, 7]
```

None of them takes a function argument: they are ordinary values in,
ordinary values out. That matters inside a `Fold`, where a
[pipeline body](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive)
cannot stand in for a two-parameter lambda without `Params:`, and an
expression is the shorter way to say it.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Cursed Technique: Apply
    Using: (xs) -> length(unique(xs))
Reveal: stdout
```
```input
a,b,a,c
```
```output
3
```

Each mirrors the primitive of the same job exactly, because the two spellings
have to answer the same question the same way.

| Builtin | Type | Behavior |
|---|---|---|
| `reverse(xs)` | `List<T> -> List<T>` | Reversed copy. Also accepts Text. |
| `sort(xs)` | `List<T> -> List<T>` (T ordered) | Ascending, stable, over the ordering [`Sort`](ref-expansions.md#sort--quicksort--listt---listt-t-ordered) and `<` share: Int, Float, Text, a Tuple of ordered types, or a Lineage with `Order By`. For descending order, `reverse` the result; to sort by a key, map each element to a tuple whose first field is the key. O(n log n). |
| `unique(xs)` | `List<T> -> List<T>` (T keyable, or a List of keyables) | Deduplicated, keeping the first occurrence of each value in its original position — `Unique`, inside a lambda. O(n) with a hash table. |
| `flatten(xss)` | `List<List<T>> -> List<T>` | One level, left to right. |
| `zip(a, b)` | `List<A> × List<B> -> List<(A, B)>` | Element-wise pairs, truncated to the shorter — the `Zip` consumer without the channels. |
| `enumerate(xs)` | `List<T> -> List<(Int, T)>` | Each element tupled with its 0-based index. |
| `chunk(xs, n)` | `List<T> × Int -> List<List<T>>` | Non-overlapping blocks, **keeping a short final one**. **Error** if `n < 1`. |
| `windows(xs, n)` | `List<T> × Int -> List<List<T>>` | Sliding windows of exactly `n`, so a trailing partial one is **dropped** — the difference from `chunk`. A list of length L gives L - n + 1 windows, and none when `n` > L. **Error** if `n < 1`. |
| `transpose(xss)` | `List<List<T>> -> List<List<T>>` | Rows become columns. An empty list transposes to an empty list. **Error** on a ragged input, naming the row. |

A `Set` or a `Map` reaches these through `tolist` and `entries`, which is the
same bridge the rest of the table uses.

`reverse`, `sort` and `unique` keep the list's type:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {reversed: reverse(xs), sorted: sort(xs), descending: reverse(sort(xs)), distinct: unique(xs), distinct_sorted: sort(unique(xs))}
Reveal: stdout
```
```input
4
1
4
3
1
```
```output
{reversed: [1, 3, 4, 1, 4], sorted: [1, 1, 3, 4, 4], descending: [4, 4, 3, 1, 1], distinct: [4, 1, 3], distinct_sorted: [1, 3, 4]}
```

`sort` orders tuples field by field — here by score, then name:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (line) -> tuple(toint(last(words(line))), first(words(line)))
Cursed Technique: Apply
    Using: (rows) -> sort(rows)
Reveal: stdout
```
```input
mia 7
leo 9
ada 7
bo 3
```
```output
[[3, bo], [7, ada], [7, mia], [9, leo]]
```

`zip` stops at the shorter list; `enumerate` pairs each element with its
index:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (names) -> {zipped: zip(names, list(90, 85)), numbered: enumerate(names)}
Reveal: stdout
```
```input
ann
bob
cy
```
```output
{zipped: [[ann, 90], [bob, 85]], numbered: [[0, ann], [1, bob], [2, cy]]}
```

`chunk` keeps a short last block, `windows` drops a partial one, `flatten`
joins one level and `transpose` turns rows into columns:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {chunks: chunk(xs, 3), windows: windows(xs, 3), flat: flatten(chunk(xs, 3)), columns: transpose(chunk(take(xs, 6), 3))}
Reveal: stdout
```
```input
1
2
3
4
5
6
7
```
```output
{chunks: [[1, 2, 3], [4, 5, 6], [7]], windows: [[1, 2, 3], [2, 3, 4], [3, 4, 5], [4, 5, 6], [5, 6, 7]], flat: [1, 2, 3, 4, 5, 6, 7], columns: [[1, 4], [2, 5], [3, 6]]}
```

A ragged input to `transpose` names the row: on the four numbers 1–4,
`transpose(chunk(xs, 3))` stops with
`transpose: grid is not rectangular: row 1 has 1 cells, expected 3`.

`contains` and `indexof` compare a list element by value, so the elements may
themselves be lists:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Cursed Technique: Chunk 2
Cursed Technique: Apply
    Using: (cs) -> tuple(indexof(cs, list(3, 4)), contains(cs, list(4, 3)))
Reveal: stdout
```
```input
1 2 3 4 5 6
```
```output
[1, false]
```

### Tuples

A tuple holds a fixed number of values that need not share a type — a point
is the tuple `(Int, Int)`. Build one with `tuple`, take it apart with `item`
and a literal index, or name its fields in a lambda's parameters:
`((a, b)) -> …` ([destructuring](expressions.md#destructuring-a-tuple-parameter)).
A tuple prints in square brackets, like a list: `[ada, 31, false]`. It is
ordered when all its parts are (sorting part by part from the left), and
keyable when all its parts are.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Cursed Technique: Apply
    Using: (xs) -> tuple(length(xs), first(xs))
Cursed Technique: Apply
    Using: (t) -> item(t, 0) * 10 + length(t)
Reveal: stdout
```
```input
a,b,c
```
```output
32
```

A tuple as a `Sort By` key sorts by its first field, then its second:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by " "
Domain Expansion: Sort By
    Using: (w) -> tuple(length(w), w)
Reveal: stdout
```
```input
pear fig apple kiwi
```
```output
[fig, kiwi, pear, apple]
```

| Builtin | Type | Behavior |
|---|---|---|
| `tuple(a, b, …)` | `T1 × T2 × … -> (T1, T2, …)` (≥ 2 args) | Build a **heterogeneous** tuple. Unlike `list`, the elements need not share a type — this is how a mixed `Group By` key or a `Sort By` tiebreak is written. |
| `item(t, i)` | `(T1, …) × Int -> Ti` | Tuple element. The index must be an Int **literal** written in the call, and in range — both checked before the program runs: the elements have different types, so the result type is only knowable when the position is. Compiles to a direct struct field. |
| `length(t)` | `(T1, …) -> Int` | A tuple's arity. |

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (line) -> consider t as tuple(first(words(line)), toint(last(words(line))), length(line) > 8) in {whole: t, name: item(t, 0), score: item(t, 1) * 2, long: item(t, 2)}
Reveal: stdout
```
```input
ada 31
bartholomew 7
```
```output
[{whole: [ada, 31, false], name: ada, score: 62, long: false}, {whole: [bartholomew, 7, true], name: bartholomew, score: 14, long: true}]
```

An index held in a name is refused before the program runs:

```domain ignore
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> consider i as 1 in item(tuple(s, 2), i)
Reveal: stdout
```
```text
domain: example.domain: 2:1: Apply: 3:42: item over a Tuple needs a literal index (its elements have different types)
```

### Ranges

Inclusive integer ranges `[lo, hi]` — the shape `Merge Ranges` reads and
writes — as a `List<(Int, Int)>` or as two-element lists.

| Builtin | Type | Behavior |
|---|---|---|
| `mapranges(ranges, rules)` | `List<(Int, Int)> × List<List<Int>> -> List<(Int, Int)>` (or ranges as `List<List<Int>>`, returned in the same shape) | Sends inclusive `[lo, hi]` ranges through rules written `[destination, source, length]`: the part of a range inside `[source, source + length - 1]` moves by `destination - source`, the rest keeps its value. The result is sorted, and ranges that overlap or touch are merged. As a `Fold` step it threads ranges through block after block of rules — see below. **Error** when a range has `lo > hi` or is not a pair, or a rule is not exactly three numbers or has a negative length. |

A single block of rules, with a range that one rule covers in part:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Cursed Technique: Apply
    Using: (n) -> mapranges(list(point(item(n, 0), item(n, 1))), list(list(100, 5, 3)))
Reveal: stdout
```
```input
1 10
```
```output
[[1, 4], [8, 10], [100, 102]]
```

Moved, untouched and merged ranges side by side:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {moved: mapranges(list(list(79, 92), list(55, 67)), list(list(50, 98, 2), list(52, 50, 48))), untouched: mapranges(list(point(1, 5)), list(list(100, 50, 10))), merged: mapranges(list(point(1, 3), point(4, 6)), emptylist(list(0)))}
Reveal: stdout
```
```input
```
```output
{moved: [[57, 69], [81, 94]], untouched: [[1, 5]], merged: [[1, 6]]}
```

`mapranges` is the step of a `Fold` over blocks of rules, with the ranges as
the seed. Two blocks and the seeds 79–92 and 55–67: the first block moves
both up by two, and the second has no rule that reaches them:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "blocks":
    Cursed Technique: Drop While
        Using: (b) -> startswith(b, "seeds")
    Cursed Technique: Map Each
        Cursed Technique: Split Text by "\n"
        Cursed Technique: Drop While
            Using: (l) -> ikke isdigit(charat(l, 0))
        Cursed Technique: Extract Integers
Cursed Technique: Take Item 0
Cursed Technique: Extract Integers
Cursed Technique: Chunk 2
Cursed Technique: Map Each
    Using: (p) -> list(item(p, 0), item(p, 0) + item(p, 1) - 1)
Maximum Technique: Fold
    From: blocks
    Using: (ranges, rules) -> mapranges(ranges, rules)
Reveal: stdout
```
```input
seeds: 79 14 55 13

seed-to-soil map:
50 98 2
52 50 48

soil-to-fertilizer map:
0 15 37
37 52 2
39 0 15
```
```output
[[57, 69], [81, 94]]
```

An inverted range stops the program:
`mapranges(list(point(9, 2)), list(list(0, 0, 5)))` stops with
`mapranges: range 0 is inverted: [9, 2]`.
