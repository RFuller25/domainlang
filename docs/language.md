# Language reference

This page describes how a Domain program is put together: the source format,
the keywords, statements and their arguments, input and output, the
expression and type rules, and each construct a program is built from —
bindings, Channels, Parts, Shikigami, Domain Expansions, Lineages, loops,
Switch, globals and vows — and finally the errors and limits.

If you have not written a Domain program yet, read
[getting-started.md](getting-started.md) first; it introduces everything here
in order, one small program at a time. The operations themselves (`Split`,
`Sum`, `Sort`, …) are in [primitives.md](primitives.md), the builtin functions
used inside a `Using:` lambda are in [expressions.md](expressions.md), and
`Match Pattern` templates have [a page of their own](match-pattern.md).

Every example marked with an `input` and an `output` block is a whole program:
`input` is what was fed to it on standard input, and `output` is exactly what
it printed to standard output. Examples that show an error give the message as
Domain prints it, with the program file called `prog.domain`.

## A program is a pipeline

A program is a list of statements, one per line, run from top to bottom. Each
statement takes the value the statement above it produced (the *pipeline
value*), does one thing to it, and hands the result to the statement below.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
```
```input
199
200
208
210
```
```output
817
```

Line by line: `Cursed Energy: stdin` reads all of standard input as one Text;
the prelude Shikigami `Ints` splits it into lines and converts each line to an
Int, giving a `List<Int>`; `Maximum Technique: Sum` adds the list up; and
`Reveal: stdout` prints the result.

`Reveal` passes its input through unchanged, so it can be written in the middle
of a program to see a value on its way:

```domain run
Cursed Energy: stdin
Reveal: stdout
Shikigami: Lines
Reveal: stdout
Maximum Technique: Count
Reveal: stdout
```
```input
alpha
beta
gamma
```
```output
alpha
beta
gamma
[alpha, beta, gamma]
3
```

## Source format

- **One statement per line**, written `Keyword: operation phrase` — or just
  `operation phrase`, because the keyword is optional (see
  [Optional keywords](#optional-keywords)).
- **Indentation is significant, and spaces only.** Indented lines form a block
  belonging to the statement above them: its named arguments, its
  [`Consider` bindings](#local-bindings), or a nested pipeline. Any number of
  spaces works as long as lines at the same depth line up.
- **A comment starts at `#`, or at the word `technically`**, and runs to the
  end of the line ([below](#comments)).
- **Strings are double-quoted**, written on one line, and understand the
  escapes `\n`, `\t`, `\r`, `\\`, `\"` and `\0`.
- **Blank lines mean nothing.**

One construct is exempt from all of this: the body of a foreign block
(`Domain Expansion: Python`, and its siblings for other languages) is source
in that language, taken verbatim — its own comment character, its own
brackets, tabs if it wants them. See
[Lines in another language](#lines-in-another-language) and
[Foreign Block](ref-expansions.md#foreign-block--t---text-or-a-declared-in---out).

Tabs are not allowed in indentation:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Filter
	Using: (l) -> l = "x"
Reveal: stdout
```
```text
domain: prog.domain: 4:1: tabs are not allowed for indentation; use spaces
```

A line that dedents to a column no enclosing block used is an error:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Filter
        Using: (l) -> l = "x"
    Reveal: stdout
```
```text
domain: prog.domain: 5:5: inconsistent dedent: indentation does not match any enclosing block
```

An expression can continue onto further lines in two ways. Inside an open
parenthesis, line breaks are ignored until it closes:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> (n * n
        + 1)
Reveal: stdout
```
```input
1
2
3
```
```output
[2, 5, 10]
```

And a named argument's value may continue on following lines that are indented
deeper than the argument's own line:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) ->
        toint(item(split(l, "x"), 0))
            * toint(item(split(l, "x"), 1))
Maximum Technique: Sum
Reveal: stdout
```
```input
2x3
4x5
```
```output
26
```

A parenthesis that is never closed is reported where it was opened:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> (n * 2
Reveal: stdout
```
```text
domain: prog.domain: 4:19: unclosed '(': the expression opened here never ends
```

## Comments

A comment runs to the end of the line and starts either of two ways: at `#`,
or at the word `technically`. Either may stand on a line of its own or follow
code.

```domain run
# Count the lines that mention "error".
Cursed Energy: stdin          # the whole of standard input, as one Text
Shikigami: Lines

technically this line is a comment too
Cursed Technique: Filter      # keep matching lines
    Using: (l) -> contains(l, "error")   technically a trailing comment
Maximum Technique: Count
Reveal: stdout
```
```input
ok
error: disk
ok
error: net
```
```output
2
```

`technically` is a comment marker because the language is written in sentences
and its asides can be too: "technically the grid is ragged" reads as the
remark it is.

It is a **word**, and it only starts a comment where a word can start and
where no word continues past it:

| Written | Read as |
|---|---|
| `technically fine` | a comment |
| `Technically, fine` | a comment — case does not matter |
| `technicallyOK` | an identifier |
| `technically_true` | an identifier |
| `Reveal: "technically"` | a string, exactly as `"#"` is |

There is no block comment, and neither marker means anything inside a foreign
block.

## The two layers

A Domain program is written in two small languages, one inside the other.

1. **The pipeline layer** uses the themed keywords. A program is an ordered
   list of statements, each of which transforms a single implicit *current
   value* and hands the result to the next. Input and output happen only
   here.
2. **The expression layer** is plain and unthemed. It is what you write inside
   a `Using:` lambda to decide a per-element detail:
   `(a, b) -> a + b = 2020`. See [Expressions](#expressions) below and
   [expressions.md](expressions.md).

The whole program is type-checked **before** anything runs. Each statement is
matched to an operation, its input type is checked against what the previous
statement produced, and its output type is computed — lambda result types
included. A mistyped pipeline fails with a line and column, never halfway
through your input ([Types](#types)).

## Keywords

A statement is a *keyword*, a colon, and an *operation phrase*:

```text
Maximum Technique: Sum
^^^^^^^^^^^^^^^^^  ^^^
keyword            operation phrase
```

Each themed keyword names a role a statement can play.

| Keyword | Role |
|---|---|
| `Innate Domain:` | declares what kind of program this is ([below](#innate-domain--the-programs-scope), [scopes.md](scopes.md)). Must be written with its keyword |
| `Inherited Technique:` | imports a library of Shikigami, Domain Expansions and Lineages ([below](#inherited-technique--importing-a-library)). Must be written with its keyword |
| `Cursed Energy:` | the input source; must be the first statement ([below](#cursed-energy--input)) |
| `Cursed Technique:` | transforms: Map Each, Filter, Split, Window, Apply, Switch, … |
| `Channeled Energy:` | type conversions: Convert To Integers, Convert To Grid, … |
| `Maximum Technique:` | reductions and aggregation: Sum, Count, Max, Fold, Join, Combine, … |
| `Domain Expansion:` | a **named algorithm, which the optimizer may replace** with a faster one that gives the same result (Sort, BFS, Dijkstra, Explore, …), a [block of code in another language](#lines-in-another-language), or a call to one of [your own](#domain-expansion--your-own-functions) |
| `Domain Expansion "name" (params) : Out` | defines a function for the expression layer ([below](#domain-expansion--your-own-functions)) |
| `Reverse Cursed Technique:` | inversions (Reverse) |
| `Simple Domain:` | loops ([below](#simple-domain--loops)) |
| `Channel "name":` | a named side branch computed from the current value ([below](#channels--multi-section-inputs)) |
| `Part "label":` | a labelled answer computed from the current value ([below](#part--two-answers-from-one-parse)) |
| `Cursed Object:` / `Cursed Tool:` | declares a global / changes one ([below](#cursed-object--globals)) |
| `Shikigami "name" (params) : In -> Out` / `Shikigami: Name` | defines a user operation / calls one ([below](#shikigami--user-defined-operations)) |
| `Binding Vow:` | an assertion about the current value ([below](#binding-vows--debug-assertions)) |
| `Lineage "Name":` / `Incarnate: Name` | declares a record type, with methods, class methods, Heirlooms and a Curtain / makes the current value one ([below](#lineage--your-own-record-types)). `Incarnate:` must be written with its keyword |
| `Reveal:` | prints the current value ([below](#reveal--output)) |

Two more things appear inside a statement's indented block rather than as
statements of their own:

| Written | Meaning |
|---|---|
| `Consider name As …` / `Consider name Of …` | a local binding for that statement's expressions ([below](#local-bindings)) |
| an indented pipeline where a `Using:` lambda would go | a sub-pipeline standing in for the lambda ([below](#indented-pipeline-bodies)) |

Every operation available under each keyword is listed in
[primitives.md](primitives.md).

Keywords must be written with the capitalisation shown. The operation phrase
after the colon is matched without regard to case, so `Maximum Technique: sum`
means the same as `Maximum Technique: Sum`. A keyword in the wrong case is not
recognised:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
reveal: stdout
```
```text
domain: prog.domain: 4:1: unknown keyword "reveal"; keywords are capitalized: Reveal
```

A keyword followed by nothing is an error:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique:
Reveal: stdout
```
```text
domain: prog.domain: 3:1: keyword "Cursed Technique" has no operation
```

and so is an operation that does not exist under that keyword. The message
lists the operations that do:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Frobnicate
Reveal: stdout
```
```text
domain: prog.domain: 3:1: unknown operation "Frobnicate" under "Maximum Technique"; known operations: All, Any, Count, Count By, Count Cells, Count Matching, Difference, Find, Find Cycle, Find Index, Fold, Group By, Intersect, Join, Max, Max By, Merge Ranges, Min, Min By, Product, Product By, Reduce, Select Top K, Sum, Sum By, Sum Each Group, Union
```

A keyword written without its colon is reported as a missing colon:

```domain ignore
Cursed Energy: stdin
Reveal stdout
```
```text
domain: prog.domain: 2:14: expected ':' after keyword "Reveal stdout", got NEWLINE
```

## Optional keywords

The keyword may be left off. A line written as a bare operation phrase means
the same statement, so these two programs are identical:

```domain ignore
Cursed Energy: input.txt                    input.txt
Cursed Technique: Split Text by "\n\n"      Split Text by "\n\n"
Channeled Energy: Convert To Integers       Convert To Integers
Domain Expansion: Quicksort, Descending     Quicksort, Descending
Maximum Technique: Select Top 3, Sum        Select Top 3, Sum
Reveal: stdout                              stdout
```

The two spellings mix freely, line by line — write the keyword where it helps
a reader and leave it out where it is noise. The type checker, the optimizer
and every tool see the same program either way.

Here only `Reveal` keeps its keyword:

```domain run
stdin
Ints
Sum
Reveal: stdout
```
```input
3
4
5
```
```output
12
```

**How a bare phrase is recognised.** The compiler tries these in order and
takes the first that fits:

1. **a Shikigami name** — a call is just the name (`Top K Sum`)
2. **a statement with a `From:` argument** — it draws on channels (`Combine`)
3. **a loop** — `Repeat N`, `While`, `Iterate Until Fixed Point`. (The
   operations `Take While`, `Drop While` and `Iterate n` share words with
   loops but are not loops, and are not matched here.)
4. **a vow** — `Count Equals N`, `All Values <cmp> N`
5. **the output** — `stdout`
6. **an input source**, on the first line only — `stdin`, or something shaped
   like a path (`input.txt`, `data/day1.txt`). Paths are recognised before
   operation names, so a file called `sum.txt` is a file.
7. **an operation** — any primitive whose phrase matches
8. **an input source**, on the first line only — anything left over

**Ambiguity is an error, never a guess.** If a phrase could be an operation
under two different keywords, Domain says so ("ambiguous operation … write
the keyword to choose") and asks you to write the keyword. The built-in
operations are registered so that this does not happen for any of their own
spellings, so in practice the keyword can be left out of any line whose
phrase names a built-in operation.

A phrase that matches nothing is an error:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Frobnicate the lines
Reveal: stdout
```
```text
domain: prog.domain: 3:1: cannot infer a keyword for "Frobnicate the lines": no operation matches this phrase
```

`domain expansion: lint` adds a suggestion when the phrase is close to a real
operation:

```text
error[name]: cannot infer a keyword for "Splt Each by \",\"": no operation matches this phrase
  --> prog.domain:2:1
  help: did you mean "Split Each" (Cursed Technique)?
  fix: auto-fixable — run `domain expansion: fix`
```

**Where the keyword is required:**

- `Innate Domain:`, `Inherited Technique:` and `Incarnate:` are always written
  out. A bare library name would look exactly like an input file or a
  misspelled operation.
- If you write a keyword, write its colon. `Reveal stdout` is a syntax error,
  not a bare phrase; the linter offers to add the colon.

## Statements and arguments

A statement is a keyword, an operation phrase, and optionally an indented
block of **named arguments**:

```domain
Cursed Technique: Match Pattern
    Mode: Each
    Using: "{a:int}-{b:int},{c:int}-{d:int}"
```

### The operation phrase

After the colon comes the phrase: words, quoted strings, whole numbers
(optionally negative), and the comparison symbols `=`, `<`, `>`, `<=`, `>=`.
What the phrase means is up to the operation. `Split Text by ","` takes the
string `","`; `Window 2` takes the number 2; `Binding Vow: All Values >= -3`
takes a comparison and a negative number:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Window 2
Cursed Technique: Map Each
    Using: (w) -> item(w, 1) - item(w, 0)
Binding Vow: All Values >= -3
Reveal: stdout
```
```input
3,1,4,1,5
```
```output
[-2, 3, -3, 4]
```

Numbers in a phrase must be whole numbers. A decimal is refused there (it is
allowed in expressions and in named arguments):

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Window 2.5
Reveal: stdout
```
```text
domain: prog.domain: 3:26: decimal literal "2.5" is not allowed in an operation phrase: phrase arguments are integer-only (decimals are only allowed in expressions and named arguments)
```

Text after a top-level comma is a *modifier*. `Domain Expansion: Sort,
Descending` is the Sort operation with the modifier `Descending`:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Sort, Descending
Reveal: stdout
```
```input
5
9
1
```
```output
[9, 5, 1]
```

### Named arguments

Lines indented under a statement of the form `Name: value` are *named
arguments*. The names the parser accepts are:

`Answer`, `By`, `Case`, `Col`, `Combine`, `Cost`, `Count`, `Default`, `Fill`,
`From`, `Goal`, `Height`, `High`, `Index`, `Key`, `Limit`, `Low`, `Mark`,
`Mode`, `Params`, `Row`, `Seed`, `Size`, `Start`, `Step`, `Then`, `Thickness`,
`Times`, `Until`, `Using`, `Value`, `While`, `Width`, `With`, `Zip`.

Which of them an operation reads is up to the operation. A value is one of:

- a number (`3`, `-3`, `2.5`), a string (`", "`), or a name (`Descending`, a
  global, `true`);
- a lambda, `(a, b) -> expression` (see [Expressions](#expressions));
- for `From:` and `Params:`, a comma-separated list of names;
- for `Case:` in Match Pattern, a tag followed by a template string (see [match-pattern.md](match-pattern.md)).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Fold
    Seed: 0
    Using: (acc, n) -> acc * 10 + n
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

A scalar argument takes exactly one value. To compute it, write a lambda
instead.

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Fold
    Seed: 1 + 1
    Using: (a, n) -> a + n
Reveal: stdout
```
```text
domain: prog.domain: 4:13: Seed: takes one value (a number, a string or a name) or a lambda; to compute it, write a lambda: Seed: (x) -> …
```

A misspelt argument name is not a named argument at all, so the operation
reports the argument it is missing:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Usng: (n) -> n * 2
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each requires a Using: lambda
```

An argument the operation does not read has no effect and is not an error —
`Seed: 3` under `Map Each` changes nothing — but `domain expansion: lint`
reports it (see [diagnostics.md](diagnostics.md#the-linter)):

```text
warning[style]: "Map Each" ignores the argument "Usng"
  --> prog.domain:4:5
  help: delete the `Usng:` line — nothing reads it, so it has no effect
```

Which arguments an operation accepts is listed with it in
[primitives.md](primitives.md). The ones you will meet most:

- `Using:` — a lambda, or a `Match Pattern` template string.
- `Mode:` — selects a variant (`One`/`Each` for `Match Pattern`;
  `Filter`/`Count`/`First`/`Map` for `All Pairs` and `Combinations`).
- `Seed:` — a fold's starting value.
- `From:` — the channels a statement reads (`Combine`, `Difference`, `Fold`,
  `Zip`).

### Indented pipeline bodies

A stage that takes a one-parameter `Using:` lambda may instead be given an
indented pipeline. The nested statements run with the element (or whatever the
lambda would have received) as their pipeline value, and their result is what
the lambda would have returned. Here each blank-line-separated block of numbers
is summed by a nested two-statement pipeline:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Map Each
    Shikigami: Ints
    Maximum Technique: Sum
Maximum Technique: Max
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
11000
```

`Channel`, `Part` and `Simple Domain` also take indented bodies
([below](#channels--multi-section-inputs)). A stage with no `Using:` lambda
cannot take one:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
    Reveal: stdout
```
```text
domain: prog.domain: 3:1: Sum does not take an indented pipeline body: it has no Using: lambda for one to stand in for. The statements that take an indented body are Channel, Part, Simple Domain, and any stage with a 1-parameter Using: lambda
```

For an operation whose lambda takes several parameters, such as `Fold`, name
them with `Params:`. The body's input is the **last** parameter; every name,
the last included, can also be read by name in the body's expressions:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Maximum Technique: Fold
    Seed: 0
    Params: best, block
    Shikigami: Ints
    Maximum Technique: Sum
    Cursed Technique: Apply
        Using: (s) -> max(best, s)
Reveal: stdout
```
```input
1000
2000

4000

5000
6000

7000
```
```output
11000
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Fold
    Seed: 0
    Cursed Technique: Apply
        Using: (x) -> x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Fold takes a 2-parameter Using: lambda, and a body computes one value from one value — name the parameters with `Params:` so the body knows which one it is over, or write the lambda out
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Params: x
    Cursed Technique: Apply
        Using: (v) -> v + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each takes a 1-parameter Using: lambda, so its body already has a name for the only value there is — drop the Params: line
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Fold
    Seed: 0
    Params: a, b, c
    Cursed Technique: Apply
        Using: (x) -> x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Fold takes 2 parameter(s), but Params: names 3
```

More on bodies — reading a stage binding from one, and what they compile to —
is in [expressions.md](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive).

### Apply — a step no operation covers

`Apply` runs its `Using:` lambda on the whole value. It is the general-purpose
step for a computation that no named operation covers, and its result may
have any type:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> tuple(min(xs), max(xs), sum(xs) / length(xs))
Reveal: stdout
```
```input
4
8
15
16
23
42
```
```output
[4, 42, 18]
```

Most examples on this page use `Apply` to compute something small from the
whole value.

### Local bindings

A statement's block may also hold `Consider` lines. Each names a value that
the statement's expressions can use:

- **`Consider NAME Of …`** computes the value from the pipeline value arriving
  at the statement. What follows `Of` is an operation, a lambda, an indented
  sub-pipeline, or `Itself`.
- **`Consider NAME As …`** never sees the pipeline value. It names a constant,
  an expression, or a helper function.

A binding line is written indented under a statement, alongside its named
arguments:

```text
Cursed Technique: Filter
    Consider limit As 100
    Using: (n) -> n <= limit
```

It is in scope for every expression of that statement and for every statement
nested under it. Bindings are made in the order written, and each can use the
ones above it. `Consider`, `As` and `Of` are matched without regard to case.

There are two forms. `As` names the value of an expression or a lambda;
`Of` names something computed from the statement's input (its *current
value*).

`Of` is how a per-element lambda gets at something computed from the whole
list:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Integers
Cursed Technique: Filter
    Consider mean Of (xs) -> sum(xs) / length(xs)
    Using: (x) -> x > mean
Reveal: stdout
```
```input
1
2
3
10
```
```output
[10]
```

`Consider` always needs its keyword. An argument's name is fixed vocabulary
(`Mode:`, `Using:`) while a binding's name is yours, so keeping the two apart
means a misspelled `Usng:` is reported as a misspelled argument rather than
quietly becoming a binding nobody reads.

#### `Consider NAME As expression`

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Consider limit As 100
    Consider half As limit / 2
    Using: (n) -> n >= half and n <= limit
Reveal: stdout
```
```input
20
50
75
100
150
```
```output
[50, 75, 100]
```

An `As` expression cannot see the current value. A binding whose expression
is a plain constant is substituted into the lambdas that read it, so it costs
nothing at run time.

#### `Consider NAME As (params) -> body`: function bindings

When the value is a lambda, the binding is a function, called like a builtin.
It must take at least one parameter. Each call is expanded in place, with each
argument evaluated once. There are no function values in Domain, so a function
binding can only be called, never passed around or stored.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Consider dims As (l) -> split(l, "x")
    Consider side As (l, i) -> toint(item(dims(l), i))
    Consider paper As (a, b, c) -> 2 * a * b + 2 * b * c + 2 * c * a + min(a * b, min(b * c, c * a))
    Using: (l) -> paper(side(l, 0), side(l, 1), side(l, 2))
Maximum Technique: Sum
Reveal: stdout
```
```input
2x3x4
1x1x10
```
```output
101
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider f As (n) -> n * 2
    Using: (x) -> x + f
Reveal: stdout
```
```text
domain: prog.domain: 5:23: "f" is a function binding, so it has to be called: write f(…). Domain has no function values, which is why a bare name cannot stand for one
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider f As 2
    Using: (x) -> f(x)
Reveal: stdout
```
```text
domain: prog.domain: 5:20: "f" is a value, not a function, so it cannot be called
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider f As (n) -> n * 2
    Using: (x) -> f(x, 1)
Reveal: stdout
```
```text
domain: prog.domain: 5:20: f takes 1 argument(s), got 2
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider f As (n) -> n * 2
    Using: (x) -> f := 3
Reveal: stdout
```
```text
domain: prog.domain: 4:5: `f` is a function binding, so `f :=` has nothing to write to: a function is inlined at each call site rather than stored
```

#### `Consider NAME Of (x) -> body`

The lambda is applied to the statement's current value once, before the
statement runs:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider total Of (xs) -> sum(xs)
    Using: (n) -> n * 100 / total
Reveal: stdout
```
```input
10
30
60
```
```output
[10, 30, 60]
```

#### `Consider NAME Of Operation`

An operation phrase runs a one-stage pipeline on the current value. The
operation may have its own named arguments, indented under the binding:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Consider top Of Max
    Using: (n) -> n * 2 > top
Reveal: stdout
```
```input
3
9
5
10
```
```output
[9, 10]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Consider longest Of Max By
        Using: (w) -> length(w)
    Using: (w) -> if w = longest then w + " <" else w
Reveal: stdout
```
```input
nue
toad
divine dog
```
```output
[nue, toad, divine dog <]
```

#### `Consider NAME Of` with an indented pipeline

With nothing after `Of`, the indented lines below are a sub-pipeline run on the
current value:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Consider median Of
        Domain Expansion: Sort
        Cursed Technique: Apply
            Using: (xs) -> item(xs, length(xs) / 2)
    Using: (n) -> n > median
Reveal: stdout
```
```input
7
1
9
4
6
```
```output
[7, 9]
```

A `Consider` cannot be written directly inside another binding's
sub-pipeline; put it under a statement there.

#### `Consider NAME Of Itself`

Names the current value as it is:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Consider all Of Itself
    Using: (w) -> w + "/" + totext(length(all))
Reveal: stdout
```
```input
a
b
c
```
```output
[a/3, b/3, c/3]
```

`Of` needs a current value, so it is refused under the first statement:

```domain ignore
Cursed Energy: stdin
    Consider all Of Itself
Reveal: stdout
```
```text
domain: prog.domain: 2:5: `Consider all Of Itself` has no current value to name
```

#### Scope of a binding

A binding is visible in nested bodies, where an inner binding or a lambda
parameter with the same name hides it:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Map Each
    Consider cap As 3
    Shikigami: Ints
    Cursed Technique: Map Each
        Using: (n) -> min(n, cap)
    Maximum Technique: Sum
Reveal: stdout
```
```input
1
5

2
2
9
```
```output
[4, 7]
```

A binding must be written under a statement (or at the top of a Shikigami
body, see [Bindings in a Shikigami](#bindings-in-a-shikigami)), not on its own
at the top level:

```domain ignore
Consider limit As 3
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: a Consider binding belongs to a statement: indent it under the stage whose expressions use it (or, in a Shikigami, under the definition)
```

#### Updating a binding with `:=`

A binding made with `As` can be updated with `:=` from an expression of its
statement. The new value is kept for the next element the statement processes:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Consider n As 0
    Using: (l) -> totext(n := n + 1) + ". " + l
Reveal: stdout
```
```input
Itadori
Fushiguro
Kugisaki
```
```output
[1. Itadori, 2. Fushiguro, 3. Kugisaki]
```

The binding is set up afresh each time its statement runs. In the next
example the inner `Map Each` runs once for each block, so its counter starts
again at 0 for each block:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Map Each
    Shikigami: Lines
    Cursed Technique: Map Each
        Consider n As 0
        Using: (l) -> totext(n := n + 1) + l
Reveal: stdout
```
```input
a
b

c
d
e
```
```output
[[1a, 2b], [1c, 2d, 3e]]
```

The same holds in a loop: a binding under a statement in a loop body starts
again on every lap. Here `k` counts 1, 2 on each of the three laps, so each
element ends up `+1` or `+2` per lap. To carry a value from lap to lap, use a
global.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat 3
    Cursed Technique: Map Each
        Consider k As 0
        Using: (x) -> x + (k := k + 1)
Reveal: stdout
```
```input
0
0
```
```output
[3, 6]
```

A `:=` cannot change the type of the binding:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider t As 0
    Using: (x) -> t := "a"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 5:21: "t" holds Int, so := cannot write Text to it
```

#### Binding errors

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider a As 1
    Consider a As 2
    Using: (x) -> x + a
Reveal: stdout
```
```text
domain: prog.domain: 5:5: "a" is bound twice in the same block; a second Consider of the same name has nothing to shadow
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider length As 1
    Using: (x) -> x
Reveal: stdout
```
```text
domain: prog.domain: 4:5: "length" is an expression builtin and cannot be used as a binding name
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider then As 1
    Using: (x) -> x
Reveal: stdout
```
```text
domain: prog.domain: 4:14: "then" cannot be used as a binding name: it is an expression keyword
```

The names that cannot be bound are the expression keywords `as`,
`of`, `in`, `if`, `then`, `else`, `consider`, `and`, `or`, `ikke` and `also`,
and the names of builtin functions.

### Measured arguments

Many operations take a literal in their phrase — `Window 3`, `Chunk 4`,
`Select Top 3`, `Split Text by ","`. Any of these may instead be written as a
named argument holding a lambda over the **current value**, so the number or
separator is computed from the data rather than fixed in the program. This is
a *measured argument*.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Chunk
    Size: (xs) -> length(xs) / 2
Reveal: stdout
```
```input
1,2,3,4,5,6
```
```output
[[1, 2, 3], [4, 5, 6]]
```

Here the separator is chosen by looking at the text:

```domain run
Cursed Energy: stdin
Cursed Technique: Split
    By: (t) -> if indexof(t, ";") >= 0 then ";" else ","
Maximum Technique: Count
Reveal: stdout
```
```input
a;b;c
```
```output
3
```

The rules:

- The lambda receives the whole current value — plus one trailing parameter
  per enclosing `For` loop.
- It must return the type the literal would have had: `Int` for a count,
  `Text` for a separator, the cell type for a fill.
- It runs once each time the statement runs, before the operation does.

The arguments that can be measured are `Size:`, `Step:`, `Count:`, `Index:`,
`Times:`, `Low:`, `High:`, `By:`, `With:`, `Fill:`, `Default:`, `Mark:`,
`Seed:`, `Row:`, `Col:`, `Height:`, `Width:` and `Thickness:`.
[The primitive reference](ref-transforms.md#measured-arguments) lists which
operations take which.

**What cannot be measured.** An argument can be measured when it is *data*.
Three kinds are not, and must stay literal:

1. **Arguments that decide a type.** `Combinations k` fixes how many
   parameters the `Using:` lambda takes; a `Match Pattern` template fixes the
   output record's fields; a `Mode:` picks the result's shape. Types are
   settled before the program runs.
2. **Arguments read before there is a current value.** The input source and
   an `Inherited Technique:` target are needed before any data exists.
3. **Arguments that name part of the program.** `From:` names channels;
   `Channel`, `Part` and `Shikigami` name declarations.

Writing the same number both ways is an error:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Window 3
    Size: 2
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Window: Size: is written twice — once in the phrase and once as Size:; keep one
```

## Cursed Energy — input

`Cursed Energy: <target>` reads text and must be the first statement of the
program (only declarations — definitions, imports, `Innate Domain` and
`Cursed Object` globals — may stand above it). Its value is a single `Text`;
every line break and carriage return at the very end of the input is removed.

- `Cursed Energy: stdin` reads standard input (`stdin` is matched without
  regard to case).
- Any other target is a file name, resolved relative to the directory of the
  program file, not the directory you run it from.

```domain run
Cursed Energy: input.txt
Shikigami: Ints
Maximum Technique: Product
Reveal: stdout
```
```input
2
3
7
```
```output
42
```

(Here the `input` block is the contents of `input.txt`, in the program's
directory.)

If the named file does not exist, standard input is read instead, so a
program written for `input.txt` can also be fed through a pipe while the file
is absent. When the file is there, it wins and standard input is not read.

A source anywhere but first is an error:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Cursed Energy (Read Source) must be the first stage; it takes no input
```

## Reveal — output

`Reveal: stdout` prints the pipeline value followed by a line break, and passes
the value on unchanged. `Reveal: stderr` prints to standard error instead (so
in the next example the list `[1, 2]` went to standard error and only `3`
appears in the output). Any target other than `stderr` prints to standard
output.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Reveal: stderr
Maximum Technique: Sum
Reveal: stdout
```
```input
1
2
```
```output
3
```

`Reveal: stderr` is the way to look at a value in the middle of a pipeline
without changing what the program prints as its answer. And because `Reveal`
does not change the current value, the pipeline may continue after one.

A Reveal with no value before it is an error:

```domain ignore
Reveal: stdout
```
```text
domain: prog.domain: 1:1: Reveal has nothing to emit (empty pipeline)
```

How values print:

- Int: decimal digits. Float: the shortest decimal that reads back as the same
  number, with no trailing `.0` for whole values (`3.0` prints as `3`). Text:
  the text itself, with no quotes. Bool: `true` or `false`.
- List and tuple: `[a, b, c]`.
- Record: `{x: 1, y: b}`; a Lineage value prints its name in front:
  `Point{x: 1, y: 2}` (see [Lineage](#lineage--your-own-record-types)).
- Map: `{key: value, ...}`. Set: `{a, b, c}`. Both print in the order their
  entries were first added.
- Grid: one row per line, cells separated by single spaces.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> tuple(3, 2.5, t, 1 < 2, list(1, 2), {x: 1, y: "b"})
Reveal: stdout
Cursed Technique: Apply
    Using: (v) -> tomap(list(tuple("a", 1), tuple("b", 2)))
Reveal: stdout
Cursed Technique: Apply
    Using: (m) -> toset(list(3, 1, 2, 3))
Reveal: stdout
Cursed Technique: Apply
    Using: (s) -> 10 / 4
Reveal: stdout
Cursed Technique: Apply
    Using: (s) -> 10.0 / 4
Reveal: stdout
Cursed Technique: Apply
    Using: (s) -> 1.0 * 3
Reveal: stdout
```
```input
hi
```
```output
[3, 2.5, hi, true, [1, 2], {x: 1, y: b}]
{a: 1, b: 2}
{3, 1, 2}
2
2.5
3
```

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Reveal: stdout
```
```input
123
456
```
```output
1 2 3
4 5 6
```

Grids, Maps, Sets and the other types are described in full in
[data-model.md](data-model.md).

## Innate Domain — the program's scope

`Innate Domain: <name>` declares what kind of program the file is, which
decides the vocabulary of operations it resolves against. This build has one,
`Advent of Code`, which is also the default, so the line changes nothing today.
The name is matched without regard to case; it takes no arguments and no body;
a program may have at most one; and it applies to the whole file wherever it
is written.

```domain run
Innate Domain: Advent of Code
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Min
Reveal: stdout
```
```input
8
3
5
```
```output
3
```

There are no aliases:

```domain ignore
Innate Domain: aoc
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: unknown Innate Domain "aoc"; the ones this build has are: Advent of Code
```

What a scope is, and why the line exists, is in [scopes.md](scopes.md).

## Lines in another language

A line consisting of a language name, behind `Domain Expansion:`, starts a
block of code in that language. Everything indented under it is captured
verbatim and is not read as Domain. The block runs as a separate process, with
the pipeline value written to its standard input and its standard output read
back as the next value. An optional `: InType -> OutType` after the language
name declares the types. The languages this build knows are Python, Go, rask,
cRust and Weave (matched without regard to case); [Foreign Block](ref-expansions.md#foreign-block--t---text-or-a-declared-in---out)
covers the details.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Python : List<Int> -> Int
    import sys
    print(max(int(x) for x in sys.stdin) * 2)
Reveal: stdout
```
```input
3
10
4
```
```output
20
```

The block's own source is exempt from Domain's rules on indentation,
comments and brackets. Each language, its type mapping and the toolchain it
needs are in
[Foreign Block](ref-expansions.md#foreign-block--t---text-or-a-declared-in---out).

## Expressions

Expressions appear in lambdas (`Using: (x) -> ...`), in `Consider` bindings,
in global declarations, and in the bodies of Domain Expansions. This section
covers the expression language itself; the builtin functions (`length`,
`item`, `split`, `toint`, …) are listed in [expressions.md](expressions.md) and
used here only as needed.

### Lambdas

A lambda is a parenthesised parameter list, `->`, and a body expression:

```text
(x) -> x * 2
(acc, n) -> acc + n
```

Which stage passes how many arguments is part of each operation's definition
(`Map Each` passes one element, `Fold` passes the accumulator and an element).
Parameter names are ordinary identifiers and may not repeat:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x, x) -> x
Reveal: stdout
```
```text
domain: prog.domain: 4:16: duplicate lambda parameter "x"
```

A lambda's parameters cannot be assigned to (`:=` is for [bindings](#updating-a-binding-with-) and
[globals](#cursed-object--globals)):

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x := x + 1
Reveal: stdout
```
```text
domain: prog.domain: 4:12: "x" is a lambda parameter, so `x :=` has nothing to write to. Name the updated value with `consider x as …`, or bind it with `Consider x As …` above the statement if the update has to outlive this element
```

#### Tuple patterns in parameters

A parameter may be written as a tuple pattern, which takes the argument apart.
Patterns have at least two fields, may nest, and may use `_` for a field that
is not needed:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> tuple(l, length(l))
Cursed Technique: Map Each
    Using: ((word, n)) -> word + "=" + totext(n)
Reveal: stdout
```
```input
ab
cde
```
```output
[ab=2, cde=3]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ps as split(l, " -> ") in tuple(tuple(toint(item(split(item(ps, 0), ","), 0)), toint(item(split(item(ps, 0), ","), 1))), item(ps, 1))
Cursed Technique: Map Each
    Using: (((x, y), _)) -> x * y
Reveal: stdout
```
```input
3,4 -> north
5,6 -> south
```
```output
[12, 30]
```

Patterns work for any parameter position, for example the accumulator of a
Fold. (`Seed:` here is a lambda because a named argument takes a single value;
a lambda seed receives the list being folded.)

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Fold
    Seed: (xs) -> tuple(0, 0)
    Using: ((evens, odds), n) -> if n % 2 = 0 then tuple(evens + n, odds) else tuple(evens, odds + n)
Reveal: stdout
```
```input
1
2
3
4
```
```output
[6, 4]
```

A pattern must bind at least one name, and the argument must be a tuple of
the right length:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: ((_, _)) -> 1
Reveal: stdout
```
```text
domain: prog.domain: 4:13: the pattern (_, _) binds no names; write a plain parameter instead
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: ((a, b)) -> a + b
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:13: the pattern (a, b) destructures a Tuple, but this parameter is Int
```

### Literals

| Literal | Type | Examples |
|---|---|---|
| whole number | `Int` (64-bit) | `0`, `42` |
| decimal | `Float` | `2.5`, `0.1` (digits on both sides of the point) |
| string | `Text` | `"abc"`, `"a\nb"` |
| record | record type | `{name: "Yuji", hp: 10}` |
| Lineage value | that Lineage | `Point{x: 1, y: 2}` (see [Lineage](#lineage--your-own-record-types)) |

A negative number is unary minus applied to a literal (`-3`).

A string is written on one line. Inside it, `\n` (newline), `\t` (tab),
`\r` (carriage return), `\\` (backslash), `\"` (double quote) and `\0` (the
zero byte) are escapes; any other backslash sequence is an error (see
[Operators from other languages](#operators-from-other-languages)). Text values print without quotes:

```domain run
# \t, \" and \\ inside strings
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (w) -> w + "\t\"" + w + "\" \\ done"
Reveal: stdout
```
```input
ab
cd
```
```output
[ab	"ab" \ done, cd	"cd" \ done]
```

There is no Boolean literal: `true` and `false` are not names in an
expression. A Bool comes from a comparison or a logical operator:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> tuple(n, n % 2 = 0)
Reveal: stdout
```
```input
7
8
```
```output
[[7, false], [8, true]]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x and x > 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:21: logical operator needs Bool operands, got Int and Bool
```

Lists, tuples, sets and maps have no literal syntax; they are built with
builtin functions such as `list(1, 2, 3)`, `tuple(a, b)`, `toset(xs)` and
`tomap(pairs)`. Braces always start a record:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> {1: x}
Reveal: stdout
```
```text
domain: prog.domain: 4:20: { starts a record literal, so it needs a field name: {name: value}. Braces are not (yet) map or set literals — write tomap(...) or toset(...) for those
```

### Operators

From loosest to tightest binding:

| Level | Operators | Notes |
|---|---|---|
| 1 | `:=` | assignment; right-associative |
| 2 | `or` | |
| 3 | `and` | |
| 4 | `ikke` | logical not (prefix) |
| 5 | `=` `<` `>` `<=` `>=` | comparison |
| 6 | `+` `-` | |
| 7 | `*` `/` `%` | |
| 8 | `-` | unary minus (prefix) |
| 9 | `f(...)`, `.field` | call, field access |

Binary operators at the same level group to the left: `10 - 3 - 2` is
`(10 - 3) - 2`. Parentheses group explicitly.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(1 + 2 * 3 - 4 / 2, 10 - 3 - 2, 2 * 3 % 4, -2 * 3)
Reveal: stdout
Cursed Technique: Apply
    Using: (xs) -> list(ikke 1 = 2 and 2 = 3, ikke (1 = 2 and 2 = 3), 1 = 1 or 1 = 2 and 1 = 3, 1 + 1 = 2)
Reveal: stdout
```
```input

```
```output
[5, 5, 2, -6]
[false, true, true, true]
```

The second line shows how `ikke` interacts with its neighbours: `ikke` binds
looser than comparison, so `ikke 1 = 2` is `ikke (1 = 2)`, but tighter than
`and`, so `ikke 1 = 2 and 2 = 3` is `(ikke (1 = 2)) and (2 = 3)`. `and` binds
tighter than `or`.

#### Arithmetic

`+`, `-`, `*` and `/` work on Int and Float. When one operand is a Float and
the other an Int, the computation is done in Float. Int division truncates
toward zero. `%` takes two Ints and is the floored remainder: the result has
the sign of the divisor, so with a positive divisor it is never negative
(`-7 % 2` is `1`), which is what wrap-around indexing wants.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(7 + 2, 7 - 2, 7 * 2, 7 / 2, 7 % 2, -7 / 2, -7 % 2, 7 % -2, 2 + 3 * 4, (2 + 3) * 4, -2 * -3)
Reveal: stdout
```
```input

```
```output
[9, 5, 14, 3, 1, -3, 1, -1, 14, 20, 6]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(7 / 2.0, 1.5 + 1, 0.1 + 0.2, 3.0 * 2, tofloat(trunc(7.9)), tofloat(3) / 4)
Reveal: stdout
```
```input

```
```output
[3.5, 2.5, 0.30000000000000004, 6, 7, 0.75]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x % 2.0
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:21: % needs Int operands, got Int and Float
```

Division or remainder by zero stops the program:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> 10 / (x - 1)
Reveal: stdout
```
```text
domain: 3:1: element 0: 4:22: division by zero (in Map Each)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x % (x - 1)
Reveal: stdout
```
```text
domain: 3:1: element 0: 4:21: mod by zero (in Map Each)
```

`+` on two Texts concatenates them. Text and a number do not mix; convert with
`totext` first.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (name) -> "Hello, " + name + "!"
Reveal: stdout
```
```input
Gojo
Yuji
```
```output
[Hello, Gojo!, Hello, Yuji!]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> "n=" + x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:24: arithmetic needs Int or Float operands, got Text and Int
```

#### Comparison

`=` compares any two values of the same type (and an Int with a Float by
value). `<`, `>`, `<=` and `>=` compare numbers, Texts (character by
character, so `"2" < "10"` is false), and tuples (field by field, left to
right). Lineage values compare only if the Lineage declares `Order By`
(see [Lineage](#lineage--your-own-record-types)).

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(3 = 3, 3 = 3.0, 2 < 10, "2" < "10", "abc" <= "abd", tuple(1, 9) < tuple(2, 0), list(1, 2) = list(1, 2))
Reveal: stdout
```
```input

```
```output
[true, true, true, false, true, true, true]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x < "a"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:21: cannot compare Int < Text (different types)
```

#### Logic

`and`, `or` and `ikke` take Bools. `and` and `or` evaluate their right side
only when needed, so the right side can rely on what the left side checked:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n > 0 and ikke n % 2 = 0 or n = -4
Reveal: stdout
```
```input
1
2
3
-4
-5
```
```output
[1, 3, -4]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (x) -> x = 0 or 100 / x > 10
Reveal: stdout
```
```input
5
0
20
```
```output
[5, 0]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> ikke x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:19: ikke needs a Bool operand, got Int
```

### Conditionals: `if ... then ... else ...`

`if c then a else b` requires a Bool condition and arms of the same type. The
`else` is required. Only the chosen arm is evaluated.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> if n % 15 = 0 then "FizzBuzz" else if n % 3 = 0 then "Fizz" else if n % 5 = 0 then "Buzz" else totext(n)
Maximum Technique: Join with " "
Reveal: stdout
```
```input
9
10
14
15
```
```output
Fizz Buzz 14 FizzBuzz
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> if n = 0 then 0 else 100 / n
Reveal: stdout
```
```input
5
0
20
```
```output
[20, 0, 5]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> if x > 1 then x else "small"
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:19: if arms must have the same type, got Int and Text
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> if x then 1 else 2
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:19: if condition must be Bool, got Int
```

### Local names: `consider ... as ... in ...`

`consider NAME as VALUE in BODY` evaluates `VALUE` once, names it, and
evaluates `BODY` with the name in scope. The body extends as far right as
possible, so several `consider`s chain:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ps as split(l, "-") in consider lo as toint(item(ps, 0)) in consider hi as toint(item(ps, 1)) in hi - lo + 1
Maximum Technique: Sum
Reveal: stdout
```
```input
2-4
6-8
10-10
```
```output
7
```

The words `as`, `in`, `if`, `then`, `else`, `consider` and `also` cannot be
the name:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> consider in as 1 in x
Reveal: stdout
```
```text
domain: prog.domain: 4:28: expected a name after "consider", got the keyword "in"
```

`if`, `then`, `else`, `consider`, `as`, `in`, `also`, `and`, `or` and `ikke`
are keywords only in lower case and only in expressions.

(The statement-level `Consider NAME As ...`, with capitals, is a different
construct: a binding attached to a stage, covered in [Local bindings](#local-bindings).)

### Records and field access

A record literal is `{field: value, ...}`. It needs at least one field, field
names may not repeat, and there is no trailing comma. `.field` reads a field.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ws as split(l, " ") in {name: item(ws, 0), age: toint(item(ws, 1))}
Cursed Technique: Filter
    Using: (p) -> p.age >= 18
Cursed Technique: Map Each
    Using: (p) -> p.name
Reveal: stdout
```
```input
Megumi 15
Nanami 28
Gojo 28
```
```output
[Nanami, Gojo]
```

`with(record, "field", value)` returns a copy with one field replaced (the
field's type must stay the same):

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> {name: t, hp: 10}
Cursed Technique: Apply
    Using: (r) -> with(r, "hp", r.hp - 3)
Reveal: stdout
```
```input
Todo
```
```output
{name: Todo, hp: 7}
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> {}
Reveal: stdout
```
```text
domain: prog.domain: 4:20: an empty record has no fields; write at least one, e.g. {n: 0}
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> {x, 1}
Reveal: stdout
```
```text
domain: prog.domain: 4:21: record field "x" needs a colon before its value: {x: value}
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> {a: x, a: 1}
Reveal: stdout
```
```text
domain: prog.domain: 4:29: record has a duplicate field "a"; it was already given at 4:20
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> {a: x, b: 1,}
Reveal: stdout
```
```text
domain: prog.domain: 4:31: a record literal has no trailing comma; remove it or add another field
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> {a: x}.b
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:25: record {a:Int} has no field "b"
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x.a
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:20: field access .a on non-record type Int
```

### Tuples

`tuple(a, b, ...)` builds a tuple of two or more values, which may have
different types. `item(t, i)` reads field `i` (from 0). Tuples print like
lists, `[a, b]`. Tuple patterns in lambda parameters (above) are usually
easier to read than `item`.

### Function calls

`name(arg, ...)` calls:

- a builtin function ([expressions.md](expressions.md));
- a function binding made with `Consider f As (a, b) -> ...` (see [Local bindings](#local-bindings));
- a user-defined Domain Expansion (see [Domain Expansion](#domain-expansion--your-own-functions));
- a Hereditary Technique, `Lineage.name(...)`, or an Innate Technique,
  `value.name(...)` (see [Lineage](#lineage--your-own-record-types)).

There are no function values: a lambda cannot be stored in a variable or passed
to a builtin. No builtin takes a function; to map or filter inside an
expression, give the stage an indented pipeline body (see
[Indented pipeline bodies](#indented-pipeline-bodies)). Calling an
unknown name is an error, with a suggestion when the name is a common spelling
from another language:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> len(x)
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:22: unknown function "len"; Domain spells it length
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> map(x)
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:22: unknown function "map"; no builtin takes a function. To map, filter or fold inside a lambda, write a pipeline body: Using: followed by an indented pipeline (docs/expressions.md, "Pipeline bodies")
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> squar(x)
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:24: unknown function "squar"; the builtins are listed in docs/expressions.md
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> item(x)
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:23: item takes 2 argument(s), got 1
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x + y
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:23: unknown identifier "y"
```

### Assignment: `:=` and `also`

`name := value` writes a new value to a stage binding or a global and yields
that value. It is covered with
[bindings](#updating-a-binding-with-) and [globals](#cursed-object--globals);
here is the shape:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider best As 0
    Using: (x) -> best := max(best, x)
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
[3, 3, 4, 4, 5]
```

The left side must be a name (or an Heirloom, [Lineage](#lineage--your-own-record-types)):

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> (x + 1) := 2
Reveal: stdout
```
```text
domain: prog.domain: 4:27: the left side of := must be a name, or an Heirloom like Point.made
```

`BODY also C1, C2, ...` evaluates `BODY`, then the clauses in order, and yields
the value of `BODY`. The body's value is taken before the clauses run, so a
clause that updates a name the body read does not change what the body
yielded. It is used to update state alongside computing a result:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider total As 0
    Using: (x) -> total + x also total := total + x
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

An `also` list may be written at the top of a lambda body, as the value of a
`Consider ... As` binding, or inside parentheses. Inside a call's argument
list it must be parenthesised, and a second `also` at the same level must be
nested with parentheses:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider t As 0
    Using: (x) -> max(t also t := x, 1)
Reveal: stdout
```
```text
domain: prog.domain: 5:25: an `also` list inside a call's arguments is ambiguous with the argument commas; parenthesize it: f((a also b), c)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider t As 0
    Using: (x) -> t also t := x also t := 1
Reveal: stdout
```
```text
domain: prog.domain: 5:33: this `also` list is already open; write `(a also b) also c` to nest one inside another
```

### Operators from other languages

The lexer recognises a few operators from other languages and says what to
write instead:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n == 3
Reveal: stdout
```
```text
domain: prog.domain: 4:21: "==" is not an operator in Domain; equality is a single "=": a = b
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n != 3
Reveal: stdout
```
```text
domain: prog.domain: 4:21: "!=" is not an operator in Domain; "not equal" is written ikke a = b
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n > 1 && n < 5
Reveal: stdout
```
```text
domain: prog.domain: 4:25: "&&" is not an operator in Domain; write "and": a and b
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> !(n = 3)
Reveal: stdout
```
```text
domain: prog.domain: 4:19: "!" is not an operator in Domain; "not" is written ikke: ikke a = b
```

Any other unknown character is reported as such:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> n ^ 2
Reveal: stdout
```
```text
domain: prog.domain: 4:21: unexpected character "^"
```

Inside strings, the escapes are `\n`, `\t`, `\r`, `\\`, `\"` and `\0`. Any
other is an error:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Filter
    Using: (l) -> l = "a\qb"
Reveal: stdout
```
```text
domain: prog.domain: 4:26: unknown escape sequence \q
```

## Types

Every value in a Domain program has a type, and every statement's input and
output types are worked out before the program runs. A type error anywhere
stops the program before it reads any input or prints anything.

### The types

| Type | Values |
|---|---|
| `Int` | 64-bit whole numbers |
| `Float` | 64-bit floating point numbers |
| `Text` | strings |
| `Bool` | `true` / `false` (produced by comparisons and logic; there is no literal) |
| `List<T>` | ordered lists of `T` |
| `Set<T>` | sets of `T`, kept in first-insertion order |
| `Map<K, V>` | maps from `K` to `V`, kept in first-insertion order |
| `Grid<T>` | rectangular grids of `T` |
| `Sparse<T>` | grids stored as only their filled cells |
| `Graph<K>` | graphs with nodes of type `K` |
| `(A, B, ...)` | tuples of two or more values of possibly different types |
| `{a: A, b: B}` | records with named fields |
| a Lineage name | values of a user-defined Lineage (see [Lineage](#lineage--your-own-record-types)) |
| `View` | a text picture (used by the visualiser; not comparable) |

Set elements, Map keys and Graph nodes must be *keyable*: Int, Text, or Lists,
Tuples and Records made of keyable values. Float is not keyable.

### Where types are written

Most of a program needs no written types: each stage's output type follows
from its input type and its arguments. Types are written in a few places:

- a Shikigami signature, `Shikigami "Name" : In -> Out`, and its parameters
  (see [Shikigami](#shikigami--user-defined-operations));
- a Domain Expansion's parameters and return type (see [Domain Expansion](#domain-expansion--your-own-functions));
- a Lineage's Traits and its Techniques' parameters and return types
  (see [Lineage](#lineage--your-own-record-types));
- a foreign block's optional `: In -> Out` signature (see
  [Lines in another language](#lines-in-another-language)).

The written forms are the names above, with type arguments in angle brackets,
tuple types in parentheses, and record types in braces:

```domain run
Shikigami "Pairs Of" : Text -> List<(Text, Int)>
    Shikigami: Lines
    Cursed Technique: Map Each
        Using: (l) -> consider ws as split(l, " ") in tuple(item(ws, 0), toint(item(ws, 1)))

Domain Expansion "score" (p: (Text, Int), bonus: Int) : Int
    item(p, 1) * 10 + bonus

Lineage "Card":
    Trait name: Text
    Trait tags: Set<Text>
    Trait counts: Map<Text, Int>

Cursed Energy: stdin
Shikigami: Pairs Of
Cursed Technique: Map Each
    Using: (p) -> score(p, 1)
Reveal: stdout
```
```input
a 3
b 4
```
```output
[31, 41]
```

Record types are equal when they have the same field names with the same field
types, in any order:

```domain run
Domain Expansion "adult" (p: {age: Int, name: Text}) : Bool
    p.age >= 18

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ws as split(l, " ") in {name: item(ws, 0), age: toint(item(ws, 1))}
Cursed Technique: Filter
    Using: (p) -> adult(p)
Reveal: stdout
```
```input
Megumi 15
Nanami 28
```
```output
[{name: Nanami, age: 28}]
```

A lambda type, `(A, B) -> R`, may be written only as the type of a Shikigami
parameter (see [Parameters](#parameters)):

```domain ignore
Domain Expansion "twice" (f: (Int) -> Int, x: Int) : Int
    x

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:30: a lambda type is only valid as a Shikigami parameter, not as a pipeline type
```

Errors in written types:

```domain ignore
Domain Expansion "half" (n: Integer) : Int
    n / 2

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> half(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:29: unknown type "Integer"; write one of Int, Float, Text, Bool, List<T>, Set<T>, Grid<T>, Sparse<T>, Graph<K>, Map<K,V>, (A, B), {a: Int}
```

```domain ignore
Domain Expansion "lead" (xs: List<Int, Int>) : Int
    item(xs, 0)

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:30: List takes 1 type argument(s), got 2
```

```domain ignore
Domain Expansion "lead" (xs: Int<Text>) : Int
    xs

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:30: Int takes no type arguments
```

```domain ignore
Domain Expansion "hasit" (s: Set<Float>, x: Float) : Bool
    contains(s, x)

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:30: Set elements must be keyable (Int, Text, or Lists/Tuples/Records of them), got Float
```

```domain ignore
Domain Expansion "unit" (x: ()) : Int
    1

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:31: empty type ()
```

### Checking

Checking happens statement by statement. Each operation states what input type
it accepts, and each lambda's body is typed with its parameters' types:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Maximum Technique: Sum
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Sum expects input of type List<Int>, but the pipeline produced List<Text>
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Filter predicate must return Bool, got Int
```

Because the whole program is checked first, the `Reveal` on line 2 of the next
program prints nothing: the error on line 4 is found before anything runs.

```domain ignore
Cursed Energy: stdin
Reveal: stdout
Shikigami: Ints
Maximum Technique: Join with ","
Reveal: stdout
```
```text
domain: prog.domain: 4:1: Join expects input of type List<Text>, but the pipeline produced List<Int>
```

Expression rules (see [Expressions](#expressions)) in brief:

- `+ - * /` take Int or Float; mixing the two gives Float. `+` also joins two
  Texts. `%` takes Ints.
- `=` compares two values of the same type, or an Int with a Float.
  `< > <= >=` compare numbers, Texts, tuples, and Lineages with `Order By`.
- `and`, `or`, `ikke` and `if` conditions take Bool; both `if` arms have the
  same type.
- Field access needs a record (or Lineage) with that field.
- A `:=` cannot change the type of what it writes to.

The one implicit conversion is Int to Float inside arithmetic and comparison.
Nowhere else is an Int accepted as a Float: not in a list, and not as an
argument to a Domain Expansion.

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> list(n, 2.5)
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:23: list elements must share one type, got Int and Float
```

```domain ignore
Domain Expansion "half" (x: Float) : Float
    x / 2

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> half(n)
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Map Each: 7:23: half argument 1 (x) must be Float, got Int
```

Two record types with different fields are different types, even when one
has every field the other needs:

```domain ignore
Domain Expansion "adult" (p: {age: Int}) : Bool
    p.age >= 18

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> {name: l, age: 20}
Cursed Technique: Filter
    Using: (p) -> adult(p)
Reveal: stdout
```
```text
domain: prog.domain: 8:1: Filter: 9:24: adult argument 1 (p) must be {age:Int}, got {name:Text, age:Int}
```

### How types are printed in messages

Messages print types as they are written: `List<Int>`, `Map<Text, Int>`,
`(Int, Text)`; records without spaces after the colons, `{name:Text, age:Int}`;
and Lineages by name.

## Channels — multi-section inputs

```text
Channel "name":
    <statements>
```

A Channel branches from the current value: its indented statements run on the
current value, and the result is stored under the Channel's name. The Channel
statement itself passes the current value through unchanged, so a second
Channel below it branches from the same value.

That makes channels the tool for an input with more than one section: split
it, give each section its own channel, and join the results.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"

Channel "rules":
    Cursed Technique: Take Item 0
    Cursed Technique: Split Text by "\n"
    Maximum Technique: Count

Channel "pages":
    Cursed Technique: Take Item 1
    Cursed Technique: Split Text by "\n"
    Maximum Technique: Count

Maximum Technique: Combine
    From: rules, pages
    Using: (r, p) -> r * 100 + p
Reveal: stdout
```
```input
a
b
c

x
y
```
```output
302
```

A stored Channel is read by one of four operations with a `From:` argument:

| Operation | `From:` | Result |
|---|---|---|
| `Maximum Technique: Combine` + `Using:` | one or more Channels | the lambda applied to the Channels' values, one parameter per Channel |
| `Maximum Technique: Difference` | two Channels holding Sets or Lists | the Set of elements of the first that are not in the second |
| `Maximum Technique: Fold` + `Using:` | one Channel holding a List | a fold over that List, starting from the current value |
| `Maximum Technique: Zip` | two Channels holding Lists | a List of pairs, as long as the shorter List |
| `Maximum Technique: Zip` + `Using:` | two Channels holding Lists | the two-parameter lambda applied to each pair |

Channels are also the source of a `For x in name` loop (see [For](#for)).

`Difference`, `Fold` with `From:`, and `Zip`, in turn:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "invited":
    Cursed Technique: Take Item 0
    Shikigami: Lines
Channel "arrived":
    Cursed Technique: Take Item 1
    Shikigami: Lines
Maximum Technique: Difference
    From: invited, arrived
Reveal: stdout
```
```input
Gojo
Geto
Shoko
Utahime

Shoko
Gojo
```
```output
{Geto, Utahime}
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "moves":
    Cursed Technique: Take Item 1
    Shikigami: Ints
Cursed Technique: Take Item 0
Shikigami: Ints
Maximum Technique: Fold
    From: moves
    Using: (pos, step) -> list(item(pos, 0) + step, item(pos, 1) * step)
Reveal: stdout
```
```input
0
1

3
-2
5
```
```output
[6, -30]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "left":
    Cursed Technique: Take Item 0
    Shikigami: Ints
    Domain Expansion: Sort
Channel "right":
    Cursed Technique: Take Item 1
    Shikigami: Ints
    Domain Expansion: Sort
Maximum Technique: Zip
    From: left, right
Reveal: stdout
Maximum Technique: Zip
    From: left, right
    Using: (a, b) -> abs(a - b)
Maximum Technique: Sum
Reveal: stdout
```
```input
3
4
2
1
3
3

4
3
5
3
9
3
```
```output
[[1, 3], [2, 3], [3, 3], [3, 4], [3, 5], [4, 9]]
11
```

A `From:` consumer may stand inside a Part:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
    Maximum Technique: Sum
Part "p":
    Maximum Technique: Combine
        From: a
        Using: (a) -> a * 10
    Reveal: stdout
```
```input
1
2
```
```output
Part p: 30
```

**A channel may read the channels declared above it**, so a value derived from
other channels can be named once instead of recomputed wherever it is needed:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"

Channel "nums":
    Channeled Energy: Convert To Integers

Channel "total":
    Maximum Technique: Combine
        From: nums
        Using: (ns) -> sum(ns)

Maximum Technique: Combine
    From: nums, total
    Using: (ns, t) -> t / length(ns)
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

A loop body may read a channel too: a `For x in name` loop walks one, and a
statement in the body may take one with `From:` ([below](#loops-and-channels)).
A Shikigami body and a `Using:` sub-pipeline may not read channels.

#### Rules for Channels

- Channels are defined only at the top level of the program: not inside a
  Part, a loop, a Switch arm, a Shikigami, a body, or another Channel.
- Each name is defined once, above every statement that reads it.
- A Channel's body cannot read or write globals (see [Cursed Object](#cursed-object--globals)).

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
    Maximum Technique: Sum
Channel "a":
    Maximum Technique: Count
Reveal: stdout
```
```text
domain: prog.domain: 5:1: channel "a" is already defined
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
    Maximum Technique: Sum
Maximum Technique: Combine
    From: a, b
    Using: (a, b) -> a + b
Reveal: stdout
```
```text
domain: prog.domain: 5:1: unknown channel "b" in From:
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
Reveal: stdout
```
```text
domain: prog.domain: 4:1: Channel "a" must be followed by an indented sub-pipeline
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Part "1":
    Channel "a":
        Maximum Technique: Sum
    Reveal: stdout
```
```text
domain: prog.domain: 4:5: Channels cannot be defined inside a Part; define them above the Parts and consume them with From:
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
    Channel "b":
        Maximum Technique: Sum
    Maximum Technique: Count
Reveal: stdout
```
```text
domain: prog.domain: 4:5: Channels cannot be nested inside a Channel body
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Channel "b":
        Cursed Technique: Apply
            Using: (x) -> x
    Cursed Technique: Apply
        Using: (x) -> x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: in the body: 4:5: Channels cannot be nested inside a Shikigami or Using: body
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
    Maximum Technique: Sum
Maximum Technique: Max
    From: a
Reveal: stdout
```
```text
domain: prog.domain: 5:1: From: is only supported by Combine, Difference, Fold, and Zip
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
    Maximum Technique: Sum
Channel "b":
    Maximum Technique: Count
Maximum Technique: Combine
    From: a, b
    Using: (a) -> a
Reveal: stdout
```
```text
domain: prog.domain: 7:1: Combine lambda takes 1 parameter(s) but From: names 2 channel(s) (plus 0 ambient)
```

## Part — two answers from one parse

An Advent of Code day asks two questions about the same input. A
`Part "label":` statement runs an indented sub-pipeline **on the current
value** and labels whatever that sub-pipeline prints — so everything above the
Parts runs once and feeds both.

```domain run
Cursed Energy: input.txt
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Split Each by "\n"
Channeled Energy: Convert Each List to Integers
Maximum Technique: Sum Each Group

Part "1":
    Maximum Technique: Max
    Reveal: stdout

Part "2":
    Domain Expansion: Quicksort, Descending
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
Part 1: 24000
Part 2: 45000
```

**A Part does not change the current value.** Like a
[Channel](#channels--multi-section-inputs), it branches off and leaves the
main pipeline as it was. Each Part therefore starts from the same value, and
nothing one Part does is visible to the next — or to a `Reveal` after them:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers

Part "sorted":
    Domain Expansion: Sort
    Reveal: stdout

Part "first":
    Cursed Technique: Take Item 0
    Reveal: stdout

Reveal: stdout
```
```input
3,1,2
```
```output
Part sorted: [1, 2, 3]
Part first: 3
[3, 1, 2]
```

**A Part prints only what its body `Reveal`s.** There is no implicit print. A
Part that never reveals anything is pointless, and the linter warns about it.

**The label** is free text, not just a number — `Part "totals":` is fine. Every
`Reveal` in the body prints its value after `Part <label>: `. A value that
spans several lines, a Grid for instance, starts on the line *after* the
label, so it stays aligned:

```domain run
Cursed Energy: stdin
Shikigami: Digit Grid
Part "grid":
    Reveal: stdout
Part "total":
    Reveal: stdout
    Cursed Technique: Apply
        Using: (g) -> 0
    Reveal: stdout
```
```input
12
34
```
```output
Part grid:
1 2
3 4
Part total:
1 2
3 4
Part total: 0
```

**Globals are restored when a Part ends.** Each Part starts from the same
value *and* the same globals, and nothing a Part writes is visible after it:

```domain run
Cursed Object: seen As 0
Cursed Energy: stdin
Shikigami: Ints
Part "a":
    Cursed Tool: seen Of (xs) -> length(xs)
    Cursed Technique: Apply
        Using: (xs) -> seen
    Reveal: stdout
Part "b":
    Cursed Technique: Apply
        Using: (xs) -> seen
    Reveal: stdout
Cursed Technique: Apply
    Using: (xs) -> seen
Reveal: stdout
```
```input
5
6
7
```
```output
Part a: 3
Part b: 0
0
```

#### Rules for Parts

- Parts are written only at the top level, after at least one statement.
- The label is a quoted string; labels are unique.
- A Part may read Channels defined above it, but may not define Channels.

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Part 1:
    Reveal: stdout
```
```text
domain: prog.domain: 3:1: a Part takes a quoted label, e.g. `Part "1":`, not 1
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Part "1":
    Reveal: stdout
Part "1":
    Reveal: stdout
```
```text
domain: prog.domain: 5:1: Part "1" is already defined
```

```domain ignore
Part "1":
    Reveal: stdout
```
```text
domain: prog.domain: 1:1: Part "1" has no upstream value to branch from
```

```domain ignore
Cursed Energy: stdin
Part "1":
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Part "1" must be followed by an indented sub-pipeline
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Part "1":
        Reveal: stdout
    Cursed Technique: Apply
        Using: (x) -> x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: in the body: 4:5: Part blocks are only allowed at the top level
```

## Shikigami — user-defined operations

A Shikigami gives a name to a sequence of statements, so it can be used like a
built-in operation. Define it with the name in quotes, an optional parameter
list, and an indented body; call it with `Shikigami: Name`, passing any
parameters as named arguments.

```domain run
Shikigami "Top K Sum" (k: Int) : List<Int> -> Int
    Domain Expansion: Quicksort, Descending
    Maximum Technique: Select Top k, Sum

Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Shikigami: Top K Sum
    k: 2
Reveal: stdout
```
```input
5,1,9,3
```
```output
14
```

A definition is a declaration, not a step, so it may sit above or below the
pipeline that uses it. One definition can be called any number of times, with
different arguments each time:

```domain run
Shikigami "Top K Sum" (k: Int) : List<Int> -> Int
    Domain Expansion: Quicksort, Descending
    Maximum Technique: Select Top k, Sum

Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers

Part "one":
    Shikigami: Top K Sum
        k: 1
    Reveal: stdout

Part "three":
    Shikigami: Top K Sum
        k: 3
    Reveal: stdout
```
```input
5,1,9,3
```
```output
Part one: 9
Part three: 17
```

The `Shikigami:` keyword on a call is optional like any other, so a call can
be written as just the name:

```domain ignore
Shikigami: Top K Sum        Top K Sum
    k: 3                        k: 3
```

**A call is replaced by the definition's body** before the program is
optimized or run. So a Shikigami costs nothing, and the optimizer sees
straight through it — `Top K Sum` above is rewritten into a quickselect
exactly as if its two statements had been written in place.

### Parameters

A parameter is a value written at the call site. It is either a simple value
or a lambda:

| Declared | Passed as | Where the body can use it |
|---|---|---|
| `k: Int` | `k: 3` | in operation phrases (`Select Top k`) and in lambdas |
| `s: Text` | `s: "note"` | in operation phrases and in lambdas |
| `f: Float` | `f: 1.5` | in lambdas only; an Int argument is widened |
| `b: Bool` | `b: true` | in lambdas only; written as bare `true` / `false` |
| `p: (Int) -> Bool` | `p: (x) -> x > 100` | wherever a lambda is expected |

An `Int` or `Text` parameter named in an operation phrase becomes that
phrase's number or string (`Split Each by sep` with `sep: ";"` is
`Split Each by ";"`):

```domain run
Shikigami "Fields" (sep: Text, n: Int) : Text -> List<List<Text>>
    Cursed Technique: Split Text by "\n"
    Cursed Technique: Split Each by sep
    Cursed Technique: Map Each
        Using: (fs) -> take(fs, n)

Cursed Energy: stdin
Shikigami: Fields
    sep: ";"
    n: 2
Reveal: stdout
```
```input
a;b;c
d;e;f
```
```output
[[a, b], [d, e]]
```

A simple parameter is substituted into the body wherever its name appears:

```domain run
Shikigami "Over" (limit: Int) : List<Int> -> Int
    Cursed Technique: Filter
        Using: (x) -> x > limit
    Maximum Technique: Count

Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Shikigami: Over
    limit: 4
Reveal: stdout
```
```input
1,5,2,9
```
```output
2
```

A lambda parameter lets the caller supply part of the operation — here, the
test to count by:

```domain run
Shikigami "Count Where" (p: (Int) -> Bool) : List<Int> -> Int
    Maximum Technique: Count Matching
        Using: p

Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Shikigami: Count Where
    p: (x) -> mod(x, 2) = 0
Reveal: stdout
```
```input
1,2,3,4
```
```output
2
```

The lambda is checked against its declared type at the call, so the wrong
number of parameters or the wrong result type is reported there. A lambda
parameter may be used in more than one place in the body.

A lambda parameter is also how a
[measured argument](#measured-arguments) is passed in. Declare the parameter
as a function and hand it to the argument:

```domain
Shikigami "Sized Windows" (size: (List<Int>) -> Int)
    Cursed Technique: Window
        Size: size
```

(Declaring it `size: Int` and passing a lambda is an error: a simple parameter
is substituted as a literal value.)

**Lists, grids and other composite values cannot be parameters**, because
there is no way to write one at a call site. They reach a Shikigami the way
they reach any operation: as the current value.

A `Bool` parameter is given as bare `true` or `false`:

```domain run
Shikigami "Ordered" (down: Bool) : List<Int> -> List<Int>
    Domain Expansion: Sort
    Cursed Technique: Apply
        Using: (xs) -> if down then reverse(xs) else xs

Cursed Energy: stdin
Shikigami: Ints
Ordered
    down: true
Reveal: stdout
```
```input
3
1
2
```
```output
[3, 2, 1]
```

### Declared signatures

`: In -> Out` after the parameter list states what type the Shikigami takes
from the pipeline and what type it leaves there. It is optional. When written,
it is checked at both ends:

- the **input** against the pipeline's type at each call, so calling it on the
  wrong thing is reported at the call — `Shikigami "Top K Sum" expects input
  of type List<Int>, but the pipeline produced Text` — rather than somewhere
  inside the body;
- the **output** against what the body actually produces.

```domain run
Shikigami "Top Two" : List<Int> -> Int
    Domain Expansion: Quicksort, Descending
    Maximum Technique: Select Top 2, Sum

Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Shikigami: Top Two
Reveal: stdout
```
```input
5,1,9,3
```
```output
14
```

**Writing types.** `Int`, `Float`, `Text`, `Bool`, `List<T>`, `Set<T>`,
`Grid<T>`, `Sparse<T>`, `Map<K,V>`, tuples as `(A, B)`, and records as
`{a: Int, b: Text}`. This is the same spelling type errors use. The order of a
record's fields does not matter: `{b: Text, a: Int}` matches
`{a: Int, b: Text}`. The outermost `->` separates input from output, so
`: (Int, Int) -> Int` takes a tuple and returns an `Int`.

**A signature names exact types** — there are no type variables. To write an
operation that works on more than one type, leave the signature off:

```domain run
Shikigami "Second"
    Cursed Technique: Take Item 1

Cursed Energy: stdin
Cursed Technique: Split Text by ","
Shikigami: Second
Reveal: stdout
```
```input
a,b,c
```
```output
b
```

A signature that does not match is reported at the call, or at the
definition when the body produces something else:

```domain ignore
Shikigami "Total" : List<Int> -> Int
    Maximum Technique: Sum

Cursed Energy: stdin
Shikigami: Lines
Shikigami: Total
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Shikigami "Total" expects input of type List<Int>, but the pipeline produced List<Text>
```

```domain ignore
Shikigami "Total" : List<Int> -> Text
    Maximum Technique: Sum

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Total
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Shikigami "Total" declares it produces Text (defined at 1:1), but its body produces Int
```

### Bindings in a Shikigami

`Consider` lines written at the top of the body, before its first statement,
are in scope for the whole body:

```domain run
Shikigami "Spread" : List<Int> -> List<Int>
    Consider lo Of Min
    Consider hi Of Max
    Cursed Technique: Map Each
        Using: (x) -> (x - lo) * 100 / (hi - lo)

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Spread
Reveal: stdout
```
```input
10
15
20
30
```
```output
[0, 25, 50, 100]
```

### Globals in a Shikigami

A Shikigami defined in the program's own file reads and writes globals like
any other statement. One that comes from the prelude or a library cannot,
because it was written without knowledge of the program's names (see below).

```domain run
Cursed Object: bonus As 100
Shikigami "Plus Bonus" : List<Int> -> List<Int>
    Cursed Technique: Map Each
        Using: (x) -> x + bonus

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Plus Bonus
Reveal: stdout
```
```input
1
2
```
```output
[101, 102]
```

A `Cursed Object` inside a Shikigami body is re-declared on every call; see
[A declaration inside a loop runs every lap](#a-declaration-inside-a-loop-runs-every-lap).

### Naming: a Shikigami may not be named after a built-in

A call is just the name, so a Shikigami called `Sum` would leave no way to
write the built-in `Sum`. These names are refused:

- an operation's name, or any phrase that the operation would accept (`Sum`,
  `Convert To Grid`, `Quicksort`, `Sort By`, and `Cut`, which is how
  `Minimum Cut` can be written)
- a themed keyword (`Cursed Technique`, `Reveal`)
- an [expression builtin](expressions.md) (`length`, `gcd`, `sum`, `pick`),
  compared without regard to case
- a loop kind (`Repeat`), a vow shape (`All Values`), `stdout`, or `stdin`

Only names that *are* a built-in are reserved, not every name that contains
one: `Scaled Sum`, `Sort Text` and `Top K Sum` are all fine. The check happens
at the definition, so a clash is reported there — in a library too:

```domain ignore
Shikigami "Sum" : List<Int> -> Int
    Maximum Technique: Count

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: Shikigami "Sum" is named after the built-in operation "Sum" (Maximum Technique); the themed keyword is optional, so a call to it would be indistinguishable from the built-in — pick another name
```

### Recursion is refused

A Shikigami cannot call itself, directly or through another. A call is
replaced by the body, and a recursive definition would never finish expanding.
The error names the cycle:

```domain ignore
Shikigami "Again" : List<Int> -> List<Int>
    Shikigami: Again

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Again
Reveal: stdout
```
```text
domain: prog.domain: 6:1: in Shikigami "Again" (body at 2:5): Shikigami "Again" is recursive (Again -> Again): a Shikigami is inlined at its call site, so it has no finite expansion — use `Domain Expansion: Explore` for a search over states
```

Shikigami that call other Shikigami without a cycle are fine, to any depth.

For problems that seem to need recursion, there are two tools. For a search
over states — reachability, fewest moves, counting arrangements — use
[`Domain Expansion: Explore`](ref-expansions.md), which searches a space of
states and stops when it has seen them all. For recursion over values, write a
[Domain Expansion](#domain-expansion--your-own-functions), which may call
itself and is memoized.

### Shikigami errors

```domain ignore
Cursed Energy: stdin
Shikigami: Integers
Reveal: stdout
```
```text
domain: prog.domain: 2:1: unknown Shikigami "Integers"
```

```domain ignore
Cursed Energy: stdin
Shikigami:
Reveal: stdout
```
```text
domain: prog.domain: 2:1: Shikigami call needs a name, e.g. Shikigami: Top K Sum
```

```domain ignore
Shikigami "Scale" (f: Int)
    Cursed Technique: Map Each
        Using: (x) -> x * f

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Scale
Reveal: stdout
```
```text
domain: prog.domain: 7:1: Shikigami "Scale" requires Int parameter "f"
```

A value of the wrong type is reported the same way as a missing one:

```domain ignore
Shikigami "Scale" (f: Int)
    Cursed Technique: Map Each
        Using: (x) -> x * f

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Scale
    f: "two"
Reveal: stdout
```
```text
domain: prog.domain: 7:1: Shikigami "Scale" requires Int parameter "f"
```

```domain ignore
Shikigami "Scale" (f: Int)
    Cursed Technique: Map Each
        Using: (x) -> x * f

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Scale
    f: (xs) -> 2
Reveal: stdout
```
```text
domain: prog.domain: 7:1: Shikigami "Scale": parameter "f" is declared Int but was given a lambda — to pass a measured argument through a Shikigami, declare the parameter as a lambda type (e.g. f: (List<Int>) -> Int) and hand it to the measured slot in the body
```

```domain ignore
Shikigami "Count If" (keep: (Int) -> Bool) : List<Int> -> Int
    Cursed Technique: Filter
        Using: keep
    Maximum Technique: Count

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Count If
    keep: (a, b) -> a > b
Reveal: stdout
```
```text
domain: prog.domain: 8:1: Shikigami "Count If": parameter "keep" is declared (Int) -> Bool, so its lambda takes 1 argument(s), got 2
```

```domain ignore
Shikigami "Count If" (keep: (Int) -> Bool) : List<Int> -> Int
    Cursed Technique: Filter
        Using: keep
    Maximum Technique: Count

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Count If
    keep: (a) -> a + 1
Reveal: stdout
```
```text
domain: prog.domain: 8:1: Shikigami "Count If": parameter "keep" is declared (Int) -> Bool, but its lambda returns Int
```

```domain ignore
Shikigami "Ordered" (down: Bool) : List<Int> -> List<Int>
    Domain Expansion: Sort

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Ordered
    down: yes
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Shikigami "Ordered": Bool parameter "down" takes true or false, got "yes"
```

```domain ignore
Shikigami "Holder" (xs: List<Int>) : List<Int> -> List<Int>
    Domain Expansion: Sort

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Holder
    xs: 1
Reveal: stdout
```
```text
domain: prog.domain: 1:21: Shikigami "Holder": parameter "xs" cannot have type List<Int> — a parameter is a value written at the call site, so it must be Int, Text, Float, Bool, or a lambda type like (Int) -> Bool
```

A parameter is replaced by its value, so it cannot be assigned to:

```domain ignore
Shikigami "Bump" (n: Int)
    Cursed Technique: Map Each
        Using: (x) -> n := x

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Bump
    n: 1
Reveal: stdout
```
```text
domain: prog.domain: 7:1: Shikigami "Bump" writes to its parameter "n" with `:=`, which it cannot: a parameter is substituted into the body at each call site, so there is nothing to write to. Bind it with `Consider nState As n` at the top of the body and update that instead
```

### Inherited Technique — importing a library

`Inherited Technique: <library>` loads a file of definitions — Shikigami,
Domain Expansions and Lineages — so they can be used by name:

```domain ignore
Inherited Technique: aoc
Inherited Technique: grids/hex

Cursed Energy: input.txt
Shikigami: Lines
Shikigami: All Ints          # defined in aoc.domain
```

The library is named **without** its `.domain` extension, and
`Inherited Technique:` must be written with its keyword.

Here is a library in a `lib` directory beside the program, and the program
calling into it:

```domain run
Inherited Technique: lib/tally
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> triangle(n)
Reveal: stdout
Shikigami: Count Over
    limit: 10
Reveal: stdout
```
```lib lib/tally.domain
# A small library: definitions only.
Shikigami "Count Over" (limit: Int) : List<Int> -> Int
    Cursed Technique: Filter
        Using: (x) -> x > limit
    Maximum Technique: Count

Domain Expansion "triangle" (n: Int) : Int
    n * (n + 1) / 2

Shikigami "Plus Bonus" : List<Int> -> List<Int>
    Cursed Technique: Map Each
        Using: (x) -> x + bonus
```
```input
3
4
5
```
```output
[6, 10, 15]
1
```

**A library holds definitions and nothing else.** A pipeline statement in an
imported file is an error. A library may import other libraries.

**An import is a declaration, not a step.** It applies to the whole file
wherever it is written — by convention, at the top — as this program with its
import at the bottom shows:

```domain run
Cursed Energy: stdin
Shikigami: Doubled
Reveal: stdout

Inherited Technique: helpers
```
```lib helpers.domain
Shikigami "Doubled"
    Cursed Technique: Split Text by ","
    Channeled Energy: Convert To Integers
    Cursed Technique: Map Each
        Using: (n) -> n * 2
```
```input
1,2,3
```
```output
[2, 4, 6]
```

**Where libraries are looked for.** The first match wins:

1. the directory of the file doing the importing;
2. each directory in `$DOMAIN_PATH` (colon-separated);
3. `~/.config/domain/lib`.

A name with a slash (`grids/hex`) is looked up the same way under each of
those. A library's own imports are looked for from the library's directory.
An absolute path is used as given, and so is one starting with `./` or `../`
— which is then taken from the directory `domain` is run in, not from the
importing file's directory. If nothing is found, the error lists every place
searched.

**When two definitions share a name**, the nearer one wins:

```
prelude  <  imports, in the order written  <  the program's own definitions
```

So a later import's definition hides an earlier one's, and a library's own
definitions win over the ones it imported. A library reached by two routes is
loaded once. The
[naming rule](#naming-a-shikigami-may-not-be-named-after-a-built-in) applies
to imported definitions too.

The program's own definition of `Count Over` hides the library's:

```domain run
Inherited Technique: lib/tally
Shikigami "Count Over" (limit: Int) : List<Int> -> Int
    Cursed Technique: Filter
        Using: (x) -> x >= limit
    Maximum Technique: Count

Cursed Energy: stdin
Shikigami: Ints
Shikigami: Count Over
    limit: 4
Reveal: stdout
```
```lib lib/tally.domain
Shikigami "Count Over" (limit: Int) : List<Int> -> Int
    Cursed Technique: Filter
        Using: (x) -> x > limit
    Maximum Technique: Count
```
```input
3
4
5
```
```output
2
```

And a library's definition hides the prelude's. Here `lib/commas.domain`
defines an `Ints` that splits on commas instead of lines:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
Inherited Technique: lib/commas
```
```lib lib/commas.domain
Shikigami "Ints" : Text -> List<Int>
    Cursed Technique: Split Text by ","
    Channeled Energy: Convert To Integers
```
```input
1,2,3
```
```output
6
```

**Globals stay in the program.** A library's Shikigami and Domain Expansions
cannot see the importing program's globals: they were written without sight
of its names. `Plus Bonus` in `lib/tally` reads a name `bonus`; the program
declaring a global of that name does not give it one:

```domain ignore
Inherited Technique: lib/tally
Cursed Object: bonus As 100
Cursed Energy: stdin
Shikigami: Ints
Shikigami: Plus Bonus
Reveal: stdout
```
```text
domain: prog.domain: 5:1: in Shikigami "Plus Bonus" (tally.domain:12:27): "bonus" is a global and cannot be read inside a Shikigami defined outside this file — its definition was written without sight of this program's names, so it cannot depend on them. Pass the value in as a parameter, or move the work into a Shikigami defined in this file
```

(For a Domain Expansion the message is the same, and still says
"Shikigami".)

**Libraries are needed only when the program is built.** Imported definitions
are substituted into the program like local ones, so they are optimized the
same way, and a compiled binary never looks for the library again.

#### Import errors

```domain ignore
Inherited Technique: lib/missing
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: cannot find the library "lib/missing"; looked in:
    lib/missing.domain
    /root/.config/domain/lib/lib/missing.domain
```

```domain ignore
Inherited Technique: lib/prog
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: library prog.domain must contain only Shikigami, Domain Expansion and Lineage definitions (found a pipeline statement at 5:1)
```

(`lib/prog.domain` held a Shikigami followed by `Cursed Energy: stdin`.)

Imports may not form a cycle (here `lib/cyc_a.domain` imports `cyc_b`, which
imports `cyc_a`):

```domain ignore
Inherited Technique: lib/cyc_a
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: import cycle: cyc_a.domain → cyc_b.domain → cyc_a.domain
```

An import chain deeper than 32 files is refused.

### The prelude

The prelude is a small standard library of Shikigami, available in every
program with no import:

| Shikigami | What it does | Type |
|---|---|---|
| `Lines` | splits on `"\n"` | `Text -> List<Text>` |
| `Blocks` | splits on `"\n\n"`, then each block on `"\n"` | `Text -> List<List<Text>>` |
| `Ints` | splits on `"\n"` and converts to integers | `Text -> List<Int>` |
| `Digit Grid` | splits into lines, then characters, converts to integers, builds a grid | `Text -> Grid<Int>` |
| `Top K Sum` (k: Int) | sorts descending, takes the top k, sums them | `List<Int> -> Int` |

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
```
```input
1
2
3
```
```output
6
```

`Blocks` parses paragraph-separated input, and `Top K Sum` takes a parameter:

```domain run
Cursed Energy: stdin
Shikigami: Blocks
Channeled Energy: Convert Each List to Integers
Maximum Technique: Sum Each Group
Shikigami: Top K Sum
    k: 2
Reveal: stdout
```
```input
1
2

10

100
```
```output
110
```

Their definitions are ordinary Domain:

```domain
Shikigami "Lines" : Text -> List<Text>
    Cursed Technique: Split Text by "\n"

Shikigami "Blocks" : Text -> List<List<Text>>
    Cursed Technique: Split Text by "\n\n"
    Cursed Technique: Split Each by "\n"

Shikigami "Ints" : Text -> List<Int>
    Cursed Technique: Split Text by "\n"
    Channeled Energy: Convert List to Integers

Shikigami "Digit Grid" : Text -> Grid<Int>
    Cursed Technique: Split Text by "\n"
    Cursed Technique: Split Each by ""
    Channeled Energy: Convert Each List to Integers
    Channeled Energy: Convert To Grid

Shikigami "Top K Sum" (k: Int) : List<Int> -> Int
    Domain Expansion: Quicksort, Descending
    Maximum Technique: Select Top k, Sum
```

A definition of your own, or one from a library, with the same name replaces
the prelude's.

## Domain Expansion — your own functions

A Shikigami names a run of *stages*. A Domain Expansion definition names an
*expression*: a function with typed parameters and a typed result, called
from any lambda like a builtin, and free to call itself.

```domain run
Domain Expansion "paths" (r: Int, c: Int) : Int
    Consider edge As r = 0 or c = 0
    if edge then 1 else paths(r - 1, c) + paths(r, c - 1)

Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert List to Integers
Cursed Technique: Map Each
    Using: (n) -> paths(n, n)
Reveal: stdout
```
```input
2
16
```
```output
[6, 601080390]
```

### Definition

```text
Domain Expansion "name" (param: Type, ...) : ResultType
    <optional Consider lines>
    <one expression>
```

- The name is one word (letters, digits, `_`), because it is called like a
  builtin: `name(arg, ...)`.
- Parameters are `name: Type` with any type (see [Types](#types)). The list may be empty,
  `()`.
- The result type is required.
- The body is optional `Consider NAME As ...` lines, then exactly one
  expression. The expression may run over several lines.

Definitions are written at the top level of a file (or in a library, see
[Inherited Technique](#inherited-technique--importing-a-library)). A definition may come after the statements that call it.

```domain run
Domain Expansion "fuel" (mass: Int) : Int
    mass / 3 - 2

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (m) -> fuel(m)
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

A body's `Consider` lines may name values (computed from the parameters) or
local functions:

```domain run
Domain Expansion "score" (round: Text) : Int
    Consider them As ord(charat(round, 0)) - ord("A")
    Consider me As ord(charat(round, 2)) - ord("X")
    Consider outcome As (a, b) -> (b - a + 4) % 3
    me + 1 + 3 * outcome(them, me)

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (r) -> score(r)
Maximum Technique: Sum
Reveal: stdout
```
```input
A Y
B X
C Z
```
```output
15
```

A body's `Consider` line binds a value or, written with a lambda, a helper
function, exactly as on a statement. `Consider … Of` is refused: there is no
pipeline value to read. An inner `consider x as … in …`, written in lower
case, is part of the expression.

A library may hold Domain Expansions next to its Shikigami and Lineages
([Inherited Technique](#inherited-technique--importing-a-library)); a
definition in the program shadows a library's of the same name.

### Calls

A call passes exactly as many arguments as there are parameters, each of
exactly the declared type. Int arguments are not converted to Float:

```domain ignore
Domain Expansion "f" (n: Int, m: Int) : Int
    n + m

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 7:20: Domain Expansion f takes 2 argument(s), got 1
```

```domain ignore
Domain Expansion "half" (x: Float) : Float
    x / 2

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> half(n)
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Map Each: 7:23: half argument 1 (x) must be Float, got Int
```

A Domain Expansion with no parameters is called with empty parentheses:

```domain run
Domain Expansion "base" () : Int
    10

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> toint(l) * base()
Reveal: stdout
```
```input
1
2
```
```output
[10, 20]
```

#### As a statement

`Domain Expansion: name` calls the function as a stage: the pipeline value is
passed as the first parameter, and any further parameters are given as named
arguments (numbers, strings, `true`/`false`, or names):

```domain run
Domain Expansion "between" (xs: List<Int>, lo: Int, hi: Int) : Int
    countof(xs, lo) + countof(xs, hi)

Domain Expansion "doubled" (xs: List<Int>) : List<Int>
    concat(xs, xs)

Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: doubled
Reveal: stdout
Domain Expansion: between
    lo: 2
    hi: 5
Reveal: stdout
```
```input
2
5
7
```
```output
[2, 5, 7, 2, 5, 7]
4
```

```domain ignore
Domain Expansion "g" (xs: List<Int>, k: Int) : Int
    sum(xs) * k

Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: g
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Domain Expansion: g needs a k: argument
```

```domain ignore
Domain Expansion "g" (xs: List<Int>, k: Int) : Int
    sum(xs) * k

Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: g
    j: 2
Reveal: stdout
```
```text
domain: prog.domain: 7:5: Domain Expansion g has no parameter "j" (it takes k:)
```

```domain ignore
Domain Expansion "g" (xs: List<Text>, k: Int) : Int
    length(xs) * k

Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: g
    k: 2
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Domain Expansion g expects input of type List<Text>, but the pipeline produced List<Int>
```

```domain ignore
Domain Expansion "g" () : Int
    1

Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: g
Reveal: stdout
```
```text
domain: prog.domain: 6:1: Domain Expansion g takes no parameters, so it has no place for the pipeline value; call g() inside a lambda
```

### Recursion and memoisation

A Domain Expansion may call itself, and two or more may call each other:

```domain run
Domain Expansion "fuelall" (mass: Int) : Int
    if mass / 3 - 2 <= 0 then 0
    else mass / 3 - 2 + fuelall(mass / 3 - 2)

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (m) -> fuelall(m)
Maximum Technique: Sum
Reveal: stdout
```
```input
14
1969
100756
```
```output
51314
```

```domain run
Domain Expansion "iseven" (n: Int) : Bool
    if n = 0 then 1 = 1 else isodd(n - 1)

Domain Expansion "isodd" (n: Int) : Bool
    if n = 0 then 1 = 0 else iseven(n - 1)

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> iseven(n)
Reveal: stdout
```
```input
3
10
7
0
```
```output
[10, 0]
```

A recursive expansion is **memoized** when every parameter is an `Int`,
`Text`, `Bool`, or a list, tuple or record of them, and when the expansion —
directly or through anything it calls — draws no randomness, writes no
global, and reads no global that the program changes after declaring it.
Each distinct set of arguments is then computed once per run and reused. An
expansion that is not memoized is also left exactly where it is by the
optimizer. It is what makes the next program finish: counting lattice paths
through a 30 by 30 grid naively would take about 10^17 calls.

```domain run
Domain Expansion "paths" (r: Int, c: Int) : Int
    if r = 0 or c = 0 then 1 else paths(r - 1, c) + paths(r, c - 1)

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> paths(n, n)
Reveal: stdout
```
```input
2
10
30
```
```output
[6, 184756, 118264581564861424]
```

The same applies to this simulation of splitting stones over 75 steps:

```domain run
Domain Expansion "stones" (n: Int, blinks: Int) : Int
    Consider width As (k) -> length(totext(k))
    if blinks = 0 then 1
    else if n = 0 then stones(1, blinks - 1)
    else if width(n) % 2 = 0 then
        consider half as pow(10, width(n) / 2) in
        stones(n / half, blinks - 1) + stones(n % half, blinks - 1)
    else stones(n * 2024, blinks - 1)

Cursed Energy: stdin
Cursed Technique: Split Text by " "
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Using: (n) -> stones(n, 75)
Maximum Technique: Sum
Reveal: stdout
```
```input
125 17
```
```output
65601038650482
```

Reading a global that is declared once and never changed keeps the memo,
since it is a constant of the run:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert List to Integers
Cursed Object: costs Of (xs) -> xs
Domain Expansion "cheapest" (i: Int) : Int
    if i >= length(costs) then 0
    else item(costs, i) + min(list(cheapest(i + 1), cheapest(i + 2)))
Cursed Technique: Apply
    Using: (xs) -> min(list(cheapest(0), cheapest(1)))
Reveal: stdout
```
```input
10
15
20
```
```output
15
```

Recursion is limited to a depth of 100,000 nested calls, in both the
interpreter and compiled programs:

```domain ignore
Domain Expansion "down" (n: Int) : Int
    if n = 0 then 0 else 1 + down(n - 1)

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> down(n * 100000)
Reveal: stdout
```
```text
domain: 6:1: element 0: 2:34: Domain Expansion down: recursion deeper than 100000 calls (in Map Each)
```

### Globals in Domain Expansions

A body sees its parameters, its own `Consider` lines, the other Domain
Expansions, and the globals declared above the first statement that calls it
— the same forward-only rule a statement follows. It reads their values at
the moment of each call, and may write them with `:=`. It sees no channels
and no stage bindings; pass those as arguments.

```domain run
Cursed Object: rate As 3

Domain Expansion "cost" (n: Int) : Int
    n * rate

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> cost(n)
Reveal: stdout
Cursed Tool: rate As 10
Cursed Technique: Map Each
    Using: (n) -> cost(n / 3)
Reveal: stdout
```
```input
1
2
```
```output
[3, 6]
[10, 20]
```

```domain ignore
Domain Expansion "f" (n: Int) : Int
    n + k

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Cursed Object: k As 1
Reveal: stdout
```
```text
domain: prog.domain: 1:1: in Domain Expansion f: "k" is a global declared at 8:16, below the first call to f at 7:20; a Domain Expansion sees the globals declared above where it is first called
```

An expansion that uses a global cannot be called inside a Channel, and one
from a library sees no globals at all.

### Errors in definitions

```domain ignore
Domain Expansion "f" (n: Int)
    n + 1

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:30: Domain Expansion "f" needs a result type, e.g. `Domain Expansion "f" (n: Int) : Int`
```

```domain ignore
Domain Expansion "add one" (n: Int) : Int
    n + 1

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:1: Domain Expansion "add one": the name is called in expressions, so it must be one word (letters, digits, _)
```

```domain ignore
Domain Expansion "f" (n: Int, n: Int) : Int
    n + 1

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:31: Domain Expansion "f" has two parameters named "n"
```

```domain ignore
Domain Expansion "f" (n: Int) : Int
    totext(n)

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:1: Domain Expansion f is declared to return Int, but its body gives Text
```

```domain ignore
Domain Expansion "f" (n: Int) : Int
    Consider k As 2

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 4:1: Domain Expansion "f" needs an expression after its Consider lines
```

```domain ignore
Domain Expansion "f" (n: Int) : Int
    n + 1
    n + 2

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 3:5: a Domain Expansion body is one expression; unexpected IDENT("n")
```

```domain ignore
Domain Expansion "f" (n: Int) : Int
    Consider k Of Itself
    n + 1

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 2:5: a Domain Expansion has no pipeline value for `Consider … Of` to read; use `Consider … As`
```

Parameters are values, not variables:

```domain ignore
Domain Expansion "f" (n: Int) : Int
    n := n + 1

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:1: "n" is a parameter of Domain Expansion "f", so `n :=` has nothing to write to; name the new value with `consider`
```

The name must not already belong to something else:

```domain ignore
Domain Expansion "f" (n: Int) : Int
    n + 1

Domain Expansion "f" (n: Int) : Int
    n + 2

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 4:1: Domain Expansion "f" is defined twice
```

```domain ignore
Domain Expansion "length" (n: Int) : Int
    n

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:1: "length" is already the expression builtin "length", so it cannot also be a Domain Expansion — pick another name
```

```domain ignore
Domain Expansion "sort" (xs: List<Int>) : List<Int>
    xs

Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: sort
Reveal: stdout
```
```text
domain: prog.domain: 1:1: "sort" is already the built-in operation "Sort" (Domain Expansion), so it cannot also be a Domain Expansion — pick another name
```

```domain ignore
Cursed Object: f As 1
Domain Expansion "f" (n: Int) : Int
    n + 1

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 2:1: "f" is already a global (declared at 1:16), so it cannot also be a Domain Expansion
```

```domain ignore
Shikigami "f" : List<Int> -> List<Int>
    Domain Expansion: Sort
Domain Expansion "f" (n: Int) : Int
    n + 1

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f(n)
Reveal: stdout
```
```text
domain: prog.domain: 3:1: "f" is already a Shikigami, so it cannot also be a Domain Expansion
```

## Lineage — your own record types

A `record(…)` has whatever fields it was built with. A **Lineage** is a
record type with a name: its fields, called Traits, are declared once with
their types and any defaults, and its values print with the name, compare
with `=`, and, given an `Order By:` line, sort and compare with `<`.

```domain run
Lineage "Robot":
    Trait p: Int
    Trait v: Int
    Trait tag: Text As "bot"
    Order By: (b) -> tuple(b.p, b.v)

Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Match Pattern
    Using: "p={p:int} v={v:int}"
Incarnate: Robot
Domain Expansion: Quicksort
Cursed Technique: Map Each
    Using: (b) -> with(b, "p", b.p + b.v)
Reveal: stdout
```
```input
p=3 v=1
p=1 v=5
p=2 v=-2
```
```output
[Robot{p: 6, v: 5, tag: bot}, Robot{p: 0, v: -2, tag: bot}, Robot{p: 4, v: 1, tag: bot}]
```

```text
Lineage "Name":
    Trait field: Type [As default]
    Heirloom name As value
    Order By: (x) -> key
    Innate Technique "name" (param: Type, ...) : ResultType
        <body>
    Hereditary Technique "name" (param: Type, ...) : ResultType
        <body>
    Curtain:
        <any of the member lines above except Order By>
```

A Lineage is defined at the top level of a file (or in a
library, see [Inherited Technique](#inherited-technique--importing-a-library)).
Its name is one word of letters and digits starting with a capital letter.
It has at least one Trait. Member names (Traits, Heirlooms, Techniques) are
unique within a Lineage. The member words (`Trait`, `Heirloom`, `Innate`,
`Hereditary`, `Technique`, `Order By`, `Curtain`, `As`) are matched without
regard to case.

A Lineage is a type. Write it in a Domain Expansion's header, a Shikigami's
signature, or inside another type: `List<Robot>`, `Map<Text, Robot>`, a Trait
of another Lineage. A library may hold Lineages beside its Shikigami and
Domain Expansions.

### Traits and construction

Each `Trait name: Type` is a field. A value is made with the Lineage's name
followed by a record literal, `Name{field: value, ...}`, and prints with its
name in front. Traits are read with `.field`, like record fields.

```domain run
Lineage "Point":
    Trait r: Int
    Trait c: Int

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ps as split(l, ",") in Point{r: toint(item(ps, 0)), c: toint(item(ps, 1))}
Reveal: stdout
Cursed Technique: Map Each
    Using: (p) -> abs(p.r) + abs(p.c)
Reveal: stdout
```
```input
3,4
-1,7
0,0
```
```output
[Point{r: 3, c: 4}, Point{r: -1, c: 7}, Point{r: 0, c: 0}]
[7, 8, 0]
```

A Trait may have a default, `Trait name: Type As expression`, used when a
construction leaves that Trait out. A Trait of type List, Set or Map with no
default defaults to empty. Any other Trait with no default must be given:

```domain run
Lineage "Monkey":
    Trait name: Text
    Trait items: List<Int>
    Trait seen: Int As 0
    Trait mood: Text As "calm"

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> Monkey{name: l}
Reveal: stdout
```
```input
Abu
Bubbles
```
```output
[Monkey{name: Abu, items: [], seen: 0, mood: calm}, Monkey{name: Bubbles, items: [], seen: 0, mood: calm}]
```

```domain ignore
Lineage "P":
    Trait r: Int
    Trait c: Int

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P{r: 1}
Reveal: stdout
```
```text
domain: prog.domain: 7:19: P{…} needs c: the Trait has no default
```

A default may use literals and builtin functions, but no names (not even
globals):

```domain ignore
Cursed Object: k As 1
Lineage "P":
    Trait r: Int As k

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:5: the default of Trait P.r: 3:21: unknown identifier "k" (a default sees no names, only literals and functions)
```

```domain ignore
Lineage "P":
    Trait r: Int As "zero"

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 2:5: Trait P.r is Int, but its default is Text
```

`with(value, "field", new)` gives a copy with one Trait replaced, and keeps the
Lineage type:

```domain run
Lineage "Sub":
    Trait depth: Int
    Trait pos: Int
    Trait aim: Int As 0

Cursed Energy: stdin
Shikigami: Lines
Maximum Technique: Fold
    Seed: (ls) -> Sub{depth: 0, pos: 0}
    Using: (s, l) -> consider ws as split(l, " ") in consider n as toint(item(ws, 1)) in if item(ws, 0) = "down" then with(s, "aim", s.aim + n) else if item(ws, 0) = "up" then with(s, "aim", s.aim - n) else with(with(s, "pos", s.pos + n), "depth", s.depth + s.aim * n)
Reveal: stdout
Cursed Technique: Apply
    Using: (s) -> s.pos * s.depth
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
Sub{depth: 60, pos: 15, aim: 10}
900
```

Two values of a Lineage are equal (`=`) when all their Traits are equal:

```domain run
Lineage "P":
    Trait r: Int

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> tuple(P{r: 1} = P{r: 1}, P{r: 1} = P{r: 2})
Reveal: stdout
```
```input
x
```
```output
[true, false]
```

A Lineage is a type of its own: a plain record with the same fields is not a
value of the Lineage.

```domain ignore
Lineage "P":
    Trait r: Int

Domain Expansion "getr" (p: P) : Int
    p.r

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> getr({r: 1})
Reveal: stdout
```
```text
domain: prog.domain: 8:1: Apply: 9:23: getr argument 1 (p) must be P, got {r:Int}
```

```domain ignore
Lineage "P":
    Trait r: Int

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P{r: 1, z: 2}
Reveal: stdout
```
```text
domain: prog.domain: 6:19: Lineage P has no Trait "z" (its Traits are r)
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> Q{r: 1}
Reveal: stdout
```
```text
domain: prog.domain: 11:19: Q{…} makes an Incarnation of a Lineage, but no Lineage "Q" is declared (write `Lineage "Q":` with its Traits)
```

The Traits of a construction are worked out in the order written.

### `Incarnate:`

`Incarnate: Name` turns a record, or each record in a List, into a value of
the Lineage. The record's fields must all be Traits of the Lineage; Traits the
record lacks take their defaults. This pairs naturally with Match Pattern's
named holes (see [match-pattern.md](match-pattern.md)), which produce records:

```domain run
Lineage "Claim":
    Trait id: Int
    Trait x: Int
    Trait y: Int
    Trait w: Int
    Trait h: Int

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "#{id:int} @ {x:int},{y:int}: {w:int}x{h:int}"
Incarnate: Claim
Reveal: stdout
```
```input
#1 @ 1,3: 4x4
#2 @ 3,1: 4x4
```
```output
[Claim{id: 1, x: 1, y: 3, w: 4, h: 4}, Claim{id: 2, x: 3, y: 1, w: 4, h: 4}]
```

```domain run
Lineage "Config":
    Trait width: Int
    Trait height: Int
    Trait wrap: Text As "no"

Cursed Energy: stdin
Cursed Technique: Match Pattern
    Using: "{width:int}x{height:int}"
Incarnate: Config
Reveal: stdout
```
```input
101x103
```
```output
Config{width: 101, height: 103, wrap: no}
```

With a `Using:` lambda, each value is first mapped to a record by the lambda:

```domain run
Lineage "Box":
    Trait l: Int
    Trait w: Int
    Trait h: Int
    Trait label: Text As "?"

Cursed Energy: stdin
Shikigami: Lines
Incarnate: Box
    Using: (s) -> consider d as split(s, "x") in {l: toint(item(d, 0)), w: toint(item(d, 1)), h: toint(item(d, 2))}
Reveal: stdout
```
```input
2x3x4
1x1x10
```
```output
[Box{l: 2, w: 3, h: 4, label: ?}, Box{l: 1, w: 1, h: 10, label: ?}]
```

A value that is already of the Lineage passes through unchanged.

```domain ignore
Cursed Energy: stdin
Incarnate: Point
Reveal: stdout
```
```text
domain: prog.domain: 2:1: Incarnate: names the Lineage to make, like `Incarnate: Point`, and no Lineage by that name is declared
```

```domain ignore
Lineage "P":
    Trait r: Int

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> {r: 1, s: 2}
Incarnate: P
Reveal: stdout
```
```text
domain: prog.domain: 7:1: Incarnate: P has no Trait "s" for the record's field (its Traits are r); drop the field with Using:
```

```domain ignore
Lineage "P":
    Trait r: Int

Cursed Energy: stdin
Incarnate: P
Reveal: stdout
```
```text
domain: prog.domain: 5:1: Incarnate: P makes a P from a record of its Traits (or from what Using: gives), but the value here is Text
```

```domain ignore
Lineage "P":
    Trait r: Int

Cursed Energy: stdin
Incarnate: P
    Seed: 1
Reveal: stdout
```
```text
domain: prog.domain: 6:5: Incarnate: P takes only Using: (v) -> …, got Seed:
```

A `Using:` lambda may also give a `record(…)` built from field names and
values:

```domain run
Lineage "Cell":
    Trait r: Int
    Trait c: Int As 0
    Order By: (x) -> tuple(x.r, x.c)

Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert List to Integers
Incarnate: Cell
    Using: (n) -> record("r", n % 3, "c", n)
Maximum Technique: Fold
    Seed: (xs) -> Cell{r: 9}
    Using: (best, x) -> if x < best then x else best
Reveal: stdout
```
```input
5
7
3
```
```output
Cell{r: 0, c: 3}
```

### Innate Techniques

An Innate Technique is a function called on one value of the Lineage:
`value.name(args)`. Inside its body the value is `self`. The body has the same
form as a Domain Expansion's (see [Domain Expansion](#domain-expansion--your-own-functions)): optional `Consider ... As` lines,
then one expression. Innate Techniques may call each other, and calls chain:

```domain run
Lineage "Box":
    Trait l: Int
    Trait w: Int
    Trait h: Int

    Innate Technique "area" () : Int
        2 * self.l * self.w + 2 * self.w * self.h + 2 * self.h * self.l

    Innate Technique "slack" () : Int
        min(self.l * self.w, min(self.w * self.h, self.h * self.l))

    Innate Technique "paper" () : Int
        self.area() + self.slack()

    Innate Technique "grown" (by: Int) : Box
        Box{l: self.l + by, w: self.w + by, h: self.h + by}

Cursed Energy: stdin
Shikigami: Lines
Incarnate: Box
    Using: (s) -> consider d as split(s, "x") in {l: toint(item(d, 0)), w: toint(item(d, 1)), h: toint(item(d, 2))}
Cursed Technique: Map Each
    Using: (b) -> tuple(b.paper(), b.grown(1).paper())
Reveal: stdout
```
```input
2x3x4
1x1x10
```
```output
[[58, 106], [43, 100]]
```

### Hereditary Techniques

A Hereditary Technique is a function that belongs to the Lineage rather than
to one value. It is called on the Lineage's name, `Name.name(args)`, and has
no `self`. It is the natural place for a parser or a constructor:

```domain run
Lineage "Range":
    Trait lo: Int
    Trait hi: Int

    Hereditary Technique "parse" (s: Text) : Range
        consider ps as split(s, "-") in Range{lo: toint(item(ps, 0)), hi: toint(item(ps, 1))}

    Innate Technique "covers" (o: Range) : Bool
        self.lo <= o.lo and o.hi <= self.hi

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider halves as split(l, ",") in tuple(Range.parse(item(halves, 0)), Range.parse(item(halves, 1)))
Cursed Technique: Filter
    Using: ((a, b)) -> a.covers(b) or b.covers(a)
Maximum Technique: Count
Reveal: stdout
```
```input
2-4,6-8
2-3,4-5
5-7,7-9
2-8,3-7
6-6,4-6
2-6,4-8
```
```output
2
```

Techniques may be recursive, and are memoised under the same conditions as
Domain Expansions (see [Domain Expansion](#domain-expansion--your-own-functions)).

#### Technique call errors

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P.twice()
Reveal: stdout
```
```text
domain: prog.domain: 11:26: P.twice is an Innate Technique, so it is called on a P, like p.twice(…); a Hereditary Technique is called on the Lineage
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P{r: 1}.zero()
Reveal: stdout
```
```text
domain: prog.domain: 10:1: Apply: 11:31: zero is a Hereditary Technique, so it is called on the Lineage: P.zero(…)
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P{r: 1}.thrice()
Reveal: stdout
```
```text
domain: prog.domain: 10:1: Apply: 11:33: Lineage P has no Innate Technique "thrice"
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P.one()
Reveal: stdout
```
```text
domain: prog.domain: 11:24: Lineage P has no Hereditary Technique "one"
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P{r: 1}.twice(3)
Reveal: stdout
```
```text
domain: prog.domain: 10:1: Apply: 11:32: P.twice takes 0 argument(s), got 1
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> length(t).twice()
Reveal: stdout
```
```text
domain: prog.domain: 10:1: Apply: 11:34: .twice(…) calls an Innate Technique, and Int is not a Lineage
```

### Heirlooms

`Heirloom name As value` declares a value shared by the whole Lineage, read as
`Name.name`. It behaves as a global (see [Cursed Object](#cursed-object--globals)) whose name is `Name.name`:

```domain run
Lineage "Robot":
    Trait x: Int
    Trait y: Int
    Trait dx: Int
    Trait dy: Int
    Heirloom w As 11
    Heirloom h As 7

    Innate Technique "step" (t: Int) : Robot
        Consider x As ((self.x + t * self.dx) % Robot.w + Robot.w) % Robot.w
        Consider y As ((self.y + t * self.dy) % Robot.h + Robot.h) % Robot.h
        with(with(self, "x", x), "y", y)

    Innate Technique "quarter" () : Int
        if self.x = Robot.w / 2 or self.y = Robot.h / 2 then 0
        else 1 + (if self.x > Robot.w / 2 then 1 else 0) + (if self.y > Robot.h / 2 then 2 else 0)

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Match Pattern
    Using: "p={x:int},{y:int} v={dx:int},{dy:int}"
Incarnate: Robot
Cursed Technique: Map Each
    Using: (r) -> r.step(100).quarter()
Cursed Technique: Apply
    Using: (qs) -> countof(qs, 1) * countof(qs, 2) * countof(qs, 3) * countof(qs, 4)
Reveal: stdout
```
```input
p=0,4 v=3,-3
p=6,3 v=-1,-3
p=10,3 v=-1,2
p=2,0 v=2,-1
p=0,0 v=1,3
p=3,0 v=-2,-2
p=7,6 v=-1,-3
p=3,0 v=-1,-2
p=9,3 v=2,3
p=7,3 v=-1,2
p=2,4 v=2,-3
p=9,5 v=-3,-3
```
```output
12
```

An Heirloom can be written with `Name.name := value`:

```domain run
Lineage "Ticket":
    Trait who: Text
    Trait n: Int
    Heirloom issued As 0

    Hereditary Technique "issue" (who: Text) : Ticket
        Ticket{who: who, n: Ticket.issued := Ticket.issued + 1}

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (name) -> Ticket.issue(name)
Reveal: stdout
Cursed Technique: Apply
    Using: (ts) -> Ticket.issued
Reveal: stdout
```
```input
Maki
Panda
Toge
```
```output
[Ticket{who: Maki, n: 1}, Ticket{who: Panda, n: 2}, Ticket{who: Toge, n: 3}]
3
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom n

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:15: an Heirloom needs its starting value: `Heirloom n As 0`
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P.made := "many"
Reveal: stdout
```
```text
domain: prog.domain: 10:1: Apply: 11:26: "P.made" holds Int, so := cannot write Text to it
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P.twice
Reveal: stdout
```
```text
domain: prog.domain: 11:20: P.twice is a Technique, so it is called: P.twice(…)
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P.r
Reveal: stdout
```
```text
domain: prog.domain: 11:20: r is a Trait, so each P has its own: read it from one, like p.r
```

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P.count
Reveal: stdout
```
```text
domain: prog.domain: 11:20: Lineage P has no Heirloom "count"
```

A name before the dot that is not a Lineage is read as an ordinary
identifier:

```domain ignore
Lineage "P":
    Trait r: Int
    Heirloom made As 0
    Innate Technique "twice" () : Int
        self.r * 2
    Hereditary Technique "zero" () : P
        P{r: 0}

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> Q.made
Reveal: stdout
```
```text
domain: prog.domain: 10:1: Apply: 11:19: unknown identifier "Q"
```

### `Order By`

Without an `Order By` line, values of a Lineage can be compared with `=` but
not with `<`, `>`, `<=` or `>=`, and cannot be sorted:

```domain ignore
Lineage "P":
    Trait r: Int

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> P{r: 1} < P{r: 2}
Reveal: stdout
```
```text
domain: prog.domain: 5:1: Apply: 6:27: Lineage P has no ordering, so < cannot compare it; give it an `Order By:` line
```

`Order By: (x) -> key` gives the Lineage an order: values compare by the key
the lambda computes. The key must be an Int, Float, Text, or a tuple of them.
With it, the relational operators work, `Domain Expansion: Sort` sorts, and
operations that take an ordered key (`Max By`, `Min By`, `Sort By`) accept the
value itself as the key.

In this example hands with fewer distinct cards rank higher, ties broken by
the cards' text:

```domain run
Lineage "Hand":
    Trait cards: Text
    Trait bid: Int
    Order By: (h) -> tuple(size(toset(chars(h.cards))) * -1, h.cards)

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ws as split(l, " ") in Hand{cards: item(ws, 0), bid: toint(item(ws, 1))}
Domain Expansion: Sort
Reveal: stdout
Cursed Technique: Apply
    Using: (hs) -> item(hs, 0) < item(hs, 1)
Reveal: stdout
```
```input
AAKQQ 10
ABCDE 20
AAAAB 30
AABBC 40
```
```output
[Hand{cards: ABCDE, bid: 20}, Hand{cards: AABBC, bid: 40}, Hand{cards: AAKQQ, bid: 10}, Hand{cards: AAAAB, bid: 30}]
true
```

```domain run
Lineage "Hand":
    Trait cards: Text
    Trait bid: Int
    Order By: (h) -> tuple(size(toset(chars(h.cards))) * -1, h.cards)

Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ws as split(l, " ") in Hand{cards: item(ws, 0), bid: toint(item(ws, 1))}
Maximum Technique: Max By
    Using: (h) -> h
Reveal: stdout
```
```input
AAKQQ 10
ABCDE 20
AAAAB 30
AABBC 40
```
```output
Hand{cards: AAAAB, bid: 30}
```

The key must be the same every time, so it may not draw randomness, write
anything, or use a global that changes.

```domain ignore
Lineage "P":
    Trait r: Int
    Order By: (p) -> p.r
    Order By: (p) -> -p.r

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 4:5: Lineage "P" has two Order By lines
```

```domain ignore
Lineage "P":
    Trait r: Int
    Order By: (p, q) -> p.r

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:15: Order By takes one P and returns its key, like (p) -> tuple(p.r, p.c); this lambda takes 2
```

```domain ignore
Lineage "P":
    Trait r: Int
    Order By: (p) -> p.r > 0

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:15: P's Order By gives Bool, which has no order; give an Int, Float, Text or a tuple of them, like tuple(p.r, p.c)
```

Sorting computes each value's key once.

### `Curtain:` (private members)

Members written in an indented block under `Curtain:` can be used only by the
Lineage's own Techniques and its `Order By:` line. Outside them, a private
Trait cannot be read, given in a construction, or replaced with `with`; a
private Technique cannot be called; a private Heirloom cannot be read or
written. A private Trait should have a default, or a Hereditary Technique to
build the value, since outside code cannot give it one. Private Traits still
print, compare and sort.

```domain run
Lineage "Account":
    Trait owner: Text
    Innate Technique "deposit" (n: Int) : Account
        with(self, "cents", self.cents + n * 100)
    Innate Technique "balance" () : Int
        self.cents / 100
    Curtain:
        Trait cents: Int As 0

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> Account{owner: "Nanami"}.deposit(item(xs, 0)).deposit(item(xs, 1))
Cursed Technique: Apply
    Using: (a) -> a.balance()
Reveal: stdout
```
```input
40
2
```
```output
42
```

```domain ignore
Lineage "Account":
    Trait owner: Text
    Innate Technique "balance" () : Int
        self.cents / 100
    Curtain:
        Trait cents: Int As 0

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> Account{owner: t}.cents
Reveal: stdout
```
```text
domain: prog.domain: 9:1: Apply: 10:36: Account.cents is behind Account's Curtain, so only Account's own Techniques can use it
```

```domain ignore
Lineage "Account":
    Trait owner: Text
    Curtain:
        Trait cents: Int As 0

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> Account{owner: t, cents: 500}
Reveal: stdout
```
```text
domain: prog.domain: 8:19: Account.cents is behind Account's Curtain, so only Account's own Techniques can use it
```

```domain ignore
Lineage "Account":
    Trait owner: Text
    Curtain:
        Trait cents: Int As 0

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> Account{owner: t}
Reveal: stdout
Cursed Technique: Apply
    Using: (a) -> with(a, "cents", 99)
Reveal: stdout
```
```text
domain: prog.domain: 10:1: Apply: 11:23: Account.cents is behind Account's Curtain, so only Account's own Techniques can use it
```

```domain ignore
Lineage "Counter":
    Trait n: Int
    Curtain:
        Innate Technique "bump" () : Counter
            with(self, "n", self.n + 1)
        Heirloom made As 0

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> Counter{n: 1}.bump()
Reveal: stdout
```
```text
domain: prog.domain: 9:1: Apply: 10:37: Counter.bump is behind Counter's Curtain, so only Counter's own Techniques can use it
```

Private Traits are still printed when the value is printed:

```domain run
Lineage "Account":
    Trait owner: Text
    Curtain:
        Trait cents: Int As 0

Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> Account{owner: t}
Reveal: stdout
```
```input
x
```
```output
Account{owner: x, cents: 0}
```

A curtained Technique is a helper the public ones share:

```domain run
Lineage "Counter":
    Trait n: Int As 0
    Curtain:
        Trait seen: Set<Int> As emptyset(0)
        Innate Technique "remember" (x: Int) : Counter
            with(self, "seen", insert(self.seen, x))
    Innate Technique "add" (x: Int) : Counter
        if contains(self.seen, x) then self
        else with(self.remember(x), "n", self.n + 1)

Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert List to Integers
Maximum Technique: Fold
    Seed: (xs) -> Counter{}
    Using: (k, x) -> k.add(x)
Cursed Technique: Apply
    Using: (k) -> k.n
Reveal: stdout
```
```input
4
2
4
9
2
```
```output
3
```

### Trees: a Lineage that holds itself

A Lineage cannot have a Trait of its own type directly, since every value
would then need another inside it:

```domain ignore
Lineage "Node":
    Trait value: Int
    Trait next: Node

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: Lineage Node contains itself (Node → Node), so every Node would need another inside it and none could be made; hold it in a List, Set or Map, which can start empty, like `Trait kids: List<Node>`
```

It can hold values of its own type inside a List, Set or Map, which may be
empty, so a value can be as deep as its input: a tree of orbits, a directory
listing, an expression. A Trait like `kids: List<Node>` starts empty when it
is left out, so a leaf is just `Node{label: "a", size: 20}`. Because the
expression language has no loops, Techniques walk the tree by calling
themselves over an index, one child at a time:

```domain run
Lineage "Node":
    Trait label: Text
    Trait size: Int
    Trait kids: List<Node>

    Hereditary Technique "leaf" (label: Text, size: Int) : Node
        Node{label: label, size: size}

    Hereditary Technique "sumfrom" (ks: List<Node>, i: Int) : Int
        if i >= length(ks) then 0
        else item(ks, i).total() + Node.sumfrom(ks, i + 1)

    Innate Technique "total" () : Int
        self.size + Node.sumfrom(self.kids, 0)

    Innate Technique "depth" () : Int
        1 + Node.deepest(self.kids, 0)

    Hereditary Technique "deepest" (ks: List<Node>, i: Int) : Int
        if i >= length(ks) then 0
        else max(item(ks, i).depth(), Node.deepest(ks, i + 1))

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> Node{label: "/", size: item(xs, 0), kids: list(Node.leaf("a", item(xs, 1)), Node{label: "b", size: item(xs, 2), kids: list(Node.leaf("c", item(xs, 3)))})}
Reveal: stdout
Cursed Technique: Apply
    Using: (root) -> tuple(root.total(), root.depth(), length(item(root.kids, 1).kids))
Reveal: stdout
```
```input
100
20
3
4000
```
```output
Node{label: /, size: 100, kids: [Node{label: a, size: 20, kids: []}, Node{label: b, size: 3, kids: [Node{label: c, size: 4000, kids: []}]}]}
[4123, 3, 1]
```

```domain run
Lineage "Dir":
    Trait files: Int
    Trait subdirs: Map<Text, Dir>

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> Dir{files: item(xs, 0), subdirs: tomap(list(tuple("src", Dir{files: item(xs, 1)}), tuple("doc", Dir{files: item(xs, 2)})))}
Reveal: stdout
Cursed Technique: Apply
    Using: (d) -> get(d.subdirs, "doc").files
Reveal: stdout
```
```input
1
7
2
```
```output
Dir{files: 1, subdirs: {src: Dir{files: 7, subdirs: {}}, doc: Dir{files: 2, subdirs: {}}}}
2
```

The orbit map of Advent of Code 2019 day 6, as a tree:

```domain run
Lineage "Body":
    Trait name: Text
    Trait moons: List<Body>
    Hereditary Technique "grow" (sky: Map<Text, List<Text>>, name: Text) : Body
        Body{name: name, moons: Body.each(sky, getor(sky, name, emptylist("")), 0)}
    Hereditary Technique "each" (sky: Map<Text, List<Text>>, lines: List<Text>, i: Int) : List<Body>
        if i >= length(lines) then emptylist(Body{name: ""})
        else concat(list(Body.grow(sky, last(split(item(lines, i), ")")))), Body.each(sky, lines, i + 1))
    Innate Technique "orbits" (depth: Int) : Int
        depth + Body.sum(self.moons, depth + 1, 0)
    Hereditary Technique "sum" (bs: List<Body>, depth: Int, i: Int) : Int
        if i >= length(bs) then 0
        else item(bs, i).orbits(depth) + Body.sum(bs, depth, i + 1)

Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Maximum Technique: Group By
    Using: (l) -> first(split(l, ")"))
Cursed Technique: Apply
    Using: (sky) -> Body.grow(sky, "COM").orbits(0)
Reveal: stdout
```
```input
COM)B
B)C
C)D
D)E
E)F
B)G
G)H
D)I
E)J
J)K
K)L
```
```output
42
```

Equality, ordering with `Order By:`, sets, map keys, printing and `tojson`
all follow the tree down. A tree held in a Set or as a map key must be
keyable all the way down, so its Traits are Lists and Records of `Int` and
`Text`; one with a Map Trait can still be printed, held in a List and walked.

### Naming rules

```domain ignore
Lineage "point":
    Trait r: Int

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: Lineage "point": the name is a type, so it is one word of letters and digits starting with a capital, like Point
```

```domain ignore
Lineage "Set":
    Trait r: Int

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: "Set" is already a built-in type, so it cannot also be a Lineage
```

```domain ignore
Lineage "Reveal":
    Trait r: Int

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:1: "Reveal" is a themed keyword, so it cannot also be a Lineage
```

```domain ignore
Lineage "P":
    Trait r: Int
Lineage "P":
    Trait c: Int

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Lineage "P" is declared twice (first at 1:1)
```

```domain ignore
Lineage "P":
    Trait r: Int
    Trait r: Text

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:12: Lineage "P" already has a member named "r"
```

```domain ignore
Lineage "Empty":
    Heirloom n As 0

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 4:1: Lineage "Empty" needs at least one Trait
```

```domain ignore
Lineage "P":
    Trait r: Int
    Field c: Int

Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 3:5: a Lineage holds Trait, Heirloom, Innate Technique, Hereditary Technique, Order By and Curtain: lines, not "Field"
```

## Simple Domain — loops

A loop runs an indented sub-pipeline — its *body* — over the current value,
repeatedly. On each lap the value goes in at the top of the body and what
comes out at the bottom is the value for the next lap; after the last lap that
value continues below the loop. There are five kinds:

| Loop | Runs the body |
|---|---|
| `Repeat N` | exactly N times |
| `While` | as long as its `Using:` test is true of the current value |
| `Iterate Until Fixed Point` | until the value stops changing |
| `For x in <list>` | once per element of a fixed list |
| `For Each x In` | once per element of a list computed from the current value |

**The body must give back the type it was given.** Whatever goes into a lap
comes out of it as the same type; that is what makes running it again
meaningful. To get something of a different type *out* of a loop — a count of
laps, say — use a [global](#cursed-object--globals).

```domain ignore
Simple Domain: Repeat 3
    <body>

Simple Domain: While
    Using: (v) -> v > 1
    <body>

Simple Domain: Iterate Until Fixed Point
    <body>
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat 2
    Maximum Technique: Sum
Reveal: stdout
```
```text
domain: prog.domain: 3:1: loop body must preserve the value type (got List<Int> -> Int)
```

`Repeat N` runs the body a fixed number of times:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Simple Domain: Repeat 3
    Cursed Technique: Apply
        Using: (n) -> n * 2
Reveal: stdout
```
```input
1
```
```output
8
```

`While` tests the current value before each lap and stops as soon as the test
is false:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Simple Domain: While
    Using: (v) -> v > 1
    Cursed Technique: Apply
        Using: (n) -> n / 2
Reveal: stdout
```
```input
20
```
```output
1
```

### Repeat N

Runs the body N times (N may be 0):

```domain run
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat 3
    Cursed Technique: Map Each
        Using: (n) -> n * 2
Reveal: stdout
```
```input
1
5
```
```output
[8, 40]
```

Instead of a number, the count can be computed from the value entering the
loop with a `Times:` lambda. It is evaluated once, before the first lap:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat
    Times: (xs) -> length(xs)
    Cursed Technique: Map Each
        Using: (n) -> n + 10
Reveal: stdout
```
```input
1
2
3
```
```output
[31, 32, 33]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat -1
    Cursed Technique: Map Each
        Using: (v) -> v + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Repeat count must be >= 0
```

### While

Runs the body for as long as the `Using:` predicate holds for the current
value. The predicate is tested before each lap, so the body may run zero
times. This program repeatedly replaces a number by the sum of its last digit
and the rest (9875, 992, 101, 11, 2):

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Simple Domain: While
    Using: (v) -> v >= 10
    Cursed Technique: Apply
        Using: (v) -> v / 10 + v % 10
Reveal: stdout
```
```input
9875
```
```output
2
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: While
    Cursed Technique: Map Each
        Using: (x) -> x + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: While needs a Using: predicate
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: While
    Using: (xs) -> length(xs)
    Cursed Technique: Map Each
        Using: (x) -> x + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: While predicate must return Bool, got Int
```

### Iterate Until Fixed Point

Runs the body until a lap gives back a value equal to the one it was given:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Iterate Until Fixed Point
    Cursed Technique: Map Each
        Using: (n) -> if n > 3 then n / 2 else n
Reveal: stdout
```
```input
100
7
2
```
```output
[3, 3, 2]
```

`While` and `Iterate Until Fixed Point` give up with an error after
**1,000,000,000** laps. A loop that gets there is not slow but stuck, and an
error is more useful than a program that never returns
([Limits](#limits)).

### For

`For x in <list>` walks a list that is fixed before the loop starts. The list
is either a channel holding a `List<T>` or an inline `range(N)`, which counts
`0` to `N-1`.

Inside the body, the loop variable is added as an **extra trailing parameter**
to every lambda — every `Using:`, and every [measured
argument](#measured-arguments). The name written in the header is only a
label: lambdas receive the element by position, under whatever parameter
name they give it.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Simple Domain: For i in range(4)
    Cursed Technique: Apply
        Using: (v, i) -> v * 10 + i
Reveal: stdout
```
```input
0
```
```output
123
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "moves":
    Cursed Technique: Take Item 1
    Shikigami: Ints
Cursed Technique: Take Item 0
Shikigami: Ints
Simple Domain: For d in moves
    Cursed Technique: Map Each
        Using: (x, d) -> x + d
Reveal: stdout
```
```input
1
2
3

10
-1
100
```
```output
[110, 111, 112]
```

Nested `For` loops each add their own parameter, outermost first:
`(v, a, b)` inside `For a in …` containing `For b in …`. Every lambda in the
body must take the extra parameters:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: For i in range(3)
    Cursed Technique: Map Each
        Using: (x) -> x + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: in loop body: 4:5: Map Each lambda must take 2 parameter(s), got 1
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: For x in steps
    Cursed Technique: Map Each
        Using: (v, x) -> v + x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: unknown channel "steps" in For
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: For x
    Cursed Technique: Map Each
        Using: (v, x) -> v + x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: For needs a variable and source, e.g. For x in y or For x in range(5)
```

`N` in `range(N)` must be a literal whole number, 0 or more: `range(n)` with a
name is an error ("range(...) needs an integer, e.g. range(5)"), and so is a
negative number. Arithmetic inside the parentheses is not evaluated:
`range(2 + 1)` is currently read as `range(2)`, without an error, so write
the number itself.

### For Each

`For Each x In` takes its list from a `Using:` lambda applied to the value
entering the loop, and passes two extra trailing arguments to every lambda in
the body: the element and its index. The index is there so the body can write
an updated element back (for instance with `set(xs, i, ...)` or `with`).

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {items: xs, total: 0}
Simple Domain: For Each x In
    Using: (st) -> st.items
    Cursed Technique: Apply
        Using: (st, x, i) -> with(st, "total", st.total + x * (i + 1))
Cursed Technique: Apply
    Using: (st) -> st.total
Reveal: stdout
```
```input
5
6
7
```
```output
38
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: For Each x In
    Cursed Technique: Map Each
        Using: (v, x, i) -> v + x
Reveal: stdout
```
```text
domain: prog.domain: 3:1: For Each x In needs a Using: lambda producing the list, e.g. Using: (w) -> w.xs
```

The body does not write the element back automatically — to change the list,
say so, usually with `set(xs, i, v)`:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Simple Domain: For Each n In
    Using: (xs) -> xs
    Cursed Technique: Apply
        Using: (xs, n, i) -> set(xs, i, n * 2)
Reveal: stdout
```
```input
1,2,3
```
```output
[2, 4, 6]
```

The `Using:` lambda is evaluated again each time the loop statement itself
runs. So when a `For Each` sits inside another loop, it walks the list as it
is on that lap, however much it has grown or shrunk since.

### Loops and channels

A loop body may read a channel with `From:`. A channel is computed before the
loop starts and never changes, so this is how a loop gets at read-only data
without carrying it around in its own value. The useful form is `Fold` with
`From:`, which folds the channel's list into the loop's value each lap.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Channel "steps":
    Cursed Technique: Take Item 1
    Shikigami: Ints
Cursed Technique: Take Item 0
Cursed Technique: Apply
    Using: (t) -> toint(t)
Simple Domain: Repeat 3
    Maximum Technique: Fold
        From: steps
        Using: (v, s) -> v * 2 + s
Reveal: stdout
```
```input
1

1
0
```
```output
106
```

A Shikigami body and a `Using:` sub-pipeline cannot read a channel, so a loop
written inside one of those cannot either.

### Loop errors

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat 2
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Simple Domain loop has an empty body
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Forever
    Cursed Technique: Map Each
        Using: (x) -> x + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: unknown Simple Domain loop kind "Forever"
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Simple Domain:
    Cursed Technique: Map Each
        Using: (x) -> x + 1
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Simple Domain needs a loop kind (Repeat N / Iterate Until Fixed Point / While / For)
```

```domain ignore
Simple Domain: Repeat 2
    Cursed Technique: Map Each
        Using: (v) -> v + 1
Reveal: stdout
```
```text
domain: prog.domain: 1:1: Simple Domain loop needs an upstream value
```

## Switch — choosing a path

`Cursed Technique: Switch` runs one of several sub-pipelines, chosen by tests
on the current value. Each `Case:` holds a test — a lambda of the current
value that returns `Bool` — and, indented under it, the stages to run when
that test is the first to hold. `Otherwise:` catches whatever no Case took and
must come last.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Cursed Technique: Switch
    Case: (n) -> n > 100
        Cursed Technique: Apply
            Using: (n) -> n / 100
    Case: (n) -> n % 2 = 0
        Cursed Technique: Apply
            Using: (n) -> n / 2
    Otherwise:
        Cursed Technique: Apply
            Using: (n) -> 3 * n + 1
Reveal: stdout
```
```input
7
```
```output
22
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Cursed Technique: Switch
        Case: (row) -> sum(row) > 100
            Maximum Technique: Max
        Case: (row) -> length(row) > 3
            Maximum Technique: Min
        Otherwise:
            Maximum Technique: Sum
Reveal: stdout
```
```input
60 50
1 2 3 4
5 6
```
```output
[60, 1, 11]
```

All arms must end with the same type. With no `Otherwise:`, a value that no
Case takes goes through unchanged, so every arm must then keep the type:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Case: (xs) -> length(xs) % 2 = 1
        Cursed Technique: Drop While
            Using: (x) -> x < 0
    Case: (xs) -> sum(xs) > 10
        Reverse Cursed Technique: Reverse
Reveal: stdout
```
```input
5
6
7
8
```
```output
[8, 7, 6, 5]
```

A Switch can stand anywhere a stage can, and an arm can hold any statements,
including `Reveal`:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Cursed Technique: Switch
    Case: (n) -> n % 2 = 0
        Cursed Technique: Apply
            Using: (n) -> n / 2
    Otherwise:
        Cursed Technique: Apply
            Using: (n) -> 3 * n + 1
        Reveal: stdout
Reveal: stdout
```
```input
3
4
```
```output
22
22
```

The rules:

- **Tests run in order, and only the chosen arm runs.** A later test is not
  evaluated once an earlier one holds.
- **Every arm ends at one type**, which is what the Switch gives the stages
  after it. An arm may change the type — Int in, Text out — as long as all of
  them do the same.
- **Otherwise may be left out only when every arm keeps the type.** A value no
  Case takes then carries on unchanged.
- **An arm is an ordinary sub-pipeline.** It may read a channel with `From:`
  wherever its Switch could, but it may not define a Channel or hold a Part,
  either of which would exist on one path only.
- **A Switch goes anywhere a stage does**: in a loop body, where a For
  loop's variable reaches its tests, or inside a `Using:` written as a
  pipeline, which is how to branch per element. A `Consider` binding indented
  under the Switch is in scope in every test and arm. The keyword may be left
  out: a bare `Switch` is read as one.

The optimizer works inside each arm as it does anywhere else, and stops at
the Switch's edges: nothing is fused across one.

### Switch errors

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Case: (xs) -> length(xs) > 1
        Maximum Technique: Sum
Reveal: stdout
```
```text
domain: prog.domain: 3:1: this Switch turns List<Int> into Int, so it needs an Otherwise: arm for a value no Case takes
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Case: (xs) -> length(xs) > 1
        Maximum Technique: Sum
    Otherwise:
        Maximum Technique: Count
        Cursed Technique: Apply
            Using: (n) -> totext(n)
Reveal: stdout
```
```text
domain: prog.domain: 6:5: every Switch arm must end at one type: arm 2 gives Text, the first gives Int
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Otherwise:
        Maximum Technique: Sum
    Case: (xs) -> length(xs) > 1
        Maximum Technique: Count
Reveal: stdout
```
```text
domain: prog.domain: 4:5: Otherwise: must be the Switch's last arm
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Case: (xs) -> length(xs)
        Maximum Technique: Sum
    Otherwise:
        Maximum Technique: Count
Reveal: stdout
```
```text
domain: prog.domain: 4:5: Case test must return Bool, got Int
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Maximum Technique: Sum
Reveal: stdout
```
```text
domain: prog.domain: 4:5: a Switch holds only Case: and Otherwise: arms; indent the stages under one
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Using: (xs) -> length(xs) > 1
    Case: (xs) -> length(xs) > 1
        Maximum Technique: Sum
    Otherwise:
        Maximum Technique: Count
Reveal: stdout
```
```text
domain: prog.domain: 4:5: Switch takes no Using: argument; its tests go on its Case: lines
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Case: (xs) -> length(xs) > 1
    Otherwise:
        Maximum Technique: Count
Reveal: stdout
```
```text
domain: prog.domain: 5:5: Case: must be followed by an indented sub-pipeline
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Switch needs Case: arms, e.g.
    Case: (x) -> x > 0
        <stages>
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Switch
    Case: (xs) -> length(xs) > 1
        Consider k As 2
        Maximum Technique: Sum
    Otherwise:
        Maximum Technique: Count
Reveal: stdout
```
```text
domain: prog.domain: 5:9: a Consider binding belongs to a stage: indent it under the stage inside the arm
```

## Cursed Object — globals

A `Consider` binding lasts for one statement. **`Cursed Object`** declares a
name that lasts for the rest of the program, and **`Cursed Tool`** changes its
value.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Object: bump As 10
Cursed Technique: Map Each
    Using: (x) -> x + bump
Reveal: stdout
```
```input
1,2,3
```
```output
[11, 12, 13]
```

The reason to want one is usually a loop. A loop body must hand back the type
it was given, so a loop cannot simply return "the result, and also how many
laps it took". A global is somewhere to put the second thing:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> toint(t)
Cursed Object: laps As 0
Simple Domain: While
    Using: (v) -> v > 1
    Cursed Technique: Apply
        Using: (n) -> (n / 2) also laps := laps + 1
Cursed Technique: Apply
    Using: (v) -> laps
Reveal: stdout
```
```input
20
```
```output
4
```

Inside a lambda, `laps := laps + 1` writes to the global, and `also` runs that
write after computing the lambda's result (see
[expressions.md](expressions.md#updating-a-local--)). `Cursed Tool: laps As
laps + 1` is the same write as a statement of its own.

### Declaring: `As` and `Of`

The two words mean what they mean on a `Consider`: **`As` never sees the
pipeline value; `Of` always does.**

| Written | The global holds |
|---|---|
| `Cursed Object: n As 0` | a value |
| `Cursed Object: n As k + 1` | an expression over globals already declared |
| `Cursed Object: n Of (xs) -> length(xs)` | something computed from the pipeline value at this line |
| `Cursed Object: n Of Sum` | the same, written as an operation |
| `Cursed Object: n Of` + an indented pipeline | the same, written as a sub-pipeline |
| `Cursed Object: n Of Itself` | the pipeline value at this line, unchanged |

In every case the value is computed when the pipeline reaches the line.

`Cursed Object: NAME As expression` declares a global. It is a statement of
its own, it passes the pipeline value through unchanged, and it may come
before `Cursed Energy`:

```domain run
Cursed Object: limit As 12
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n <= limit
Maximum Technique: Count
Reveal: stdout
```
```input
5
12
13
40
```
```output
2
```

The value can also be computed from the current value with `Of`, exactly as
for a `Consider` binding (a lambda, an operation, an indented pipeline, or
`Itself`):

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Object: total Of (xs) -> sum(xs)
Cursed Technique: Map Each
    Using: (n) -> totext(n) + "/" + totext(total)
Reveal: stdout
```
```input
1
2
3
```
```output
[1/6, 2/6, 3/6]
```

Several globals can be declared at once as an indented block of
`NAME As ...` / `NAME Of ...` lines. They are set in order, and each sees the
ones above it:

```domain run
Cursed Object:
    width As 11
    height As 7
    area As width * height
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> n % area
Reveal: stdout
```
```input
5
80
-1
```
```output
[5, 3, 76]
```

A global cannot hold a function. `Cursed Object: f As (x) -> …` is refused;
use a `Consider … As` binding for a helper function.

### Changing a global: `Cursed Tool`

`Cursed Tool: NAME As ...` (or `Of ...`) assigns a new value to an existing
global. It too passes the pipeline value through. Inside a body it runs once
per element:

```domain run
Cursed Object: best As 0
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Map Each
    Shikigami: Ints
    Maximum Technique: Sum
    Cursed Tool: best Of (s) -> max(best, s)
Reveal: stdout
Cursed Technique: Apply
    Using: (xs) -> best
Reveal: stdout
```
```input
1
2

10

4
```
```output
[3, 10, 4]
10
```

A global can also be written with `:=` from any expression. Unlike a
`Consider` binding, a global keeps its value across loop laps and across
statements. This program counts the steps of a Collatz sequence starting
from 6:

```domain run
Cursed Object: laps As 0
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Simple Domain: While
    Using: (v) -> v > 1
    Cursed Technique: Apply
        Using: (v) -> (if v % 2 = 0 then v / 2 else 3 * v + 1) also laps := laps + 1
Cursed Technique: Apply
    Using: (v) -> laps
Reveal: stdout
```
```input
3
3
```
```output
8
```

### Scope

A global is in scope **from its own line to the end of the program**, whatever
block it was declared in. Reading one above its declaration is an error.

A nearer name of the same spelling — a lambda parameter, a `consider` local, a
`Consider` binding — hides the global for as long as that name is in scope.

A global's type is fixed by its declaration, and every later write is checked
against it. A global may not be given a name the language already uses: an
operation, a keyword, a loop kind, a vow, `stdout`/`stdin`, an expression
builtin, or a Channel.

A parameter of the same name hides a global:

```domain run
Cursed Object: n As 100
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> n + 1
Reveal: stdout
```
```input
1
2
```
```output
[2, 3]
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> n + offset
Cursed Object: offset As 10
Reveal: stdout
```
```text
domain: prog.domain: 3:1: Map Each: 4:23: unknown identifier "offset" — "offset" is a global declared at 5:16, and a global is in scope only from its `Cursed Object` line onward; move the declaration above this stage
```

A declaration's own name is not in scope in its initialiser:

```domain ignore
Cursed Object: n As n + 1
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:16: `Cursed Object: n As`: 1:21: unknown identifier "n" — "n" is a global declared at 1:16, and a global is in scope only from its `Cursed Object` line onward; move the declaration above this stage
```

### A declaration inside a loop runs every lap

`Cursed Object` is a statement, so inside a loop body it runs again on every
lap — and a counter declared there is reset every time. Declare it above the
loop and change it with `Cursed Tool`:

```domain ignore
Simple Domain: Repeat 10
    Cursed Object: n As 0        # 0 again every lap — almost certainly a mistake
    Cursed Tool:   n As n + 1    # what was meant, with n declared above the loop
```

The linter warns about the first form. A declaration written with `Of` is
exempt, because reading the value arriving on each lap is the point of it.

A `Cursed Object` inside a Shikigami body works the same way. Every call
re-declares the global, starting it again from its declared value, so a
Shikigami that keeps a counter can be called as often as you like. The global
has one type, though, so every call must give it the same type.

### Where globals cannot reach

- **Parts are isolated.** Each Part starts from the same value *and* the same
  globals. Anything a Part writes to a global is discarded when the Part ends.
- **Channel bodies cannot read or write globals.** A channel's result must not
  depend on when it happened to be computed.
- **Prelude and imported Shikigami cannot read or write globals.** Their
  authors never saw your program's names. A Shikigami defined in your own file
  can.

### What a global costs

A global that nothing writes to after its declaration is a constant, and costs
nothing — `Cursed Object: target As 2020` leaves every optimization available.

A global that *is* written to is different. A statement that reads it no
longer depends only on its input, so the optimizer leaves that statement
exactly as written (see [optimizer.md](optimizer.md)). `domain expansion:
lint` names each statement this applies to.

### Errors with globals

```domain ignore
Cursed Object: k As 1
Cursed Energy: stdin
Cursed Object: k As 2
Reveal: stdout
```
```text
domain: prog.domain: 3:16: "k" is already a global, declared at 1:16; use `Cursed Tool: k As …` to change it
```

```domain ignore
Cursed Energy: stdin
Cursed Tool: k As 2
Reveal: stdout
```
```text
domain: prog.domain: 2:14: "k" is not a global, so `Cursed Tool` has nothing to write to (no globals are declared above this line). Declare it with `Cursed Object: k As …` first
```

```domain ignore
Cursed Object: k As 1
Cursed Energy: stdin
Cursed Tool: k As "two"
Reveal: stdout
```
```text
domain: prog.domain: 3:14: "k" holds Int, so `Cursed Tool` cannot write Text to it; widen it where it is declared (1:16)
```

```domain ignore
Cursed Object: k As 1
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> k := 2.5
Reveal: stdout
```
```text
domain: prog.domain: 4:1: Map Each: 5:21: "k" holds Int, so := cannot write Float to it
```

```domain ignore
Cursed Object: count As 0
Cursed Energy: stdin
Shikigami: Ints
Part "a":
    Cursed Tool: count Of (xs) -> length(xs)
    Cursed Technique: Apply
        Using: (xs) -> count
    Reveal: stdout
Part "b":
    Cursed Technique: Apply
        Using: (xs) -> count
    Reveal: stdout
Cursed Technique: Apply
    Using: (xs) -> count
Reveal: stdout
```
```text
domain: prog.domain: 1:16: "count" is already the built-in operation "Count" (Maximum Technique), so it cannot also be a global — pick another name
```

```domain ignore
Cursed Object: f As (n) -> n + 1
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: prog.domain: 1:16: a global cannot be a function: `Cursed Object: f As` a lambda has no type to hold. Use `Consider f As (…) -> …`, which is inlined at its call sites, or `Cursed Object: f Of (x) -> …` to compute a value from the current one
```

```domain ignore
Cursed Object: k As 1
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> k(n)
Reveal: stdout
```
```text
domain: prog.domain: 5:20: "k" is a global, which is a value rather than a function, so it cannot be called
```

```domain ignore
Cursed Object: seen As 0
Cursed Energy: stdin
Shikigami: Ints
Channel "a":
    Maximum Technique: Sum
    Cursed Tool: seen Of (s) -> s
Channel "b":
    Maximum Technique: Count
Maximum Technique: Combine
    From: a, b
    Using: (a, b) -> a + b
Reveal: stdout
```
```text
domain: prog.domain: 6:5: Cursed Tool is not allowed inside a Channel — a Channel is computed once, before whatever consumes it, so anything it read or wrote would depend on an order nothing downstream can see. Declare the global outside the Channel and set it from the Channel's value once a From: consumer has taken it
```

## Binding Vows — debug assertions

A vow states something that should be true of the current value. It never
changes the value. If it is false, the program stops and reports the vow, the
line, and the value that broke it.

```domain
Binding Vow: Count Equals 200      # the current list has exactly 200 items
Binding Vow: All Values > 0        # every number in the current List<Int> passes

Binding Vow: Holds                 # any test, over any type
    Using: (g) -> rows(g) = cols(g)
```

`Count Equals N` and `All Values <cmp> N` are shorthand for the two commonest
checks on a list of integers; `All Values` accepts `>`, `>=`, `<`, `<=` and
`=`. `Holds` is the general form and takes any lambda returning `Bool`.

A vow that holds is invisible — the value passes through untouched:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Binding Vow: All Values > 0
Maximum Technique: Sum
Reveal: stdout
```
```input
1,2,3
```
```output
6
```

`Holds` works on any type, here a grid:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Binding Vow: Holds
    Using: (g) -> rows(g) = cols(g)
Maximum Technique: Count Cells
    Using: (c) -> c = "#"
Reveal: stdout
```
```input
#.
.#
```
```output
2
```

A Binding Vow states something that must be true of the value at that point.
It passes the value through unchanged; if the claim is false, the program
stops with a message giving the vow and the value. There are three forms:

- `Binding Vow: Count Equals N` (or `Count = N`): the List has N elements. The
  count may instead be computed with a `Count:` lambda.
- `Binding Vow: All Values <cmp> N`, where `<cmp>` is `>`, `>=`, `<`, `<=` or
  `=`: every element of a `List<Int>` compares that way with N.
- `Binding Vow: Holds` with a `Using:` predicate on the whole value.

```domain run
Cursed Energy: stdin
Shikigami: Lines
Binding Vow: Count Equals 3
Cursed Technique: Map Each
    Using: (l) -> toint(l)
Binding Vow: All Values > 0
Binding Vow: Holds
    Using: (xs) -> sum(xs) < 1000
Maximum Technique: Sum
Reveal: stdout
```
```input
12
14
969
```
```output
995
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Map Each
    Shikigami: Lines
    Binding Vow: Count = 2
    Maximum Technique: Join with "+"
Binding Vow: Count Equals
    Count: (xs) -> 2
Reveal: stdout
```
```input
a
b

c
d
```
```output
[a+b, c+d]
```

When a vow fails, the message gives the line of the vow:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Binding Vow: Count Equals 3
Cursed Technique: Map Each
    Using: (l) -> toint(l)
Binding Vow: All Values > 0
Binding Vow: Holds
    Using: (xs) -> sum(xs) < 1000
Maximum Technique: Sum
Reveal: stdout
```
```text
domain: 6:1: vow violated [All Values > 0]: element 1 (-14) violates value > 0; actual value: [12, -14, 100] (in Binding Vow)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Binding Vow: Count Equals 3
Reveal: stdout
```
```text
domain: 3:1: vow violated [Count Equals 3]: expected count 3, got 2; actual value: [1, 2] (in Binding Vow)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Binding Vow: Holds
    Using: (xs) -> sum(xs) > 10
Reveal: stdout
```
```text
domain: 3:1: vow violated [Holds]: predicate is false; actual value: [1, 2] (in Binding Vow)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Binding Vow: Sorted
Reveal: stdout
```
```text
domain: prog.domain: 3:1: unsupported Binding Vow "Sorted" (Count Equals N, All Values <cmp> N, or Holds with a Using: predicate)
```

Vows are for development. `--release` removes them: `domain run --release`
skips them, and `domain build --release` leaves them out of the binary — so a
program must not depend on a vow to work.

## Errors and limits

A program can fail in two ways: when it is checked, before anything runs, or
while it runs. Either way the message goes to standard error, starts with
`domain: `, and the exit status is 1.

### Errors found before the program runs

Lexing, parsing, name resolution and type checking all happen before the
first stage runs. Their messages name the program file, then `line:column`:

```text
domain: <file>: <line>:<column>: <message>
```

Several such errors can be reported together, one per line; the lines after
the first carry only `line:column`. Parsing stops after 10 errors:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> n +
Cursed Technique: Map Each
    Using: (n) -> n *
Cursed Technique: Map Each
    Using: (n) -> n -
Cursed Technique: Map Each
    Using: (n) -> n /
Cursed Technique: Map Each
    Using: (n) -> n %
Cursed Technique: Map Each
    Using: (n) -> n <
Cursed Technique: Map Each
    Using: (n) -> n >
Cursed Technique: Map Each
    Using: (n) -> n =
Cursed Technique: Map Each
    Using: (n) -> n and
Cursed Technique: Map Each
    Using: (n) -> n or
Cursed Technique: Map Each
    Using: (n) -> n <=
Cursed Technique: Map Each
    Using: (n) -> n >=
Reveal: stdout
```
```text
domain: prog.domain: 4:22: unexpected NEWLINE in expression
6:22: unexpected NEWLINE in expression
8:22: unexpected NEWLINE in expression
10:22: unexpected NEWLINE in expression
12:22: unexpected NEWLINE in expression
14:22: unexpected NEWLINE in expression
16:22: unexpected NEWLINE in expression
18:22: unexpected NEWLINE in expression
20:24: unexpected NEWLINE in expression
22:23: unexpected NEWLINE in expression
22:23: too many errors (stopped after 10)
```

Because nothing has run, a program with a check-time error prints nothing to
standard output. The sections above show the check-time errors that belong
to each construct next to it.

### Errors while the program runs

The first runtime error stops the program. Its message has no file name:

```text
domain: <stage line>:<stage column>: [element <i>: <line>:<column>: ]<message> (in <stage>)
```

- The first position is the stage that failed.
- For a stage that works element by element, `element <i>:` or `item <i>:`
  gives the 0-based index of the element being processed, followed by the
  position of the expression that failed.
- `(in <stage>)` names the operation.

```domain ignore
# the error names the element, the expression's position and the stage
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> split(l, ",")
Cursed Technique: Map Each
    Using: (p) -> toint(item(p, 0)) / toint(item(p, 1))
Reveal: stdout
```
```input
8,2
9,3
5,0
```
```text
domain: 6:1: element 2: 7:37: division by zero (in Map Each)
```

When the failing expression is inside a Domain Expansion, the inner position
is the position in the expansion's body:

```domain ignore
Domain Expansion "ratio" (a: Int, b: Int) : Int
    a / b

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Window
    Size: 2
Cursed Technique: Map Each
    Using: (w) -> ratio(item(w, 1), item(w, 0))
Reveal: stdout
```
```input
2
6
0
5
```
```text
domain: 8:1: element 2: 2:7: division by zero (in Map Each)
```

Output already revealed stays revealed. A failure in a later Part does not
take back an earlier Part's line (the `output` block below is what reached
standard output before the error):

```domain ignore
# Part 1 prints before Part 2 fails
Cursed Energy: stdin
Shikigami: Ints
Part "1":
    Maximum Technique: Sum
    Reveal: stdout
Part "2":
    Cursed Technique: Map Each
        Using: (n) -> 100 / (n - 3)
    Maximum Technique: Sum
    Reveal: stdout
```
```input
1
2
3
```
```output
Part 1: 6
```
```text
domain: 8:5: item 2: 9:27: division by zero (in Sum By)
```

The stage named in `(in …)` is the operation that actually ran. The program
above has a `Map Each` followed by `Sum`; Domain ran them as one combined
`Sum By`, reported at the position of the `Map Each` (8:5), with `item 2:`
rather than `element 2:`. Treat the stage name as a hint, and the positions
as the reliable part.

An error inside a prelude Shikigami (see [The prelude](#the-prelude)) is
reported at the line that calls it:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Reveal: stdout
```
```input
1
x
```
```text
domain: 2:1: item 1: "x" is not an integer (in Convert To Integers)
```

#### Common runtime errors

Integer division and remainder by zero are shown under
[Arithmetic](#arithmetic). Indexing past the end of a list or text, a missing
map key, text that is not a number:

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> item(split(l, ","), 2)
Reveal: stdout
```
```input
a,b,c
d,e
```
```text
domain: 3:1: element 1: 4:23: item: index 2 out of range (length 2) (in Map Each)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> charat(l, 3)
Reveal: stdout
```
```input
abcd
ab
```
```text
domain: 3:1: element 1: 4:25: charat: index 3 out of range (length 2) (in Map Each)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> get(tomap(list(tuple("a", 1))), l)
Reveal: stdout
```
```input
a
b
```
```text
domain: 3:1: element 1: 4:22: get: map has no key b (in Map Each)
```

```domain ignore
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> toint(l) * 2
Reveal: stdout
```
```input
4
four
```
```text
domain: 3:1: element 1: 4:24: toint: "four" is not an integer (in Map Each)
```

Reducing an empty list where the result is undefined:

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n > 100
Maximum Technique: Min
Reveal: stdout
```
```input
1
2
```
```text
domain: 5:1: Min of an empty list is undefined (in Min)
```

A Binding Vow that does not hold ([Binding Vows](#binding-vows--debug-assertions))
and a line that a Match Pattern template does not describe
([match-pattern.md](match-pattern.md)) are runtime errors of the same shape.

### Limits

| Limit | Value | Reported as |
|-------|-------|-------------|
| Parse errors reported | 10 | `too many errors (stopped after 10)` |
| Expression nesting | 500 levels | `this nests more than 500 levels deep, which is deeper than Domain reads` |
| Library import chain | 32 files | `import chain deeper than 32 files` |
| Domain Expansion recursion | 100000 calls deep | `Domain Expansion <name>: recursion deeper than 100000 calls` |
| `Simple Domain: While` laps | 1,000,000,000 | `loop exceeded 1000000000 iterations (non-terminating?)` |
| `Simple Domain: Iterate Until Fixed Point` laps | 1,000,000,000 | `did not converge within 1000000000 iterations` |

#### Expression nesting

An expression may nest at most 500 levels. Each binary operator counts as a
level, so a long chain of `+` reaches the limit as surely as deep
parentheses. A lambda that adds 601 ones, `(t) -> 1 + 1 + … + 1`, is refused:

```text
domain: prog.domain: 3:2015: this nests more than 500 levels deep, which is deeper than Domain reads
```

#### Import chain

A program may import a library that imports another, and so on, at most 32
files deep. Here `lib/deep/d1` imports `d2`, which imports `d3`, up to `d33`
(each file holds one `Inherited Technique:` line, except the last, and one
Domain Expansion `f<i>`). A chain of 32 files is accepted; 33 is refused:

```domain ignore
Inherited Technique: lib/deep/d1
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> f1(n)
Reveal: stdout
```
```text
domain: prog.domain: 1:1: import chain deeper than 32 files
```

#### Recursion depth

A Domain Expansion may be at most 100000 calls deep, in the interpreter and in
compiled programs alike; the error is shown under
[Recursion and memoisation](#recursion-and-memoisation).

#### Loop laps

`Simple Domain: While` and `Simple Domain: Iterate Until Fixed Point` stop
with an error after 1,000,000,000 laps. Reaching that takes minutes (about
three and a half minutes for the first program below and two for the second,
on the machine these examples were run on), so the error is a guard against a
loop that never ends, not something to rely on.

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Simple Domain: While
    Using: (v) -> v >= 0
    Cursed Technique: Apply
        Using: (v) -> v + 1
Reveal: stdout
```
```input
0
```
```text
domain: 4:1: loop exceeded 1000000000 iterations (non-terminating?) (in Simple Domain (While))
```

```domain ignore
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Simple Domain: Iterate Until Fixed Point
    Cursed Technique: Apply
        Using: (v) -> v + 1
Reveal: stdout
```
```input
1
```
```text
domain: 4:1: did not converge within 1000000000 iterations (in Simple Domain (Fixed Point))
```

`Repeat N` and the `For` loops run a number of laps fixed before they start, so
this limit does not apply to them.
