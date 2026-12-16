# List and text transforms — `Cursed Technique`

One class of the [primitive reference](primitives.md).

## Cursed Technique — transforms

The stages that turn one value into another of a different shape: cutting text
into pieces, parsing it, and turning one list into another (or one value into a
list). The `Cursed Technique` stages that work on a `Grid`, a `Sparse` grid or
a `Map` are on [ref-transforms-grid.md](ref-transforms-grid.md); `Reverse` has a
keyword of its own and is on [ref-structure.md](ref-structure.md).

Rules that hold for every stage on this page:

- **The phrase is matched by its words**, not exactly, and without regard to
  case: any phrase with `Split` and without `Each` is `Split`, so
  `Split Text by "\n"` and `Split Lines by "\n"` are the same stage. Each
  section names the words its stage looks for. The keyword may be left off, and
  is then inferred from the phrase.
- **A `Set` or a `Map` goes where a list goes.** A set is read in insertion
  order and a map as its `(key, value)` entries in insertion order. The stages
  that keep the input's shape — `Filter`, `Unique`, `Take While`, `Drop While`,
  `Partition` — return a `List` for such input, not a set or a map.
- **A one-parameter `Using:` may be an indented pipeline** instead of a lambda:
  the element flows through the nested stages and the result is the lambda's
  value. `Params:` names the parameter so later lines of the body can refer to
  it. See [pipeline bodies](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive).
- **An integer or separator in the phrase may be named instead** (`Window 3`
  or `Size: 3`, `Split Text by ","` or `By: ","`), and the named form also takes
  a lambda over the current value. Writing the same argument both ways is an
  error. See [measured arguments](#measured-arguments).

The examples read standard input (`Cursed Energy: stdin`); several use the
prelude Shikigami `Lines` (the input split on `"\n"`) and `Ints` (the same,
converted to integers), described in [language.md](language.md#the-prelude).

### Split — `Text -> List<Text>`

```
Cursed Technique: Split Text by "<sep>"
Cursed Technique: Split Text
    By: "<sep>"
```

| | |
|---|---|
| Input | `Text` |
| Output | `List<Text>` |
| Arguments | the separator: a phrase string, or `By:` (Text, or a lambda `(t) -> Text`) |

Any phrase with the word `Split` and without the word `Each` names this stage;
`Split Text by` is the usual spelling. It splits the text at every occurrence
of the separator (Go's `strings.Split`):

- An empty separator `""` splits into single characters (runes). This is how a
  line becomes its characters without leaving the pipeline layer.
- Two separators in a row give an empty string between them, and a separator at
  either end gives an empty string at that end.
- An empty text gives a list of one empty string, `[""]`, not an empty list.

A missing separator is an error at check time (``Split requires a separator
string (e.g. by "\n"), or a measured `By:` lambda``). Writing it both in the
phrase and as `By:` is an error too (`Split: By: is written twice — once in the
phrase and once as By:; keep one`).

The separator is a [measured argument](#measured-arguments), so a program that
has to look at the text before it knows how to split it can:

```domain
Cursed Technique: Split
    By: (t) -> if indexof(t, "\t") >= 0 then "\t" else ","
```

Cost: O(length of the text).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Maximum Technique: Count
Reveal: stdout
```
```input
1000
2000

4000

5000
6000
```
```output
3
```

The empty separator splits by rune, not by byte:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text
    By: ""
Reveal: stdout
```
```input
héllo
```
```output
[h, é, l, l, o]
```

Separators at the ends and side by side leave empty strings:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Reveal: stdout
```
```input
,a,,b,
```
```output
[, a, , b, ]
```

### Split Each — `List<Text> -> List<List<Text>>`

```
Cursed Technique: Split Each by "<sep>"
```

| | |
|---|---|
| Input | `List<Text>` |
| Output | `List<List<Text>>` |
| Arguments | the separator, as for `Split` (phrase string or `By:`) |

Any phrase with both `Split` and `Each`. `Split`, applied to every element with
the same separator and the same rules for empty separators and empty strings. A
`By:` lambda receives the whole list, not each element.

Cost: O(total length).

The usual opening for an input of paragraphs — split into paragraphs, then each
paragraph into lines:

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

10
20
30
```
```output
[3, 60]
```

Every element is split with the same separator, so a ragged input stays ragged
rather than being an error:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by " -> "
Reveal: stdout
```
```input
a -> b
b -> c -> d
```
```output
[[a, b], [b, c, d]]
```

### Map Each — `List<T> × (T -> U) -> List<U>`

```
Cursed Technique: Map Each
    Using: (x) -> <expression>
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<U>`, where `U` is the lambda's result type |
| Arguments | `Using:` (a one-parameter lambda, or an indented body) |

Phrase words `Map` and `Each`. Applies the lambda to every element in order and
returns the results in the same order. One value in, one value out, per
element; the lambda's return type becomes the element type, so a `Map Each` may
change it. An empty list gives an empty list.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (m) -> m / 3 - 2
Maximum Technique: Sum
Reveal: stdout
```
```input
12
14
1969
100756
```
```output
34241
```

**The `Using:` may be written as an indented pipeline** instead of a lambda.
That is how a per-element job reaches a *primitive*: the expression layer
cannot iterate, so no lambda can sort or search an element that is itself a
list. Here each element, a list of numbers, runs through its own small
pipeline:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Split Each by "\n"
Channeled Energy: Convert Each List to Integers
Cursed Technique: Map Each
    Domain Expansion: Sort, Descending
    Maximum Technique: Select Top 2, Sum
Reveal: stdout
```
```input
1
5
3

10
2
```
```output
[8, 12]
```

This is not a `Map Each` feature: a body stands in wherever a one-parameter
`Using:` lambda is accepted. See
[pipeline bodies](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive)
for the rule, the primitives it reaches, and its limits.

`Map Each` takes a `List`, a `Set` or a `Map` and always hands back a
**`List`**. That is right for what it is: the lambda may change the element
type, and the result has an order the input need not have had. To keep the
kind of collection, use the mapping stage for that kind:
[`Map Cells`](ref-transforms-grid.md#map-cells--gridt--t---u---gridu-or-sparse)
keeps a `Grid` (and a `Sparse`),
[`Map Values`](ref-transforms-grid.md#map-values--mapkv--v---w---mapkw) keeps a
`Map`, and the four below keep a `Set`, a `Map`'s keys, and a `Graph`.

| | |
|---|---|
| `Map Elements` | `Set<T> × (T -> U) -> Set<U>` |
| `Map Keys` | `Map<K,V> × (K -> J) -> Map<J,V>` |
| `Map Nodes` | `Graph<K> × (K -> J) -> Graph<J>` |
| `Map Weights` | `Graph<K> × ((K, K, Int) -> Int) -> Graph<K>` |

The last two are the graph's version of the pair `Map Keys` and `Map Values`
are for a `Map`: one changes what the nodes are called, the other what the arcs
between them weigh.

**A mapping that is not injective merges.** Two set elements that map to one
value become one element, two keys become one key, two nodes become one node;
each section below says what merging does. A stage that refused it would be
refusing ordinary uses — folding case, rounding a coordinate, shortening a
name.

### Map Elements — `Set<T> × (T -> U) -> Set<U>`

```
Cursed Technique: Map Elements
    Using: (x) -> <expression>
```

| | |
|---|---|
| Input | `Set<T>` |
| Output | `Set<U>`, `U` keyable |
| Arguments | `Using:` (one-parameter lambda) |

Applies the lambda to every element and returns a set, so elements that map to
the same value become one and the result can be smaller than the input. The
element type may change; the new one must be keyable, as every `Set` element
must.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Channeled Energy: Convert To Set
Cursed Technique: Map Elements
    Using: (x) -> x % 3
Reveal: stdout
```
```input
4
7
9
10
```
```output
{1, 0}
```

Four elements in, three out: `Fire` and `fire` are one element once the case is
folded.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Set
Cursed Technique: Map Elements
    Using: (t) -> lower(t)
Reveal: stdout
```
```input
Fire,WATER,fire,Wind
```
```output
{fire, water, wind}
```

### Map Keys — `Map<K,V> × (K -> J) -> Map<J,V>`

```
Cursed Technique: Map Keys
    Using: (k) -> <new key>
```

| | |
|---|---|
| Input | `Map<K, V>` |
| Output | `Map<J, V>`, `J` keyable |
| Arguments | `Using:` (one-parameter lambda over the key) |

`Map Values`' other half: applies the lambda to every key and keeps the values,
in the order their keys were in. When two keys map to the same new key, the
value written later (the later entry in the map's order) wins — `insert`'s rule
— and the key stays where the first of them was.

Cost: one call per entry.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Maximum Technique: Count By
    Using: (w) -> w
Cursed Technique: Map Keys
    Using: (k) -> upper(k)
Reveal: stdout
```
```input
ab,cd,ab
```
```output
{AB: 2, CD: 1}
```

`ab` and `fg` both have length 2; the later value, 3, wins, at the position of
the first:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {int}"
Channeled Energy: Convert To Map
Cursed Technique: Map Keys
    Using: (k) -> length(k)
Reveal: stdout
```
```input
ab 1
cde 2
fg 3
```
```output
{2: 3, 3: 2}
```

### Map Nodes — `Graph<K> × (K -> J) -> Graph<J>`

```
Cursed Technique: Map Nodes
    Using: (n) -> <new node>
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `Graph<J>`, `J` keyable |
| Arguments | `Using:` (one-parameter lambda over a node) |

Renames every node. Every arc and every weight survives, isolated nodes
included. Two nodes that map to the same name become **one node holding the
arcs of both** — which is what interning a long name to a short one is for.

Cost: one call per node, O(arcs) to rebuild.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Cursed Technique: Map Nodes
    Using: (n) -> slice(n, 0, 1)
Reveal: stdout
```
```input
alpha beta
beta gamma
```
```output
{a: [(b, 1)], b: [(g, 1)], g: []}
```

`a` and `A` become one node, holding both arcs:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by "-"
Channeled Energy: Convert To Graph
Cursed Technique: Map Nodes
    Using: (n) -> upper(n)
Channeled Energy: Convert To Adjacency
Reveal: stdout
```
```input
a-b
A-c
```
```output
{A: [B, C], B: [], C: []}
```

### Map Weights — `Graph<K> × ((K, K, Int) -> Int) -> Graph<K>`

```
Cursed Technique: Map Weights
    Using: (from, to, w) -> <Int expression>
```

| | |
|---|---|
| Input | `Graph<K>` |
| Output | `Graph<K>` |
| Arguments | `Using:` (three parameters: source node, target node, old weight; returns `Int`) |

Replaces every arc's weight with the lambda's value. Nodes and arcs are
unchanged. The lambda takes the arc's ends as well as its weight because a new
weight is seldom a function of the old one alone.

Cost: one call per arc.

The old weight is there for the ordinary case of scaling it:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {word} {int}"
Channeled Energy: Convert To Graph
Cursed Technique: Map Weights
    Using: (a, b, w) -> w * 10
Channeled Energy: Convert To Edges
Reveal: stdout
```
```input
a b 1
b c 2
```
```output
[[a, b, 10], [b, c, 20]]
```

The ends make this the bridge from a **node-weighted** graph to one the search
stages read: weigh every arc by the cost of *entering* its destination, and
`Dijkstra` answers the node-weighted question unchanged.

```domain run
Cursed Energy: stdin
Cursed Object: cost As tomap(list(tuple("a", 5), tuple("b", 2), tuple("c", 9)))
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Channeled Energy: Convert To Graph
Cursed Technique: Map Weights
    Using: (f, t, w) -> getor(cost, t, 0)
Domain Expansion: Dijkstra
    Start: "a"
Reveal: stdout
```
```input
a b
b c
a c
```
```output
{a: 0, b: 2, c: 9}
```

Entering `c` costs 9 whichever way you go, and going through `b` first costs 11,
so the direct arc wins. The start node's own weight is not counted — nothing
enters it — which is the one thing to add by hand if the question wants it.

### Filter — `List<T> × (T -> Bool) -> List<T>`

```
Cursed Technique: Filter
    Using: (x) -> <Bool expression>
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<T>` |
| Arguments | `Using:` (a predicate returning `Bool`) |

Any phrase with the word `Filter` except `Filter Entries` (see
[ref-transforms-grid.md](ref-transforms-grid.md#filter-entries--mapkv--k-v---bool---mapkv)).
Keeps the elements for which the predicate is true, in their original order. A
predicate that does not return `Bool` is an error at check time.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (x) -> x % 2 = 0
Reveal: stdout
```
```input
3
8
5
12
```
```output
[8, 12]
```

Matching nothing is the empty list, not an error, so a reduction can follow
without a guard:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n > 1000
Maximum Technique: Count
Reveal: stdout
```
```input
1
2
3
```
```output
0
```

### Unique — `List<T> -> List<T>` (T keyable)

```
Cursed Technique: Unique
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`), `T` keyable |
| Output | `List<T>` |
| Arguments | none |

Removes repeated elements, keeping the first occurrence of each, in order of
first appearance. The element type must be keyable: `Int`, `Text`, or lists,
tuples and records of them (not `Float`).

Cost: O(n) with a hash set.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Fields
Cursed Technique: Unique
Reveal: stdout
```
```input
b a b c a
```
```output
[b, a, c]
```

The first occurrence wins, so `Unique` keeps input order, and `Unique` before a
`Sort` and after one give different lists (with the same elements):

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Unique
Reveal: stdout
```
```input
5,3,5,3,1
```
```output
[5, 3, 1]
```

### Match Pattern — `Text -> V` or `List<Text> -> List<V>`

```
Cursed Technique: Match Pattern
    Using: "<template>"
    Mode: One | Each | Try | Scan        # optional

Cursed Technique: Match Pattern "<template>"

Cursed Technique: Match Pattern
    Mode: Each | Try                     # optional
    Case: <tag> "<template>"
    Case: <tag> "<template>"
```

| | |
|---|---|
| Input | `Text` (mode `One`) or `List<Text>` (modes `Each`, `Try`, `Scan`) |
| Output | one value (`One`) or a `List` of values (`Each`, `Try`, `Scan`) |
| Arguments | the template (`Using:` or a phrase string); `Mode:`; `Case:` (repeatable) |

Phrase words `Match` and `Pattern`. Parses text against a template made of
literal characters and typed holes. The template is checked when the program is
checked, and it decides the output type: named holes give a record, so the
fields arrive as `Int` or `Text` and `.field` reads them downstream. The full
template grammar is on [match-pattern.md](match-pattern.md).

Cost: one regular-expression match per line, linear in the line length.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int}-{b:int},{c:int}-{d:int}"
Maximum Technique: Count Matching
    Using: (r) -> r.a <= r.c and r.d <= r.b
Reveal: stdout
```
```input
2-8,3-7
6-6,4-6
2-6,4-8
```
```output
1
```

#### Holes

| Hole | Matches | Value |
|---|---|---|
| `{int}` | `-?\d+` | `Int` |
| `{hex}` | `[0-9a-fA-F]+` | `Int`, read in base 16 |
| `{digits}` | `[0-9]+` | `Text`, leading zeros kept |
| `{word}` | a run of non-space characters | `Text` |
| `{char}` | exactly one character | `Text` |
| `{text}` | any characters, greedy | `Text` |
| `{~}` | a run of whitespace | no value (for column-aligned input) |

A hole is positional (`{int}`) or named (`{x:int}`). A template uses one kind or
the other, not both.

- Named holes give a record with the names as fields, in template order.
- Positional holes give a `List` when every hole has the same type, and a tuple
  otherwise.

Literal characters match themselves exactly, and the whole line must match
(except in mode `Scan`). Because `{text}` is greedy, `{a:text} {b:text}` splits
at the last space.

Positional holes of one type give a list; of mixed types, a tuple:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {int}"
Reveal: stdout
```
```input
forward 5
down 8
```
```output
[[forward, 5], [down, 8]]
```

Hex, digit-string and single-character holes, and a whitespace gap:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{d:char}{~}{n:digits}{~}(#{c:hex})"
Reveal: stdout
```
```input
R 06 (#70c710)
D   5 (#0dc571)
```
```output
[{d: R, n: 06, c: 7390992}, {d: D, n: 5, c: 902513}]
```

#### Repetition and groups

- `{ns:int+ sep=", "}` (or positional `{int+ sep=" "}`) matches one or more
  elements separated by the separator and gives a `List`, which is how
  `Time: 7 15 30` parses in one stage. The separator is required (a default
  would be right about half the time) and may not be empty. `{word+ …}` and
  `{char+ …}` exclude the separator's first character from each element.
  `{text}` cannot repeat. A separator that starts with a character the hole
  itself matches (a digit for `{digits+}`) is refused.
- `[? … ]` is an optional group. When it does not match, each hole inside takes
  its type's zero value (`0`, `""`, an empty list). Inside it, `{?name}` is a
  `Bool` field saying whether the group matched. Only `[?` opens a group; a bare
  `[` is a literal.
- `{ds:( … )+ sep=", "}` repeats a whole sub-template and gives a `List` of
  records. Groups do not nest.

Inside a Domain string the quotes around a separator are written `\"`:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{id:int}: {ns:int+ sep=\" \"}"
Reveal: stdout
```
```input
190: 10 19
3267: 81 40 27
```
```output
[{id: 190, ns: [10, 19]}, {id: 3267, ns: [81, 40, 27]}]
```

An optional group and its presence flag:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{name:word} ({w:int})[? -> {?kids}{ks:word+ sep=\", \"}]"
Reveal: stdout
```
```input
pbga (66)
fwft (72) -> ktlj, cntj, xhth
```
```output
[{name: pbga, w: 66, kids: false, ks: []}, {name: fwft, w: 72, kids: true, ks: [ktlj, cntj, xhth]}]
```

A repeated group gives a list of records:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "Game {id:int}: {draws:({n:int} {colour:word})+ sep=\", \"}"
Reveal: stdout
```
```input
Game 1: 3 blue, 4 red
Game 2: 1 green
```
```output
[{id: 1, draws: [{n: 3, colour: blue}, {n: 4, colour: red}]}, {id: 2, draws: [{n: 1, colour: green}]}]
```

#### Modes

- `One`: `Text` in, one value out. A line that does not match is an error.
- `Each`: `List<Text>` in, one value per line. Any line that does not match is
  an error naming the line and the template.
- `Try`: like `Each`, but lines that do not match are dropped — one pass per
  line shape over a file that mixes them. It only swallows a *shape* mismatch:
  a hole whose text matched but cannot be converted (an integer too large)
  still stops the program.
- `Scan`: reads the template as a *fragment* and finds every non-overlapping
  occurrence inside each line, concatenated line by line. A line with none
  contributes nothing.

Without `Mode:` the stage chooses `One` for `Text` input and `Each` for
`List<Text>` input. `Try` and `Scan` are never chosen automatically. A mode that
does not fit the input type is an error at check time.

Mode `One` parses a single `Text`:

```domain run
Cursed Energy: stdin
Cursed Technique: Match Pattern
    Mode: One
    Using: "target area: x={x0:int}..{x1:int}, y={y0:int}..{y1:int}"
Reveal: stdout
```
```input
target area: x=20..30, y=-10..-5
```
```output
{x0: 20, x1: 30, y0: -10, y1: -5}
```

Mode `Try` keeps the lines that fit:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Try
    Using: "$ cd {dir:word}"
Reveal: stdout
```
```input
$ cd /
$ ls
dir a
$ cd a
```
```output
[{dir: /}, {dir: a}]
```

Mode `Scan` finds the template inside noisy lines:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Scan
    Using: "mul({int},{int})"
Cursed Technique: Map Each
    Using: (p) -> first(p) * last(p)
Maximum Technique: Sum
Reveal: stdout
```
```input
xmul(2,4)%&mul[3,7]!@^do_not_mul(5,5)
+mul(32,64]then(mul(11,8)mul(8,5))
```
```output
161
```

A line that does not match is an error in mode `Each`:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int}-{b:int}"
Reveal: stdout
```
```text
domain: 3:1: input "3 to 4" does not match template "{a:int}-{b:int}" (in Match Pattern)
```

#### Case alternatives

Several `Case: <tag> "<template>"` lines give alternative templates, tried in
the order written; the first that matches wins. Every case must use named holes
and produce the same fields with the same types — that is what keeps the output
one type. The output record gets an extra `kind` field, first, holding the tag
of the case that matched. `Case:` combines with mode `Each` or `Try`, not with
`Scan` and not with `Using:`. A line that matches no case is an error under
`Each` (`… matches none of the N Case: templates`).

This is the ordered, one-pass answer to what `Mode: Try` can only do as one
pass per shape, concatenating by shape and losing the input's own order.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Case: on     "turn on {a:int},{b:int} through {c:int},{d:int}"
    Case: off    "turn off {a:int},{b:int} through {c:int},{d:int}"
    Case: toggle "toggle {a:int},{b:int} through {c:int},{d:int}"
Reveal: stdout
```
```input
turn on 0,0 through 999,999
toggle 0,0 through 999,0
turn off 499,499 through 500,500
```
```output
[{kind: on, a: 0, b: 0, c: 999, d: 999}, {kind: toggle, a: 0, b: 0, c: 999, d: 0}, {kind: off, a: 499, b: 499, c: 500, d: 500}]
```

### Split Fields — `Text -> List<Text>` or `List<Text> -> List<List<Text>>`

```
Cursed Technique: Split Fields
```

| | |
|---|---|
| Input | `Text`, or `List<Text>` |
| Output | `List<Text>`, or `List<List<Text>>` (one list per line) |
| Arguments | none |

Phrase words `Split` and `Fields`: the classic `fields()` helper. Splits on runs
of whitespace (spaces, tabs, newlines) and drops leading and trailing
whitespace, so it never produces an empty string — the difference from
`Split Text by " "`. An all-blank text gives an empty list. The form is chosen
by the input type: on a `List<Text>` it splits each line separately.

Cost: O(total length).

On a whole `Text`, newlines separate fields too:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Fields
Reveal: stdout
```
```input
  3   4
4	3
```
```output
[3, 4, 4, 3]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Fields
Reveal: stdout
```
```input
move 1 from 2 to 1
move   3 from 1 to 3
```
```output
[[move, 1, from, 2, to, 1], [move, 3, from, 1, to, 3]]
```

### Extract Integers — `Text -> List<Int>` or `List<Text> -> List<List<Int>>`

```
Cursed Technique: Extract Integers
```

| | |
|---|---|
| Input | `Text`, or `List<Text>` |
| Output | `List<Int>`, or `List<List<Int>>` (one list per line) |
| Arguments | none |

Phrase words `Extract` and `Integers`. Mines every integer out of messy text:
every run of digits, with an optional leading `-`, converted to an `Int`, and
everything else ignored. A `-` directly after a digit is a separator, not a
sign: `36-92` is `36` and `92`, while `x=-5` is `-5`. A line with no digits
gives an empty list. A number that does not fit in a 64-bit integer is an
error. The form is chosen by the input type, as for `Split Fields`.

Cost: O(total length).

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Reveal: stdout
```
```input
Sensor at x=-5, y=12: range 36-92
```
```output
[-5, 12, 36, 92]
```

Given a list it gives a list per line, so a whole input parses in two stages:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Reveal: stdout
```
```input
Game 1: 3 blue, 4 red
no numbers here
p=0,4 v=3,-3
```
```output
[[1, 3, 4], [], [0, 4, 3, -3]]
```

### Ragged Columns — `List<Text> -> List<List<Text>>`

```
Cursed Technique: Ragged Columns
```

| | |
|---|---|
| Input | `List<Text>` |
| Output | `List<List<Text>>` |
| Arguments | none |

Phrase words `Ragged` and `Columns`. Returns the character columns of a block
of lines: column `c` holds the `c`-th character (rune) of every line long
enough to have one, top to bottom. Lines need not be padded to one length; a
short line simply contributes nothing to the later columns. There are as many
columns as the longest line has characters, and spaces are kept as cells.
Compare [`Transpose`](ref-transforms-grid.md#transpose--gridt---gridt--listlistt---listlistt),
which refuses ragged input; on equal-length lines the two agree.

Cost: O(total length).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Ragged Columns
Reveal: stdout
```
```input
abc
d
ef
```
```output
[[a, d, e], [b, f], [c]]
```

The classic use is reading a drawing of stacks (AoC 2022 day 5), whose crates
for stack `k` sit in column `4(k-1)+1`. Every fourth column from column 1 holds
a stack, read top to bottom; the spaces are cells too, so they are removed
afterwards:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Ragged Columns
Cursed Technique: Enumerate
Cursed Technique: Filter
    Using: (e) -> item(e, 0) % 4 = 1
Cursed Technique: Map Each
    Using: (e) -> replace(textjoin(item(e, 1), ""), " ", "")
Reveal: stdout
```
```input
    [D]
[N] [C]
[Z] [M] [P]
```
```output
[NZ, DCM, P]
```

### Window — `List<T> -> List<List<T>>`

```
Cursed Technique: Window <size>
Cursed Technique: Window <size> <step>
Cursed Technique: Window
    Size: <Int or lambda>
    Step: <Int or lambda>
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<List<T>>` |
| Arguments | size (phrase or `Size:`, required, at least 1); step (second phrase integer or `Step:`, default 1, at least 1) |

Every run of `size` consecutive elements that fits entirely in the list,
starting at index 0 and moving `step` each time. A list shorter than `size`
gives no windows, and a trailing partial window is dropped (compare
[`Chunk`](#chunk--listt---listlistt), which keeps it). Literal sizes or steps
below 1 are refused at check time (`Window size and step must be >= 1, got size
0 step 1`). Size and step are [measured arguments](#measured-arguments):

```domain
Cursed Technique: Window
    Size: (xs) -> length(xs) / 2     # windows half the list long
```

A `Window` followed by a `Map Each` that sums, maxes, mins or multiplies each
window is the same as
[`Sliding Reduce`](ref-expansions.md#sliding-reduce--listint---listint), which
the optimizer substitutes.

Cost: O(n × size) to build the windows.

The 2021 day 1 idiom — how many readings are larger than the one before:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Window 2
Maximum Technique: Count Matching
    Using: (w) -> last(w) > first(w)
Reveal: stdout
```
```input
199
200
208
210
200
```
```output
3
```

A step equal to the size makes the windows non-overlapping, and the trailing
`5` is dropped:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Window
    Size: 2
    Step: 2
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
[[1, 2], [3, 4]]
```

### Measured arguments

An argument a phrase takes as a literal may instead be written as an indented
named argument holding a **lambda over the current value**, so it can depend on
the data flowing through the pipe rather than on the source:

| Primitive | phrase form | measured form |
|---|---|---|
| `Window` | `Window SIZE [STEP]` | `Size:`, `Step:` |
| `Chunk` | `Chunk SIZE` | `Size:` |
| `Sliding Reduce` | `Sliding Reduce SIZE [STEP]` | `Size:`, `Step:` |
| `Select Top K` | `Select Top K` | `Count:` |
| `Take Item` | `Take Item I` | `Index:` |
| `Iterate` | `Iterate N` | `Times:` |
| `Repeat` (`Simple Domain`) | `Repeat N` | `Times:` |
| `Fast Forward` / `Evolve Counts` | — | `Times:` |
| `Find Cycle` | — | `Limit:` |
| `Range` | `Range [LO] HI` | `Low:`, `High:` |
| `Binding Vow: Count Equals` | `Count Equals N` | `Count:` |
| `Split` / `Split Each` | `Split Text by "SEP"` | `By:` (Text) |
| `Join` | `Join "SEP"` | `With:` (Text) |
| `Pad Grid` | `Pad Grid N` | `Thickness:`; `Fill:` (the cell type) |
| `Convert To Sparse Grid` | — | `Default:`, `Mark:` (the cell type) |
| `Fold` / `Scan` | — | `Seed:` (the accumulator type) |
| `Subgrid` | `Subgrid R C H W` | `Row:`, `Col:`, `Height:`, `Width:` |
| `BFS` / `Dijkstra` / `Flood Fill` on a grid | `… from R C` | `Row:`, `Col:` |
| `BFS` / `Dijkstra` on a graph, `Shortest Path`, `Longest Path` | — | `Start:`, `Goal:` (the node type) |

The rules, which are the same for every measured argument:

- the lambda takes **one parameter, the whole current value** — the binding
  `Apply` gives its lambda — plus one trailing parameter per enclosing `For`
  loop, exactly as a `Using:` lambda does there. It must return the slot's own
  type — `Int` for a count, `Text` for a separator, the cell type for a fill or
  a default (checked against the value it has to match, exactly as a literal's
  type is);
- the same named slot also accepts a plain literal (`Size: 3`). A slot written
  **both** ways — `Window 3` with a `Size:` under it — is a resolve error
  rather than a silent win for either spelling;
- it is evaluated **once per execution of the statement**, before the
  primitive runs. Inside a loop that means once per lap, which is the point: a
  `Window` over a list that shrinks each lap re-measures each lap;
- an argument with no bound of its own is checked where it always was: a
  measured `Take Item` index is range-checked against the list (`index 99 out
  of range (length 3)`), and a measured `Range` pair against each other;
- bounds move with the value. `Window 0` is a resolve error; a `Size:` that
  *measures* 0 can only fail once it has been measured, so it is a runtime
  error naming what it measured and from what. It is an error and not a clamp
  — a window silently widened to 1 is a wrong answer that looks right. The
  guard is writable: `Size: (xs) -> max(1, length(xs) / 2)`;
- a measured argument is invisible to the optimizer's constant folding. The
  two rewrites whose fused nodes take the value as data (`Window` + a reduce,
  `Sort` + `Select Top K`) carry it through and still fire; the rewrites that
  are valid *because* of what the literal is stand down — see
  [optimizer.md](optimizer.md#measured-arguments-and-the-passes-that-fold-literals).

Arguments that *type* the program stay literal: the `k` of `Combinations k`
(it fixes the `Using:` lambda's arity) and a `Match Pattern` template (it fixes
the output record's fields) are decisions the resolver makes, not data.

A measured argument reaches a `Shikigami` through a lambda parameter — declare
it as the function the slot takes and hand it over (see
[language.md](language.md#parameters)).

### Flatten — `List<List<T>> -> List<T>`

```
Cursed Technique: Flatten
```

| | |
|---|---|
| Input | `List<List<T>>` |
| Output | `List<T>` |
| Arguments | none |

Concatenates the inner lists, in order. One level of nesting only, so a
`Flatten` after a `Split Each` undoes exactly the grouping the split made.

Cost: O(total elements).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Cursed Technique: Flatten
Reveal: stdout
```
```input
1 2
3
4 5 6
```
```output
[1, 2, 3, 4, 5, 6]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by " "
Cursed Technique: Flatten
Reveal: stdout
```
```input
a b
c
d e
```
```output
[a, b, c, d, e]
```

### Enumerate — `List<T> -> List<(Int, T)>`

```
Cursed Technique: Enumerate
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<(Int, T)>` |
| Arguments | none |

Pairs each element with its 0-based index. A tuple prints like a list — the
parentheses in `(Int, Text)` are the *type*'s notation, not the value's. Read
the two sides with `item(e, 0)` and `item(e, 1)`; over `List<Int>` the pairs are
points, so `prow` and `pcol` read them too.

Cost: O(n).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Cursed Technique: Enumerate
Reveal: stdout
```
```input
a,b,c
```
```output
[[0, a], [1, b], [2, c]]
```

The index is what a positional puzzle needs:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Enumerate
Cursed Technique: Map Each
    Using: (e) -> (item(e, 0) + 1) * item(e, 1)
Maximum Technique: Sum
Reveal: stdout
```
```input
10
20
30
```
```output
140
```

### Pairs — `List<T> -> List<(T, T)>`

```
Cursed Technique: Pairs
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<(T, T)>` |
| Arguments | none |

Each element paired with the next (`zip xs (tail xs)`): `n - 1` tuples for `n`
elements, none for a list of zero or one. Any phrase with `Pairs` and without
`All` (`All Pairs` is a different stage, on
[ref-expansions.md](ref-expansions.md#all-pairs--combinations-k--listt--mode--lambda---)).

`Window 2` covers the same ground with `List<List<T>>` elements; `Pairs` gives a
tuple, and over `List<Int>` that tuple is a point (`prow`/`pcol` read it).

Cost: O(n).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Pairs
Reveal: stdout
```
```input
1,2,3,4
```
```output
[[1, 2], [2, 3], [3, 4]]
```

The 2021 day 1 count without a `Window`:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Pairs
Maximum Technique: Count Matching
    Using: (p) -> item(p, 1) > item(p, 0)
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
4
```

### Chunk — `List<T> -> List<List<T>>`

```
Cursed Technique: Chunk <n>
Cursed Technique: Chunk
    Size: <Int or lambda>
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<List<T>>` |
| Arguments | the block size (phrase or `Size:`, at least 1) |

Consecutive non-overlapping blocks of `n` elements, **keeping a short final
block**. That is the difference from `Window n n`, which drops a trailing
partial window. A list shorter than the size gives one block holding all of
it. The size is a [measured argument](#measured-arguments):
`Size: (xs) -> length(xs) / 3`.

Cost: O(n).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Chunk 3
Reveal: stdout
```
```input
vJrwpWtwJgWrhcsFMMfFFhFp
jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL
PmmdzqPrVvPwwTWBwg
wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn
ttgJtRGJQctTZtZT
```
```output
[[vJrwpWtwJgWrhcsFMMfFFhFp, jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL, PmmdzqPrVvPwwTWBwg], [wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn, ttgJtRGJQctTZtZT]]
```

Nothing is dropped:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Chunk 2
Maximum Technique: Sum Each Group
Reveal: stdout
```
```input
1,2,3,4,5
```
```output
[3, 7, 5]
```

### Take While / Drop While — `List<T> × (T -> Bool) -> List<T>`

```
Cursed Technique: Take While
    Using: (x) -> <Bool expression>
Cursed Technique: Drop While
    Using: (x) -> <Bool expression>
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<T>` |
| Arguments | `Using:` (a predicate) |

`Take While` keeps the longest leading run whose elements all satisfy the
predicate; `Drop While` returns everything from the first failure onward.
Together they split the list at one point: `Take While p` followed by
`Drop While p` is always the original. **They are not `Filter`**: both stop
testing at the first element that fails, so later elements are neither taken
nor tested.

Cost: one call per element up to the first failure.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Take While
    Using: (x) -> x > 0
Reveal: stdout
```
```input
1
2
-1
3
```
```output
[1, 2]
```

The `3` shows why neither is a `Filter`: testing stops at the `9`, so the `3`
after it is kept without being tested.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Drop While
    Using: (x) -> x < 4
Reveal: stdout
```
```input
1,2,9,3
```
```output
[9, 3]
```

Skipping a header up to the first blank line, then the blank line itself
(`ikke` is "not"):

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Drop While
    Using: (l) -> ikke l = ""
Cursed Technique: Drop While
    Using: (l) -> l = ""
Reveal: stdout
```
```input
header
more header

body 1
body 2
```
```output
[body 1, body 2]
```

### Partition — `List<T> × (T -> Bool) -> List<List<T>>`

```
Cursed Technique: Partition
    Using: (x) -> <Bool expression>
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<List<T>>` with exactly two elements |
| Arguments | `Using:` (a predicate) |

Splits the list into `[matching, non-matching]`, each keeping the input order,
in one pass with one predicate call per element (a `Filter` and its negation
cost two of each). The halves are reached the way input sections are:
`Take Item 0` / `Take Item 1` in the pipeline, `first(p)` / `last(p)` inside a
lambda.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Partition
    Using: (x) -> x < 10
Reveal: stdout
```
```input
4
15
7
30
```
```output
[[4, 7], [15, 30]]
```

Taking one half is a stage rather than a second predicate:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Partition
    Using: (x) -> x % 2 = 0
Cursed Technique: Take Item 1
Maximum Technique: Sum
Reveal: stdout
```
```input
1,2,3,4
```
```output
4
```

### Iterate — `T × (T -> T) -> List<T>`

```
Cursed Technique: Iterate <n>
    Using: (x) -> <expression of the same type>
Cursed Technique: Iterate
    Times: <Int or lambda>
    Using: (x) -> ...
```

| | |
|---|---|
| Input | any `T` |
| Output | `List<T>` |
| Arguments | count (phrase or `Times:`, at least 0); `Using:` (the step, `T -> T`) |

Applies the step `n` times and returns the state after each step. The starting
value is not included, so the result has exactly `n` elements and its last one
is where a `Simple Domain: Repeat n` loop would have finished. `Repeat` keeps
only where the value ended up; `Iterate` keeps the whole trajectory, which is
what "have I been here before?" needs. The step must return the type it
receives — it has to be applicable again — but that type can be anything,
including a whole list or grid. `Iterate 0` gives an empty list.

Not to be confused with `Simple Domain: Iterate Until Fixed Point`, the loop.

Cost: `n` calls of the step; keeps all `n` states.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Cursed Technique: Iterate 4
    Using: (x) -> x * 2
Reveal: stdout
```
```input
1
2
```
```output
[6, 12, 24, 48]
```

The trajectory is searchable for a repeat:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Cursed Technique: Iterate 8
    Using: (x) -> (x * 3) % 7
Maximum Technique: Find Cycle
Reveal: stdout
```
```input
1
```
```output
[0, 6]
```

### Unfold — `T × (T -> Bool) × (T -> T) -> List<T>`

```
Cursed Technique: Unfold
    While: (x) -> <Bool expression>
    Using: (x) -> <next state>
```

| | |
|---|---|
| Input | any `T` |
| Output | `List<T>` |
| Arguments | `While:` (a one-parameter predicate, required); `Using:` (the step, `T -> T`) |

The dual of `Fold`: where a fold consumes a list into a value, an unfold grows
a value into a list. Starting from the current value, it emits the state and
steps to the next one for as long as the `While:` predicate holds. The value is
tested *before* it is emitted, so a predicate that is false at the start gives
the empty list. More than 1,000,000,000 elements is an error, in the
interpreter and a compiled binary alike: a step that never falsifies the
predicate fails loudly instead of eating memory.

Cost: one predicate call and one step call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Cursed Technique: Unfold
    While: (n) -> ikke n = 1
    Using: (n) -> if n % 2 = 0 then n / 2 else 3 * n + 1
Reveal: stdout
```
```input
6
```
```output
[6, 3, 10, 5, 16, 8, 4, 2]
```

A predicate already false yields nothing at all, not one element:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Cursed Technique: Unfold
    While: (x) -> x > 100
    Using: (x) -> x / 2
Maximum Technique: Count
Reveal: stdout
```
```input
20
```
```output
0
```

### Scan — `List<T> × Seed? × (Acc, T -> Acc) -> List<Acc>`

```
Cursed Technique: Scan
    Using: (acc, x) -> <expression>
Cursed Technique: Scan
    Seed: <Int, Text or lambda>
    Using: (acc, x) -> <expression>
```

| | |
|---|---|
| Input | `List<T>` (or `Set`, `Map`) |
| Output | `List<T>` without a seed; `List<A>` with a seed of type `A` |
| Arguments | `Using:` (a two-parameter lambda); `Seed:` (optional) |

The running fold: `Fold` keeps only the final accumulator, `Scan` keeps them
all. There is exactly **one result per input element** — the accumulator after
that element was folded in — so the result stays index-aligned with the input:
index `i` is the fold of the first `i + 1` elements, and the last element is
what `Fold` with the same seed and lambda returns.

- With a `Seed:` the accumulator starts at the seed, which is not itself
  emitted, and its type is the accumulator type. A `Seed:` lambda is called with
  the current list and its result is the seed, which allows a tuple or another
  accumulator no literal can spell.
- Without one the first element is the starting accumulator (and the first
  output), and the lambda must be `T × T -> T`; any element type works.

An empty list gives an empty list either way.

Cost: one call per element.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Scan
    Using: (a, b) -> a + b
Reveal: stdout
```
```input
3
1
4
1
5
```
```output
[3, 4, 8, 9, 14]
```

Seeded, with a search over the running values (the floor after each step; the
first time it reaches -1):

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Cursed Technique: Scan
    Seed: 0
    Using: (floor, c) -> if c = "(" then floor + 1 else floor - 1
Maximum Technique: Find Index
    Using: (f) -> f = -1
Reveal: stdout
```
```input
()())
```
```output
4
```

### Take Item — `List<T> -> T`

```
Cursed Technique: Take Item <index>
Cursed Technique: Take Item
    Index: <Int or lambda>
```

| | |
|---|---|
| Input | `List<T>` |
| Output | `T` |
| Arguments | the 0-based index (phrase or `Index:`) |

The element at the index. It leaves the list layer entirely: the current value
afterwards is one element, not a one-element list. A negative index or one past
the end is a runtime error (`index 5 out of range (length 2)`). Commonly picks a
section of the input after a `Split` (see
[Channels](language.md#channels--multi-section-inputs)), or one half of a
`Partition`.

Cost: O(1).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Take Item 1
Reveal: stdout
```
```input
rules
here

the
data
```
```output
the
data
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Domain Expansion: Sort
Cursed Technique: Take Item 0
Reveal: stdout
```
```input
5,3,9,1
```
```output
1
```

```domain ignore
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Take Item 5
Reveal: stdout
```
```text
domain: 3:1: index 5 out of range (length 2) (in Take Item)
```

### Apply — `T × (T -> U) -> U`

```
Cursed Technique: Apply
    Using: (v) -> <expression>
```

| | |
|---|---|
| Input | any `T` |
| Output | `U`, the lambda's result type |
| Arguments | `Using:` (a one-parameter lambda, or an indented body) |

Applies the lambda once to the whole current value: the single-value
counterpart of `Map Each`. Useful on its own, as a loop body, and as the usual
way to finish a computation with an expression.

Cost: one call.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> tuple(sum(xs), length(xs), max(xs) - min(xs))
Reveal: stdout
```
```input
5
9
2
```
```output
[16, 3, 7]
```

Because it transforms the value rather than its elements, it reshapes a whole
list in one step:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Apply
    Using: (xs) -> concat(drop(xs, 2), take(xs, 2))
Reveal: stdout
```
```input
1,2,3,4,5
```
```output
[3, 4, 5, 1, 2]
```

### Range — `-> List<Int>`

```
Cursed Technique: Range <high>
Cursed Technique: Range <low> <high>
Cursed Technique: Range
    Low: <Int or lambda>
    High: <Int or lambda>
```

| | |
|---|---|
| Input | any value (ignored, except by `Low:`/`High:` lambdas) |
| Output | `List<Int>` |
| Arguments | one phrase integer (high; low is 0) or two (low, high); or `Low:` / `High:` |

The half-open integer range `[low, high)`. The current value is replaced, as
`Combine` and `Zip` replace it, which makes `Range` a source in the middle of a
pipeline; a `Low:` or `High:` lambda receives the value, so
`High: (xs) -> length(xs)` sizes a range from the data. `low = high` gives an
empty list. `high < low` is an error: at check time for literal bounds (`Range
bounds are half-open [5, 3), so the high bound may not be below the low one`),
at run time for measured ones. Any phrase with `Range` and without `Merge`
names this stage, so `Range 0 to 5` reads as written.

Half-open deliberately: `range(N)` in a `For` header already means `0..N-1`, and
two meanings of "range" in one language would be worse than the occasional
`Range 1 16`. It also matches `slice`, `take` and `drop`.

Cost: O(high − low).

```domain run
Cursed Energy: stdin
Cursed Technique: Range 3 7
Reveal: stdout
```
```input
ignored
```
```output
[3, 4, 5, 6]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Range
    High: (ls) -> length(ls)
Reveal: stdout
```
```input
a
b
c
```
```output
[0, 1, 2]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Range 1 to 6
Maximum Technique: Product
Reveal: stdout
```
```input
```
```output
120
```
