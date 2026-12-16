# Inversions and statements

One class of the [primitive reference](primitives.md).

## Reverse Cursed Technique — inversions

### Reverse — `List<T> -> List<T>` or `Text -> Text`

```
Reverse Cursed Technique: Reverse
```

| | |
|---|---|
| Input | `List<T>` or `Text` |
| Output | the same type |
| Arguments | none |

Reverses a list, or reverses a text character by character (by rune), choosing
the form by the current type. It is the one stage under the
`Reverse Cursed Technique:` keyword. A palindrome check needs no
`Split Text by ""` round trip.

Cost: O(n).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Reverse Cursed Technique: Reverse
Reveal: stdout
```
```input
1
2
3
```
```output
[3, 2, 1]
```

```domain run
Cursed Energy: stdin
Reverse Cursed Technique: Reverse
Reveal: stdout
```
```input
stressed
```
```output
desserts
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Reverse Cursed Technique: Reverse
Reveal: stdout
```
```input
a,b,c
```
```output
[c, b, a]
```

## Simple Domain, Channel, Shikigami, Binding Vow, Reveal

The output stage (Reveal, called Emit in the catalog) and the assertion stage
(Binding Vow) are documented below. Control flow (`Repeat N`, `While`,
`Iterate Until Fixed Point`, `Switch`), Channels and their consumers,
`Part` blocks, Shikigami definitions and calls, vows and output are described
in full in [language.md](language.md); the channel consumers are in
[ref-reductions.md](ref-reductions.md#channel-consumers). All are supported by
both backends, including vow stripping under `--release`.

### Emit — `T -> (output)`

```
Reveal: stdout
Reveal: stderr
```

| | |
|---|---|
| Input | any type `T` |
| Output | the same value, unchanged (`T`) |
| Arguments | the stream: `stdout` (default) or `stderr` |

Prints the current value followed by a newline, and passes the value on
unchanged. If the line contains the word `stderr` the value goes to standard
error; any other target prints to standard output. Because the value passes
through, a `Reveal: stderr` in the middle of a pipeline is a debugging print
that changes neither the program's answer nor a golden test of it; a host that
captures only standard output never sees it.

The value is printed according to its static type (the full rules are in
[language.md](language.md#reveal--output)):

| Type | Printed as |
|---|---|
| `Int`, `Text`, `Bool` | `42`, the text itself, `true` |
| `Float` | shortest form: `0.5`, `2` |
| `List<Int>` | `[1, 2, 3]` |
| `List<Text>` | `[a b, c]` (no quotes) |
| tuple | `[0, a]`, like a list |
| record | `{r: 0, c: 1}` |
| `Map<K,V>` | `{0: a, 1: c}` |
| `Set<T>` | `{a, c}` |
| `Grid<Text>` | one row per line, cells run together |
| `Grid<Int>` | one row per line, cells separated by one space |
| `Sparse<T>` | the stored cells as a map: `{[0, 0]: #, [1, 1]: #}` |
| `Graph<K>` | each node with its `(target, weight)` arcs: `{a: [(b, 3)], b: [(c, 4)], c: []}` |

Inside a `Part "N":` block the line is labelled `Part N: `.

A Reveal with no value before it is an error: `Reveal has nothing to emit
(empty pipeline)`.

Cost: one write of the rendered value.

Only `9` reaches standard output here; `[4, 5]` went to standard error:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Reveal: stderr
Maximum Technique: Sum
Reveal: stdout
```
```input
4
5
```
```output
9
```

The pipeline continues after a Reveal, so one program can print several
values:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Split Each by ""
Channeled Energy: Convert Each List to Integers
Channeled Energy: Convert To Grid
Reveal: stdout
Cursed Technique: Apply
    Using: (g) -> 4 / 2.0
Reveal: stdout
```
```input
12
34
```
```output
1 2
3 4
2
```

### Binding Vow — `T -> T` (asserts)

```
Binding Vow: Count Equals <n>
Binding Vow: All Values <cmp> <n>
Binding Vow: Holds
    Using: (v) -> <Bool expression>
```

| | |
|---|---|
| Input | any type `T` (each form below has its own requirement) |
| Output | the same value, unchanged |
| Arguments | `Count:` (Int or lambda, Count form), `Using:` (predicate, Holds form) |

An assertion. It checks the current value and passes it on unchanged, or stops
the program with an error that quotes the vow and the offending value. With
`--release` (on `run` or `build`) every vow is skipped, and `domain build
--release` leaves them out of the binary.

Forms:

- `Count Equals N` (also `Count = N`): the value must be a list (or set or map)
  of exactly `N` elements. `N` may be given as `Count:` instead, either a
  literal or a lambda over the current value.
- `All Values <cmp> N`, where `<cmp>` is one of `>`, `>=`, `<`, `<=`, `=`: the
  value must be a `List<Int>` whose every element compares true against the
  integer `N`. The error names the first failing element and its index.
- `Holds` with `Using:`: any predicate over the current value, of any type. It
  must return `Bool`.

Any other phrase is refused at check time: `unsupported Binding Vow "..."
(Count Equals N, All Values <cmp> N, or Holds with a Using: predicate)`. The
editor offers vows (`alt+v`) but never applies them, since they are claims
about the input.

Cost: Count is O(1); All Values is O(n); Holds is one call of the predicate.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Binding Vow: Count Equals 3
Binding Vow: All Values > 0
Binding Vow: Holds
    Using: (xs) -> first(xs) < last(xs)
Maximum Technique: Sum
Reveal: stdout
```
```input
1
5
9
```
```output
15
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Binding Vow: Count = 2
Binding Vow: All Values >= 1
Reveal: stdout
```
```input
1
2
```
```output
[1, 2]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Binding Vow: All Values > 0
Maximum Technique: Sum
Reveal: stdout
```
```text
domain: 3:1: vow violated [All Values > 0]: element 1 (-2) violates value > 0; actual value: [3, -2, 7] (in Binding Vow)
```
