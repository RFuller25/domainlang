# Text builtins

Part of the [expression layer reference](expressions.md).

### Text

Text is a string of Unicode characters. **Positions count characters (runes),
not bytes**, everywhere: `length("café")` is 4, and `length`, `charat`,
`slice`, `indexof` and `padleft` agree with each other and with
`Split Text by ""`, so an index means the same thing in both layers on
non-ASCII input. Positions start at 0. No builtin changes a Text in place;
each returns a new one.

Two Texts are joined with `+`. `+` does not accept a Text and a number
together; convert the number with `totext` first. Texts compare with `=` and
order with `<` by character code (see
[data-model.md](data-model.md#three-properties-types-differ-in)).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Map Each
    Using: (w) -> upper(slice(w, 0, 3))
Reveal: stdout
```
```input
apple
fig
```
```output
[APP, FIG]
```

`length` counts runes and `charat` indexes them, so text handling is
character-based rather than byte-based:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Count Matching
    Using: (w) -> charat(w, 0) = charat(w, length(w) - 1)
Reveal: stdout
```
```input
level
apple
noon
```
```output
2
```

#### Case and white space

| Builtin | Type | Behavior |
|---|---|---|
| `trim(s)` | `Text -> Text` | Leading and trailing white space removed — spaces, tabs, newlines and other Unicode white space. |
| `upper(s)` / `lower(s)` | `Text -> Text` | Case conversion, one character at a time, so the length never changes: `upper("straße")` is `STRAßE`. |

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (line) -> "[" + trim(line) + "] " + upper(trim(line)) + " " + lower(trim(line))
Maximum Technique: Join with "\n"
Reveal: stdout
```
```input
   Hello World  
	École
```
```output
[Hello World] HELLO WORLD hello world
[École] ÉCOLE école
```

#### Splitting

| Builtin | Type | Behavior |
|---|---|---|
| `split(s, sep)` | `Text × Text -> List<Text>` | The expression layer's `Split Text by`: cut at every occurrence of `sep`, keeping empty pieces, so `split("a,,b", ",")` has three elements. An empty `sep` splits into runes, like `chars`. An empty `s` gives a list of one empty Text, which prints as `[]` just as an empty list does. Line splitting is `split(s, "\n")` — the pipeline layer's `Lines` Shikigami is the same operation. |
| `words(s)` | `Text -> List<Text>` | Split on runs of white space, dropping empties, so leading, trailing and repeated spaces, tabs and newlines produce nothing. `words("")` is empty. |
| `chars(s)` | `Text -> List<Text>` | The runes, each as a one-character Text — the expression layer's `Split Text by ""`. |

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {split: split(s, ","), words: words(replace(s, ",", " ")), chars: chars("naïve"), empty_sep: split("abc", "")}
Reveal: stdout
```
```input
a,b,,c
```
```output
{split: [a, b, , c], words: [a, b, c], chars: [n, a, ï, v, e], empty_sep: [a, b, c]}
```

#### Tests

| Builtin | Type | Behavior |
|---|---|---|
| `startswith(s, p)` / `endswith(s, p)` | `Text × Text -> Bool` | Prefix / suffix test. True when `p` is empty. |
| `contains(s, sub)` | `Text × Text -> Bool` | Substring test; true when `sub` is empty. `indexof(s, sub) >= 0` said the same thing, but a membership question should read the same whatever it is asked of. |
| `isdigit(s)` | `Text -> Bool` | Every rune is an ASCII digit `0`–`9`. A sign or a decimal point makes it false (`isdigit("-5")`), and so does a digit from another script. The empty text is **false**: "every rune is a digit" is vacuously true of it, which is never what a guard means. |
| `isalpha(s)` | `Text -> Bool` | Every rune is a letter, in any script; same empty rule. |
| `isupper(s)` / `islower(s)` | `Text -> Bool` | No rune of the opposite case, and at least one cased rune — so `"AB1"` is upper and `"1"` is neither. False for the empty text. |
| `repeats(s)` | `Text -> Bool` | Whether `s` is a shorter piece written two or more times in a row (`"abab"`, `"aaa"`); `"aba"` is not, and a one-character text is not. Cost: one substring search over a Text twice as long as `s`. Not to be confused with `repeat(s, n)`, which builds a repetition. |

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (f) -> {file: f, image: endswith(f, ".png"), hidden: startswith(f, "."), draft: contains(f, "draft")}
Reveal: stdout
```
```input
cat.png
.profile
notes-draft.txt
```
```output
[{file: cat.png, image: true, hidden: false, draft: false}, {file: .profile, image: false, hidden: true, draft: false}, {file: notes-draft.txt, image: false, hidden: false, draft: true}]
```

`isdigit` and `isalpha` ask about every character; `isupper` and `islower`
about the cased ones:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (t) -> "[" + t + "] digit=" + textjoin(list(isdigit(t)), "") + " alpha=" + textjoin(list(isalpha(t)), "") + " upper=" + textjoin(list(isupper(t)), "") + " lower=" + textjoin(list(islower(t)), "")
Maximum Technique: Join with "\n"
Reveal: stdout
```
```input
2024
Zürich
AB12
ab12
12
-5
```
```output
[2024] digit=true alpha=false upper=false lower=false
[Zürich] digit=false alpha=true upper=false lower=false
[AB12] digit=false alpha=false upper=true lower=false
[ab12] digit=false alpha=false upper=false lower=true
[12] digit=true alpha=false upper=false lower=false
[-5] digit=false alpha=false upper=false lower=false
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (t) -> tuple(t, repeats(t))
Reveal: stdout
```
```input
1212
123123123
1213
7
77
```
```output
[[1212, true], [123123123, true], [1213, false], [7, false], [77, true]]
```

#### Finding and counting

| Builtin | Type | Behavior |
|---|---|---|
| `length(s)` | `Text -> Int` | Number of **runes**. Also accepts a List. |
| `indexof(s, sub)` | `Text × Text -> Int` | Rune position of the first occurrence, or `-1`. An empty `sub` is found at 0. Also accepts a List. |
| `occurrences(s, sub)` | `Text × Text -> Int` | Non-overlapping occurrences of `sub` in `s`, scanning from the left: `occurrences("aaaa", "aa")` is 2. An empty `sub` counts the gaps between characters, one more than the length. |

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {length: length(s), first_o: indexof(s, "o"), missing: indexof(s, "z"), count_o: occurrences(s, "o"), overlapping: occurrences("aaaa", "aa")}
Reveal: stdout
```
```input
crème brûlée to go
```
```output
{length: 18, first_o: 14, missing: -1, count_o: 2, overlapping: 2}
```

#### Editing

| Builtin | Type | Behavior |
|---|---|---|
| `replace(s, old, new)` | `Text × Text × Text -> Text` | Every non-overlapping occurrence, from the left: `replace("aaa", "aa", "b")` is `ba`. An empty `old` inserts `new` before every character and at the end: `replace("abc", "", "-")` is `-a-b-c-`. |
| `trimprefix(s, p)` / `trimsuffix(s, p)` | `Text × Text -> Text` | Remove `p` once if present, else return `s` unchanged — the counterparts to `startswith`/`endswith`. |
| `slice(s, lo, hi)` | `Text × Int × Int -> Text` | Half-open substring, clamped into `[0, length]` like the list form; empty when `hi <= lo`. |
| `reverse(s)` | `Text -> Text` | The runes in the opposite order. Also accepts a List. |
| `charat(s, i)` | `Text × Int -> Text` | The rune at `i`, as a 1-character Text. **Error** out of range, like `item`. |
| `withchar(s, i, ch)` | `Text × Int × Text -> Text` | Copy of `s` with the rune at `i` replaced by `ch` (functional update) — `charat`'s write side, and `set`'s twin for a `List`. **Error** if `i` is out of range, or if `ch` is not exactly one character. |
| `repeat(s, n)` | `Text × Int -> Text` | `n` copies. A non-positive count is `""`. A result beyond the build limit (about 2⁴⁰ bytes) stops the program instead of exhausting memory. |
| `padleft(s, n, p)` / `padright(s, n, p)` | `Text × Int × Text -> Text` | Widen to `n` **runes** by repeating `p` on one side from its first character, cutting the last copy where the width is reached: `padleft("7", 4, "ab")` is `aba7`. Text already that wide, or an empty `p`, returns `s` untouched; nothing is ever cut from `s`. |

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {replaced: replace(s, "-", " "), no_prefix: trimprefix(s, "id-"), no_suffix: trimsuffix(s, "-v2"), part: slice(s, 3, 8), backwards: reverse(s), third: charat(s, 2), fixed: withchar(s, 0, "I"), joined: s + "!", stars: repeat("*", 5)}
Reveal: stdout
```
```input
id-alpha-v2
```
```output
{replaced: id alpha v2, no_prefix: alpha-v2, no_suffix: id-alpha, part: alpha, backwards: 2v-ahpla-di, third: -, fixed: Id-alpha-v2, joined: id-alpha-v2!, stars: *****}
```

`withchar` is what paints one cell of a `Text` row without slicing it apart by
hand — the same idea as `set` for a `List`, over a rune instead of an element:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (row) -> withchar(row, 2, "#")
Reveal: stdout
```
```input
.....
```
```output
..#..
```

Padding to a width; text already that wide is untouched:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (line) -> "|" + padright(first(words(line)), 8, ".") + "|" + padleft(last(words(line)), 6, " ") + "|"
Maximum Technique: Join with "\n"
Reveal: stdout
```
```input
apples 12
kiwi 7
watermelons 1043
```
```output
|apples..|    12|
|kiwi....|     7|
|watermelons|  1043|
```

An index outside the text stops the program: with the input `short`,
`charat(s, 10)` stops with `charat: index 10 out of range (length 5)`.

#### Converting

| Builtin | Type | Behavior |
|---|---|---|
| `toint(s)` | `Text -> Int` | Read a base-10 integer. Surrounding white space is ignored and a leading `+` or `-` accepted. **Error** on anything else, a decimal point, an empty Text or a number too large for an Int included. Other bases: `frombase`, `fromhex`, `frombin` on [ref-builtins-bits.md](ref-builtins-bits.md#bit-operations). |
| `totext(n)` | `Int \| Float -> Text` | Render a number exactly as `Reveal` would (shortest round-trip form for floats). Numbers only; for any other value use `textjoin(list(v), "")`. `tofloat` is on [ref-builtins-math.md](ref-builtins-math.md#floats). |
| `ord(s)` | `Text -> Int` | The first rune's code point; the rest is ignored. **Error** on the empty text. `ord(c) - ord("a")` is a letter's a–z index. |
| `chr(n)` | `Int -> Text` | The character with code point `n`. **Error** on a negative number, one above 0x10FFFF, or a surrogate (0xD800–0xDFFF). |

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> {ints: toint(item(ls, 0)) + toint(item(ls, 1)), as_text: totext(toint(item(ls, 0))) + "/" + totext(1.5), codes: tuple(ord("a"), ord("€"), ord("abc")), chars: chr(65) + chr(8364)}
Reveal: stdout
```
```input
 40
-2
```
```output
{ints: 38, as_text: 40/1.5, codes: [97, 8364, 97], chars: A€}
```

With the input `3.5`, `toint(s)` stops with `toint: "3.5" is not an integer`.

#### Joining

| Builtin | Type | Behavior |
|---|---|---|
| `textjoin(xs, sep)` | `List<T> × Text -> Text` | Renders each element exactly as `Reveal` would (`Text` elements pass through unchanged; `Int`, `Float`, `Bool`, `Record`, and any other renderable type are converted) and joins the results with `sep`. An empty list gives `""`. `List<Text>` is the expression layer's `Join`. |

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {numbers: textjoin(xs, " + ") + " = " + totext(sum(xs)), points: textjoin(list(point(1, 2), point(3, 4)), " -> "), floats: textjoin(list(0.5, 2.0), ","), nothing: textjoin(drop(xs, 9), ",")}
Reveal: stdout
```
```input
4
5
6
```
```output
{numbers: 4 + 5 + 6 = 15, points: [1, 2] -> [3, 4], floats: 0.5,2, nothing: }
```

#### Hashing

| Builtin | Type | Behavior |
|---|---|---|
| `md5(s)` | `Text -> Text` | The MD5 digest of the UTF-8 bytes of `s` as 32 lowercase hex digits — the hash older puzzles mine for leading zeros. For puzzles, not for security. |

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (line) -> tuple(line, md5(line), startswith(md5(line), "00"))
Reveal: stdout
```
```input
abc
abcdef609043
```
```output
[[abc, 900150983cd24fb0d6963f7d28e17f72, false], [abcdef609043, 000001dbbfa3a5c83a2d506429c7b00e, true]]
```

### Nested lists written as text

Input nested to a depth the input decides — `[1,[2,[3,4]],5]` — cannot be a
Domain type, but it can stay text and be read with these. The text may contain
only Int literals (optionally negative), commas, square brackets and spaces.
The statement
[`Sort Nested`](ref-expansions.md#sort-nested--listtext---listtext) sorts a
whole list of them.

| Builtin | Type | Behavior |
|---|---|---|
| `nestedflat(s)` | `Text -> List<(Int, Int)>` | Every number in `s`, left to right, as `(depth, value)`: how many lists enclose it, and the number. `[1,[2]]` gives `[[1, 1], [2, 2]]`; a bare number has depth 0; an empty list contributes nothing. |
| `nestedcmp(a, b)` | `Text × Text -> Int` | `-1`, `0` or `1` as `a` orders before, level with or after `b`, by the packet ordering: numbers by value, lists element by element (the one that runs out first is smaller), a number against a list as a one-element list — so `[[1]]` and `[1]` compare equal. |

Both stop the program on malformed text: an unclosed bracket, a missing
comma, text after the value, a number too large for an Int, or nesting more
than 10000 deep. With the input `[1,[2]`, `nestedflat(s)` stops with
`nestedflat: "[1,[2]" has an unclosed [`.

Which pairs of packets are in the right order — the sum of their positions:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Split Each by "\n"
Cursed Technique: Enumerate
Maximum Technique: Sum By
    Using: ((i, p)) -> if nestedcmp(item(p, 0), item(p, 1)) < 0 then i + 1 else 0
Reveal: stdout
```
```input
[1,1,3,1,1]
[1,1,5,1,1]

[[1],[2,3,4]]
[[1],4]

[9]
[[8,7,6]]
```
```output
3
```

Flattened, the depth of each number is one lambda away — here the deepest:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> nestedflat(trim(s))
Maximum Technique: Max By
    Using: (p) -> item(p, 0)
Reveal: stdout
```
```input
[1,[2,[3,[4]]],5]
```
```output
[4, 4]
```

Both at once, including a bare number and the `[[1]]` against `[1]` case:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> {flat: nestedflat(first(ls)), bare: nestedflat("7"), cmp_12: nestedcmp(first(ls), item(ls, 1)), cmp_21: nestedcmp(item(ls, 1), first(ls)), same: nestedcmp("[[1]]", "[1]")}
Reveal: stdout
```
```input
[1,[2,[3]],4]
[1,[2,[4]]]
```
```output
{flat: [[1, 1], [2, 2], [3, 3], [1, 4]], bare: [[0, 7]], cmp_12: -1, cmp_21: 1, same: 0}
```
