# View builtins — describing a picture

Part of the [expression layer reference](expressions.md).

Most of Domain computes an answer. These build a **View**: a description of a
picture, which `Reveal` draws.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Apply
    Using: (xs) -> box(stack(text("TOTAL"), text(sum(xs))))
Reveal: stdout
```
```input
1,2,3,4
```
```output
┌─────┐
│TOTAL│
│10   │
└─────┘
```

A View is **opaque**. It has no length, no ordering, and no equality: those are
questions about a value, and a View is a description of one.

```domain
Using: (w) -> text(w) = text(w)     # refused: a View cannot be compared
```

## Building one

| Builtin | Type | Meaning |
|---|---|---|
| `text(v)` | `T -> View` | A panel of one value, rendered as `Reveal` renders it. Newlines make several lines. |
| `blank()` | `-> View` | Nothing at all — an empty slot. |
| `draw(board)` | `Grid<T> \| Sparse<T> \| List<T> -> View` | A whole board, each cell as it would print, row by row. |

`text` takes anything, so a score, a cell and a label all become panels
without writing `totext` first:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> stack(text(42), text(2 > 1), text("done"))
Reveal: stdout
```
```input
```
```output
42
true
done
```

## Combining them

| Builtin | Type | Meaning |
|---|---|---|
| `stack(v…)` | `View… -> View` | Panels one above another, left-aligned. |
| `beside(v…)` | `View… -> View` | Panels side by side, top-aligned. |
| `box(v)` | `View -> View` | A drawn border around a panel. |
| `margin(v, w, h)` | `View × Int × Int -> View` | `w` columns and `h` rows of space around a panel. |
| `align(v, w, h, how)` | `View × Int × Int × Text -> View` | A panel placed in a `w`×`h` area: `"left"`, `"center"` or `"right"`. |
| `fit(v, w, h)` | `View × Int × Int -> View` | A panel forced to exactly `w`×`h`. |

Every combinator is rectangular: a short column still holds its width, so
nothing to its right slides left.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> beside(stack(text("a"), text("bbbb")), text("|"), text("X"))
Reveal: stdout
```
```input
```
```output
a   |X
bbbb
```

`align` never clips — losing part of a picture without being asked is worse
than overflowing one. `fit` is where clipping is asked for by name.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> stack(box(fit(text("abcdef"), 3, 1)), box(fit(text("hi"), 4, 2)))
Reveal: stdout
```
```input
```
```output
┌───┐
│abc│
└───┘
┌────┐
│hi  │
│    │
└────┘
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> box(align(text("hi"), 8, 1, "center"))
Reveal: stdout
```
```input
```
```output
┌────────┐
│   hi   │
└────────┘
```

## Drawing a board

`draw` renders a whole board. It takes no per-cell function — the expression
layer has no higher-order builtins at all, and it does not need one here,
because the pipeline layer already has `Map Cells`. Build the board of glyphs
there and draw it here:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Map Cells
    Using: (c) -> if c = "#" then "█" else "·"
Cursed Technique: Apply
    Using: (g) -> box(draw(g))
Reveal: stdout
```
```input
#..#
.##.
#..#
```
```output
┌────┐
│█··█│
│·██·│
│█··█│
└────┘
```

A `List` of rows works the same way, and a `List` of `Text` is taken as lines
already rendered:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Apply
    Using: (lines) -> box(draw(lines))
Reveal: stdout
```
```input
one
two
```
```output
┌───┐
│one│
│two│
└───┘
```

## A board of Views

`draw`'s cells may be `View`s instead of plain values, built in the same
`Map Cells` that built the glyphs above, and it lays each one out in its place.
`Grid<View>`, `Sparse<View>` and `List<List<View>>` all work; a flat
`List<View>` is the twin of a `List<Text>` of already-rendered lines, one View
per whole row.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Cursed Technique: Map Cells
    Using: (c) -> if c = "#" then text("█") else text("·")
Cursed Technique: Apply
    Using: (g) -> box(draw(g))
Reveal: stdout
```
```input
#..#
.##.
#..#
```
```output
┌────┐
│█··█│
│·██·│
│█··█│
└────┘
```

## How a View prints

`Reveal` writes the picture as plain text, and trims the trailing spaces from
every line: what goes to a pipe is what a test diffs, and invisible trailing
whitespace an editor might strip would make a different string for reasons
that have nothing to do with the program.

Width is counted in **runes**, matching `length` on `Text`.

## Writing a value out

`tojson(v)` writes a value as JSON. It is here rather than on a page of its own
because it is the same idea as the rest of this one: a value described in a
form something else can read.

| Builtin | Type | Meaning |
|---|---|---|
| `tojson(v)` | `T -> Text` | `v` as compact JSON: lists, tuples and sets as arrays, records as objects in field order, maps as objects with their keys rendered as text and sorted. **Error** for a value with no JSON form (a grid, a graph, an infinite float). |

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Apply
    Using: (xs) -> tojson({scores: xs, best: max(xs)})
Reveal: stdout
```
```input
3,9,4
```
```output
{"scores":[3,9,4],"best":9}
```

A Record is an object in the order its fields were declared, a List is an
array, and a Map is an object with its keys rendered and **sorted** — a
document a server compares has to be the same bytes for the same value.

A `View` has no JSON form, and asking for one is refused rather than producing
something meaningless: it describes a picture rather than a value.

```domain
Using: (w) -> tojson(text("hi"))     # refused
```
