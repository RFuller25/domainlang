# Chance

Part of the [expression layer reference](expressions.md).

Three builtins, and they are the only ones in the language whose answer is not
decided by their arguments. Everything else is a function of what it was
handed — which is the assumption almost every [optimizer](optimizer.md) pass
rests on, and why these three are treated specially by all of them.

| Builtin | Type | Meaning |
|---|---|---|
| `random(n)` | `Int -> Int` | A whole number from 0 to `n - 1`, each equally likely. `n` must be at least 1; `random(0)` stops the program. |
| `randomf()` | `-> Float` | A Float from 0 up to but not including 1, with 53 random bits. |
| `pick(xs)` | `List<T> \| Set<T> -> T` | One element, each equally likely. From a Set it chooses by position in insertion order. An empty List or Set stops the program. |

## The stream is seeded

Every run of a program draws from one stream of pseudo-random numbers, and
`domain run` always starts that stream from the same seed. The sequence is a
pure function of that seed, so a program prints the same "random" values every
time it runs, a test gives the same answer every time, and a run that went
wrong can be reproduced exactly.

Each call takes the next values from the stream, so what a call returns
depends on how many values were drawn before it. The example below prints the
same numbers on your machine as it does here:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(random(100), random(100), random(100))
Reveal: stdout
```
```input
```
```output
[65, 19, 90]
```

All three builtins share the one stream. Here one record draws from each:

```domain run
# Every run starts from the same seed, so these numbers are the same each time.
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> {die: random(6), percent: random(100), unit: randomf(), choice: pick(ls), from_set: pick(toset(ls))}
Reveal: stdout
```
```input
red
green
blue
```
```output
{die: 5, percent: 19, unit: 0.9710027535867962, choice: blue, from_set: red}
```

The generator is splitmix64. It is mirrored exactly in the compiled backend,
so an interpreted run and a compiled one draw the same sequence — which is
what lets a program that rolls dice still be checked against the
[oracle](compiler.md).

`pick` draws one element, and a `Set` reads as its elements the way it does
everywhere else:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Cursed Technique: Apply
    Using: (xs) -> pick(xs) + pick(xs) + pick(xs)
Reveal: stdout
```
```input
a,b,c,d,e
```
```output
aea
```

`random(n)` maps the stream onto a range by rejection sampling rather than by
a remainder. A remainder is slightly biased when `n` does not divide 2⁶⁴: the
low values come up a little more often than the high ones.

`random` with a count below 1, and `pick` on an empty List or Set, stop the
program:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> random(length(ls) - 1)
Reveal: stdout
```

With the one-line input `only`, this stops with
`random() needs a count above zero, got 0 (in Apply)`. The empty-list case
reads `pick() has nothing to choose from: the list is empty`.

## What they cost

A stage whose lambda calls one of these **gives up its optimizer rewrites**,
exactly as a stage that writes to a binding does, and for the same reason: the
passes are aggressive in ways that a call with its own answer would notice.
Fusion turns "all of f, then all of g" into "f then g, per element"; algorithm
substitution applies a lambda a different number of times; constant folding
applies one twice to see what it does. All of that is sound for a function of
its arguments and none of it is sound for a die roll.

So this fuses:

```domain
Cursed Technique: Map Each
    Using: (n) -> n * 2
Maximum Technique: Max
```

and this does not, and prints the same answer with `--no-optimize` as without,
because the number of draws is part of what the program means:

```domain
Cursed Technique: Map Each
    Using: (n) -> n * random(1000)
Maximum Technique: Max
```

Nor is `random(3)` ever folded to a literal while the program is being
lowered. Folding it would draw once, then bake the result in, and every run of
that program would draw the same number.
