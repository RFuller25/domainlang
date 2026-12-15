# Innate Domain — the kind of program this is

Every Domain program has a **scope**: the vocabulary in reach, the shapes a
program may take, and how it is run. `Innate Domain:` declares it.

```domain ignore
Innate Domain: Advent of Code
```

Almost no program writes that line, because it is the default. A file with no
`Innate Domain:` is an `Advent of Code` program — puzzle input in, answer out
— which is every program in [`examples/`](../examples/README.md) and
[`challenges/`](../challenges/README.md).

## What a scope decides

A scope owns the **vocabulary**: which primitives a phrase can name. A scope
only ever **adds** to it. Declaring one never makes an operation unavailable,
and the names a scope adds are reserved only inside that scope — elsewhere you
may use them for your own `Shikigami`.

## The one that exists

| Scope | For |
|---|---|
| `Advent of Code` | Puzzle input in, answer out: the pipeline Domain was designed around. |

`Advent of Code` has no short spelling. `Innate Domain: aoc` is an error,
because `aoc` is a common name for a *library* — and a library is imported
with [`Inherited Technique:`](#the-rules), which is what the error suggests.

Declaring it explicitly changes nothing at all:

```domain run
Innate Domain: Advent of Code

Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Sum
Reveal: stdout
```
```input
1,2,3,4
```
```output
10
```

The same program without the line is the same program:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Sum
Reveal: stdout
```
```input
1,2,3,4
```
```output
10
```

## The rules

**One per program.** A second `Innate Domain:` is an error naming where the
first one was, rather than the last line quietly winning.

**Hoisted, like a Shikigami definition.** Where the line sits in the file does
not matter. By convention it goes first, because it is the thing a reader most
needs to know before reading anything else.

**The keyword is required.** A bare `Advent of Code` line is an operation
phrase, not a declaration — the same rule `Inherited Technique:` lives under,
and for the same reason.

**Not a file path.** An `Innate Domain` names a scope this build has. To load
a library of your own Shikigami, use
[`Inherited Technique:`](language.md#inherited-technique--importing-a-library):

```domain ignore
Innate Domain: Advent of Code   # what kind of program this is
Inherited Technique: aoc        # a library of Shikigami to load
```

An `Innate Domain:` naming something this build does not have is an error at
that line, listing what it does have. `domain expansion: lint` goes
further: if the name is a library on the search path, it says so, names the
keyword you meant, and offers the one-word fix.
