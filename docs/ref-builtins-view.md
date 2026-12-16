# View builtins — describing a picture

Part of the [expression layer reference](expressions.md).

Most of Domain computes an answer. These build a **View**: a description of a
picture made of text — a panel, a board, a table — which `Reveal` draws. A View
is built only by the builtins on this page and is meant to be printed.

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

A View is **opaque**. It has no length, no ordering and no equality: it cannot
be compared with `=`, used as a Map key or Set element, sorted, or turned into
JSON. Those are questions about a value, and a View is a description of one;
compare or store the values it was drawn from instead.

```domain ignore
Using: (w) -> text(w) = text(w)     # refused: a View cannot be compared
```

Every layout works on rectangles: a block of text is padded on the right to
its widest line, so a short column still holds its width and nothing to its
right slides left.

## Building one

| Builtin | Type | Meaning |
|---|---|---|
| `text(v)` | `T -> View` | A panel showing `v` exactly as `Reveal` would write it. A Text with newlines becomes several lines. `v` may be any type except a View: `text(box(…))` is refused with `text() takes something to render, but its argument is already a View`. |
| `blank()` | `-> View` | An empty View with no lines at all. It takes no space in a `stack` or `beside`, which makes it the way to draw nothing in one branch of an `if`. |
| `draw(board)` | `Grid<T> \| Sparse<T> \| List<T> -> View` | A whole board, each cell as it would print, row by row — see [Drawing a board](#drawing-a-board). |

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

```domain run
# blank() is an empty View; it takes no space in a stack or beside.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> box(stack(text("top"), if length(s) > 3 then text(s) else blank(), text("end")))
Reveal: stdout
```
```input
ab
```
```output
┌───┐
│top│
│end│
└───┘
```

## Combining them

| Builtin | Type | Meaning |
|---|---|---|
| `stack(v…)` | `View… -> View` | The Views one above another, left-aligned; as wide as the widest. Any number of arguments; `stack()` is empty. |
| `beside(v…)` | `View… -> View` | The Views side by side, aligned at the top. A View shorter than its neighbours is padded with blank lines below it, so the columns to its right stay in place. `beside()` is empty. |
| `box(v)` | `View -> View` | `v` inside a one-character border of `┌ ┐ └ ┘ ─ │`: two columns wider and two rows taller. |
| `margin(v, w, h)` | `View × Int × Int -> View` | `w` blank columns on each side and `h` blank rows above and below. A negative amount counts as 0. |
| `align(v, w, h, how)` | `View × Int × Int × Text -> View` | `v` placed in an area at least `w` columns wide and `h` rows tall. `how` is `"left"`, `"center"` or `"right"` and sets the horizontal position; centring puts an odd spare column on the right. Vertically `v` sits at the top, with blank rows added below. A View larger than the area is not cut: the area grows to fit it. |
| `fit(v, w, h)` | `View × Int × Int -> View` | `v` forced to exactly `w` columns and `h` rows: what lies beyond is cut off, and a smaller View is padded on the right and at the bottom. |

Every argument of `stack` and `beside` must be a View; passing a Text is
refused with `stack argument 2 must be a View — build one with text(), and
combine with stack/beside/box — got Text`.

`align` with any other `how` stops the program with `align(): "middle" is not
an alignment; use "left", "center" or "right"` and exit status 1.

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

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> box(stack(text("Scores"), beside(text(xs), text("  total "), text(sum(xs)))))
Reveal: stdout
```
```input
7
12
5
```
```output
┌────────────────────┐
│Scores              │
│[7, 12, 5]  total 24│
└────────────────────┘
```

```domain run
# beside pads a shorter column with blank space below so the columns stay
# lined up. A Text value with newlines becomes several lines.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> box(beside(box(text("a\nbb\nccc")), text(" | "), box(text(s))))
Reveal: stdout
```
```input
hi
```
```output
┌────────────┐
│┌───┐ | ┌──┐│
││a  │   │hi││
││bb │   └──┘│
││ccc│       │
│└───┘       │
└────────────┘
```

`align` never clips — losing part of a picture without being asked is worse
than overflowing one. `fit` is where clipping is asked for by name, and it is
the only layout that can lose part of the picture.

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

```domain run
# align places a View in an area without clipping; fit cuts or pads to
# exactly that size; margin adds columns on both sides and rows above and
# below.
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> stack(box(align(text(s), 9, 1, "left")), box(align(text(s), 9, 1, "center")), box(align(text(s), 9, 1, "right")), box(align(text(s), 2, 1, "right")), box(fit(text(s), 3, 2)), box(margin(text(s), 2, 1)))
Reveal: stdout
```
```input
tide
```
```output
┌─────────┐
│tide     │
└─────────┘
┌─────────┐
│  tide   │
└─────────┘
┌─────────┐
│     tide│
└─────────┘
┌────┐
│tide│
└────┘
┌───┐
│tid│
│   │
└───┘
┌────────┐
│        │
│  tide  │
│        │
└────────┘
```

## Drawing a board

`draw(board)` lays out a whole board in one call. `board` can be:

- a `Grid<T>`: each row on one line, the cells written as `Reveal` would write
  them with nothing between them (unlike printing a Grid of numbers, which
  separates cells with a space);
- a `Sparse<T>`: drawn as the Grid that covers its bounding box, unset cells
  showing the default;
- a `List<List<T>>` of rows: the same as a Grid, row by row;
- a `List<Text>`: each Text is one line, already rendered;
- a `List<View>`: the Views stacked;
- a Grid or list of rows whose cells are Views — see
  [A board of Views](#a-board-of-views).

`draw` takes no per-cell function — the expression layer has no higher-order
builtins at all, and it does not need one here, because the pipeline layer
already has `Map Cells`. Build the board of glyphs there and draw it here:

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

A `List` of `Text` is taken as lines already rendered:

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

A `List` of rows writes its cells side by side, and a `List` of Views stacks
them:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> stack(draw(list(list(1, 2, 3), list(4, 5, 6))), text("--"), draw(ls), text("--"), draw(list(box(text("x")), box(text("yy")))))
Reveal: stdout
```
```input
first line
second
```
```output
123
456
--
first line
second
--
┌─┐
│x│
└─┘
┌──┐
│yy│
└──┘
```

## A board of Views

`draw`'s cells may be `View`s instead of plain values, built in the same
`Map Cells` that built the glyphs above, and it lays each one out in its place:
each row's cells beside one another, and the rows stacked, so a cell can be
more than one line tall. `Grid<View>`, `Sparse<View>` and `List<List<View>>`
all work; a flat `List<View>` is the twin of a `List<Text>` of
already-rendered lines, one View per whole row.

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

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> draw(list(list(box(text(first(xs))), box(text(item(xs, 1)))), list(box(text(item(xs, 2))), box(text("…")))))
Reveal: stdout
```
```input
1
22
333
```
```output
┌─┐┌──┐
│1││22│
└─┘└──┘
┌───┐┌─┐
│333││…│
└───┘└─┘
```

## How a View prints

`Reveal` lays the View out into a rectangle of lines and writes it as plain
text, trimming the trailing spaces from every line: what goes to a pipe is
what a test diffs, and invisible trailing whitespace an editor might strip
would make a different string for reasons that have nothing to do with the
program.

Width is counted in **runes** (code points), matching `length` on `Text`.
Characters that a terminal shows double-width, such as many CJK characters and
emoji, therefore make lines look misaligned.

## Writing a value out

`tojson(v)` writes a value as JSON. It is here rather than on a page of its own
because it is the same idea as the rest of this one: a value described in a
form something else can read.

| Builtin | Type | Meaning |
|---|---|---|
| `tojson(v)` | `T -> Text` | `v` as compact JSON with no spaces. Int and Float are numbers, Text a string, Bool `true`/`false`; lists and tuples are arrays; a Set is an array in insertion order; records and Lineage values are objects; a Map is an object whose keys are rendered as text and then **sorted as text**, so `"10"` comes before `"9"`. A View is refused before the program runs; a Grid, a Sparse grid, a Graph, or a Float that is infinite or NaN stops the program (`tojson(): Sparse has no JSON form`). |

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

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> tojson({name: first(ls), tags: toset(drop(ls, 1)), counts: tomap(list(tuple("9", 1), tuple("10", 2))), ratio: 0.5, ok: length(ls) > 1})
Reveal: stdout
```
```input
ada
x
y
x
```
```output
{"name":"ada","tags":["x","y"],"counts":{"10":2,"9":1},"ratio":0.5,"ok":true}
```

A Map's keys are sorted so that a document a server compares is the same bytes
for the same value. A record's fields come in its type's order, whichever
order it was built in. Inside strings, `"`, `\` and the control characters
are escaped (`\n`, `\r`, `\t`, and `\u00XX` for the rest); `<`, `>` and `&`
are written as they are, so `tojson("<a & b>")` is `"<a & b>"`. Tuples,
points included, are arrays.

A `View` has no JSON form, and asking for one is refused rather than producing
something meaningless (`a View has no JSON form — it describes a picture
rather than a value`):

```domain ignore
Using: (w) -> tojson(text("hi"))     # refused
```
