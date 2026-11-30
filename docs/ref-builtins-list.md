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

A list is ordered, every element has one type, and positions count from 0.
Nothing here changes a list in place: an update returns a new list.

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
| `list(a, b, …)` | `T × … -> List<T>` (≥ 1 arg) | Construct a list; all elements must share one type. |
| `emptylist(v)` | `T -> List<T>` | The empty list. `v` is a **type witness**, never stored — the same trick `emptyset`/`emptymap` play, and the reason `list()` is not the spelling: with no arguments there is nothing to read the element type from, and every expression's type is fixed at resolve time. |
| `range(lo, hi)` | `Int × Int -> List<Int>` | The half-open `[lo, hi)`, matching the `Range` primitive. Empty when `hi <= lo`. |
| `fill(n, v)` | `Int × T -> List<T>` | `n` copies of `v`. Total: a negative count is the empty list, like `take`. |
| `concat(a, b)` | `List<T> × List<T> -> List<T>` | `a` then `b`. Both lists must share one type. |

#### Reading a list

| Builtin | Type | Behavior |
|---|---|---|
| `length(xs)` | `List<T> -> Int` | Number of elements. |
| `item(xs, i)` | `List<T> × Int -> T` | 0-based element. **Error** if `i` is out of range. |
| `first(xs)` | `List<T> -> T` | **Error** on the empty list. |
| `last(xs)` | `List<T> -> T` | **Error** on the empty list. |
| `take(xs, n)` | `List<T> × Int -> List<T>` | First `n` elements. Total: `n` clamps to `[0, length]`. |
| `drop(xs, n)` | `List<T> × Int -> List<T>` | All but the first `n`. Clamps like `take`. |
| `slice(xs, lo, hi)` | `List<T> × Int × Int -> List<T>` | Half-open `[lo, hi)`. Total: bounds clamp like `take`/`drop`, and an inverted range gives the empty list. |

#### Searching a list

| Builtin | Type | Behavior |
|---|---|---|
| `contains(xs, v)` | `List<T> \| Set<T> × T -> Bool` (T keyable) | Membership over a list or a set. Element type must be keyable (Int, Text, or Lists/Tuples/Records of them) — so a set of points, or a list of lists, works. On a Graph it asks about node membership, and a node may be a List too. |
| `indexof(xs, v)` | `List<T> × T -> Int` (T keyable, a List of keyables included) | Position of the first equal element, or `-1` — the sentinel `Find Index` uses. |
| `countof(xs, v)` | `List<T> × T -> Int` (T keyable, a List of keyables included) | How many elements equal `v`. `occurrences` is the same question asked of Text. |

To find the first element that satisfies a condition, rather than one equal to
a value, use the `Find` / `Find Index` statements or a
[pipeline body](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive):
no builtin takes a lambda.

#### Changing a list

| Builtin | Type | Behavior |
|---|---|---|
| `set(xs, i, v)` | `List<T> × Int × T -> List<T>` | Copy of `xs` with element `i` replaced (functional update). **Error** if `i` is out of range. |

`reverse`, `sort`, `unique` and the rest of the whole-list operations are
[below](#first-order-list-operations). In a `Fold`, `While` or `Repeat`, `set`
usually updates in place rather than copying — see
[building and updating a collection](ref-builtins-collections.md#building-and-updating-a-collection).

#### The numbers in a list

| Builtin | Type | Behavior |
|---|---|---|
| `sum(xs)` | `List<N> -> N` (N = Int or Float) | Total; `0` for the empty list. |
| `min(xs)` | `List<N> -> N` (N = Int or Float) | **Error** on the empty list. |
| `max(xs)` | `List<N> -> N` (N = Int or Float) | **Error** on the empty list. |
| `product(xs)` | `List<N> -> N` (N = Int or Float) | The product; `1` for the empty list, as `sum` is `0`. |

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

None of them takes a function argument, which is the rule they respect — they
are ordinary values in, ordinary values out:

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


None of these takes a function argument, so none of them is a higher-order
builtin — they were simply absent, and each absence forced a nested pipeline
body where an expression would have done. Inside a `Fold`, where a body cannot
stand in for a 2-parameter lambda at all, the absence was total.

Each mirrors the primitive of the same job exactly, because the two spellings
have to answer the same question the same way.

| Builtin | Type | Behavior |
|---|---|---|
| `reverse(xs)` | `List<T> -> List<T>` | Reversed copy. |
| `sort(xs)` | `List<T> -> List<T>` (T ordered) | Ascending, stable, over the ordering [`Sort`](ref-expansions.md#sort--quicksort--listt---listt-t-ordered) and `<` share. |
| `unique(xs)` | `List<T> -> List<T>` (T keyable, or a List of keyables) | Deduplicated, keeping first-seen order — `Unique`, inside a lambda. |
| `flatten(xss)` | `List<List<T>> -> List<T>` | One level, left to right. |
| `zip(a, b)` | `List<A> × List<B> -> List<(A, B)>` | Element-wise pairs, truncated to the shorter — the `Zip` consumer without the channels. |
| `enumerate(xs)` | `List<T> -> List<(Int, T)>` | Each element tupled with its 0-based index. |
| `chunk(xs, n)` | `List<T> × Int -> List<List<T>>` | Non-overlapping blocks, **keeping a short final one**. **Error** if `n < 1`. |
| `windows(xs, n)` | `List<T> × Int -> List<List<T>>` | Sliding windows of exactly `n`, so a trailing partial one is **dropped** — the difference from `chunk`. **Error** if `n < 1`. |
| `transpose(xss)` | `List<List<T>> -> List<List<T>>` | Rows become columns. **Error** on a ragged input, naming the row. |

A `Set` or a `Map` reaches these through `tolist` and `entries`, which is the
same bridge the rest of the table uses.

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
| `item(t, i)` | `(T1, …) × Int -> Ti` | Tuple element. The index must be a **literal**: the elements have different types, so the result type is only knowable when the position is. Compiles to a direct struct field. |
| `length(t)` | `(T1, …) -> Int` | A tuple's arity. |

### Ranges

Inclusive integer ranges `[lo, hi]` — the shape `Merge Ranges` reads and
writes — as a `List<(Int, Int)>` or as two-element lists.

| Builtin | Type | Behavior |
|---|---|---|
| `mapranges(ranges, rules)` | `List<(Int, Int)> × List<List<Int>> -> List<(Int, Int)>` (or ranges as `List<List<Int>>`) | Sends inclusive `[lo, hi]` ranges through rules written `[destination, source, length]`: the part of a range inside `[source, source + length - 1]` moves by `destination - source`, the rest keeps its value. The result is sorted and merged. As a `Fold` step it threads ranges through block after block of rules — see below. |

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
