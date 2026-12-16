# Match Pattern: the typed-hole template language

Most puzzle input is lines of text with numbers and words in fixed places.
`Match Pattern` parses such a line with a **template**: you write the line as
it looks, with a typed *hole* wherever a value goes, and get the values back
with the right types.

```
"{name:word} has {n:int}"   on   "ana has 3"   →   {name: ana, n: 3}
```

This page is the full reference for the template syntax, what a template
produces, and how matching fails. The operation itself is summarized in
[the primitive reference](ref-transforms.md#match-pattern--text---v-or-listtext---listv).

## The shape of it

- **Syntax:** a template string with typed holes. The template is written in
  the program, so the type of the result is known before the program runs.
- **Hole types:** `{int}`, `{hex}`, `{digits}`, `{word}`, `{char}`, `{text}`,
  and the gap `{~}`.
- **Repetition:** `{ns:int+ sep=", "}` captures one or more elements as a
  `List`.
- **Groups:** `[? … ]` makes a run of the template optional; `( … )+` repeats
  one, yielding a `List` of its values.
- **Named holes → Record; positional holes → List or tuple.**
- **`Mode:`** selects single-match, match-all, keep-what-fits or find-anywhere,
  and infers the first two from the input type when omitted.
- **`Case:`** carries several templates on one stage, in priority order, with a
  `kind` field naming the one that matched.

## Writing a template

```text
Cursed Technique: Match Pattern "template"
Cursed Technique: Match Pattern
    Mode: One | Each | Try | Scan
    Using: "template"
Cursed Technique: Match Pattern
    Mode: ...
    Case: tag "template"
    Case: tag "template"
```

The template is written either as a string after the operation name or as
`Using:`. It is an ordinary string literal, so a `"` inside it is written `\"`
(this matters for separators, `sep=\", \"`).

Without a template the stage is refused:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern requires a template, e.g. Using: "{a:int}-{b:int}"
```

## Holes and their types

| Hole | Matches | Value |
|------|---------|-------|
| `{int}` | an optional `-` and decimal digits | Int |
| `{hex}` | hexadecimal digits, either case | Int (read in base 16) |
| `{digits}` | decimal digits | Text (leading zeros kept) |
| `{char}` | exactly one character | Text |
| `{word}` | a run of non-space characters | Text |
| `{text}` | any text up to whatever follows the hole | Text |
| `{~}` | one or more whitespace characters | nothing (no field) |
| `{name:int}`, `{name:word}`, … | the same, named | a record field `name` |

`{hex}` captures an `Int` because that is what a hex run is for: `#70c710`
arrives as `7390992` rather than as text a later `fromhex` has to convert.
`{digits}` is the opposite choice for the opposite reason — a run of digits
whose **leading zeros matter** is the only reason to prefer it over `{int}`,
and an `Int` cannot hold them.

Everything outside braces (and outside `[? … ]`, below) is literal text that
must appear exactly. A bare `[` or `]` is literal:

```domain run
# a bare [ is an ordinary character
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "mem[{addr:int}] = {value:int}"
Reveal: stdout
```
```input
mem[8] = 11
mem[7] = 101
```
```output
[{addr: 8, value: 11}, {addr: 7, value: 101}]
```

Each line must match the whole template, from its first character to its
last.

```domain run
# Dig plan: direction, distance, colour
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{dir:char} {n:int} (#{colour:hex}) {code:digits} {note:text}"
Reveal: stdout
```
```input
R 6 (#70c710) 007 a long note
D 5 (#0dc571) 120 x
```
```output
[{dir: R, n: 6, colour: 7390992, code: 007, note: a long note}, {dir: D, n: 5, colour: 902513, code: 120, note: x}]
```

`{word}` stops only at a space, so punctuation that follows a word without a
space belongs to the word unless the template names it as a literal (compare
`{name:word} ({weight:int})` below, where the literal ` (` ends the word).

`{text}` is greedy: it takes as much as it can while the rest of the template
still matches. So `"{a:text} {b:text}"` on `x y z` gives `a` = `x y` and
`b` = `z` — the split falls at the last space, not the first. Put a literal or
a narrower hole between two `text` holes when that matters.

## Named holes make a record

A hole written `{name:type}` is named. When the holes are named, each match is
a record with one field per hole, in template order:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{name:word} ({weight:int})"
Reveal: stdout
```
```input
pbga (66)
xhth (57)
```
```output
[{name: pbga, weight: 66}, {name: xhth, weight: 57}]
```

```domain run
# Each claim: "#id @ left,top: widthxheight"
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "#{id:int} @ {x:int},{y:int}: {w:int}x{h:int}"
Cursed Technique: Map Each
    Using: (c) -> c.w * c.h
Maximum Technique: Sum
Reveal: stdout
```
```input
#1 @ 1,3: 4x4
#2 @ 3,1: 4x4
#3 @ 5,5: 2x2
```
```output
36
```

Hole names follow identifier rules (a letter or `_`, then letters, digits or
`_`) and are unique within a template:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{2a:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: hole {2a:int} has invalid hole name "2a" (must be a valid identifier)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int}-{a:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: template "{a:int}-{a:int}" has duplicate hole name "a"
```

## Positional holes make a list or a tuple

Holes with no name are positional. When every positional hole produces the
same type the match is a List of that type; otherwise it is a tuple (printed
like a list, read with `item(t, i)`):

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{int}x{int}x{int}"
Reveal: stdout
```
```input
2x3x4
1x1x10
```
```output
[[2, 3, 4], [1, 1, 10]]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "{word} {int}"
Reveal: stdout
```
```input
forward 5
down 5
up 3
```
```output
[[forward, 5], [down, 5], [up, 3]]
```

A single positional hole still gives a one-element List:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern "Game {int}"
Reveal: stdout
```
```input
Game 1
Game 22
```
```output
[[1], [22]]
```

Named and positional holes cannot be mixed in one template:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int}-{int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: template "{a:int}-{int}" mixes named and positional holes
```

Other template errors:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "hello"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: template "hello" has no holes
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:float}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: unknown hole type "float" in {a:float} (want int, hex, digits, word, char, or text)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: unterminated hole starting at offset 0 in "{a:int"
```

## Repeated holes

A hole may repeat, which is how a line with a variable-length run of values —
`Time: 7 15 30`, `target: 1,2,3` — becomes a list without a second parsing
stage.

An `int`, `hex`, `digits`, `word` or `char` hole may repeat:
`{name:type+ sep="…"}` (or `{type+ sep="…"}` when positional) matches one or
more values separated by the given separator, and gives a List of them.

```domain run
# "Card 1: 41 48 83 | 83 86 6": how many of my numbers win?
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "Card {id:int}: {win:int+ sep=\" \"} | {mine:int+ sep=\" \"}"
Cursed Technique: Map Each
    Using: (c) -> size(intersect(toset(c.win), toset(c.mine)))
Reveal: stdout
```
```input
Card 1: 41 48 83 86 17 | 83 86 6 31 17 9 48 53
Card 2: 13 32 20 | 61 30 68 82 17 32 24 19
```
```output
[4, 1]
```

| Form | Meaning | Captures as |
|---|---|---|
| `{int+ sep=" "}` | one or more integers | `List<Int>`, positional |
| `{ns:int+ sep=", "}` | named, one or more integers | `List<Int>`, field `ns` |
| `{ws:word+ sep=","}` | named, one or more words | `List<Text>`, field `ws` |

Three rules, each of which exists because the alternative silently matches the
wrong thing:

- **The separator is required.** A default would be right about half the time —
  a space for `1 2 3`, a comma for `1,2,3` — and a template that quietly parses
  the wrong thing is worse than one that asks. `{ns:int+}` is an error. It must
  be a non-empty quoted string, and not a character the hole's own type
  matches.
- **`+` is one-or-more**, so a line with a single element still matches and
  still yields a one-element list.
- **`text` cannot repeat.** A `text` hole is greedy to the next literal, so a
  repeated one would swallow its own separators and capture the whole run as
  element zero. `word+` is the repeatable spelling of "some text".

A repeated hole changes the hole's type, and so it changes the output shape:
`"{int} {int+ sep=\",\"}"` is `Int` then `List<Int>`, two different types, and
therefore a tuple rather than a `List`.

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{ns:int+}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: hole {ns:int+} repeats but names no separator — write {…+ sep=", "}
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{ns:int+ sep=\"\"}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: hole {ns:int+ sep=""} has an empty separator, so its elements have no boundary
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{xs:hex+ sep=\"a\"}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: hole {xs:hex+ sep="a"} separates hex elements with "a", which is itself one — the run would have no boundary
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{ws:text+ sep=\" \"}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: hole {ws:text+ sep=" "} repeats a text hole, which is greedy to the next literal and would swallow its own separators — use word+
```

## Whitespace gaps: `{~}`

`{~}` matches one or more whitespace characters and produces no value. It is
for columns aligned with a varying number of spaces:

```domain run
# columns aligned with a varying number of spaces
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int}{~}{b:int}"
Cursed Technique: Map Each
    Using: (p) -> abs(p.a - p.b)
Maximum Technique: Sum
Reveal: stdout
```
```input
3   4
4   3
2   5
1    3
3 9
```
```output
13
```

A literal space in a template matches exactly one space; `{~}` is how a
template says the gap varies. It owns **no field**: a gap is structure, not
data. `"Register {r:word}:{~}{v:int}"` matches `Register A: 12` and
`Register A:   12` alike, and refuses `Register A:12` — the template author
wrote a gap, so there is a gap.

## Optional groups: `[? … ]` and `{?flag}`

Repetition applies to a single hole. A run of *structure* — a clause that may
be absent, or a repeating pair — is a **group**.

`[? … ]` marks a run of literals and holes that may be absent. When it is
absent, each hole inside takes its type's zero: `0` for `int` and `hex`, `""`
for the Text holes, an empty List for repeated holes. A `{?name}` inside the
group is a Bool field that says whether the group matched; it matches no text
itself.

```domain run
# a valve line with or without a "(stuck)" marker
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "Valve {name:word} rate={rate:int}[? ({?stuck}stuck for {turns:int})]"
Reveal: stdout
```
```input
Valve AA rate=0
Valve BB rate=13 (stuck for 3)
```
```output
[{name: AA, rate: 0, stuck: false, turns: 0}, {name: BB, rate: 13, stuck: true, turns: 3}]
```

```domain run
# an instruction with an optional argument, as one record type
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{op:word}[? {?has}{v:int}]"
Reveal: stdout
```
```input
noop
addx 3
addx -5
```
```output
[{op: noop, has: false, v: 0}, {op: addx, has: true, v: 3}, {op: addx, has: true, v: -5}]
```

A hole is not a different type depending on whether its group matched,
because that would need a sum type, and the language has none; the zero is
the whole of "absent". When the zero and a captured zero have to be told
apart, add the flag:

| Template `"{v:int}[? (was {n:int}){?changed}]"` on | Result |
|---|---|
| `7 (was 0)` | `{v: 7, n: 0, changed: true}` |
| `7` | `{v: 7, n: 0, changed: false}` |

The flag is **opt-in**. When the optional part holds a repeated hole, absent
already means the empty list and `length(r.kids) > 0` answers the question; a
mandatory flag beside it would be noise.

**The marker is `[?`, not a bare `[`.** Brackets are ordinary characters in AoC
input, and `"[{a:int},{b:int}]"` is a template that matches `[1,2]` — so a bare
bracket stays a literal and only `[?` opens a group. The flag is spelled as a
hole rather than a bracket attribute (`[?name …]`) because that would be
ambiguous against a group whose body *starts* with a literal of that shape —
`[?Time: {n:int}]` is exactly the kind of thing AoC input contains — while `{`
is already reserved inside a template.

A flag outside an optional group is refused ("{?f} is a presence flag, which
only means something inside an optional group").

An optional group must contain a hole or a flag, may contain at most one flag,
and may not be empty:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "x[?]"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: optional group [?] in "x[?]" is empty, so there is nothing for it to make optional
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "x[? y]"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: optional group [? y] has no holes and no {?flag}, so nothing records whether it matched — make its text a literal, or add a flag
```

## Repeated groups

`{name:( inner template )+ sep="…"}` matches one or more copies of the inner
template, separated by the separator, and gives a List of what the inner
template gives (a record if its holes are named). Spaces just inside the
parentheses are ignored; a space that really separates elements belongs in
the separator.

```domain run
# "Game 1: 3 blue, 4 red": each draw becomes a record
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "Game {id:int}: {draws:( {n:int} {colour:word} )+ sep=\", \"}"
Reveal: stdout
```
```input
Game 1: 3 blue, 4 red, 1 green
Game 2: 2 green
```
```output
[{id: 1, draws: [{n: 3, colour: blue}, {n: 4, colour: red}, {n: 1, colour: green}]}, {id: 2, draws: [{n: 2, colour: green}]}]
```

An optional group may contain a repeated group; when the optional group is
absent, the repeated group's field is an empty List:

```domain run
# a repeated group inside an optional group: absent means an empty List
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{name:word}:[? {parts:( {n:int} {item:word} )+ sep=\", \"}]"
Reveal: stdout
```
```input
crate: 2 bolt, 3 nut
empty:
```
```output
[{name: crate, parts: [{n: 2, item: bolt}, {n: 3, item: nut}]}, {name: empty, parts: []}]
```

A group must repeat, and a repeated group may not contain an optional group:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{ds:( {n:int} )}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: hole {ds:( {n:int} )} groups without repeating it — a group is only useful repeated, so write {…:( … )+ sep=", "}
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{ds:( [? {n:int}] )+ sep=\",\"}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: hole {ds:( [? {n:int}] )+ sep=","}: group "[? {n:int}]" contains an optional group; groups do not nest
```

The element type is the inner template's own output type, under the same rules
a top-level template follows: named inner holes give a `List` of records,
positional ones a `List` of tuples or lists.

**One level of nesting.** A group holds literals and holes, never another
group. That keeps the inner template a plain template, with the same rules,
and one level covers the AoC inputs this was designed against.

## Modes

`Mode:` says how the template is applied to the stage's input.

| Mode | Input | Result |
|------|-------|--------|
| `One` | Text | one value; the whole text must match |
| `Each` | List<Text> | a List, one value per line; every line must match |
| `Try` | List<Text> | a List of the values of the lines that match; other lines are skipped |
| `Scan` | List<Text> | every occurrence of the template *inside* each line, all lines concatenated |

When `Mode:` is left out it is inferred: `One` for Text input, `Each` for
List<Text> input. `Try` and `Scan` are never inferred.

**Neither `Try` nor `Scan` is inferred.** Each drops input the template did not
describe, which is something a program has to ask for: if `Try` were the
default for a mismatch, a typo in a template would quietly parse nothing
instead of failing.

`One` on a single line of input (the input keeps no trailing newline):

```domain run
# one line of input, one record
Cursed Energy: stdin
Cursed Technique: Match Pattern
    Mode: One
    Using: "target area: x={x1:int}..{x2:int}, y={y1:int}..{y2:int}"
Cursed Technique: Apply
    Using: (t) -> (t.x2 - t.x1 + 1) * (t.y2 - t.y1 + 1)
Reveal: stdout
```
```input
target area: x=20..30, y=-10..-5
```
```output
66
```

```domain run
# Text input: Mode One is inferred
Cursed Energy: stdin
Cursed Technique: Match Pattern "Player 1 starting position: {int}"
Reveal: stdout
```
```input
Player 1 starting position: 4
```
```output
[4]
```

`Each` fails on the first line that does not match, including an empty line.
This is a runtime error:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int},{b:int}"
Reveal: stdout
```
```input
1,2
3;4
```
```text
domain: 3:1: input "3;4" does not match template "{a:int},{b:int}" (in Match Pattern)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "{a:int}"
Reveal: stdout
```
```input
1

2
```
```text
domain: 3:1: input "" does not match template "{a:int}" (in Match Pattern)
```

`Try` keeps the lines that match and drops the rest:

```domain run
# keep only the "move" lines; the rest are skipped
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Try
    Using: "move {n:int} from {a:int} to {b:int}"
Reveal: stdout
```
```input
    [D]
[N] [C]
 1   2

move 1 from 2 to 1
move 3 from 1 to 3
```
```output
[{n: 1, a: 2, b: 1}, {n: 3, a: 1, b: 3}]
```

`Try` is the answer to a file whose lines are not all the same shape — though
for several shapes in one pass, [`Case:`](#alternatives-case) keeps the input's
order. `Try` drops a line of the wrong *shape*. A line of the right shape whose
capture then fails to convert — an integer out of `int64` range — is a broken
line rather than a different kind of line, so it still stops the program:

```text
captured "99999999999999999999" is not a valid integer (in Match Pattern)
```

Silently skipping it would turn a corrupt input into a quietly short answer.

`Scan` reads the template as a description of a **fragment** instead of a whole
line, and takes every occurrence — AoC 2024 day 3, which `Extract Integers`
can only serve by discarding the structure that says which numbers belong
together. A line holding none contributes nothing — that is an *answer* here,
not a failure, which is why `Scan` has to be asked for:

```domain run
# every mul(a,b) inside corrupted memory
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Scan
    Using: "mul({int},{int})"
Cursed Technique: Map Each
    Using: (p) -> item(p, 0) * item(p, 1)
Maximum Technique: Sum
Reveal: stdout
```
```input
xmul(2,4)%&mul[3,7]!@^do_not_mul(5,5)+mul(32,64]then(mul(11,8)mul(8,5))
```
```output
161
```

```domain run
# Scan: a line with no occurrence contributes nothing; results are concatenated
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Scan
    Using: "{n:int} {colour:word}"
Reveal: stdout
```
```input
3 blue, 4 red
nothing here
2 green
```
```output
[{n: 3, colour: blue,}, {n: 4, colour: red}, {n: 2, colour: green}]
```

(In the last example `{colour:word}` took `blue,` with its comma, because
`{word}` runs to the next space.)

Mode and input type must agree, and the mode must be one of the four:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: All
    Using: "{a:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern Mode must be One, Each, Try or Scan, got "All"
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: One
    Using: "{a:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern Mode: One expects Text input, got List<Text>
```

```domain ignore
Cursed Energy: stdin
Cursed Technique: Match Pattern
    Mode: Try
    Using: "{a:int}"
Reveal: stdout
```
```text
domain: prog.domain: 2:1: Match Pattern Mode: Try expects List<Text> input, got Text
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Match Pattern
    Using: "{a:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern expects Text or List<Text> input, got List<Int>
```

## Alternatives: `Case:`

Regex alternation *inside* a template would let two branches capture different
field sets, and the output type could then only be a union — which this
language has no way to spell. So the alternation lives at the stage.

Several templates can be given on one stage, each as `Case: tag "template"`.
They are tried in order and the first that matches wins. Every case must use
named holes and produce the same fields; the result is a record whose first
field, `kind`, is the tag of the case that matched (Text), followed by the
fields. Input order is kept.

```domain run
# three instruction shapes, one record type, input order kept
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Case: on     "turn on {a:int},{b:int} through {c:int},{d:int}"
    Case: off    "turn off {a:int},{b:int} through {c:int},{d:int}"
    Case: toggle "toggle {a:int},{b:int} through {c:int},{d:int}"
Cursed Technique: Map Each
    Using: (i) -> i.kind
Reveal: stdout
```
```input
turn on 0,0 through 999,999
toggle 0,0 through 999,0
turn off 499,499 through 500,500
```
```output
[on, toggle, off]
```

`Case:` works with modes `One`, `Each` (the default for a list) and `Try`:

```domain run
# Try with Case: lines that match no case are skipped
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Try
    Case: up   "up {n:int}"
    Case: down "down {n:int}"
Cursed Technique: Map Each
    Using: (m) -> if m.kind = "up" then -m.n else m.n
Maximum Technique: Sum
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
10
```

**Order is priority order.** `turn on {n:int}` before `turn {n:int}` means the
specific one wins; the reverse means it never fires. And where `Mode: Try` with
one template per shape reads the file once per shape and concatenates the
results *by shape*, `Case:` is one ordered pass, which a simulation needs.

In `Each` mode a line that matches no case is a runtime error:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Case: up   "up {n:int}"
    Case: down "down {n:int}"
Reveal: stdout
```
```input
up 3
forward 2
```
```text
domain: 3:1: input "forward 2" matches none of the 2 Case: templates (in Match Pattern)
```

The rules on cases:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Case: up   "up {n:int}"
    Case: jump "jump {height:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern case "jump" produces {height:Int}, but an earlier case produces {n:Int} — every case has to produce the same fields, or the stage would have no one output type
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Case: up   "up {int}"
    Case: down "down {int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern case "up" uses positional holes; Case: alternatives need named holes, so the kind field has somewhere to live
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Case: up   "up {kind:word}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern case "up" has a hole named "kind", which is the field naming which case matched — rename the hole
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Case: up "up {n:int}"
    Case: up "u {n:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern names the case "up" twice; each tag has to say which template matched
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "up {n:int}"
    Case: down "down {n:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern takes either one template or a list of Case: alternatives, not both — delete the Using:, or fold it in as another Case:
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Mode: Scan
    Case: up   "up {n:int}"
    Case: down "down {n:int}"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Match Pattern: Mode: Scan takes a single template, not Case: alternatives
```

## How matching works

A template must match the **whole** text it is given (except under
`Mode: Scan`). Literal characters must appear exactly; each hole captures the
text its type allows, and the captured text is then converted to the hole's
type.

A repeated hole captures the whole run and then splits it on the separator. A
repeated `word` stops at the separator's first character, so `a,b,c` with
`sep=","` is three words rather than one.

Interpreted and compiled programs match identically. A compiled program is
faster at it — a template made only of `{int}` holes and unambiguous literal
separators compiles to a plain scanning loop.

## Error behavior

- **No match** (a line that doesn't fit the template) is a runtime error
  naming the offending input and the template. AoC inputs are regular, so a
  non-match almost always means a real bug — fail loudly, in the spirit of
  Binding Vows. `Mode: Try` is the opt-out, and only for this one failure.
- **Conversion failure** (`{int}` capturing a value out of `int64` range) is a
  runtime error with the offending text. `Mode: Try` does not skip it.
- **A malformed template** — no holes, an unknown hole type, an unclosed `{`,
  a bad or duplicate hole name, mixed named and positional holes, a repetition
  with no or an unusable separator, a repeated `text` hole, a group that does
  not repeat, nested groups, a `{?flag}` outside an optional group, an
  optional group that records nothing — is an error before the program runs:
  the template is a literal, so it is checked with the rest of the program.

## Worked cases

Each of these is covered by a test.

| Input | Template | Result |
|---|---|---|
| `2-4,6-8` (2022 D4) | `"{a:int}-{b:int},{c:int}-{d:int}"` | `{a:2,b:4,c:6,d:8}` |
| `forward 5` (2021 D2) | `"{dir:word} {n:int}"` | `{dir:"forward", n:5}` |
| `move 1 from 2 to 1` (2022 D5) | `"move {n:int} from {src:int} to {dst:int}"` | `{n:1,src:2,dst:1}` |
| `1-3 a: abcde` (2020 D2) | `"{lo:int}-{hi:int} {ch:word}: {pw:text}"` | `{lo:1,hi:3,ch:"a",pw:"abcde"}` |
| `2x3x4` (2015 D2) | `"{int}x{int}x{int}"` | `[2,3,4]` |
| `Time: 7 15 30` (2023 D6) | `"{label:word}: {ns:int+ sep=\" \"}"` | `{label:"Time", ns:[7,15,30]}` |
| `toggle 1,1 through 2,2` (2015 D6) | `Mode: Try` + one template per verb | the lines of that verb |
| `fwft (72) -> ktlj, cntj` (2017 D7) | `"{name:word} ({w:int})[? -> {kids:word+ sep=\", \"}]"` | both line shapes, one pass |
| `Game 1: 3 blue, 4 red` (2023 D2) | `"Game {id:int}: {draws:( {n:int} {c:word} )+ sep=\", \"}"` | `draws: List<{n,c}>` |
| `xmul(2,4)%&mul[3,7]` (2024 D3) | `Mode: Scan` + `"mul({a:int},{b:int})"` | only the real ones |
| `turn on 0,0 through 9,9` (2015 D6) | three `Case:` lines | one pass, `kind` per line |
| `#70c710` (2023 D18) | `"#{c:hex}"` | `{c: 7390992}` |

## Deliberate omissions

The template language is kept small on purpose, so that a template stays
readable at a glance. It does not have:

- **Alternatives inside a template.** For lines of several shapes use
  `Case:`, one template per shape.
- **Nested groups.** One level only — a group holds literals and holes, never
  another group.
- Recursive patterns.
- **Hole types of your own.** The six above (`int`, `hex`, `digits`, `char`,
  `word`, `text`) are the whole set, and a template cannot introduce another —
  a hole naming an unknown type is refused rather than treated as a literal.
- **Implicit whitespace flexibility.** A literal space matches exactly one
  space, and nothing is trimmed for you; a gap that varies has to be written as
  one, with `{~}`.

For input that needs more than this, `Extract Integers` mines every integer out
of a messy line without a template at all, and `Split Fields` handles
whitespace-separated columns.
