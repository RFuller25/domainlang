# Reductions — `Maximum Technique`

One class of the [primitive reference](primitives.md).

Stages that collapse a list into one value: a number, a boolean, an element, a
text, a map or a set. All are written under `Maximum Technique:`. The channel
consumers at the end of the page ([Combine](#combine--channel-consumer---u),
[Difference](#difference--channel-consumer---sett-t-keyable) and
[Zip](#zip--channel-consumer---lista-b), and Fold with `From:`) read named
channels instead of the current value.

As on the other pages, a `Set` or `Map` is accepted wherever a list is (a map
is read as `(key, value)` entries), and a one-parameter `Using:` may be written
as an indented pipeline.

## Maximum Technique — reductions

### Sum — `List<Int> -> Int`

```
Maximum Technique: Sum
```

| | |
|---|---|
| Input | `List<Int>` or `List<Float>` |
| Output | `Int` or `Float` |
| Arguments | none |

The total. An empty list sums to `0`, which lets a Sum follow a Filter that may
match nothing. Integer overflow wraps silently (64-bit two's complement), as in
Go. Floats are added in list order; float addition is not associative, so the
order is part of the answer.

Cost: O(n).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
```
```input
1721
979
366
```
```output
3066
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Integers
Cursed Technique: Filter
    Using: (n) -> n > 100
Maximum Technique: Sum
Reveal: stdout
```
```input
3
4
1
5
```
```output
0
```

### Sum Each Group — `List<List<Int>> -> List<Int>`

```
Maximum Technique: Sum Each Group
```

| | |
|---|---|
| Input | `List<List<Int>>` |
| Output | `List<Int>` |
| Arguments | none |

Any phrase with `Sum` and either `Group` or `Each`. Sums every inner list,
keeping their order; an empty inner list sums to `0`. It reduces one level, so
the result is still a list, ready for a Max or Select Top K.

Cost: O(total elements).

```domain run
Cursed Energy: stdin
Shikigami: Blocks
Channeled Energy: Convert Each List to Integers
Maximum Technique: Sum Each Group
Maximum Technique: Max
Reveal: stdout
```
```input
1000
2000
3000

4000

5000
6000

7000
8000
9000

10000
```
```output
24000
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Split Each by "\n"
Channeled Energy: Convert Each List to Integers
Maximum Technique: Sum Each Group
Reveal: stdout
```
```input
1
2
3

10
20
```
```output
[6, 30]
```

### Max / Min / Product — `List<Int> -> Int`

```
Maximum Technique: Max
Maximum Technique: Min
Maximum Technique: Product
```

| | |
|---|---|
| Input | `List<Int>` or `List<Float>`; Max and Min also take any ordered element |
| Output | the element type |
| Arguments | none |

The largest element, the smallest, or the product of all of them. Max and Min
also take a list of Text, of tuples of ordered values, or of a Lineage with an
`Order By:` line, and return the first of equal elements, as Max By does. `Maximum` and
`Minimum` are accepted as the words. (A phrase with `Spanning` or `Cut` names
the graph stages [Minimum Spanning Tree](ref-expansions.md) and Minimum Cut
instead.)

All three start from the first element, so unlike Sum none has an answer for
the empty list; it is a runtime error: `Max of an empty list is undefined`
(`Min of …`, `Product of …`). Product overflow wraps silently, like Sum.

Select Top K, Sum By and Product By stay `Int`-only.

Cost: O(n).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Max
Reveal: stdout
```
```input
3
17
-2
```
```output
17
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Using: (r) -> max(r) - min(r)
Maximum Technique: Minimum
Reveal: stdout
```
```input
5 1 9 5
7 5 3
2 4 6 8
```
```output
4
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Product
Reveal: stdout
```
```input
3
4
5
```
```output
60
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (x) -> x > 100
Maximum Technique: Min
Reveal: stdout
```
```text
domain: 5:1: Min of an empty list is undefined (in Min)
```

### Count — `List<T> | Set<T> -> Int`

```
Maximum Technique: Count
```

| | |
|---|---|
| Input | `List<T>`, `Set<T>` or `Map<K, V>` |
| Output | `Int` |
| Arguments | none |

The number of elements (entries, for a map). Any phrase with `Count` that has
none of `Matching`, `Cells` or `By`. Over a set it counts the distinct
elements, which is the shortest way to ask how many different ones there are.

Cost: O(1).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Count
Reveal: stdout
```
```input
one
two
three
```
```output
3
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Channeled Energy: Convert To Set
Maximum Technique: Count
Reveal: stdout
```
```input
abcabd
```
```output
4
```

### Count Matching — `List<T> × (T -> Bool) -> Int`

```
Maximum Technique: Count Matching
    Using: (x) -> <Bool expression>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `Int` |
| Arguments | `Using:` (predicate) |

The number of elements for which the predicate is true: Filter followed by
Count, without building the filtered list. The optimizer fuses a Filter and a
Count into this stage.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Maximum Technique: Count Matching
    Using: (l) -> contains(l, "ab")
Reveal: stdout
```
```input
abc
xyz
cab
```
```output
2
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Integers
Maximum Technique: Count Matching
    Using: (n) -> n > 2
Reveal: stdout
```
```input
1
3
2
5
```
```output
2
```

### Count Cells — `Grid<T> | Sparse<T> × (T -> Bool) -> Int`

```
Maximum Technique: Count Cells
    Using: (cell) -> <Bool expression>
Maximum Technique: Count Cells
    Using: (g, r, c) -> <Bool expression>
```

| | |
|---|---|
| Input | `Grid<T>` or `Sparse<T>` |
| Output | `Int` |
| Arguments | `Using:` (predicate, one or three parameters) |

Phrase words `Count` and `Cells`. The number of cells for which the predicate
is true. Like [Map Cells](ref-transforms-grid.md), a three-parameter lambda
receives `(grid, row, col)` instead of the cell value, for a predicate that
has to look around the cell it is judging.

Over a `Sparse<T>` only the set cells are counted, and only the one-parameter
form is accepted: `Count Cells over a Sparse grid takes a 1-parameter lambda
…; the positional (grid, row, col) form needs dense bounds — Convert To Grid
first`.

Cost: one call per cell.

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

The three-parameter form counts the low points of a height map, cells lower
than each of their up to four neighbours. `or` does not evaluate its right side
when the left is true, so `at` is never called off the grid:

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Maximum Technique: Count Cells
    Using: (g, r, c) -> (ikke inbounds(g, r - 1, c) or at(g, r - 1, c) > at(g, r, c)) and (ikke inbounds(g, r + 1, c) or at(g, r + 1, c) > at(g, r, c)) and (ikke inbounds(g, r, c - 1) or at(g, r, c - 1) > at(g, r, c)) and (ikke inbounds(g, r, c + 1) or at(g, r, c + 1) > at(g, r, c))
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
4
```

### Select Top K — `List<Int> -> List<Int>` (or `-> Int` with `, Sum`)

```
Maximum Technique: Select Top <k>
Maximum Technique: Select Top <k>, Sum
Maximum Technique: Select Top
    Count: <Int or lambda>
```

| | |
|---|---|
| Input | `List<Int>` |
| Output | `List<Int>`; `Int` with the `, Sum` modifier |
| Arguments | `k` (phrase integer or `Count:`, at least 0); `, Sum` modifier |

Takes the first `k` elements of the list, in list order. It does not sort, so
it is normally written after a descending sort. With `, Sum` it returns their
sum. If `k` exceeds the length, the whole list is taken; `k` of `0` gives `[]`.

The count is a [measured argument](ref-transforms.md#measured-arguments)
(`Count:`); a negative measured count is a runtime error. Directly after a
Sort, the optimizer fuses the pair into a quickselect (see
[optimizer.md](optimizer.md)), and the fused stage still measures `Count:` at
run time.

Cost: O(k).

```domain run
Cursed Energy: stdin
Shikigami: Blocks
Channeled Energy: Convert Each List to Integers
Maximum Technique: Sum Each Group
Domain Expansion: Sort, Descending
Maximum Technique: Select Top 3, Sum
Reveal: stdout
```
```input
1000
2000
3000

4000

5000
6000

7000
8000
9000

10000
```
```output
45000
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Select Top 10
Reveal: stdout
```
```input
4
8
```
```output
[4, 8]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Domain Expansion: Sort, Descending
Maximum Technique: Select Top 3
Reveal: stdout
```
```input
5,1,9,3,7
```
```output
[9, 7, 5]
```

### Fold — `List<T> × Seed × (Acc, T -> Acc) -> Acc`

```
Maximum Technique: Fold
    Seed: <Int, Text, or lambda over the list>
    Using: (acc, x) -> <new accumulator>
    Then: (acc) -> <result>             # optional
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `A`, the accumulator type; or the `Then:` result type |
| Arguments | `Seed:` (required); `Using:` (two parameters); `Then:` (optional) |

A left fold: starting from the seed, calls the lambda with the accumulator and
each element in turn. The lambda must return the accumulator's type. An empty
list gives the seed.

The seed is an `Int` or `Text` literal, or a lambda that receives the list and
returns the seed. `Seed:` is a
[measured argument](ref-transforms.md#measured-arguments), and here measuring
widens the stage: a lambda seed takes its type from its body, so the
accumulator can be any type, such as a tuple. A missing seed is an error at
check time: `Fold requires a Seed: (an Int or Text literal, or a lambda over
the current value)`.

`Then:` is applied once to the final accumulator (to the seed, for an empty
list), and the stage's result is its value, whose type may differ from the
accumulator's. It is resolved as the Fold followed by an Apply. It also sees
the final value of any `Consider` binding the body updated with `:=`.

[Reduce](#reduce--listt--t-t---t---t) is the same left fold seeded by the first
element, and [Scan](ref-transforms.md#scan--listt--seed--acc-t---acc---listacc)
keeps every intermediate accumulator. With `From:` naming a channel, Fold reads
the channel instead; see [Fold From](#fold-from) below.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Fold
    Seed: 0
    Using: (acc, x) -> acc * 10 + x
Reveal: stdout
```
```input
4
0
2
```
```output
402
```

A lambda seed makes the accumulator a tuple, and `Then:` combines its two
fields at the end:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {int}"
Maximum Technique: Fold
    Seed: (xs) -> tuple(0, 0)
    Using: (p, c) -> if item(c, 0) = "forward" then tuple(item(p, 0) + item(c, 1), item(p, 1)) else if item(c, 0) = "down" then tuple(item(p, 0), item(p, 1) + item(c, 1)) else tuple(item(p, 0), item(p, 1) - item(c, 1))
    Then: (p) -> item(p, 0) * item(p, 1)
Reveal: stdout
```
```input
forward 5
down 5
forward 8
up 3
down 8
forward 2
```
```output
150
```

The state may also live in `Consider` bindings that the body updates, read
back by `Then:`:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Fold
    Consider depth As 0
    Consider dist As 0
    Seed: 0
    Using: (acc, x) -> if x > 0 then (dist := dist + x) else (depth := depth - x)
    Then: (acc) -> depth * dist
Reveal: stdout
```
```input
5,-3,2,-4
```
```output
49
```

#### Fold From

```
Maximum Technique: Fold
    From: <channel>
    Using: (acc, item) -> <new accumulator>
    Then: (acc) -> <result>             # optional
```

With `From:` naming exactly one channel, Fold runs over the channel's list and
the current pipeline value is the seed. A state built in the main pipeline (for
example parsed crate stacks) can then be driven by a list built in a channel
(the moves). The lambda must return the accumulator's type; `Then:` works as
above.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "moves":
    Cursed Technique: Take Item 1
    Cursed Technique: Split Text by "\n"
    Channeled Energy: Convert List to Integers
Cursed Technique: Take Item 0
Cursed Technique: Apply
    Using: (t) -> toint(t)
Maximum Technique: Fold
    From: moves
    Using: (pos, step) -> mod(pos + step, 100)
    Then: (pos) -> pos * 10
Reveal: stdout
```
```input
50

-68
-30
40
```
```output
920
```

### Reduce — `List<T> × (T, T -> T) -> T`

```
Maximum Technique: Reduce
    Using: (a, b) -> <same type>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `T` |
| Arguments | `Using:` (two parameters, `T × T → T`) |

A fold with no seed: the first element is the starting accumulator, so no
`Seed:` is needed and none is accepted. It folds left. The lambda must return
the element type, which may be any type the pipeline carries, including ones a
`Seed:` literal cannot spell, such as points. A list of one element gives that
element without calling the lambda. An empty list is a runtime error:
`Reduce of an empty list is undefined (Fold with a Seed: has an answer for it)`.
(A phrase with `Sliding` or `Rolling` names
[Sliding Reduce](ref-expansions.md) instead.)

Cost: `n − 1` calls.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Reduce
    Using: (a, b) -> lcm(a, b)
Reveal: stdout
```
```input
4
6
10
```
```output
60
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Reduce
    Using: (a, b) -> a * 10 + b
Reveal: stdout
```
```input
1,2,3,4
```
```output
1234
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Using: (xs) -> point(first(xs), last(xs))
Maximum Technique: Reduce
    Using: (a, b) -> padd(a, b)
Reveal: stdout
```
```input
1 2
10 20
```
```output
[11, 22]
```

### Any / All — `List<T> × (T -> Bool) -> Bool`

```
Maximum Technique: Any
    Using: (x) -> <Bool expression>
Maximum Technique: All
    Using: (x) -> <Bool expression>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `Bool` |
| Arguments | `Using:` (predicate) |

Whether the predicate holds for at least one element (Any) or for every
element (All). Both stop at the element that decides the answer: Any at the
first true, All at the first false. `Count Matching … > 0` gives the same
answer but always visits the whole list. On an empty list Any is `false` and
All is `true`.

`All Pairs` is the
[combination generator](ref-expansions.md#all-pairs--combinations-k--listt--mode--lambda---)
and `All Values > n` is a
[Binding Vow](ref-structure.md#simple-domain-channel-shikigami-binding-vow-reveal);
neither is this stage.

Cost: up to one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Pairs
Maximum Technique: All
    Using: (p) -> item(p, 0) < item(p, 1)
Reveal: stdout
```
```input
1
3
6
7
```
```output
true
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Maximum Technique: Any
    Using: (l) -> length(l) > 3
Reveal: stdout
```
```input
ab
abc
```
```output
false
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Filter
    Using: (x) -> x > 100
Maximum Technique: All
    Using: (x) -> x > 0
Reveal: stdout
```
```input
1,2,3
```
```output
true
```

### Find / Find Index — `List<T> × (T -> Bool) -> T` | `List<T> × (T -> Bool) -> Int`

```
Maximum Technique: Find
    Using: (x) -> <Bool expression>
Maximum Technique: Find Index
    Using: (x) -> <Bool expression>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | Find: `T`; Find Index: `Int` |
| Arguments | `Using:` (predicate) |

Find returns the first element that satisfies the predicate; if none does, it
is a runtime error: `no element satisfied the Find predicate`. Find Index
returns the 0-based index of that element, or `-1` if there is none, so it can
be asked speculatively. Both stop at the first match. (`Find Cells` is the
grid stage.)

Filter followed by `Take Item 0` is the long way round, and the optimizer
[rewrites it into a Find](optimizer.md) when the predicate cannot fail.

Cost: up to one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Find
    Using: (x) -> x % 7 = 0
Reveal: stdout
```
```input
12
15
21
28
```
```output
21
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Find Index
    Using: (x) -> x > 100
Reveal: stdout
```
```input
12
15
```
```output
-1
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Find
    Using: (x) -> x > 100
Reveal: stdout
```
```text
domain: 3:1: no element satisfied the Find predicate (in Find)
```

### Find Cycle — `List<T> -> (Int, Int)` (T keyable, or a List of keyables)

```
Maximum Technique: Find Cycle

Maximum Technique: Find Cycle
    Using: (state) -> <next state>
    Key: (state) -> <keyable>        # optional
    Limit: <Int>                     # optional
```

| | |
|---|---|
| Input | list form: `List<T>`, `T` keyable; step form: any state `S` |
| Output | `(Int, Int)`: (start of the cycle, period) |
| Arguments | step form: `Using:` (step `S → S`), `Key:`, `Limit:` |

Phrase words `Find` and `Cycle`. Where a trajectory first repeats, and its
period: the answer that turns "run this a billion times" into arithmetic. To
jump to step N directly, use
[Fast Forward](ref-expansions.md), which uses the same detection.

List form (no `Using:`): finds the first element that equals an earlier one.
The result is the index where that value first appeared, and the distance
between the two occurrences. If no element repeats the result is `(-1, 0)`,
the sentinel Find Index uses, not an error. The elements may be lists (of Int,
Text, or tuples, records or lists of them); lists of floats are not keyable.
`Key:` and `Limit:` are refused in this form: `Find Cycle: Key: and Limit:
belong to the step form, …`.

Cost: O(steps until the repeat), with every visited state kept.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Find Cycle
Reveal: stdout
```
```input
5
3
8
1
8
1
```
```output
[2, 2]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Cursed Technique: Iterate 10
    Using: (x) -> mod(x * 3, 7)
Maximum Technique: Find Cycle
Reveal: stdout
```
```input
1
```
```output
[0, 6]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Cursed Technique: Iterate 5
    Using: (x) -> x + 1
Maximum Technique: Find Cycle
Reveal: stdout
```
```input
1
```
```output
[-1, 0]
```

#### Find Cycle with a step: until the state repeats

With a `Using:` step, the current value is the start state (not a list), and
the step is applied until a state repeats, with no guessed Iterate count. The
answer is what `Iterate n` followed by Find Cycle gives for any large enough
`n`, so the indexing is the same: the start state is not among the states
counted, and index `i` is the state after `i + 1` steps. `(start, period)`
means that the state after `start + 1` steps is the first that comes round
again, every `period` steps.

States are compared by value, so they must be keyable (Int, Text, or a tuple
or record of them). For any other state, or to ignore part of it, give `Key:`,
a lambda from a state to something keyable; two states are the same when their
keys are equal. `Limit:` (a literal, or a lambda over the start state like any
measured argument) caps the number of steps, and no repeat within it gives
`(-1, 0)`. Without `Limit:`, more than 1,000,000,000 steps is an error, the
same ceiling Unfold has.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Maximum Technique: Find Cycle
    Using: (x) -> (x * x + 1) % 255
Reveal: stdout
```
```input
3
```
```output
[1, 6]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Maximum Technique: Find Cycle
    Using: (x) -> x + 1
    Limit: 100
Reveal: stdout
```
```input
1
```
```output
[-1, 0]
```

`Key:` for a state that carries a step counter, which would otherwise make
every state distinct:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> tuple(toint(t), 0)
Maximum Technique: Find Cycle
    Using: (p) -> tuple(mod(item(p, 0) * 3, 7), item(p, 1) + 1)
    Key: (p) -> item(p, 0)
Reveal: stdout
```
```input
1
```
```output
[0, 6]
```

### Sum By / Product By — `List<T> × (T -> Int) -> Int`

```
Maximum Technique: Sum By
    Using: (x) -> <Int expression>
Maximum Technique: Product By
    Using: (x) -> <Int expression>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `Int` |
| Arguments | `Using:` (one-parameter lambda returning `Int`) |

The sum (or product) of the lambda's value for each element: Map Each followed
by Sum (or Product) in one stage, without building the mapped list. The
optimizer fuses that pair into this. An empty list gives `0` for Sum By and
`1` for Product By. A phrase with `Group` or `Each` is not this stage.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by "x"
Channeled Energy: Convert Each List to Integers
Maximum Technique: Sum By
    Using: (d) -> 2 * (item(d,0)*item(d,1) + item(d,1)*item(d,2) + item(d,0)*item(d,2)) + min(d) * (sum(d) - min(d) - max(d))
Reveal: stdout
```
```input
2x3x4
1x1x10
```
```output
101
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Maximum Technique: Product By
    Using: (l) -> length(l)
Reveal: stdout
```
```input
abc
de
fghi
```
```output
24
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Sum By
    Using: (x) -> x * x
Reveal: stdout
```
```input
1,2,3
```
```output
14
```

### Join — `List<Text> -> Text`

```
Maximum Technique: Join
Maximum Technique: Join with "<sep>"
Maximum Technique: Join
    With: "<sep>"
```

| | |
|---|---|
| Input | `List<Text>` |
| Output | `Text` |
| Arguments | optional separator: a phrase string or `With:` (Text or lambda) |

Any phrase with the word `Join`, under `Maximum Technique:` only. Concatenates
the elements in order with the separator between them; with no separator they
are run together. An empty list gives the empty text. Join and Split are
inverses when they agree on the separator.

Cost: O(total length).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Maximum Technique: Join
Reveal: stdout
```
```input
CM
Z
D
```
```output
CMZD
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Fields
Domain Expansion: Sort
Maximum Technique: Join with ","
Reveal: stdout
```
```input
pear apple fig
```
```output
apple,fig,pear
```

Under another keyword it is not found:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Join with ","
Reveal: stdout
```
```text
domain: join_wrong_keyword.domain: 3:1: unknown operation "Join with \",\"" under "Cursed Technique"; known operations: Apply, Chunk, Drop While, …
```

### Group By — `List<T> × (T -> K) -> Map<K, List<T>>` (K keyable, or a List of keyables)

```
Maximum Technique: Group By
    Using: (x) -> <key>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `Map<K, List<T>>` |
| Arguments | `Using:` (key lambda; `K` keyable, or a list of keyables) |

Groups elements by the lambda's key. Keys appear in the order first seen, and
each group keeps the input order. Every element is kept, which is the
difference from [Count By](#count-by--listt--t---k---mapk-int-k-keyable-or-a-list-of-keyables).
A tuple key groups on two things at once; a list key groups, for example,
anagrams by their sorted letters.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Fields
Maximum Technique: Group By
    Using: (w) -> length(w)
Reveal: stdout
```
```input
to be or not to be
```
```output
{2: [to, be, or, to, be], 3: [not]}
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Group By
    Using: (w) -> sort(split(w, ""))
Reveal: stdout
```
```input
listen
silent
abc
cab
```
```output
{[e, i, l, n, s, t]: [listen, silent], [a, b, c]: [abc, cab]}
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Group By
    Using: (w) -> tuple(length(w), charat(w, 0))
Reveal: stdout
```
```input
ax
ay
bz
abc
```
```output
{[2, a]: [ax, ay], [2, b]: [bz], [3, a]: [abc]}
```

### Count By — `List<T> × (T -> K) -> Map<K, Int>` (K keyable, or a List of keyables)

```
Maximum Technique: Count By
    Using: (x) -> <key>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `Map<K, Int>` |
| Arguments | `Using:` (key lambda; `K` keyable, or a list of keyables) |

How many elements have each key, in the order each key is first seen: Group By
followed by taking each group's length, in one stage.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Maximum Technique: Count By
    Using: (c) -> c
Reveal: stdout
```
```input
bababc
```
```output
{b: 3, a: 2, c: 1}
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Maximum Technique: Count By
    Using: (w) -> sort(split(w, ""))
Reveal: stdout
```
```input
tea,eat,ate,tan,nat,bat
```
```output
{[a, e, t]: 3, [a, n, t]: 2, [a, b, t]: 1}
```

The most common key, by Max By over the entries. `item(e, 1)` and not
`last(e)`: an entry is a `(Text, Int)` tuple, and the list builtins do not read
tuples.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Count By
    Using: (w) -> charat(w, 0)
Channeled Energy: Convert To Entries
Maximum Technique: Max By
    Using: (e) -> item(e, 1)
Reveal: stdout
```
```input
apple
avocado
banana
```
```output
[a, 2]
```

### Min By / Max By — `List<T> × (T -> K) -> T` (K ordered)

```
Maximum Technique: Max By
    Using: (x) -> <key>
Maximum Technique: Min By
    Using: (x) -> <key>
```

| | |
|---|---|
| Input | `List<T>` (or Set, Map) |
| Output | `T`, the element itself |
| Arguments | `Using:` (key lambda; the key may be `Int`, `Float`, `Text` or a tuple of them) |

The element whose key is largest (or smallest), returned whole, not its key.
On a tie the first such element wins. The ordering is the one
[Sort By](ref-expansions.md#sort-by--listt--t---k---listt-k-ordered) uses, so
whatever Min By picks, a Sort By on the same key puts first. A tuple key
compares field by field, which gives tie-breaks. An empty list is a runtime
error: `Max By of an empty list is undefined`.

Cost: one key call per element.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {int}"
Maximum Technique: Max By
    Using: (r) -> item(r, 1)
Reveal: stdout
```
```input
ana 7
bo 9
cy 9
```
```output
[bo, 9]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Maximum Technique: Min By
    Using: (w) -> tuple(length(w), w)
Reveal: stdout
```
```input
pear
fig
kiwi
ash
```
```output
ash
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Min By
    Using: (w) -> length(w)
Reveal: stdout
```
```input
apple
kiwi
fig
cat
```
```output
fig
```

### Intersect / Union / Difference — `List<List<T>> -> Set<T>` (T keyable, or a List of keyables)

```
Maximum Technique: Intersect
Maximum Technique: Union
Maximum Technique: Difference
```

| | |
|---|---|
| Input | `List<List<T>>` (inner lists may also be sets), `T` keyable or a list of keyables |
| Output | `Set<T>` |
| Arguments | none |

Set reductions over a list of groups, starting from the first group:

- Intersect: the elements common to every group, in the first group's order.
- Union: the elements present in any group, in order of first appearance.
- Difference: the elements of the first group that appear in no later group,
  in the first group's order.

An empty outer list gives an empty set. With `From:` naming two channels, the
word `Difference` names the
[channel consumer](#difference--channel-consumer---sett-t-keyable) instead.

Cost: O(total elements).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Chunk 3
Cursed Technique: Map Each
    Cursed Technique: Split Each by ""
    Maximum Technique: Intersect
Reveal: stdout
```
```input
vJrwpWtwJgWrhcsFMMfFFhFp
jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL
PmmdzqPrVvPwwTWBwg
wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn
ttgJtRGJQctTZtZT
CrZsJsPPZsGzwwsLwLmpwMDw
```
```output
[{r}, {Z}]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by ","
Maximum Technique: Union
Reveal: stdout
```
```input
a,b
b,c
d
```
```output
{a, b, c, d}
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " "
Maximum Technique: Difference
Reveal: stdout
```
```input
a b c d e
b x
d
```
```output
{a, c, e}
```

The elements may themselves be lists:

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Cursed Technique: Chunk 4
Cursed Technique: Map Each
    Using: (c) -> list(take(c, 2), drop(c, 2))
Maximum Technique: Intersect
Reveal: stdout
```
```input
1 2 3 4 3 4 1 2
```
```output
{[1, 2], [3, 4]}
```

### Merge Ranges — `List<(Int, Int)> -> List<(Int, Int)>`

```
Maximum Technique: Merge Ranges
```

| | |
|---|---|
| Input | `List<(Int, Int)>`, `List<List<Int>>` (two per row), or a list of records with two `Int` fields |
| Output | the same type as the input |
| Arguments | none |

Treats each element as an inclusive range `low..high` and merges ranges that
overlap or touch (`3..5` and `6..8` become `3..8`). The result is sorted by low
end, so its length is how many separate spans the input covers. For a record
the first declared field is the low end. A range whose low end exceeds its high
end is a runtime error: `range 1 is inverted: 9 > 4`. For containment and
overlap tests, use plain comparisons in a lambda; see the interval idioms in
[expressions.md](expressions.md).

Cost: O(n log n).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{int}-{int}"
Maximum Technique: Merge Ranges
Reveal: stdout
```
```input
10-14
3-5
16-20
12-18
6-8
```
```output
[[3, 8], [10, 20]]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{lo:int}-{hi:int}"
Maximum Technique: Merge Ranges
Cursed Technique: Map Each
    Using: (r) -> r.hi - r.lo + 1
Maximum Technique: Sum
Reveal: stdout
```
```input
3-5
10-14
16-20
12-18
```
```output
14
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Using: (xs) -> point(first(xs), last(xs))
Maximum Technique: Merge Ranges
Maximum Technique: Count
Reveal: stdout
```
```input
1-3
2-5
8-10
20-21
```
```output
3
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{int}-{int}"
Maximum Technique: Merge Ranges
Reveal: stdout
```
```text
domain: 4:1: range 1 is inverted: 9 > 4 (in Merge Ranges)
```

## Channel consumers

A `Channel "name":` block runs an indented sub-pipeline on the current value and
stores its result under the name; the current value passes on unchanged (see
[language.md](language.md)). The stages below read channels. A `From:` argument
naming channels routes a statement to them before the primitive registry is
consulted, and the word in the phrase picks the stage:

| Phrase word | Stage | Channels |
|---|---|---|
| `Combine` | [Combine](#combine--channel-consumer---u) | one or more |
| `Zip` (no `Using:`) | [Zip](#zip--channel-consumer---lista-b) | exactly two |
| `Zip` with `Using:` | Zip With, under [Zip](#zip--channel-consumer---lista-b) | exactly two |
| `Fold` | [Fold From](#fold-from) | exactly one |
| `Difference` | [Difference](#difference--channel-consumer---sett-t-keyable) | exactly two |

Any other phrase with `From:` is an error:
`From: is only supported by Combine, Difference, Fold, and Zip`. A name that is
not a channel defined above the stage is an error: `unknown channel "x" in From:`.

### Combine — channel consumer, `-> U`

```
Maximum Technique: Combine
    From: <channel>, <channel>, ...
    Using: (a, b, ...) -> <expression>
```

| | |
|---|---|
| Input | ignored (the current value is replaced) |
| Output | the lambda's result type |
| Arguments | `From:` (channel names); `Using:` (one parameter per channel, in `From:` order) |

Calls the lambda once with the channels' values and makes its result the
current value. This is where a program that branched comes back together. The
number of parameters must equal the number of channels:
`Combine lambda takes 1 parameter(s) but From: names 2 channel(s) (plus 0
ambient)`.

Cost: one call.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "squad":
    Cursed Technique: Take Item 0
    Cursed Technique: Split Text by "\n"
    Maximum Technique: Count
Channel "score":
    Cursed Technique: Take Item 1
    Cursed Technique: Split Text by "\n"
    Channeled Energy: Convert List to Integers
    Maximum Technique: Sum
Maximum Technique: Combine
    From: squad, score
    Using: (squad, score) -> squad * 1000 + score
Reveal: stdout
```
```input
ana
bo
cy

90
110
75
```
```output
3275
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"

Channel "n":
    Maximum Technique: Count

Channel "total":
    Channeled Energy: Convert To Integers
    Maximum Technique: Sum

Maximum Technique: Combine
    From: n, total
    Using: (n, total) -> total / n
Reveal: stdout
```
```input
2
4
6
```
```output
4
```

### Difference — channel consumer, `-> Set<T>` (T keyable)

```
Maximum Technique: Difference
    From: <a>, <b>
```

| | |
|---|---|
| Input | ignored |
| Output | `Set<T>` |
| Arguments | `From:` (exactly two channels, each a `Set<T>` or `List<T>` of the same element type) |

The elements of the first channel that are not in the second, as a set in the
first channel's order. Without `From:` the word names the
[list-of-groups stage](#intersect--union--difference--listlistt---sett-t-keyable-or-a-list-of-keyables).

Cost: O(n + m).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Channel "all":
    Cursed Technique: Take Item 0
    Cursed Technique: Split Fields
Channel "seen":
    Cursed Technique: Take Item 1
    Cursed Technique: Split Fields
Maximum Technique: Difference
    From: all, seen
Reveal: stdout
```
```input
a b c d e
d b
```
```output
{a, c, e}
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"

Channel "one":
    Cursed Technique: Take Item 0
    Cursed Technique: Split Text by ","

Channel "two":
    Cursed Technique: Take Item 1
    Cursed Technique: Split Text by ","

Maximum Technique: Difference
    From: one, two
Reveal: stdout
```
```input
a,b,c

b
```
```output
{a, c}
```

### Zip — channel consumer, `-> List<(A, B)>`

```
Maximum Technique: Zip
    From: <a>, <b>
Maximum Technique: Zip
    From: <a>, <b>
    Using: (x, y) -> <expression>
```

| | |
|---|---|
| Input | ignored (the current value is replaced) |
| Output | `List<(A, B)>`; with `Using:`, `List<U>` |
| Arguments | `From:` (exactly two channels, each holding a list); `Using:` (optional, two parameters) |

Pairs the two lists element by element. The result is as long as the shorter
list; extra elements of the longer one are dropped, not an error. Over two Int
lists the pairs are points (`prow`/`pcol` read them).

Zip With: with a two-parameter `Using:`, each pair is combined by the lambda in
the same pass, and no list of tuples is built. The optimizer turns a Zip
followed by a Map Each into this.

Cost: O(min(n, m)); with `Using:`, one call per pair.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Fields
Channeled Energy: Convert Each List to Integers
Cursed Technique: Transpose
Channel "left":
    Cursed Technique: Take Item 0
    Domain Expansion: Sort
Channel "right":
    Cursed Technique: Take Item 1
    Domain Expansion: Sort
Maximum Technique: Zip
    From: left, right
Reveal: stdout
```
```input
3   4
4   3
2   5
```
```output
[[2, 3], [3, 4], [4, 5]]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Fields
Channeled Energy: Convert Each List to Integers
Cursed Technique: Transpose
Channel "left":
    Cursed Technique: Take Item 0
    Domain Expansion: Sort
Channel "right":
    Cursed Technique: Take Item 1
    Domain Expansion: Sort
Maximum Technique: Zip
    From: left, right
    Using: (a, b) -> abs(a - b)
Maximum Technique: Sum
Reveal: stdout
```
```input
3   4
4   3
2   5
1   3
3   9
3   3
```
```output
11
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"

Channel "a":
    Cursed Technique: Take Item 0
    Cursed Technique: Split Text by "\n"

Channel "b":
    Cursed Technique: Take Item 1
    Cursed Technique: Split Text by "\n"

Maximum Technique: Zip
    From: a, b
Maximum Technique: Count
Reveal: stdout
```
```input
x
y
z

1
2
```
```output
2
```
